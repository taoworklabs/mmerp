package pay

import (
	"fmt"
	"slices"

	"github.com/shopspring/decimal"
)

// Classification names what a case is, as one of a few values: the first rule that holds gives
// it. It asks facts and amounts, never another classification, so there is one layer of them.
type Classification struct {
	ID           string            `json:"id"`
	Names        map[string]string `json:"names"`
	Owner        FactOwner         `json:"owner"`
	Jurisdiction string            `json:"jurisdiction,omitempty"`
	From         string            `json:"from"`
	Recognition  Recognition       `json:"recognition,omitempty"`
	Values       []Choice          `json:"values"`
	Rules        []ClassRule       `json:"rules"`
	// Otherwise is the value when no rule holds; Unresolved stops the computation instead.
	Otherwise string `json:"otherwise"`
}

// Unresolved in Otherwise: a case no rule holds for is not one this bundle knows.
const Unresolved = "unresolved"

type ClassRule struct {
	ID   string      `json:"id"` // never comes to mean something else
	When []Condition `json:"when"`
	Is   string      `json:"is"`
	// Unsettled is what the law leaves open about the rule, as of an element's.
	Unsettled map[string]string `json:"unsettled,omitempty"`
}

// Trace is how a rule was picked, enough to say so to whoever asks about the amount.
type Trace struct {
	Rule string `json:"rule,omitempty"` // empty: no rule held, the classification's otherwise
	// Others are the rules after it that hold too: what would apply were it not for this one.
	Others []string `json:"others,omitempty"`
	// Asked is every fact, classification and amount read to get there, once each.
	Asked []Asked `json:"asked,omitempty"`
	// Unsettled: the law leaves the rule open.
	Unsettled bool `json:"unsettled,omitempty"`
}

type Asked struct {
	What   string `json:"what"` // the ID of a fact or a classification, or a tag
	Value  string `json:"value"`
	Source Source `json:"source"`
	Why    *Trace `json:"why,omitempty"` // of a classification
}

// Asks tells whether a fact was read to get there.
func (t Trace) Asks(fact string) bool {
	return slices.ContainsFunc(t.Asked, func(a Asked) bool { return a.What == fact || a.Why != nil && a.Why.Asks(fact) })
}

