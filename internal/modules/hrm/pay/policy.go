package pay

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/shopspring/decimal"
)

// Policy is a bundle resolved for one period and jurisdiction, ready to compute.
type Policy struct {
	// paid reads the params in force on the pay date, for the elements that go by it.
	paid         *Policy
	jurisdiction string
	apart        bool
	resolved     Resolved
	params       map[string]Param // by the period
	facts        map[string]Fact
	classes      map[string]class // each by the date it goes by
	elements     []element        // contributions, then taxes
	questions    []Question
}

type element struct {
	id    string
	class Class
	by    Recognition
	on    string // the day it is recognised
	rows  []row
	rules []rule          // what each row comes to
	pools map[string]bool // its rules accumulate in
}

type base struct {
	include    []string
	deduct     map[string]bool
	allowances []allowance
	floor, cap *decimal.Decimal
}

type allowance struct {
	amount decimal.Decimal
	per    string
}

type rule struct {
	coverage Coverage
	by       string
	base     base
	price    price  // without a calculation unless covered
	per      string // the classification that may pick another
	prices   map[string]price
	running  *running // nil: payment by payment
}

// Unsupported is a situation the policy cannot price. It is always an error: a value guessed
// in its place would look right and be wrong.
type Unsupported struct {
	Code, Object string
	Jurisdiction string // of the param or element, when it has one of its own
	From         string // the version that begins within the period, or the day of the payment in the way
}

const (
	// PolicyChangesWithinPeriod: Object has one version on the period's first day, another on its last.
	PolicyChangesWithinPeriod = "policy_changes_within_period"
	// JurisdictionUnknown: the bundle never names it, so a local rule may be missing.
	JurisdictionUnknown = "jurisdiction_unknown"
	// JurisdictionMismatch: a case worked somewhere the policy was not resolved for.
	JurisdictionMismatch = "jurisdiction_mismatch"
	// ParamMissing: no version of the param is in force.
	ParamMissing = "param_missing"
	// FactMissing, AmountMissing: a rule asks for something the case does not say.
	FactMissing   = "fact_missing"
	AmountMissing = "amount_missing"
	// FactInvalid: the case says of a fact something that is none of its options.
	FactInvalid = "fact_invalid"
	// ClassMissing: no version of the classification is in force.
	ClassMissing = "class_missing"
	// ClassUnresolved: no rule of the classification holds, and it has no value for that.
	ClassUnresolved = "class_unresolved"
)

func (u *Unsupported) Error() string { return "pay: " + u.Code + ": " + u.Object }

// Period is the days worked and the day they are paid, each YYYY-MM-DD.
type Period struct {
	Start, End, PayDate string
	// Apart is a payment beside the period's own payroll: what is owed once for the period is not
	// owed on it.
	Apart bool
}

