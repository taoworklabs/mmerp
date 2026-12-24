package pay

import (
	"errors"
	"fmt"
	"slices"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/platform"
)

// Case is what one person's elements are computed from.
type Case struct {
	// Jurisdiction must be the policy's: one policy never prices work done under another.
	Jurisdiction string
	Amounts      map[string]decimal.Decimal // by tag
	// Facts are the numbers stated, Choices the options; one left out was not stated.
	Facts   map[string]decimal.Decimal
	Choices map[string]string
	// Lapsed are facts someone stated under a question that has since come to ask something else:
	// what counts while nobody states them is only a trial then, never silence.
	Lapsed []string
}

// Result is one element of one case, with what explains it.
type Result struct {
	Element  string
	Class    Class
	Rule     string // the rule of Who that applied
	Coverage Coverage
	By       string // who covers it elsewhere
	Why      Trace  // how it was picked
	// Amount is what the base included; Allowances what was taken off it, in the element's
	// order; Base what the method was given, after deductions, floor and cap.
	Amount     decimal.Decimal
	Allowances []int64
	Base       decimal.Decimal
	Employee   int64
	Employer   int64
}

// Compute works out every element of every case, as [case][element]. Contributions come first,
// then taxes; within a class elements keep the bundle's order and never read each other. In
// line mode every share is rounded on its own; in total mode it is rounded once over all
// cases and allocated back, so the cases and their order are part of the input.
func (p *Policy) Compute(mode platform.Rounding, cases []Case) ([][]Result, error) {
	out := make([][]Result, len(cases))
	people := make([]asking, len(cases))
	for i, c := range cases {
		if c.Jurisdiction != p.jurisdiction {
			return nil, &Unsupported{Code: JurisdictionMismatch, Object: c.Jurisdiction}
		}
		out[i] = make([]Result, 0, len(p.elements))
		people[i] = asking{p: p, c: c, classes: map[string]classified{}}
	}
	for _, e := range p.elements {
		employee, employer := make([]decimal.Decimal, len(cases)), make([]decimal.Decimal, len(cases))
		for i := range people {
			r, s, err := e.apply(&people[i], out[i])
			if err != nil {
				return nil, fmt.Errorf("pay: case %d, %s: %w", i, e.id, err)
			}
			out[i] = append(out[i], r)
			employee[i], employer[i] = s.Employee, s.Employer
		}
		for i, v := range Column(mode, employee) {
			out[i][len(out[i])-1].Employee = v
		}
		for i, v := range Column(mode, employer) {
			out[i][len(out[i])-1].Employer = v
		}
	}
	return out, nil
}

// apply is one element for one case, unrounded; done holds the elements before it.
func (e *element) apply(x *asking, done []Result) (Result, Shares, error) {
	r := Result{Element: e.id, Class: e.class, Allowances: []int64{}}
	for _, tag := range e.include {
		v, ok := x.c.Amounts[tag]
		if !ok {
			return r, Shares{}, &Unsupported{Code: AmountMissing, Object: tag}
		}
		r.Amount = r.Amount.Add(v)
	}
	i, why, unknown, err := x.first(e.rows)
	if err != nil {
		return r, Shares{}, err
	}
	if unknown != nil {
		return r, Shares{}, unknown
	}
	if i < 0 {
		return r, Shares{}, errors.New("no rule applies")
	}
	r.Rule, r.Coverage, r.By, r.Why = e.rows[i].id, e.rules[i].coverage, e.rules[i].by, why
	base := r.Amount
	for _, d := range done {
		if e.deduct[d.Element] {
			base = base.Sub(decimal.NewFromInt(d.Employee))
		}
	}
	for _, a := range e.allowances {
		n, known, err := x.p.facts[a.per].of(x.c)
		if err != nil {
			return r, Shares{}, err
		}
		if !known {
			return r, Shares{}, &Unsupported{Code: FactMissing, Object: a.per}
		}
		v := platform.Round(a.amount.Mul(n.number))
		r.Allowances = append(r.Allowances, v)
		base = base.Sub(decimal.NewFromInt(v))
	}
	base = decimal.Max(base, decimal.Zero)
	if e.floor != nil && base.IsPositive() {
		base = decimal.Max(base, *e.floor)
	}
	if e.cap != nil {
		base = decimal.Min(base, *e.cap)
	}
	r.Base = base
	calc := e.rules[i].calc
	if per := e.rules[i].per; per != "" {
		c, err := x.class(per)
		if err != nil {
			return r, Shares{}, err
		}
		if c.unknown != nil {
			return r, Shares{}, c.unknown
		}
		if !slices.ContainsFunc(r.Why.Asked, func(a Asked) bool { return a.What == per }) {
			r.Why.Asked = append(r.Why.Asked, Asked{What: per, Value: c.value, Source: Computed, Why: &c.why})
		}
		if other, ok := e.rules[i].calcs[c.value]; ok {
			calc = other
		}
	}
	if calc == nil {
		return r, Shares{}, nil
	}
	return r, calc(base), nil
}

// Judge tells whether an element applies to a case and why, without its amounts.
func (p *Policy) Judge(id string, c Case) (Coverage, Trace, error) {
	i := slices.IndexFunc(p.elements, func(e element) bool { return e.id == id })
	if i < 0 {
		return NotCovered, Trace{}, nil
	}
	x := asking{p: p, c: c, classes: map[string]classified{}}
	j, why, unknown, err := x.first(p.elements[i].rows)
	switch {
	case err != nil:
		return "", why, err
	case unknown != nil:
		return "", why, unknown
	case j < 0:
		return "", why, errors.New("pay: no rule applies")
	}
	return p.elements[i].rules[j].coverage, why, nil
}

// Classify gives what a case is by one classification in force, and why.
func (p *Policy) Classify(id string, c Case) (string, Trace, error) {
	if _, ok := p.classes[id]; !ok {
		return "", Trace{}, &Unsupported{Code: ClassMissing, Object: id}
	}
	x := asking{p: p, c: c, classes: map[string]classified{}}
	out, err := x.class(id)
	if err == nil && out.unknown != nil {
		err = out.unknown
	}
	return out.value, out.why, err
}

var ops = map[string]func(cmp int) bool{
	"<":  func(c int) bool { return c < 0 },
	"<=": func(c int) bool { return c <= 0 },
	"=":  func(c int) bool { return c == 0 },
	">=": func(c int) bool { return c >= 0 },
	">":  func(c int) bool { return c > 0 },
}

// Column rounds one amount of every case: each on its own, or in total mode their sum once,
// allocated back.
func Column(mode platform.Rounding, raw []decimal.Decimal) []int64 {
	if mode == platform.RoundTotal {
		return platform.Allocate(raw)
	}
	out := make([]int64, len(raw))
	for i, r := range raw {
		out[i] = platform.Round(r)
	}
	return out
}
