package pay

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/shopspring/decimal"
)

// Reopen is the policy a Resolved was kept of, for the period it was resolved for: it prices as that one
// did, whatever the bundle has come to say. It refuses when it does not come to the very same. asked is what
// the rules read when it was computed: the questions to a legal entity are not kept with the policy, and
// what they were answered with, or taken as, is told by it.
func (r Resolved) Reopen(ext Extension, at Period, asked []Trace) (*Policy, error) {
	b := Bundle{Country: r.Jurisdiction, Params: r.Params, Elements: r.Elements, Facts: r.Facts, Classifications: r.Classifications}
	p, err := b.Resolve(ext, at, r.Jurisdiction)
	if err != nil {
		return nil, err
	}
	was, err := Digest(r)
	if err != nil {
		return nil, err
	}
	now, err := Digest(p.resolved)
	if err == nil && now != was {
		err = errors.New("pay: a kept policy comes to another one")
	}
	if err != nil {
		return nil, err
	}
	for _, t := range asked {
		t.each(func(a Asked) {
			if _, ok := p.facts[a.What]; ok || !r.Question(a.What) {
				return
			}
			f := Fact{ID: a.What, Kind: ChoiceFact, Owner: OfLegalEntity, Options: []Choice{{ID: a.Value}}}
			if a.Source == OnTrial {
				f.Trial = a.Value
			}
			p.facts[a.What] = f
		})
	}
	return p, nil
}

// each goes through everything a trace read, that of its classifications too.
func (t Trace) each(do func(Asked)) {
	for _, a := range t.Asked {
		do(a)
		if a.Why != nil {
			a.Why.each(do)
		}
	}
}

// Priced is what a result was worked out with: the values its rule read, for whoever explains it.
type Priced struct {
	Floor, Cap *decimal.Decimal
	// Each is what one of each allowance takes off, in the order of Result.Allowances.
	Each []PricedAllowance
	// The rates of each side, or the steps of a schedule; a method of a country's own has neither.
	Employee, Employer *decimal.Decimal
	Slices             []Slice
	// Read are the params behind all of it.
	Read []PricedBy
}

// PricedBy is a param a result was worked out with, and what it set: the base with its limits and
// allowances, the rate of one side, or the price of both.
type PricedBy struct {
	Param
	Of string
}

const (
	OfBase     = "base"
	OfEmployee = "employee"
	OfEmployer = "employer"
	OfPrice    = "price"
)

type PricedAllowance struct {
	Per    string
	Amount decimal.Decimal
}

// Priced tells what a result of the policy was worked out with; empty for one not covered.
func (p *Policy) Priced(r Result) (Priced, error) {
	var out Priced
	i := slices.IndexFunc(p.resolved.Elements, func(e Element) bool { return e.ID == r.Element })
	if i < 0 || r.Coverage != Covered {
		return out, nil
	}
	e, from := p.resolved.Elements[i], p
	if e.Recognition == ByPayDate {
		from = p.paid
	}
	i = slices.IndexFunc(e.Who, func(w Rule) bool { return w.ID == r.Rule })
	if i < 0 {
		return out, fmt.Errorf("pay: %s has no rule %s", r.Element, r.Rule)
	}
	w, base := e.Who[i], e.Base
	if w.Base != nil {
		base = *w.Base
	}
	args := w.Args
	if w.Per != nil {
		for _, a := range r.Why.Asked {
			if own, ok := w.Per.Args[a.Value]; ok && a.What == w.Per.Class {
				args = own
			}
		}
	}
	var err error
	if out.Floor, err = from.limit(base.Floor); err != nil {
		return out, err
	}
	if out.Cap, err = from.limit(base.Cap); err != nil {
		return out, err
	}
	for _, a := range base.Allowances {
		v, err := from.Number(a.Amount)
		if err != nil {
			return out, err
		}
		out.Each = append(out.Each, PricedAllowance{Per: a.Per, Amount: v})
	}
	rate := func(o Operand) (*decimal.Decimal, error) {
		if o == "" {
			return nil, nil
		}
		v, err := from.Number(o)
		return &v, err
	}
	// The arguments of the methods every country has; those of its own explain themselves.
	var a struct {
		Rate     Operand `json:"rate"`
		Employee Operand `json:"employee"`
		Employer Operand `json:"employer"`
		Table    Operand `json:"table"`
	}
	if _, ok := methods[w.Method]; ok {
		if err := json.Unmarshal(args, &a); err != nil {
			return out, err
		}
	}
	if a.Rate != "" {
		a.Employee = a.Rate
	}
	if out.Employee, err = rate(a.Employee); err != nil {
		return out, err
	}
	if out.Employer, err = rate(a.Employer); err != nil {
		return out, err
	}
	if a.Table != "" {
		table, err := from.Brackets(a.Table)
		if err != nil {
			return out, err
		}
		out.Slices = Slices(table, r.Base)
	}
	for _, v := range p.resolved.Params {
		if q, ok := from.params[v.ID]; !ok || q.From != v.From || q.Jurisdiction != v.Jurisdiction {
			continue
		}
		switch o := Operand("$" + v.ID); {
		case base.reads(v.ID):
			out.Read = append(out.Read, PricedBy{v, OfBase})
		case o == a.Employee && a.Rate == "":
			out.Read = append(out.Read, PricedBy{v, OfEmployee})
		case o == a.Employer:
			out.Read = append(out.Read, PricedBy{v, OfEmployer})
		case names(args, v.ID):
			out.Read = append(out.Read, PricedBy{v, OfPrice})
		}
	}
	return out, nil
}
