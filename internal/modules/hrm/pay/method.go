package pay

import (
	"encoding/json"
	"errors"

	"github.com/shopspring/decimal"
)

// Method reads its arguments once per policy and returns the calculation. Once released its
// meaning never changes: another way to compute is another name. It reads the params its arguments
// name and no other: which law applied is told by them.
type Method func(args json.RawMessage, p *Policy) (Calc, error)

// Calc computes the shares on a base, unrounded.
type Calc func(base decimal.Decimal) Shares

// Shares are what each side pays; a tax has only the employee's.
type Shares struct{ Employee, Employer decimal.Decimal }

// methods every country may use.
var methods = map[string]Method{"rate_share": rateShare, "rate": rate, "brackets": progressive}

// rate is the base times one rate, all on the employee.
func rate(args json.RawMessage, p *Policy) (Calc, error) {
	var a struct {
		Rate Operand `json:"rate"`
	}
	if err := Args(args, &a); err != nil {
		return nil, err
	}
	r, err := p.Number(a.Rate)
	return func(base decimal.Decimal) Shares { return Shares{Employee: base.Mul(r)} }, err
}

// rateShare is the base times each side's rate; a side left out pays nothing.
func rateShare(args json.RawMessage, p *Policy) (Calc, error) {
	var a struct {
		Employee Operand `json:"employee"`
		Employer Operand `json:"employer"`
	}
	if err := Args(args, &a); err != nil {
		return nil, err
	}
	if a.Employee == "" && a.Employer == "" {
		return nil, errors.New("rate_share: neither side has a rate")
	}
	rate := func(o Operand) (decimal.Decimal, error) {
		if o == "" {
			return decimal.Zero, nil
		}
		return p.Number(o)
	}
	employee, err := rate(a.Employee)
	if err != nil {
		return nil, err
	}
	employer, err := rate(a.Employer)
	return func(base decimal.Decimal) Shares {
		return Shares{Employee: base.Mul(employee), Employer: base.Mul(employer)}
	}, err
}

// progressive taxes each step of the base at its own rate, all on the employee.
func progressive(args json.RawMessage, p *Policy) (Calc, error) {
	var a struct {
		Table Operand `json:"table"`
	}
	if err := Args(args, &a); err != nil {
		return nil, err
	}
	table, err := p.Brackets(a.Table)
	return func(base decimal.Decimal) Shares { return Shares{Employee: Progressive(table, base)} }, err
}

// Args decodes a method's arguments strictly.
func Args(raw json.RawMessage, into any) error {
	if len(raw) == 0 {
		return errors.New("arguments missing")
	}
	return strict(raw, into)
}

// Progressive applies the steps of a schedule to base.
func Progressive(brackets []Bracket, base decimal.Decimal) decimal.Decimal {
	tax := decimal.Zero
	for _, s := range Slices(brackets, base) {
		tax = tax.Add(s.Amount)
	}
	return tax
}

// Slice is the part of a base that falls in one step of a schedule: Amount is On times Rate, unrounded.
type Slice struct {
	Rate, On, Amount decimal.Decimal
}

// Slices cuts a base into the steps of a schedule it reaches.
func Slices(brackets []Bracket, base decimal.Decimal) []Slice {
	var out []Slice
	prev := decimal.Zero
	for _, b := range brackets {
		if !base.GreaterThan(prev) {
			break
		}
		top := base
		if b.Upper != nil {
			top = decimal.Min(base, *b.Upper)
		}
		on := top.Sub(prev)
		out = append(out, Slice{Rate: b.Rate, On: on, Amount: on.Mul(b.Rate)})
		if b.Upper == nil {
			break
		}
		prev = *b.Upper
	}
	return out
}
