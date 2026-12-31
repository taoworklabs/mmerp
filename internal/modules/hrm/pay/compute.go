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
	// OnPayDate is what is stated as of the day of payment, for what goes by that day: all of it, so
	// what is left out of it is not stated then, whatever the rest of the case says. Nil: the same.
	OnPayDate *Said
	// Before is what was recognised earlier, for the rules that accumulate; nil is not said, which
	// such a rule refuses, and not nothing.
	Before *Before
}

// Said is what is stated of a case on one date: see Case.
type Said struct {
	Facts   map[string]decimal.Decimal
	Choices map[string]string
	Lapsed  []string
}

// Result is one element of one case, with what explains it.
type Result struct {
	Element  string
	Class    Class
	Rule     string // the rule of Who that applied
	Coverage Coverage
	By       string // who covers it elsewhere
	Why      Trace  // how it was picked
	// Amount is what the base included of this payment; Allowances what was taken off, in the
	// order of the base; Base what the method was given, after deductions, floor and cap. Where
	// the rule accumulates, the last two are of the whole window.
	Amount     decimal.Decimal
	Deducted   int64 // the contributions taken off, of the whole window where the rule accumulates
	Allowances []int64
	Base       decimal.Decimal
	// Taken and Given are this payment's part of them: the allowances by the fact each is per. Over
	// the payments of a window they add up to the whole.
	Taken map[string]int64
	Given decimal.Decimal
	// What each side pays, below zero when too much withheld earlier is handed back.
	Employee int64
	Employer int64
	// Running is set where the rule accumulates.
	Running *Running
}

// Compute works out every element of every case, as [case][element]. Contributions come first,
// then taxes; within a class elements keep the bundle's order and never read each other. In
// line mode every share is rounded on its own; in total mode it is rounded once over all
// cases and allocated back, so the cases and their order are part of the input. Payments of one
// account are computed one after another, by their number, each round with its own total.
func (p *Policy) Compute(mode platform.Rounding, cases []Case) ([][]Result, error) {
	turns := inTurn(cases)
	if len(turns) < 2 {
		return p.compute(mode, cases)
	}
	out := make([][]Result, len(cases))
	for n, turn := range turns {
		now := make([]Case, len(turn))
		for j, i := range turn {
			if now[j] = cases[i]; n == 0 {
				continue
			}
			b := *cases[i].Before
			b.Prior = slices.Clone(b.Prior)
			for k, done := range out {
				if done == nil || cases[k].Before == nil || cases[k].Before.Account != b.Account {
					continue
				}
				for _, r := range done {
					if r.Running != nil {
						b.Prior = append(b.Prior, r.Running.Kept)
					}
				}
			}
			now[j].Before = &b
		}
		res, err := p.compute(mode, now)
		if err != nil {
			if c, ok := errors.AsType[*CaseError](err); ok {
				c.Case = turn[c.Case]
			}
			return nil, err
		}
		for j, i := range turn {
			out[i] = res[j]
		}
	}
	return out, nil
}

// inTurn splits cases into rounds: those of one account in the order of their numbers. Two under one
// number stay together, for the elements to refuse.
func inTurn(cases []Case) [][]int {
	seqs := map[Account][]int{}
	for _, c := range cases {
		if c.Before != nil && !slices.Contains(seqs[c.Before.Account], c.Before.Seq) {
			seqs[c.Before.Account] = append(seqs[c.Before.Account], c.Before.Seq)
		}
	}
	var out [][]int
	for i, c := range cases {
		turn := 0
		if c.Before != nil {
			for _, seq := range seqs[c.Before.Account] {
				if seq < c.Before.Seq {
					turn++
				}
			}
		}
		for len(out) <= turn {
			out = append(out, nil)
		}
		out[turn] = append(out[turn], i)
	}
	return out
}

// CaseError tells which case kept the rest from being computed.
type CaseError struct {
	Case    int
	Element string
	Err     error
}

func (e *CaseError) Error() string {
	return fmt.Sprintf("pay: case %d, %s: %v", e.Case, e.Element, e.Err)
}
func (e *CaseError) Unwrap() error { return e.Err }

func (p *Policy) compute(mode platform.Rounding, cases []Case) ([][]Result, error) {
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
		owed, running := make([]owing, len(cases)), map[inPool]bool{}
		employee, employer := make([]decimal.Decimal, len(cases)), make([]decimal.Decimal, len(cases))
		for i := range people {
			r, o, err := e.apply(&people[i], out[i])
			if err != nil {
				return nil, &CaseError{Case: i, Element: e.id, Err: err}
			}
			if r.Running != nil {
				// Each would be computed as if the other did not exist.
				of := inPool{r.Running.Kept.Account, r.Running.Kept.Pool}
				if running[of] {
					return nil, &CaseError{Case: i, Element: e.id, Err: &Unsupported{Code: AccumulationOrder, Object: e.id, From: e.on}}
				}
				running[of] = true
			}
			out[i] = append(out[i], r)
			owed[i], employee[i], employer[i] = o, o.Employee, o.Employer
		}
		for i, v := range Column(mode, employee) {
			out[i][len(out[i])-1].Employee = v
		}
		for i, v := range Column(mode, employer) {
			out[i][len(out[i])-1].Employer = v
		}
		for i, o := range owed {
			o.close(mode, &out[i][len(out[i])-1])
		}
	}
	return out, nil
}