// Resolve picks what is in force for a period in a jurisdiction: of each object the most
// specific jurisdiction's, in its latest version. An element recognised by pay date, and the
// params it reads, go by that day; everything else by the period.
func (b Bundle) Resolve(ext Extension, at Period, jurisdiction string) (*Policy, error) {
	if !slices.Contains(b.jurisdictions(), jurisdiction) {
		return nil, &Unsupported{Code: JurisdictionUnknown, Object: jurisdiction}
	}
	if at.Start == "" || at.Start > at.End || at.PayDate == "" {
		return nil, fmt.Errorf("pay: period from %q to %q, paid on %q", at.Start, at.End, at.PayDate)
	}
	contributions := map[string]bool{}
	if at.Apart {
		b, contributions = b.apart(at, jurisdiction)
	}
	paramKey := func(p Param) version { return version{p.ID, p.Jurisdiction, p.From} }

	params, paidParams := map[string]int{}, map[string]int{}
	first, last, onPayDate := latest(b.Params, at.Start, jurisdiction, paramKey), latest(b.Params, at.End, jurisdiction, paramKey), latest(b.Params, at.PayDate, jurisdiction, paramKey)
	for _, v := range b.Params {
		byPeriod, byPayDate := b.ReadBy(v.ID)
		if i, ok := last[v.ID]; ok && byPeriod {
			if j, ok := first[v.ID]; !ok || i != j {
				return nil, changesWithin(paramKey(b.Params[i]))
			}
			params[v.ID] = i
		}
		if i, ok := onPayDate[v.ID]; ok && byPayDate {
			paidParams[v.ID] = i
		}
	}

	elements, err := inForce(b.Elements, at, jurisdiction, func(e Element) (version, Recognition) { return elementKey(e), e.Recognition })
	if err != nil {
		return nil, err
	}
	classes, err := inForce(b.Classifications, at, jurisdiction, func(c Classification) (version, Recognition) {
		return version{c.ID, c.Jurisdiction, c.From}, c.Recognition
	})
	if err != nil {
		return nil, err
	}

	p := &Policy{jurisdiction: jurisdiction, apart: at.Apart, params: map[string]Param{}, facts: b.facts(), classes: map[string]class{}, resolved: Resolved{Jurisdiction: jurisdiction}}
	// What an element recognised by pay date reads.
	byPayDate := &Policy{jurisdiction: jurisdiction, params: map[string]Param{}}
	p.paid = byPayDate
	for i, v := range b.Params {
		j, inPeriod := params[v.ID]
		k, inPaid := paidParams[v.ID]
		inPeriod, inPaid = inPeriod && i == j, inPaid && i == k
		if inPeriod {
			p.params[v.ID] = v
		}
		if inPaid {
			byPayDate.params[v.ID] = v
		}
		if inPeriod || inPaid {
			p.resolved.Params = append(p.resolved.Params, v)
		}
	}
	for i, e := range b.Elements {
		if j, ok := elements[e.ID]; ok && i == j {
			p.resolved.Elements = append(p.resolved.Elements, e)
		}
	}
	for i, c := range b.Classifications {
		if j, ok := classes[c.ID]; !ok || i != j {
			continue
		}
		p.resolved.Classifications = append(p.resolved.Classifications, c)
		from := p
		if c.Recognition == ByPayDate {
			from = byPayDate
		}
		if p.classes[c.ID], err = from.compileClass(c); err != nil {
			return nil, fmt.Errorf("pay: %s: %w", c.ID, err)
		}
	}
	for _, f := range b.Facts {
		if p.resolved.asks(f.ID) {
			p.resolved.Facts = append(p.resolved.Facts, f)
		}
	}
	for _, q := range b.Questions {
		if p.resolved.asks(q.ID) {
			p.questions = append(p.questions, q)
		}
	}
	for _, class := range []Class{Contribution, Tax} {
		for _, e := range p.resolved.Elements {
			if e.Class != class {
				continue
			}
			from := p
			if e.Recognition == ByPayDate {
				from = byPayDate
			}
			on := at.End
			if e.Recognition == ByPayDate {
				on = at.PayDate
			}
			c, err := from.compile(e, ext, contributions, p.classes, on)
			if err != nil {
				return nil, fmt.Errorf("pay: %s: %w", e.ID, err)
			}
			p.elements = append(p.elements, c)
		}
		if class == Contribution {
			for _, e := range p.elements {
				contributions[e.id] = true
			}
		}
	}
	return p, nil
}

func elementKey(e Element) version { return version{e.ID, e.Jurisdiction, e.From} }

// apart is the bundle less the contributions a payment apart from the period's payroll does not owe,
// with their IDs: there they come to nothing. What only they ask goes with them, so it is neither
// asked of anyone nor holds up a payment it does not price.
func (b Bundle) apart(at Period, jurisdiction string) (Bundle, map[string]bool) {
	byPeriod, byPayDate := latest(b.Elements, at.End, jurisdiction, elementKey), latest(b.Elements, at.PayDate, jurisdiction, elementKey)
	gone, owed := map[string]bool{}, Bundle{}
	for n, e := range b.Elements {
		i, ok := byPeriod[e.ID]
		if !ok || b.Elements[i].Recognition == ByPayDate {
			i, ok = byPayDate[e.ID]
		}
		switch {
		case !ok || i != n:
		case e.dueApart():
			owed.Elements = append(owed.Elements, e)
		default:
			gone[e.ID] = true
		}
	}
	left := b
	left.Elements = slices.DeleteFunc(slices.Clone(b.Elements), func(e Element) bool { return gone[e.ID] })
	left.Classifications = slices.DeleteFunc(slices.Clone(b.Classifications), func(c Classification) bool {
		asks := func(e Element) bool { return e.classifies(c.ID) }
		return slices.ContainsFunc(b.Elements, asks) && !slices.ContainsFunc(owed.Elements, asks)
	})
	owed.Classifications = left.Classifications
	left.Params = slices.DeleteFunc(slices.Clone(b.Params), func(p Param) bool { return b.isRead(p.ID) && !owed.isRead(p.ID) })
	return left, gone
}