// Open lists what has to be settled before the amounts count: facts computed on trial, by ID,
// and rules the law leaves open, as object/rule.
func (t Trace) Open(object string) []string {
	var out []string
	if t.Unsettled {
		out = append(out, object+"/"+t.Rule)
	}
	for _, a := range t.Asked {
		if a.Source == OnTrial {
			out = append(out, a.What)
		}
		if a.Why != nil {
			out = append(out, a.Why.Open(a.What)...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// subject is what a condition is about.
type subject int

const (
	ofFact subject = iota
	ofClass
	ofAmount
)

// test is a condition ready to ask: of a number against value, or of a choice among in.
type test struct {
	about subject
	id    string
	op    string
	value decimal.Decimal
	in    []string
}

type row struct {
	id        string
	when      []test
	unsettled bool
}

type class struct {
	by        Recognition
	rows      []row
	is        []string // by row
	otherwise string
}

// tests makes conditions ready, with the params in force.
func (p *Policy) tests(when []Condition) ([]test, error) {
	var out []test
	for _, w := range when {
		t := test{id: w.Fact, op: w.Op, in: w.In}
		if w.Class != "" {
			t.about, t.id = ofClass, w.Class
		} else if w.Amount != "" {
			t.about, t.id = ofAmount, w.Amount
		}
		if len(w.In) == 0 {
			var err error
			if t.value, err = p.Number(w.Value); err != nil {
				return nil, err
			}
		}
		out = append(out, t)
	}
	return out, nil
}

func (p *Policy) compileClass(c Classification) (class, error) {
	out := class{by: c.Recognition, otherwise: c.Otherwise}
	for _, r := range c.Rules {
		when, err := p.tests(r.When)
		if err != nil {
			return out, fmt.Errorf("rule %s: %w", r.ID, err)
		}
		out.rows, out.is = append(out.rows, row{id: r.ID, when: when, unsettled: r.Unsettled != nil}), append(out.is, r.Is)
	}
	return out, nil
}

// asking answers the conditions of one case, working out each classification once.
type asking struct {
	p       *Policy
	c       Case
	by      Recognition // of what asks
	classes map[string]classified
	// contributed is AllContributions of the case, nil where they were not computed.
	contributed *decimal.Decimal
}

type classified struct {
	value   string
	why     Trace
	unknown *Unsupported
}

// said is what the case states on the date that what asks goes by.
func (x *asking) said() Said {
	if x.by == ByPayDate && x.c.OnPayDate != nil {
		return *x.c.OnPayDate
	}
	return Said{Facts: x.c.Facts, Choices: x.c.Choices, Lapsed: x.c.Lapsed}
}

// first is the index of the first row whose conditions all hold, -1 when none does, and how it
// was found. A row that has one that does not hold is passed over whatever else is unknown; one
// that only an unknown keeps from being decided is unknown itself, never passed over, because the
// rows under it are right only where it is not.
func (x *asking) first(rows []row) (int, Trace, *Unsupported, error) {
	var t Trace
	for i, r := range rows {
		holds, unknown, err := x.holds(r.when, &t)
		if err != nil || unknown != nil {
			return -1, t, unknown, err
		}
		if !holds {
			continue
		}
		t.Rule, t.Unsettled = r.id, r.unsettled
		for _, o := range rows[i+1:] {
			if len(o.when) == 0 {
				continue // it holds for everyone
			}
			also, unknown, err := x.holds(o.when, &Trace{})
			if err != nil {
				return -1, t, nil, err
			}
			if also && unknown == nil {
				t.Others = append(t.Others, o.id)
			}
		}
		return i, t, nil, nil
	}
	return -1, t, nil, nil
}

// holds asks from the left and stops at the first that does not hold.
func (x *asking) holds(when []test, t *Trace) (holds bool, unknown *Unsupported, err error) {
	for _, w := range when {
		v, why, missing, err := x.value(w)
		if err != nil {
			return false, nil, err
		}
		if missing != nil {
			if unknown == nil {
				unknown = missing
			}
			continue
		}
		if !slices.ContainsFunc(t.Asked, func(a Asked) bool { return a.What == w.id }) {
			t.Asked = append(t.Asked, Asked{What: w.id, Value: v.String(), Source: v.source, Why: why})
		}
		if len(w.in) > 0 && !slices.Contains(w.in, v.choice) || len(w.in) == 0 && !ops[w.op](v.number.Cmp(w.value)) {
			return false, nil, nil
		}
	}
	return unknown == nil, unknown, nil
}

func (x *asking) value(w test) (v value, why *Trace, unknown *Unsupported, err error) {
	switch w.about {
	case ofClass:
		c, err := x.class(w.id)
		return value{choice: c.value, source: Computed}, &c.why, c.unknown, err
	case ofAmount:
		n, ok := x.c.Amounts[w.id]
		if w.id == AllContributions && x.contributed != nil {
			n, ok = *x.contributed, true
		}
		if !ok {
			return v, nil, nil, &Unsupported{Code: AmountMissing, Object: w.id}
		}
		return value{number: n, source: Computed}, nil, nil, nil
	}
	v, known, err := x.p.facts[w.id].of(x.said())
	if err == nil && !known {
		unknown = &Unsupported{Code: FactMissing, Object: w.id}
	}
	return v, nil, unknown, err
}

func (x *asking) class(id string) (classified, error) {
	if c, ok := x.classes[id]; ok {
		return c, nil
	}
	c := x.p.classes[id]
	// It goes by its own date, whatever that of the element that asks it.
	by := x.by
	x.by = c.by
	i, why, unknown, err := x.first(c.rows)
	x.by = by
	if err != nil {
		return classified{}, err
	}
	out := classified{value: c.otherwise, why: why, unknown: unknown}
	if i >= 0 {
		out.value = c.is[i]
	} else if unknown == nil && c.otherwise == Unresolved {
		out.unknown = &Unsupported{Code: ClassUnresolved, Object: id}
	}
	x.classes[id] = out
	return out, nil
}

func (b Bundle) checkClassification(c Classification, facts map[string]Fact, p *problems) {
	if !named(c.Names) {
		p.add(c.ID, "needs a name in every language it lists")
	}
	if r := c.Recognition; r != "" && r != ByPeriod && r != ByPayDate {
		p.add(c.ID, "unknown recognition %q", r)
	}
	checkChoices(c.ID, c.Values, p)
	value := func(id string) bool { return slices.ContainsFunc(c.Values, func(v Choice) bool { return v.ID == id }) }
	if value(Unresolved) {
		p.add(c.ID, "%q is no value", Unresolved)
	}
	if c.Otherwise != Unresolved && !value(c.Otherwise) {
		p.add(c.ID, "otherwise %q is none of its values", c.Otherwise)
	}
	if len(c.Rules) == 0 {
		p.add(c.ID, "has no rules")
	}
	// Whose facts tell what a person, a contract or a legal entity is.
	of := map[FactOwner][]FactOwner{OfPerson: {OfPerson}, OfEmployment: {OfPerson, OfEmployment, OfLegalEntity}, OfLegalEntity: {OfLegalEntity}}[c.Owner]
	if of == nil {
		p.add(c.ID, "unknown owner %q", c.Owner)
	}
	ids := map[string]bool{}
	for i, r := range c.Rules {
		if r.ID == "" || ids[r.ID] {
			p.add(c.ID, "rule %d needs an ID of its own", i+1)
		}
		ids[r.ID] = true
		if len(r.When) == 0 {
			p.add(c.ID, "rule %s holds for everyone: that is otherwise", r.ID)
		}
		if r.Unsettled != nil && !named(r.Unsettled) {
			p.add(c.ID, "rule %s says it is unsettled, not what is", r.ID)
		}
		if !value(r.Is) {
			p.add(c.ID, "rule %s gives %q, none of its values", r.ID, r.Is)
		}
		for _, w := range r.When {
			b.checkCondition(c.ID, r.ID, w, facts, p)
			checkDate(c.ID, "rule "+r.ID, facts[w.Fact], c.Recognition, p)
			f, asksFact := facts[w.Fact]
			switch {
			case w.Class != "":
				p.add(c.ID, "rule %s asks classification %s: there is one layer of them", r.ID, w.Class)
			case w.Amount == AllContributions:
				p.add(c.ID, "rule %s asks the contributions, which only a tax comes after", r.ID)
			case w.Amount != "" && c.Owner != OfEmployment:
				p.add(c.ID, "rule %s asks an amount, which is of an employment", r.ID)
			case asksFact && of != nil && !slices.Contains(of, f.Owner):
				p.add(c.ID, "rule %s asks %s, which is of the %s", r.ID, w.Fact, f.Owner)
			case asksFact && f.total && c.Owner != OfLegalEntity:
				p.add(c.ID, "rule %s asks %s, which is added up from what people are", r.ID, w.Fact)
			}
		}
	}
}

// checkDate refuses to ask a fact on a date it says nothing of.
func checkDate(object, what string, f Fact, by Recognition, p *problems) {
	if by == "" {
		by = ByPeriod
	}
	only := f.by
	if f.Owner == OfLegalEntity {
		only = ByPeriod // nothing reads what a legal entity is on another day
	}
	if only != "" && only != by {
		p.add(object, "%s goes by %s, and %s only by %s", what, by, f.ID, only)
	}
}

// checkCondition refuses a condition that asks nothing, or asks it the wrong way.
func (b Bundle) checkCondition(object, rule string, w Condition, facts map[string]Fact, p *problems) {
	asked := 0
	for _, id := range []string{w.Fact, w.Class, w.Amount} {
		if id != "" {
			asked++
		}
	}
	if asked != 1 {
		p.add(object, "rule %s: a condition asks one fact, classification or amount", rule)
		return
	}
	numbers := func() {
		if w.In != nil {
			p.add(object, "rule %s: %s is a number, not one of a list", rule, w.Fact+w.Amount)
		} else if ops[w.Op] == nil {
			p.add(object, "rule %s: unknown operator %q", rule, w.Op)
		}
	}
	choices := func(id string, has func(string) bool) {
		if w.Op != "" || w.Value != "" || len(w.In) == 0 {
			p.add(object, "rule %s: %s is one of a list, not a number", rule, id)
		}
		for _, v := range w.In {
			if !has(v) {
				p.add(object, "rule %s: %s has no value %q", rule, id, v)
			}
		}
	}
	switch {
	case w.Amount != "":
		if w.Amount != AllContributions && !slices.Contains(b.Tags, w.Amount) {
			p.add(object, "undeclared tag %q", w.Amount)
		}
		numbers()
	case w.Class != "":
		choices(w.Class, func(v string) bool {
			return slices.ContainsFunc(b.Classifications, func(c Classification) bool {
				return c.ID == w.Class && slices.ContainsFunc(c.Values, func(x Choice) bool { return x.ID == v })
			})
		})
		if !slices.ContainsFunc(b.Classifications, func(c Classification) bool { return c.ID == w.Class }) {
			p.add(object, "rule %s asks for unknown classification %q", rule, w.Class)
		}
	default:
		f, ok := facts[w.Fact]
		switch {
		case !ok:
			p.add(object, "rule %s asks for unknown fact %q", rule, w.Fact)
		case f.Kind == ChoiceFact:
			choices(w.Fact, f.option)
		default:
			numbers()
		}
	}
}