type inPool struct {
	account Account
	pool    string
}

// apply is one element for one case, unrounded; done holds the elements before it.
func (e *element) apply(x *asking, done []Result) (Result, owing, error) {
	r := Result{Element: e.id, Class: e.class, Allowances: []int64{}}
	x.by = e.by
	if err := e.abandons(x.c.Jurisdiction, x.c.Before); err != nil {
		return r, owing{}, err
	}
	paid := decimal.Zero
	for _, d := range done {
		if d.Class == Contribution {
			paid = paid.Add(decimal.NewFromInt(d.Employee))
		}
	}
	x.contributed = &paid
	i, why, unknown, err := x.first(e.rows)
	if err != nil {
		return r, owing{}, err
	}
	if unknown != nil {
		return r, owing{}, unknown
	}
	if i < 0 {
		return r, owing{}, errors.New("no rule applies")
	}
	is := e.rules[i]
	r.Rule, r.Coverage, r.By, r.Why = e.rows[i].id, is.coverage, is.by, why
	for _, tag := range is.base.include {
		v, ok := x.c.Amounts[tag]
		if !ok {
			return r, owing{}, &Unsupported{Code: AmountMissing, Object: tag}
		}
		r.Amount = r.Amount.Add(v)
	}
	var deducted int64
	for _, d := range done {
		if is.base.deduct[d.Element] {
			deducted += d.Employee
		}
	}
	by := is.price
	if is.per != "" {
		c, err := x.class(is.per)
		if err != nil {
			return r, owing{}, err
		}
		if c.unknown != nil {
			return r, owing{}, c.unknown
		}
		if !slices.ContainsFunc(r.Why.Asked, func(a Asked) bool { return a.What == is.per }) {
			r.Why.Asked = append(r.Why.Asked, Asked{What: is.per, Value: c.value, Source: Computed, Why: &c.why})
		}
		if other, ok := is.prices[c.value]; ok {
			by = other
		}
	}
	amount, off, out := r.Amount, deducted, owing{}
	if a := is.running; a != nil {
		if out.held, err = e.before(a, by, x.c.Before); err != nil {
			return r, owing{}, err
		}
		if out.way, out.only, err = a.way(e.id, x.c.Before); err != nil {
			return r, owing{}, err
		}
		amount, off = amount.Add(out.held.Amount), off+out.held.Deducted
		r.Running = &Running{Amount: amount, Kept: Prior{Account: x.c.Before.Account, Element: e.id,
			Scope: a.scope, Place: by.place, Pool: a.Pool, From: a.from, To: a.to, On: e.on, Seq: x.c.Before.Seq, Shape: a.shape, Price: by.key, Amount: r.Amount, Deducted: deducted}}
	}
	r.Deducted = off
	if r.Base, r.Allowances, err = is.base.left(x, amount.Sub(decimal.NewFromInt(off))); err != nil {
		return r, owing{}, err
	}
	r.Given = r.Base.Sub(out.held.Given)
	if len(is.base.allowances)+len(out.held.Taken) > 0 {
		r.Taken = map[string]int64{}
	}
	for j, a := range is.base.allowances {
		r.Taken[a.per] += r.Allowances[j]
	}
	for per, n := range out.held.Taken {
		r.Taken[per] -= n
	}
	if r.Running != nil {
		r.Running.Kept.Taken, r.Running.Kept.Given = r.Taken, r.Given
	}
	if by.calc != nil {
		out.Shares = by.calc(r.Base)
	}
	return r, out, nil
}

// left is what the method is given of an amount: less the allowances, within the floor and cap.
func (b base) left(x *asking, amount decimal.Decimal) (decimal.Decimal, []int64, error) {
	taken := []int64{}
	for _, a := range b.allowances {
		n, known, err := x.p.facts[a.per].of(x.said())
		if err != nil {
			return amount, taken, err
		}
		if !known {
			return amount, taken, &Unsupported{Code: FactMissing, Object: a.per}
		}
		v := platform.Round(a.amount.Mul(n.number))
		taken = append(taken, v)
		amount = amount.Sub(decimal.NewFromInt(v))
	}
	amount = decimal.Max(amount, decimal.Zero)
	if b.floor != nil && amount.IsPositive() {
		amount = decimal.Max(amount, *b.floor)
	}
	if b.cap != nil {
		amount = decimal.Min(amount, *b.cap)
	}
	return amount, taken, nil
}

// Judge tells whether an element applies to a case and why, without its amounts.
func (p *Policy) Judge(id string, c Case) (Coverage, Trace, error) {
	i := slices.IndexFunc(p.elements, func(e element) bool { return e.id == id })
	if i < 0 {
		return NotCovered, Trace{}, nil
	}
	x := asking{p: p, c: c, by: p.elements[i].by, classes: map[string]classified{}}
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