// classifies tells whether a rule turns on a classification.
func (e Element) classifies(id string) bool {
	return slices.ContainsFunc(e.Who, func(r Rule) bool {
		return r.Per != nil && r.Per.Class == id || slices.ContainsFunc(r.When, func(c Condition) bool { return c.Class == id })
	})
}

// isRead tells whether a rule of the bundle reads a param; a country's code may read any other.
func (b Bundle) isRead(param string) bool {
	return slices.ContainsFunc(b.Elements, func(e Element) bool { return e.reads(param) }) ||
		slices.ContainsFunc(b.Classifications, func(c Classification) bool { return c.reads(param) })
}

func (c Classification) reads(param string) bool {
	return slices.ContainsFunc(c.Rules, func(r ClassRule) bool { return compares(r.When, param) })
}

// ReadBy tells which dates pick a param's version: the pay date when an element recognised by
// it reads the param, the period when another does, or none, as a country's code may. No date
// of a period picks an annual one.
func (b Bundle) ReadBy(param string) (period, payDate bool) {
	if slices.ContainsFunc(b.Params, func(p Param) bool { return p.ID == param && p.Use == Annual }) {
		return false, false
	}
	read := func(by Recognition, reads bool) {
		payDate = payDate || reads && by == ByPayDate
		period = period || reads && by != ByPayDate
	}
	for _, e := range b.Elements {
		read(e.Recognition, e.reads(param))
	}
	for _, c := range b.Classifications {
		read(c.Recognition, c.reads(param))
	}
	return period || !payDate, payDate
}

func (e Element) reads(param string) bool {
	return e.Base.reads(param) || slices.ContainsFunc(e.Who, func(r Rule) bool {
		return compares(r.When, param) || names(r.Args, param) || r.Base != nil && r.Base.reads(param) ||
			r.Per != nil && slices.ContainsFunc(slices.Collect(maps.Values(r.Per.Args)), func(a json.RawMessage) bool { return names(a, param) })
	})
}

func (b Base) reads(param string) bool {
	o := Operand("$" + param)
	in := func(l *Limit) bool { return l != nil && (l.Of == o || l.Times == o) }
	return in(b.Floor) || in(b.Cap) || slices.ContainsFunc(b.Allowances, func(a Allowance) bool { return a.Amount == o })
}

// names tells whether a method's arguments read a param.
func names(args []byte, param string) bool {
	return bytes.Contains(args, []byte(`"$`+param+`"`))
}

func compares(when []Condition, param string) bool {
	return slices.ContainsFunc(when, func(c Condition) bool { return c.Value == Operand("$"+param) })
}

type version struct{ id, jurisdiction, from string }

// latest is the index of the version of each object in force on a day.
func latest[T any](all []T, day, jurisdiction string, key func(T) version) map[string]int {
	best := map[string]int{}
	for i, o := range all {
		k := key(o)
		if k.from > day || !within(jurisdiction, k.jurisdiction) {
			continue
		}
		if j, ok := best[k.id]; ok {
			had := key(all[j])
			if len(k.jurisdiction) < len(had.jurisdiction) || k.jurisdiction == had.jurisdiction && k.from < had.from {
				continue
			}
		}
		best[k.id] = i
	}
	return best
}

