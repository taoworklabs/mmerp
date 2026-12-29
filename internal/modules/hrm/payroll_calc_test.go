package hrm

import (
	"maps"
	"slices"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
	"github.com/taoworklabs/mmerp/internal/shared/posting"
)

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

// policy2026 is the shipped policy for April 2026, region I.
func policy2026(t *testing.T) *pay.Policy {
	t.Helper()
	return policyOf(t, vn.Bundle)
}

func policyOf(t *testing.T, bundle func() (pay.Bundle, error)) *pay.Policy {
	t.Helper()
	b, err := bundle()
	if err != nil {
		t.Fatal(err)
	}
	p, err := b.Resolve(vn.Extension, pay.Period{Start: "2026-04-01", End: "2026-04-30", PayDate: "2026-04-30"}, vn.Region("1"))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// result is a calculated pay with its amounts by name.
type result struct {
	vn.AmountsV1
	of vn.PayResult
}

func calc(t *testing.T, p *pay.Policy, mode platform.Rounding, in []vn.PayInput) []result {
	t.Helper()
	res, err := vn.Calc(p, mode, in)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]result, len(res))
	for i, r := range res {
		out[i] = result{AmountsV1: Flat(r.Amounts), of: r}
	}
	return out
}

func full(salary int64, paid string) vn.PayInput {
	terms := ContractTerms{Salary: salary}
	return vn.PayInput{StandardDays: 22, Segments: []vn.PaySegment{{From: "2026-04-01", To: "2026-04-30", Terms: terms, PaidDays: dec(paid)}},
		InsuredTerms: terms, UnpaidDays: dec("22").Sub(dec(paid)), Stated: &vn.Stated{Facts: map[string]decimal.Decimal{"part_time": decimal.Zero, "days_outside": decimal.Zero, "days_off_longest": decimal.Zero, "shortest_months": decimal.NewFromInt(1200)},
			Choices: map[string]string{"relationship": "employment", "contract_term": "indefinite"}}}
}

func TestCalcItems(t *testing.T) {
	t.Parallel()
	p := policy2026(t)
	night := full(22_000_000, "22") // 125.000/hour
	night.Overtime = []vn.OvertimeDay{
		{Date: "2026-04-04", DayKind: "weekly_off", NightHours: dec("2")},                  // 270%
		{Date: "2026-04-30", DayKind: "holiday", NightHours: dec("2")},                     // 390%
		{Date: "2026-04-07", DayKind: "weekday", DayHours: dec("2"), NightHours: dec("2")}, // 150%, then 210%
	}
	yearly := full(22_000_000, "22")
	yearly.OvertimeHoursBefore = dec("196") // 4 of the 8 hours are still tax-free
	yearly.Overtime = []vn.OvertimeDay{{Date: "2026-04-07", DayKind: "weekday", DayHours: dec("8")}}
	skip := full(22_000_000, "8") // 14 unpaid days: no insurance
	free := full(10_000_000, "22")
	free.Segments[0].Terms.Lines = []ContractLine{{Kind: "support", Name: "Ăn ca", Amount: 730_000}}
	got := calc(t, p, platform.RoundLine, []vn.PayInput{night, yearly, skip, free})

	if got[0].Overtime != 125_000*(2*27+2*39+2*15+2*21)/10 || got[0].of.OvertimeHours.String() != "8" || len(got[0].of.Warnings) != 0 {
		t.Errorf("night rates: %d %s %v", got[0].Overtime, got[0].of.OvertimeHours, got[0].of.Warnings)
	}
	if got[1].Overtime != 1_500_000 || got[1].Exempt != 750_000 || !slices.Equal(got[1].of.Warnings, []string{"overtime_year_limit"}) {
		t.Errorf("yearly limit: %d exempt %d %v", got[1].Overtime, got[1].Exempt, got[1].of.Warnings)
	}
	if got[2].InsuranceBase != 0 || got[2].SocialInsurance != 0 || got[2].EmployerUnion != 0 || got[2].Earned != 8_000_000 {
		t.Errorf("14 days: %+v", got[2].AmountsV1)
	}
	if got[3].Earned != 10_730_000 || got[3].Exempt != 730_000 || got[3].InsuranceBase != 10_000_000 {
		t.Errorf("tax-free support: %+v", got[3].AmountsV1)
	}
}

