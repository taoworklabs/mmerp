package pay

import (
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/platform"
)

// Case is what one person's elements are computed from.
type Case struct {
	// Jurisdiction must be the policy's: one policy never prices work done under another.
	Jurisdiction string
	Amounts      map[string]decimal.Decimal // by tag
	Facts        map[string]decimal.Decimal
}

// Result is one element of one case, with what explains it.
type Result struct {
	Element  string
	Class    Class
	Rule     string // the rule of Who that applied
	Coverage Coverage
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
	for i, c := range cases {
		if c.Jurisdiction != p.jurisdiction {
			return nil, &Unsupported{Code: JurisdictionMismatch, Object: c.Jurisdiction}
		}
		out[i] = make([]Result, 0, len(p.elements))
	}
	for _, e := range p.elements {
		employee, employer := make([]decimal.Decimal, len(cases)), make([]decimal.Decimal, len(cases))
		for i, c := range cases {
			r, s, err := e.apply(c, out[i])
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
func (e *element) apply(c Case, done []Result) (Result, Shares, error) {
	r := Result{Element: e.id, Class: e.class, Allowances: []int64{}}
	for _, tag := range e.include {
		v, ok := c.Amounts[tag]
		if !ok {
			return r, Shares{}, &Unsupported{Code: AmountMissing, Object: tag}
		}
		r.Amount = r.Amount.Add(v)
	}
	rule, err := e.rule(c)
	if err != nil {
		return r, Shares{}, err
	}
	r.Rule, r.Coverage = rule.id, rule.coverage
	base := r.Amount
	for _, d := range done {
		if e.deduct[d.Element] {
			base = base.Sub(decimal.NewFromInt(d.Employee))
		}
	}
	for _, a := range e.allowances {
		n, ok := c.Facts[a.per]
		if !ok {
			return r, Shares{}, &Unsupported{Code: FactMissing, Object: a.per}
		}
		v := platform.Round(a.amount.Mul(n))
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
	if rule.calc == nil {
		return r, Shares{}, nil
	}
	return r, rule.calc(base), nil
}

// rule is the first whose conditions hold; the last holds for everyone.
func (e *element) rule(c Case) (rule, error) {
	for _, r := range e.rules {
		ok, err := r.holds(c)
		if err != nil || ok {
			return r, err
		}
	}
	return rule{}, fmt.Errorf("no rule applies")
}

func (r rule) holds(c Case) (bool, error) {
	for _, w := range r.when {
		v, ok := c.Facts[w.fact]
		if !ok {
			return false, &Unsupported{Code: FactMissing, Object: w.fact}
		}
		if !ops[w.op](v.Cmp(w.value)) {
			return false, nil
		}
	}
	return true, nil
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
