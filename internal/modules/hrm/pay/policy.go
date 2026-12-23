package pay

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/shopspring/decimal"
)

// Policy is a bundle resolved for one period and jurisdiction, ready to compute.
type Policy struct {
	jurisdiction string
	resolved     Resolved
	params       map[string]Param // by the period
	elements     []element        // contributions, then taxes
}

type element struct {
	id         string
	class      Class
	include    []string
	deduct     map[string]bool
	allowances []allowance
	floor, cap *decimal.Decimal
	rules      []rule
}

type allowance struct {
	amount decimal.Decimal
	per    string
}

type rule struct {
	id       string
	when     []condition
	coverage Coverage
	calc     Calc // nil unless covered
}

type condition struct {
	fact, op string
	value    decimal.Decimal
}

// Unsupported is a situation the policy cannot price. It is always an error: a value guessed
// in its place would look right and be wrong.
type Unsupported struct {
	Code, Object string
	Jurisdiction string // of the param or element, when it has one of its own
	From         string // the version that begins within the period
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
)

func (u *Unsupported) Error() string { return "pay: " + u.Code + ": " + u.Object }

// Period is the days worked and the day they are paid, each YYYY-MM-DD.
type Period struct{ Start, End, PayDate string }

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
	paramKey := func(p Param) version { return version{p.ID, p.Jurisdiction, p.From} }
	elementKey := func(e Element) version { return version{e.ID, e.Jurisdiction, e.From} }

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

	elements := map[string]int{}
	first, last, onPayDate = latest(b.Elements, at.Start, jurisdiction, elementKey), latest(b.Elements, at.End, jurisdiction, elementKey), latest(b.Elements, at.PayDate, jurisdiction, elementKey)
	for _, e := range b.Elements {
		// The version at the end of the period says which date the element goes by; one that
		// begins between then and the pay date says it itself.
		i, ok := last[e.ID]
		if !ok {
			if i, ok = onPayDate[e.ID]; !ok || b.Elements[i].Recognition != ByPayDate {
				continue
			}
		}
		if b.Elements[i].Recognition == ByPayDate {
			if i, ok = onPayDate[e.ID]; ok {
				elements[e.ID] = i
			}
			continue
		}
		if j, ok := first[e.ID]; !ok || i != j {
			return nil, changesWithin(elementKey(b.Elements[i]))
		}
		elements[e.ID] = i
	}

	p := &Policy{jurisdiction: jurisdiction, params: map[string]Param{}, resolved: Resolved{Jurisdiction: jurisdiction}}
	// What an element recognised by pay date reads.
	byPayDate := &Policy{jurisdiction: jurisdiction, params: map[string]Param{}}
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
	contributions := map[string]bool{}
	for _, class := range []Class{Contribution, Tax} {
		for _, e := range p.resolved.Elements {
			if e.Class != class {
				continue
			}
			from := p
			if e.Recognition == ByPayDate {
				from = byPayDate
			}
			c, err := from.compile(e, ext, contributions)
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

// ReadBy tells which dates pick a param's version: the pay date when an element recognised by
// it reads the param, the period when another does, or none, as a country's code may. No date
// of a period picks an annual one.
func (b Bundle) ReadBy(param string) (period, payDate bool) {
	if slices.ContainsFunc(b.Params, func(p Param) bool { return p.ID == param && p.Use == Annual }) {
		return false, false
	}
	for _, e := range b.Elements {
		if !e.reads(param) {
			continue
		}
		if e.Recognition == ByPayDate {
			payDate = true
		} else {
			period = true
		}
	}
	return period || !payDate, payDate
}

func (e Element) reads(param string) bool {
	o := Operand("$" + param)
	in := func(l *Limit) bool { return l != nil && (l.Of == o || l.Times == o) }
	return in(e.Base.Floor) || in(e.Base.Cap) ||
		slices.ContainsFunc(e.Base.Allowances, func(a Allowance) bool { return a.Amount == o }) ||
		slices.ContainsFunc(e.Who, func(r Rule) bool {
			return slices.ContainsFunc(r.When, func(c Condition) bool { return c.Value == o }) ||
				bytes.Contains(r.Args, []byte(`"`+string(o)+`"`))
		})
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
	slices.Sort(out)
	return slices.DeleteFunc(slices.Compact(out), func(j string) bool { return j == "" })
}

func (p *Policy) compile(e Element, ext Extension, contributions map[string]bool) (element, error) {
	out := element{id: e.ID, class: e.Class, include: e.Base.Include, deduct: map[string]bool{}}
	for _, d := range e.Base.Deduct {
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
	for _, a := range e.Base.Allowances {
		v, err := p.Number(a.Amount)
		if err != nil {
			return out, err
		}
		out.allowances = append(out.allowances, allowance{amount: v, per: a.Per})
	}
	var err error
	if out.floor, err = p.limit(e.Base.Floor); err != nil {
		return out, err
	}
	if out.cap, err = p.limit(e.Base.Cap); err != nil {
		return out, err
	}
	if out.floor != nil && out.cap != nil && out.floor.GreaterThan(*out.cap) {
		return out, fmt.Errorf("floor %s is above cap %s", out.floor, out.cap)
	}
	for _, r := range e.Who {
		c := rule{id: r.ID, coverage: r.Coverage}
		for _, w := range r.When {
			v, err := p.Number(w.Value)
			if err != nil {
				return out, err
			}
			c.when = append(c.when, condition{fact: w.Fact, op: w.Op, value: v})
		}
		if r.Coverage == Covered {
			m, ok := ext.method(r.Method)
			if !ok {
				return out, fmt.Errorf("rule %s: unknown method %q", r.ID, r.Method)
			}
			if c.calc, err = m(r.Args, p); err != nil {
				return out, fmt.Errorf("rule %s: %w", r.ID, err)
			}
		}
		out.rules = append(out.rules, c)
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
