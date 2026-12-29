package pay_test

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func file(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func bundle(t *testing.T, name string, ext pay.Extension) pay.Bundle {
	t.Helper()
	b, err := pay.Parse(file(t, name), ext)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// shares are what the employee and the employer pay, by element.
type shares map[string][2]int64

func compute(t *testing.T, p *pay.Policy, mode platform.Rounding, cases ...pay.Case) []shares {
	t.Helper()
	res, err := p.Compute(mode, cases)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]shares, len(res))
	for i, person := range res {
		out[i] = shares{}
		for _, r := range person {
			out[i][r.Element] = [2]int64{r.Employee, r.Employer}
		}
	}
	return out
}

// Xland is an invented country written as data only: three shared funds, one the employer
// pays alone, rates by age, a floor, caps, four tax steps, dependants, a local tax and a
// rate that changes on 1 October. No Go is written for it: that is the test.
func TestXlandNeedsNoCode(t *testing.T) {
	b := bundle(t, "xland.json", pay.Extension{})
	person := func(place, wage, age, dependents string) pay.Case {
		return pay.Case{Jurisdiction: place, Amounts: map[string]decimal.Decimal{"xx.insurable": dec(wage), "xx.taxable": dec(wage)},
			Facts: map[string]decimal.Decimal{"age": dec(age), "dependents": dec(dependents), "personal_allowances": dec("1")}}
	}
	for _, c := range []struct {
		name, start, end string
		in               pay.Case
		want             shares
	}{
		{"September, north", "2026-09-01", "2026-09-30", person("xx.north", "400000", "45", "1"), shares{
			"xx.pension": {24_000, 32_000}, "xx.health": {8_000, 8_000}, "xx.unemployment": {3_000, 3_000}, "xx.training": {0, 2_000},
			// 400,000 − 35,000 − 80,000 − 25,000 = 260,000: 4,000 + 17,000 + 2,000.
			"xx.national_tax": {23_000, 0}, "xx.local_tax": {3_650, 0}}},
		{"another place taxes otherwise", "2026-09-01", "2026-09-30", person("xx.south", "400000", "45", "1"), shares{
			"xx.pension": {24_000, 32_000}, "xx.health": {8_000, 8_000}, "xx.unemployment": {3_000, 3_000}, "xx.training": {0, 2_000},
			"xx.national_tax": {23_000, 0}, "xx.local_tax": {7_300, 0}}},
		{"the pension rate rises in October", "2026-10-01", "2026-10-31", person("xx.north", "400000", "45", "1"), shares{
			"xx.pension": {28_000, 32_000}, "xx.health": {8_000, 8_000}, "xx.unemployment": {3_000, 3_000}, "xx.training": {0, 2_000},
			"xx.national_tax": {22_200, 0}, "xx.local_tax": {3_610, 0}}},
		{"49 pays the younger rate", "2026-09-01", "2026-09-30", person("xx.north", "100000", "49", "0"), shares{
			"xx.pension": {6_000, 8_000}, "xx.health": {2_000, 2_000}, "xx.unemployment": {1_000, 1_000}, "xx.training": {0, 500},
			"xx.national_tax": {550, 0}, "xx.local_tax": {910, 0}}},
		{"50 pays the older rate", "2026-09-01", "2026-09-30", person("xx.north", "100000", "50", "0"), shares{
			"xx.pension": {5_000, 10_000}, "xx.health": {2_000, 2_000}, "xx.unemployment": {1_000, 1_000}, "xx.training": {0, 500},
			"xx.national_tax": {600, 0}, "xx.local_tax": {920, 0}}},
		{"low pay is lifted to the health floor", "2026-09-01", "2026-09-30", person("xx.north", "60000", "30", "0"), shares{
			"xx.pension": {3_600, 4_800}, "xx.health": {2_000, 2_000}, "xx.unemployment": {600, 600}, "xx.training": {0, 300},
			"xx.national_tax": {0, 0}, "xx.local_tax": {538, 0}}},
		{"no pay owes nothing, floor or not", "2026-09-01", "2026-09-30", person("xx.north", "0", "30", "2"), shares{
			"xx.pension": {}, "xx.health": {}, "xx.unemployment": {}, "xx.training": {}, "xx.national_tax": {}, "xx.local_tax": {}}},
	} {
		p, err := b.Resolve(pay.Extension{}, pay.Period{Start: c.start, End: c.end, PayDate: c.end}, c.in.Jurisdiction)
		if err != nil {
			t.Fatal(err)
		}
		if got := compute(t, p, platform.RoundLine, c.in)[0]; !equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func equal(a, b shares) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

// totalThenSplit rounds the total to a unit, drops what is under a unit from the employee's
// share and leaves the employer the rest: the two shares are not independent.
func totalThenSplit(raw json.RawMessage, p *pay.Policy) (pay.Calc, error) {
	var a struct {
		Total    pay.Operand `json:"total"`
		Employee pay.Operand `json:"employee"`
		Unit     pay.Operand `json:"unit"`
	}
	if err := pay.Args(raw, &a); err != nil {
		return nil, err
	}
	total, err1 := p.Number(a.Total)
	employee, err2 := p.Number(a.Employee)
	unit, err3 := p.Number(a.Unit)
	return func(base decimal.Decimal) pay.Shares {
		all := base.Mul(total).Div(unit).Round(0).Mul(unit)
		own := base.Mul(employee).Div(unit).Floor().Mul(unit)
		return pay.Shares{Employee: own, Employer: all.Sub(own)}
	}, errors.Join(err1, err2, err3)
}

// Singapore's CPF on ordinary wages, in cents, by the CPF Board's table of January 2026: one
// method in Go, everything else data.
func TestSingaporeAddsOneMethod(t *testing.T) {
	ext := pay.Extension{Methods: map[string]pay.Method{"total_then_split": totalThenSplit}}
	p, err := bundle(t, "singapore.json", ext).Resolve(ext, pay.Period{Start: "2026-01-01", End: "2026-01-31", PayDate: "2026-01-31"}, "sg")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		wage, age          string
		employee, employer int64
	}{
		{"900000", "40", 160_000, 136_000}, // over the ceiling of $8,000
		{"800000", "55", 160_000, 136_000},
		{"800000", "56", 144_000, 128_000},
		{"800000", "61", 100_000, 100_000},
		{"800000", "66", 60_000, 72_000},
		{"800000", "71", 40_000, 60_000},
		// 37% of $3,333.33 is $1,233.33, 20% is $666.67: $1,233, of which $666.
		{"333333", "40", 66_600, 56_700},
	} {
		in := pay.Case{Jurisdiction: "sg", Amounts: map[string]decimal.Decimal{"sg.ordinary_wages": dec(c.wage)}, Facts: map[string]decimal.Decimal{"age": dec(c.age)}}
		if got := compute(t, p, platform.RoundLine, in)[0]["sg.cpf"]; got != [2]int64{c.employee, c.employer} {
			t.Errorf("%s cents at %s: got %v, want %d and %d", c.wage, c.age, got, c.employee, c.employer)
		}
	}
	if _, err := pay.Parse(file(t, "singapore.json"), pay.Extension{}); err == nil {
		t.Error("a method this version lacks was accepted")
	}
}

// apart is Xland's policy for a payment beside the period's own payroll.
func apart(t *testing.T, b pay.Bundle, ext pay.Extension, start, end, place string) *pay.Policy {
	t.Helper()
	p, err := b.Resolve(ext, pay.Period{Start: start, End: end, PayDate: end, Apart: true}, place)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// A contribution is owed once for the period, a tax on every payment: one beside the period's payroll
// has the taxes alone, and what only the funds ask neither is asked nor stands in its way.
func TestPaymentApart(t *testing.T) {
	b := bundle(t, "xland.json", pay.Extension{})
	in := pay.Case{Jurisdiction: "xx.north", Amounts: map[string]decimal.Decimal{"xx.taxable": dec("400000")},
		Facts: map[string]decimal.Decimal{"dependents": dec("1"), "personal_allowances": dec("1")}}
	// The pension rate rises within these days: 400,000 − 80,000 − 25,000 = 295,000.
	p := apart(t, b, pay.Extension{}, "2026-09-16", "2026-10-15", "xx.north")
	if got, want := compute(t, p, platform.RoundLine, in)[0], (shares{"xx.national_tax": {30_000, 0}, "xx.local_tax": {4_000, 0}}); !equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if p.Asks("age") {
		t.Error("asks an age, which only the funds go by")
	}
	for _, v := range p.Resolved().Params {
		if !slices.Contains([]string{"xx.tax_table", "xx.personal_allowance", "xx.dependent_allowance", "xx.local_rate"}, v.ID) {
			t.Errorf("made of %s, which it does not read", v.ID)
		}
	}
	// A fund still to come keeps nothing in the way either.
	next := b
	next.Elements = slices.Clone(b.Elements)
	fund := b.Elements[slices.IndexFunc(b.Elements, func(e pay.Element) bool { return e.ID == "xx.pension" })]
	fund.ID, fund.From = "xx.care", "2027-01-01"
	next.Elements = append(next.Elements, fund)
	if err := next.Check(pay.Extension{}); err != nil {
		t.Fatal(err)
	}
	if got := apart(t, next, pay.Extension{}, "2026-09-16", "2026-10-15", "xx.north").Resolved(); len(got.Params) != len(p.Resolved().Params) {
		t.Errorf("made of %v", got.Params)
	}
	// Deducting a fund by name is deducting nothing of it.
	named := b
	named.Elements = slices.Clone(b.Elements)
	for i, e := range named.Elements {
		if e.ID == "xx.local_tax" {
			named.Elements[i].Base.Deduct = []string{"xx.pension"}
		}
	}
	if err := named.Check(pay.Extension{}); err != nil {
		t.Fatal(err)
	}
	if got := compute(t, apart(t, named, pay.Extension{}, "2026-09-01", "2026-09-30", "xx.north"), platform.RoundLine, in)[0]["xx.local_tax"]; got[0] != 4_000 {
		t.Errorf("local tax %v", got)
	}
}

// CPF is owed on whatever is paid, and its bundle says so.
func TestContributionDueOnEveryPayment(t *testing.T) {
	ext := pay.Extension{Methods: map[string]pay.Method{"total_then_split": totalThenSplit}}
	b := bundle(t, "singapore.json", ext)
	in := pay.Case{Jurisdiction: "sg", Amounts: map[string]decimal.Decimal{"sg.ordinary_wages": dec("100000")}, Facts: map[string]decimal.Decimal{"age": dec("40")}}
	owed := func(b pay.Bundle) shares {
		return compute(t, apart(t, b, ext, "2026-01-01", "2026-01-31", "sg"), platform.RoundLine, in)[0]
	}
	if got := owed(b); !equal(got, shares{"sg.cpf": {20_000, 17_000}}) {
		t.Errorf("got %v", got)
	}

	// The version in force says: owed on every payment until the law makes it one of the month.
	later := b
	later.Elements = append(slices.Clone(b.Elements), b.Elements[0])
	later.Elements[1].From, later.Elements[1].Due = "2027-01-01", ""
	if err := later.Check(ext); err != nil {
		t.Fatal(err)
	}
	if got := owed(later); len(got) != 1 {
		t.Errorf("before the change: %v", got)
	}
	if got := compute(t, apart(t, later, ext, "2027-01-01", "2027-01-31", "sg"), platform.RoundLine, in)[0]; len(got) != 0 {
		t.Errorf("after it: %v", got)
	}

	// Paid across the change, it goes by the date the element does.
	for by, want := range map[pay.Recognition]int{pay.ByPeriod: 1, pay.ByPayDate: 0} {
		later.Elements[0].Recognition, later.Elements[1].Recognition = by, by
		p, err := later.Resolve(ext, pay.Period{Start: "2026-12-01", End: "2026-12-31", PayDate: "2027-01-05", Apart: true}, "sg")
		if err != nil {
			t.Fatal(err)
		}
		if got := compute(t, p, platform.RoundLine, in)[0]; len(got) != want {
			t.Errorf("by %s: %v", by, got)
		}
	}

	for name, change := range map[string]func(*pay.Element){
		"a word it does not know": func(e *pay.Element) { e.Due = "sometimes" },
		"a tax":                   func(e *pay.Element) { e.Class = pay.Tax },
	} {
		wrong := b
		wrong.Elements = slices.Clone(b.Elements)
		change(&wrong.Elements[0])
		if err := wrong.Check(ext); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// What the policy cannot price is an error naming it, never a value in its place.
func TestUnsupportedIsNamed(t *testing.T) {
	b := bundle(t, "xland.json", pay.Extension{})
	resolve := func(start, end, place string) error {
		_, err := b.Resolve(pay.Extension{}, pay.Period{Start: start, End: end, PayDate: end}, place)
		return err
	}
	north, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-09-01", End: "2026-09-30", PayDate: "2026-09-30"}, "xx.north")
	if err != nil {
		t.Fatal(err)
	}
	full := func() pay.Case {
		return pay.Case{Jurisdiction: "xx.north", Amounts: map[string]decimal.Decimal{"xx.insurable": dec("1"), "xx.taxable": dec("1")},
			Facts: map[string]decimal.Decimal{"age": dec("30"), "dependents": dec("0"), "personal_allowances": dec("1")}}
	}
	run := func(change func(*pay.Case)) error {
		c := full()
		change(&c)
		_, err := north.Compute(platform.RoundLine, []pay.Case{full(), c})
		return err
	}
	for _, c := range []struct {
		err          error
		code, object string
	}{
		{resolve("2026-09-16", "2026-10-15", "xx.north"), pay.PolicyChangesWithinPeriod, "xx.pension_under_50"},
		{resolve("2025-12-16", "2026-01-15", "xx.north"), pay.PolicyChangesWithinPeriod, "xx.pension_under_50"},
		{resolve("2026-09-01", "2026-09-30", "xx.nroth"), pay.JurisdictionUnknown, "xx.nroth"},
		{resolve("2026-09-01", "2026-09-30", "xx"), pay.ParamMissing, "xx.local_rate"},
		{run(func(c *pay.Case) { c.Jurisdiction = "xx.south" }), pay.JurisdictionMismatch, "xx.south"},
		{run(func(c *pay.Case) { delete(c.Facts, "age") }), pay.FactMissing, "age"},
		{run(func(c *pay.Case) { delete(c.Facts, "dependents") }), pay.FactMissing, "dependents"},
		{run(func(c *pay.Case) { delete(c.Amounts, "xx.taxable") }), pay.AmountMissing, "xx.taxable"},
	} {
		var u *pay.Unsupported
		if !errors.As(c.err, &u) || u.Code != c.code || u.Object != c.object {
			t.Errorf("got %v, want %s: %s", c.err, c.code, c.object)
		}
	}
	if err := run(func(*pay.Case) {}); err != nil {
		t.Error(err)
	}
}

// A result says which rule applied and what the base was made of.
func TestResultExplainsItself(t *testing.T) {
	p, err := bundle(t, "xland.json", pay.Extension{}).Resolve(pay.Extension{}, pay.Period{Start: "2026-09-01", End: "2026-09-30", PayDate: "2026-09-30"}, "xx.north")
	if err != nil {
		t.Fatal(err)
	}
	res, err := p.Compute(platform.RoundLine, []pay.Case{{Jurisdiction: "xx.north", Amounts: map[string]decimal.Decimal{"xx.insurable": dec("400000"), "xx.taxable": dec("400000")},
		Facts: map[string]decimal.Decimal{"age": dec("50"), "dependents": dec("2"), "personal_allowances": dec("0")}}})
	if err != nil {
		t.Fatal(err)
	}
	order := make([]string, len(res[0]))
	for i, r := range res[0] {
		order[i] = r.Element
	}
	if !slices.Equal(order, []string{"xx.pension", "xx.health", "xx.unemployment", "xx.training", "xx.national_tax", "xx.local_tax"}) {
		t.Errorf("order %v", order)
	}
	if r := res[0][0]; r.Rule != "from_50" || r.Coverage != pay.Covered {
		t.Errorf("pension %+v", r)
	}
	if r := res[0][2]; !r.Amount.Equal(dec("400000")) || !r.Base.Equal(dec("300000")) {
		t.Errorf("capped base %+v", r)
	}
	if r := res[0][4]; !slices.Equal(r.Allowances, []int64{0, 50_000}) || !r.Base.Equal(dec("319000")) {
		t.Errorf("tax base %+v", r)
	}
}