// In both modes the lines add up to the document and the posting lines balance; in total
// mode each item's sum is the rounded sum of the unrounded amounts.
func TestCalcRoundingModes(t *testing.T) {
	t.Parallel()
	p := policy2026(t)
	var in []vn.PayInput
	for _, s := range []int64{10_000_001, 10_000_003, 23_456_789, 31_111_111, 47_000_005} {
		x := full(s, "7.5")
		x.UnpaidDays = dec("3")
		x.Overtime = []vn.OvertimeDay{{Date: "2026-04-08", DayKind: "weekday", DayHours: dec("1.5")}}
		in = append(in, x)
	}
	for _, mode := range []platform.Rounding{platform.RoundLine, platform.RoundTotal} {
		res := calc(t, p, mode, in)
		lines := make([]PayrollLine, len(res))
		var sum pay.Amounts
		for i, r := range res {
			lines[i] = PayrollLine{OrgUnitID: int64(1 + i%2), Amounts: r.of.Amounts}
			sum = sum.Plus(r.of.Amounts)
			if r.Gross != r.Net+(r.SocialInsurance+r.HealthInsurance+r.UnemploymentIns)+r.IncomeTax || r.Cost != r.Gross+(r.EmployerSocial+r.EmployerHealth+r.EmployerUnemploy+r.EmployerUnion) {
				t.Errorf("%s: line %d does not add up: %+v", mode, i, r.AmountsV1)
			}
		}
		var debit, credit int64
		for _, l := range postingLines(9, nil, lines) {
			switch l.Kind {
			case posting.SalaryExpense, posting.EmployerInsuranceExpense:
				debit += l.Amount
			default:
				credit += l.Amount
			}
		}
		if debit != sum.Cost || credit != sum.Cost {
			t.Errorf("%s: posting %d / %d, document %d", mode, debit, credit, sum.Cost)
		}
		if mode != platform.RoundTotal {
			continue
		}
		raw := decimal.Zero
		for _, x := range in {
			raw = raw.Add(decimal.NewFromInt(x.Segments[0].Terms.Salary).Mul(x.Segments[0].PaidDays).Div(dec("22")))
		}
		if earned := sum.Of(vn.Earned, pay.EarningItem); earned != platform.Round(raw) {
			t.Errorf("total: earned %d, want %d", earned, platform.Round(raw))
		}
	}
}

// postingTree is le=1 → A=2 → {A1=3, A2=4}, and B=5 under le.
var postingTree = map[int64]int64{2: 1, 3: 2, 4: 2, 5: 1}

// payInUnits gives each unit n payroll lines, all with the same amounts.
func payInUnits(n map[int64]int) []PayrollLine {
	var out []PayrollLine
	for unit, k := range n {
		for range k {
			out = append(out, PayrollLine{OrgUnitID: unit, Amounts: pay.Amounts{Gross: 100, Net: 80, Cost: 100}})
		}
	}
	return out
}

// expenseByUnit returns the salary expense posted on each unit.
func expenseByUnit(lines []posting.Line) map[int64]int64 {
	out := map[int64]int64{}
	for _, l := range lines {
		if l.Kind == posting.SalaryExpense {
			out[l.OrgUnitID] += l.Amount
		}
	}
	return out
}

func TestPostingLinesMinimumGroup(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		pay  map[int64]int
		want map[int64]int64
	}{
		{"unit at the threshold keeps its line", map[int64]int{3: 3}, map[int64]int64{3: 300}},
		{"small unit rolls into its parent", map[int64]int{3: 2, 2: 3}, map[int64]int64{2: 500}},
		{"small siblings reach the threshold together", map[int64]int{3: 1, 4: 2}, map[int64]int64{2: 300}},
		{"rolls up to the legal entity", map[int64]int{5: 1, 3: 1}, map[int64]int64{1: 200}},
		{"employees on the legal entity itself", map[int64]int{1: 2}, map[int64]int64{1: 200}},
		{"unknown unit rolls to the legal entity", map[int64]int{99: 1}, map[int64]int64{1: 100}},
		// The one person left over on the legal entity takes in the smallest unit kept.
		{"remainder on the legal entity folds in the smallest unit", map[int64]int{3: 4, 4: 1, 5: 3}, map[int64]int64{3: 400, 1: 400}},
		{"small unit two levels down reaches a legal entity with its own people", map[int64]int{3: 1, 1: 1}, map[int64]int64{1: 200}},
	}
	for _, c := range cases {
		got := expenseByUnit(postingLines(1, postingTree, payInUnits(c.pay)))
		if !maps.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// People with nothing to post do not hide the one who is paid.
func TestPostingLinesCountOnlyPaidPeople(t *testing.T) {
	t.Parallel()
	lines := payInUnits(map[int64]int{3: 3})
	lines[0].Amounts, lines[1].Amounts = pay.Amounts{}, pay.Amounts{}
	got := expenseByUnit(postingLines(1, postingTree, lines))
	if want := map[int64]int64{1: 100}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestPostingLinesConserveAmounts(t *testing.T) {
	t.Parallel()
	lines := payInUnits(map[int64]int{1: 1, 2: 2, 3: 1, 4: 5, 5: 2})
	for i := range lines {
		lines[i].Gross += int64(i)
		lines[i].Net += int64(2 * i)
		lines[i].Items = []pay.PayItem{{Code: vn.IncomeTax, Class: pay.TaxItem, Amount: int64(i)}}
		lines[i].Cost = lines[i].Gross + int64(10*i)
	}
	want := map[posting.Kind]int64{}
	for _, l := range postingLines(1, nil, lines) {
		want[l.Kind] += l.Amount
	}
	got := map[posting.Kind]int64{}
	for _, l := range postingLines(1, postingTree, lines) {
		got[l.Kind] += l.Amount
	}
	if !maps.Equal(got, want) {
		t.Errorf("sums by kind: got %v, want %v", got, want)
	}
}
