package vn_test

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

var modes = []platform.Rounding{platform.RoundLine, platform.RoundTotal}

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func whole(n int64) decimal.Decimal { return decimal.NewFromInt(n) }

// policyOf is the engine's policy for the parameters of the old calculation: a bundle with every
// value a customer's own.
func policyOf(t *testing.T, bundle func() (pay.Bundle, error), p params) *pay.Policy {
	t.Helper()
	b, err := bundle()
	if err != nil {
		t.Fatal(err)
	}
	other := p.MinWage.Add(whole(1)) // the other regions': a mix-up shows
	values := map[string]decimal.Decimal{
		"base_salary": p.BaseSalary, "min_wage_region_1": other, "min_wage_region_2": p.MinWage, "min_wage_region_3": other, "min_wage_region_4": other,
		"si_employee": p.SIEmployee, "hi_employee": p.HIEmployee, "ui_employee": p.UIEmployee,
		"si_employer": p.SIEmployer, "hi_employer": p.HIEmployer, "ui_employer": p.UIEmployer, "union_employer": p.UnionEmployer,
		"insurance_cap_multiplier": p.CapMultiplier, "personal_deduction": p.Personal, "dependent_deduction": p.Dependent,
		"ot_exempt_hours_month": p.OTMonth, "ot_exempt_hours_year": p.OTYear, "ot_hours_per_day": p.HoursPerDay, "insurance_skip_days": p.SkipDays,
	}
	var own []pay.Param
	laid := 0
	for _, q := range b.Params {
		key := vn.LegalKey(q.ID, q.Jurisdiction)
		if v, was := values[key]; q.From != "2026-01-01" || q.Use == pay.Annual || !was && q.Brackets == nil {
			// The fund that had no rate of its own then, and what contracts are now sorted by.
			if key == "oa_employer" {
				q.Value = "0"
				own = append(own, q)
			}
			continue
		} else if q.Brackets == nil {
			q.Value = v.String()
		}
		if q.Brackets != nil {
			q.Brackets = p.Brackets
		}
		own, laid = append(own, q), laid+1
	}
	if laid != len(values)+1 {
		t.Fatalf("%d params laid over the bundle, want %d", laid, len(values)+1)
	}
	if b, err = b.With(own); err != nil {
		t.Fatal(err)
	}
	policy, err := b.Resolve(vn.Extension, pay.Period{Start: "2026-04-01", End: "2026-04-30", PayDate: "2026-04-30"}, vn.Region("2"))
	if err != nil {
		t.Fatal(err)
	}
	return policy
}