// inForce is the index of the version of each object that applies to a period, by the date the
// object goes by.
func inForce[T any](all []T, at Period, jurisdiction string, read func(T) (version, Recognition)) (map[string]int, error) {
	out := map[string]int{}
	key := func(o T) version { k, _ := read(o); return k }
	first, last, onPayDate := latest(all, at.Start, jurisdiction, key), latest(all, at.End, jurisdiction, key), latest(all, at.PayDate, jurisdiction, key)
	for _, o := range all {
		id := key(o).id
		// The version at the end of the period says which date the object goes by; one that
		// begins between then and the pay date says it itself.
		i, ok := last[id]
		if !ok {
			if i, ok = onPayDate[id]; !ok {
				continue
			}
			if _, by := read(all[i]); by != ByPayDate {
				continue
			}
		}
		k, by := read(all[i])
		if by == ByPayDate {
			if i, ok = onPayDate[id]; ok {
				out[id] = i
			}
			continue
		}
		if j, ok := first[id]; !ok || i != j {
			return nil, changesWithin(k)
		}
		out[id] = i
	}
	return out, nil
}

func changesWithin(v version) error {
	return &Unsupported{Code: PolicyChangesWithinPeriod, Object: v.id, Jurisdiction: v.jurisdiction, From: v.from}
}

// within tells whether jurisdiction is scope or lies inside it; an empty scope is the country.
func within(jurisdiction, scope string) bool {
	return scope == "" || jurisdiction == scope || strings.HasPrefix(jurisdiction, scope+".")
}

// jurisdictions are the country and every one the bundle names.
func (b Bundle) jurisdictions() []string {
	out := []string{b.Country}
	for _, p := range b.Params {
		out = append(out, p.Jurisdiction)
	}
	for _, e := range b.Elements {
		out = append(out, e.Jurisdiction)
	}
	for _, c := range b.Classifications {
		out = append(out, c.Jurisdiction)
	}
	slices.Sort(out)
	return slices.DeleteFunc(slices.Compact(out), func(j string) bool { return j == "" })
}

func (p *Policy) compileBase(b Base, contributions map[string]bool) (base, error) {
	out := base{include: b.Include, deduct: map[string]bool{}}
	for _, d := range b.Deduct {
		switch {
		case d == AllContributions:
			for id := range contributions {
				out.deduct[id] = true
			}
		case contributions[d]:
			out.deduct[d] = true
		default:
			return out, fmt.Errorf("deducts %q, which is not a contribution in force", d)
		}
	}
	for _, a := range b.Allowances {
		v, err := p.Number(a.Amount)
		if err != nil {
			return out, err
		}
		out.allowances = append(out.allowances, allowance{amount: v, per: a.Per})
	}
	var err error
	if out.floor, err = p.limit(b.Floor); err != nil {
		return out, err
	}
	if out.cap, err = p.limit(b.Cap); err != nil {
		return out, err
	}
	if out.floor != nil && out.cap != nil && out.floor.GreaterThan(*out.cap) {
		return out, fmt.Errorf("floor %s is above cap %s", out.floor, out.cap)
	}
	return out, nil
}

// compile reads an element with what is in force; on is the day it is recognised.
func (p *Policy) compile(e Element, ext Extension, contributions map[string]bool, classes map[string]class, on string) (element, error) {
	out := element{id: e.ID, class: e.Class, by: e.Recognition, on: on, pools: map[string]bool{}}
	own, err := p.compileBase(e.Base, contributions)
	if err != nil {
		return out, err
	}
	for _, r := range e.Who {
		c, of := rule{coverage: r.Coverage, base: own}, e.Base
		if r.Base != nil {
			of = *r.Base
			if c.base, err = p.compileBase(of, contributions); err != nil {
				return out, fmt.Errorf("rule %s: %w", r.ID, err)
			}
		}
		if r.By != nil {
			c.by = r.By.ID
		}
		when, err := p.tests(r.When)
		if err != nil {
			return out, err
		}
		for _, w := range when {
			if _, ok := classes[w.id]; w.about == ofClass && !ok {
				return out, &Unsupported{Code: ClassMissing, Object: w.id}
			}
		}
		if r.Coverage == Covered {
			m, ok := ext.method(r.Method)
			if !ok {
				return out, fmt.Errorf("rule %s: unknown method %q", r.ID, r.Method)
			}
			priced := func(args json.RawMessage) (price, error) {
				calc, err := m(args, p)
				if err != nil {
					return price{}, err
				}
				if r.Accumulate == nil {
					return price{calc: calc}, nil
				}
				return p.price(e, of, r.Method, args, calc)
			}
			if c.price, err = priced(r.Args); err != nil {
				return out, fmt.Errorf("rule %s: %w", r.ID, err)
			}
			if r.Accumulate != nil {
				if c.running, err = accumulate(*r.Accumulate, of, e.Jurisdiction, on); err != nil {
					return out, fmt.Errorf("rule %s: %w", r.ID, err)
				}
				out.pools[r.Accumulate.Pool] = true
			}
			if r.Per != nil {
				if _, ok := classes[r.Per.Class]; !ok {
					return out, &Unsupported{Code: ClassMissing, Object: r.Per.Class}
				}
				c.per, c.prices = r.Per.Class, map[string]price{}
				for value, args := range r.Per.Args {
					if c.prices[value], err = priced(args); err != nil {
						return out, fmt.Errorf("rule %s for %s: %w", r.ID, value, err)
					}
				}
			}
		}
		out.rows, out.rules = append(out.rows, row{id: r.ID, when: when, unsettled: r.Unsettled != nil}), append(out.rules, c)
	}
	return out, nil
}

func (x Extension) method(name string) (Method, bool) {
	if m, ok := methods[name]; ok {
		return m, true
	}
	m, ok := x.Methods[name]
	return m, ok
}

func (p *Policy) limit(l *Limit) (*decimal.Decimal, error) {
	if l == nil {
		return nil, nil
	}
	v, err := p.Number(l.Of)
	if err != nil || l.Times == "" {
		return &v, err
	}
	times, err := p.Number(l.Times)
	v = v.Mul(times)
	return &v, err
}

func (p *Policy) param(o Operand) (Param, error) {
	id, ok := strings.CutPrefix(string(o), "$")
	if !ok {
		return Param{}, fmt.Errorf("%q is not a param", o)
	}
	v, ok := p.params[id]
	if !ok {
		return v, &Unsupported{Code: ParamMissing, Object: id}
	}
	return v, nil
}

// Number is an operand's value: a literal, or a param in force.
func (p *Policy) Number(o Operand) (decimal.Decimal, error) {
	if !strings.HasPrefix(string(o), "$") {
		return plain(string(o))
	}
	v, err := p.param(o)
	if err != nil {
		return decimal.Decimal{}, err
	}
	return plain(v.Value)
}

// Brackets is a schedule param in force.
func (p *Policy) Brackets(o Operand) ([]Bracket, error) {
	v, err := p.param(o)
	if err == nil && v.Kind != Brackets {
		err = fmt.Errorf("%s is not a schedule", v.ID)
	}
	return v.Brackets, err
}

// plainNumber is the shape of every number in a bundle: no sign, no exponent, bounded size.
var plainNumber = regexp.MustCompile(`^[0-9]{1,15}(\.[0-9]{1,6})?$`)

func plain(s string) (decimal.Decimal, error) {
	if !plainNumber.MatchString(s) {
		return decimal.Decimal{}, fmt.Errorf("%q is not a plain number", s)
	}
	return decimal.NewFromString(s)
}

// ValidBrackets reports whether a schedule rises step by step to one last step without a bound.
func ValidBrackets(b []Bracket) error {
	prev := decimal.Zero
	for i, x := range b {
		if last := i == len(b)-1; (x.Upper == nil) != last {
			return errors.New("only the last step has no upper bound")
		}
		if x.Upper != nil {
			if !x.Upper.GreaterThan(prev) {
				return errors.New("steps do not rise")
			}
			prev = *x.Upper
		}
	}
	if len(b) == 0 {
		return errors.New("no steps")
	}
	return nil
}

// Jurisdiction is the one the policy was resolved for.
func (p *Policy) Jurisdiction() string { return p.jurisdiction }

// Apart tells that it is for a payment beside the period's own payroll.
func (p *Policy) Apart() bool { return p.apart }