func text(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// ordinary has someone work under an open-ended labour contract, with nothing stated.
func ordinary(x vn.PayInput) vn.PayInput {
	x.Stated = &vn.Stated{Facts: map[string]decimal.Decimal{"part_time": decimal.Zero, "days_outside": x.UnpaidDays, "days_off_longest": x.UnpaidDays, "shortest_months": decimal.NewFromInt(1200)},
		Choices: map[string]string{"relationship": "employment", "contract_term": "indefinite"}}
	x.StatedOnPayDate = &vn.Stated{Facts: map[string]decimal.Decimal{"part_time": decimal.Zero, "shortest_months": decimal.NewFromInt(1200), "longest_months": decimal.NewFromInt(1200), "mixed_relationships": decimal.Zero},
		Choices: map[string]string{"relationship": "employment", "contract_term": "indefinite", "contract_standing": "in_force"}}
	x.Before = &pay.Before{Account: pay.Account{Subject: strconv.FormatInt(people.Add(1), 10), Payer: "1"}, Seq: 1}
	return x
}

// people numbers those of the tests, so that no two are one whose payments add up.
var people atomic.Int64

// same runs both calculations and compares every field of every person. The bundle shipped now asks
// more, and for an ordinary labour contract gives the same.
func same(t *testing.T, name string, p params, mode platform.Rounding, in []vn.PayInput) []vn.PayResult {
	t.Helper()
	got, err := vn.Calc(policyOf(t, vn.Seeded, p), mode, in)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	labour := make([]vn.PayInput, len(in))
	for i, x := range in {
		labour[i] = ordinary(x)
		// Supports count towards insurance now where the contract says so.
		labour[i].InsuredTerms.Lines = slices.DeleteFunc(slices.Clone(x.InsuredTerms.Lines), func(l pay.ContractLine) bool { return l.Kind != "allowance" })
	}
	now, err := vn.Calc(policyOf(t, vn.Bundle, p), mode, labour)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	for i := range now {
		now[i].Items = slices.DeleteFunc(now[i].Items, func(x pay.PayItem) bool { return x.Code == vn.AccidentInsurance })
		if g, w := text(t, now[i]), text(t, got[i]); g != w {
			t.Fatalf("%s, %s, person %d under the bundle of now:\n got %s\nwant %s", name, mode, i, g, w)
		}
	}
	want := calcPayroll(p, mode, in)
	for i, w := range want {
		as := vn.PayResult{Amounts: w.Amounts(), PaidDays: w.PaidDays, OvertimeHours: w.OvertimeHours, Warnings: w.Warnings}
		// The items add up to the totals the old calculation gave.
		if as.Gross != w.Gross || as.Net != w.Net || as.Cost != w.Cost {
			t.Fatalf("%s, %s, person %d: items come to %d, %d, %d, not %d, %d, %d", name, mode, i, as.Gross, as.Net, as.Cost, w.Gross, w.Net, w.Cost)
		}
		if g, w := text(t, got[i]), text(t, as); g != w {
			t.Fatalf("%s, %s, person %d:\ninput %s\nparams %+v\n got %s\nwant %s", name, mode, i, text(t, in[i]), p, g, w)
		}
	}
	return got
}

// params2026 are the bundle's values for April 2026, region I.
func params2026() params {
	step := func(upper, rate string) pay.Bracket {
		b := pay.Bracket{Rate: dec(rate)}
		if upper != "" {
			b.Upper = new(dec(upper))
		}
		return b
	}
	return params{
		BaseSalary: dec("2340000"), MinWage: dec("5310000"), SIEmployee: dec("0.08"), HIEmployee: dec("0.015"), UIEmployee: dec("0.01"),
		SIEmployer: dec("0.175"), HIEmployer: dec("0.03"), UIEmployer: dec("0.01"), UnionEmployer: dec("0.02"), CapMultiplier: dec("20"),
		Personal: dec("15500000"), Dependent: dec("6200000"), OTMonth: dec("40"), OTYear: dec("200"), HoursPerDay: dec("8"), SkipDays: dec("14"),
		Brackets: []pay.Bracket{step("10000000", "0.05"), step("30000000", "0.1"), step("60000000", "0.2"), step("100000000", "0.3"), step("", "0.35")},
	}
}

// gen makes payrolls and parameters no one would write by hand, the same ones on every run.
type gen struct{ *rand.Rand }

func (g gen) chance(percent int) bool { return g.IntN(100) < percent }

func (g gen) half(most int) decimal.Decimal { return decimal.New(int64(g.IntN(2*most+1))*5, -1) }

func (g gen) rate() decimal.Decimal { return decimal.New(g.Int64N(3500), -4) }

func (g gen) params() params {
	p := params{BaseSalary: whole(1 + g.Int64N(5_000_000)), MinWage: whole(1 + g.Int64N(8_000_000)),
		SIEmployee: g.rate(), HIEmployee: g.rate(), UIEmployee: g.rate(), SIEmployer: g.rate(), HIEmployer: g.rate(), UIEmployer: g.rate(), UnionEmployer: g.rate(),
		CapMultiplier: whole(g.Int64N(30)), Personal: whole(g.Int64N(20_000_000)), Dependent: decimal.New(g.Int64N(70_000_000), -1),
		OTMonth: g.half(60), OTYear: g.half(300), HoursPerDay: decimal.New(5+int64(g.IntN(20))*5, -1), SkipDays: g.half(22)}
	upper := decimal.Zero
	for range g.IntN(7) {
		upper = upper.Add(whole(1 + g.Int64N(30_000_000)))
		p.Brackets = append(p.Brackets, pay.Bracket{Upper: new(upper), Rate: g.rate()})
	}
	p.Brackets = append(p.Brackets, pay.Bracket{Rate: g.rate()})
	return p
}

// money is often nothing, often beside a cap, else anything.
func (g gen) money(p params) int64 {
	near := func(d decimal.Decimal) int64 { return max(0, d.IntPart()+g.Int64N(3)-1) }
	switch g.IntN(10) {
	case 0:
		return 0
	case 1:
		return near(p.BaseSalary.Mul(p.CapMultiplier))
	case 2:
		return near(p.MinWage.Mul(p.CapMultiplier))
	case 3:
		return g.Int64N(100)
	}
	return g.Int64N(200_000_000)
}

func (g gen) terms(p params) pay.ContractTerms {
	t := pay.ContractTerms{Salary: g.money(p), Lines: []pay.ContractLine{}}
	for range g.IntN(4) {
		t.Lines = append(t.Lines, pay.ContractLine{Kind: []string{"allowance", "support"}[g.IntN(2)], Amount: g.Int64N(9_000_000), Taxable: g.chance(50)})
	}
	return t
}

func (g gen) input(p params) vn.PayInput {
	x := vn.PayInput{StandardDays: g.IntN(27), InsuredTerms: g.terms(p), UnpaidDays: g.half(26), OvertimeHoursBefore: g.half(320),
		Dependents: g.IntN(5), DeductedAtPrevious: g.chance(15), WorkOnLeaveDays: g.IntN(2)}
	if g.chance(30) {
		x.UnpaidDays = p.SkipDays
	}
	bounds := []string{"2026-04-01", "2026-04-10", "2026-04-20", "2026-04-30"}
	for i := range g.IntN(4) {
		x.Segments = append(x.Segments, vn.PaySegment{From: bounds[i], To: bounds[i+1], Terms: g.terms(p), PaidDays: g.half(12)})
	}
	for range g.IntN(4) {
		x.Overtime = append(x.Overtime, vn.OvertimeDay{Date: "2026-04-" + []string{"02", "11", "15", "25"}[g.IntN(4)],
			DayKind: []string{"weekday", "weekly_off", "holiday"}[g.IntN(3)], DayHours: g.half(12), NightHours: g.half(8)})
	}
	if g.chance(20) {
		x.UnusedLeave = &vn.UnusedLeave{Salary: g.money(p), StandardDays: g.IntN(24), Days: g.half(12)}
	}
	if g.chance(15) {
		x.Severance = &vn.Severance{Kind: []vn.AllowanceKind{vn.AllowanceNone, vn.AllowanceSeverance, vn.AllowanceJobLoss}[g.IntN(3)], Years: g.half(20),
			Average: whole(g.money(p)).Div(whole(6))}
	}
	if g.chance(40) {
		x.Adjustment = g.Int64N(60_000_000) - 40_000_000
	}
	return x
}

// The engine gives what the old calculation gave, to the đồng, on payrolls and parameters
// made at random.
func TestMatchesOldCalculation(t *testing.T) {
	const runs = 4000
	for _, mode := range modes {
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()
			g := gen{rand.New(rand.NewPCG(2026, 12))}
			var covered, suspended, taxed, negative, exempt int
			for range runs {
				p := params2026()
				if g.chance(70) {
					p = g.params()
				}
				in := make([]vn.PayInput, g.IntN(9))
				for i := range in {
					in[i] = g.input(p)
				}
				for i, r := range same(t, "random", p, mode, in) {
					if in[i].UnpaidDays.LessThan(p.SkipDays) {
						covered++
					} else {
						suspended++
					}
					if r.Of(vn.IncomeTax, pay.TaxItem) > 0 {
						taxed++
					}
					if r.Gross < 0 {
						negative++
					}
					if r.Of(vn.Exempt, pay.TaxBaseItem) > 0 {
						exempt++
					}
				}
			}
			// The generator reaches what it is for.
			for name, n := range map[string]int{"insured": covered, "not insured": suspended, "taxed": taxed, "negative gross": negative, "exempt": exempt} {
				if n < runs/50 {
					t.Errorf("only %d people %s", n, name)
				}
			}
		})
	}
}

func person(salary int64) vn.PayInput {
	terms := pay.ContractTerms{Salary: salary, Lines: []pay.ContractLine{}}
	return vn.PayInput{StandardDays: 22, InsuredTerms: terms, Segments: []vn.PaySegment{{From: "2026-04-01", To: "2026-04-30", Terms: terms, PaidDays: dec("22")}}}
}

// One đồng or half a day to either side of every limit of 2026, against figures worked out
// by hand and against the old calculation.
func TestBoundaries(t *testing.T) {
	const siCap, uiCap = 46_800_000, 106_200_000
	absent := func(days string) vn.PayInput {
		x := person(20_000_000)
		x.UnpaidDays = dec(days)
		return x
	}
	adjusted := func(salary, by int64) vn.PayInput {
		x := person(salary)
		x.Adjustment = by
		return x
	}
	for _, c := range []struct {
		name               string
		in                 vn.PayInput
		social, unemployed int64
		taxable, tax, net  int64
	}{
		// Rounded to the đồng: 46,799,999 × 8% = 3,743,999.92.
		{"under the insurance cap", person(siCap - 1), 3_744_000, 468_000, 26_385_999, 2_138_600, 39_747_399},
		{"at the insurance cap", person(siCap), 3_744_000, 468_000, 26_386_000, 2_138_600, 39_747_400},
		{"over the insurance cap", person(siCap + 1), 3_744_000, 468_000, 26_386_001, 2_138_600, 39_747_401},
		{"under the unemployment cap", person(uiCap - 1), 3_744_000, 1_062_000, 85_191_999, 16_057_600, 84_634_399},
		{"over the unemployment cap", person(uiCap + 1), 3_744_000, 1_062_000, 85_192_001, 16_057_600, 84_634_401},
		{"13.5 days unpaid", absent("13.5"), 1_600_000, 200_000, 2_400_000, 120_000, 17_780_000},
		{"14 days unpaid", absent("14"), 0, 0, 4_500_000, 225_000, 19_775_000},
		{"14.5 days unpaid", absent("14.5"), 0, 0, 4_500_000, 225_000, 19_775_000},
		{"nothing earned", person(0), 0, 0, 0, 0, 0},
		{"one đồng", person(1), 0, 0, 0, 0, 1},
		{"recovery below the deductions", adjusted(20_000_000, -5_000_000), 1_600_000, 200_000, 0, 0, 12_900_000},
		{"recovery above the pay", adjusted(1_000_000, -3_000_000), 80_000, 10_000, 0, 0, -2_105_000},
	} {
		for _, mode := range modes {
			r := same(t, c.name, params2026(), mode, []vn.PayInput{c.in})[0]
			if r.Of(vn.SocialInsurance, pay.ContributionItem) != c.social || r.Of(vn.UnemploymentInsurance, pay.ContributionItem) != c.unemployed ||
				r.Of(vn.Taxable, pay.TaxBaseItem) != c.taxable || r.Of(vn.IncomeTax, pay.TaxItem) != c.tax || r.Net != c.net {
				t.Errorf("%s, %s: %+v", c.name, mode, r.Amounts)
			}
		}
	}

	// The taxable income lands on each step's bound, and one đồng to either side.
	p := params2026()
	for _, b := range p.Brackets[:4] {
		for d := int64(-1); d <= 1; d++ {
			x := absent("14") // no insurance between the pay and the tax
			x.Segments[0].Terms.Salary = 15_500_000 + b.Upper.IntPart() + d
			for _, mode := range modes {
				if r := same(t, "tax step", p, mode, []vn.PayInput{x})[0]; r.Of(vn.Taxable, pay.TaxBaseItem) != b.Upper.IntPart()+d {
					t.Errorf("taxable %d, want %s%+d", r.Of(vn.Taxable, pay.TaxBaseItem), b.Upper, d)
				}
			}
		}
	}
	for _, mode := range modes {
		if got := same(t, "no one", p, mode, nil); len(got) != 0 {
			t.Errorf("%s: %d results for no one", mode, len(got))
		}
	}
}

// The same input gives the same bytes, however often and from however many jobs at once.
func TestDeterministic(t *testing.T) {
	g := gen{rand.New(rand.NewPCG(7, 7))}
	p := g.params()
	policy := policyOf(t, vn.Seeded, p)
	in := make([]vn.PayInput, 40)
	for i := range in {
		in[i] = g.input(p)
	}
	before := text(t, in)
	for _, mode := range modes {
		out := make([]string, 16)
		var wg sync.WaitGroup
		for i := range out {
			wg.Go(func() {
				if r, err := vn.Calc(policy, mode, in); err == nil {
					b, _ := json.Marshal(r)
					out[i] = string(b)
				}
			})
		}
		wg.Wait()
		for _, o := range out {
			if o == "" || o != out[0] {
				t.Fatalf("%s: runs differ", mode)
			}
		}
	}
	if text(t, in) != before {
		t.Error("the calculation changed its input")
	}
}

// resultsOfEngine1 is a fingerprint of the results below under engine version 1.
const resultsOfEngine1 = "817cf5331184910b75d86721177802ed25fe39382940bdf59137b31d369d4b10"

// The same input must give the same result for as long as pay.EngineVersion stands. When this
// fails on purpose, raise the version, say there what changed, and put the new fingerprint here.
func TestEngineVersion(t *testing.T) {
	if pay.EngineVersion != 1 {
		t.Fatalf("engine version %d: give it a fingerprint of its own", pay.EngineVersion)
	}
	g := gen{rand.New(rand.NewPCG(1, 1))}
	var all []vn.PayResult
	for range 100 {
		p := g.params()
		in := []vn.PayInput{g.input(p), g.input(p), g.input(p)}
		for _, mode := range modes {
			r, err := vn.Calc(policyOf(t, vn.Seeded, p), mode, in)
			if err != nil {
				t.Fatal(err)
			}
			all = append(all, r...)
		}
	}
	got, err := pay.Digest(all)
	if err != nil {
		t.Fatal(err)
	}
	if got != resultsOfEngine1 {
		t.Errorf("results changed: %s", got)
	}
}
