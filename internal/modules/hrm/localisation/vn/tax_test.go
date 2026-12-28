package vn_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// paidOn is an ordinary employee of October 2026 with a change to what holds on the pay date.
func paidOn(salary int64, change ...func(x *vn.PayInput)) vn.PayInput {
	x := ordinary(person(salary))
	for _, s := range []*vn.Stated{x.Stated, x.StatedOnPayDate} {
		s.Facts, s.Choices = maps.Clone(s.Facts), maps.Clone(s.Choices)
	}
	for _, c := range change {
		c(&x)
	}
	return x
}

func says(fact, value string) func(*vn.PayInput) {
	return func(x *vn.PayInput) { x.StatedOnPayDate.Choices[fact] = value }
}

func counts(fact, value string) func(*vn.PayInput) {
	return func(x *vn.PayInput) { x.StatedOnPayDate.Facts[fact] = dec(value) }
}

// under is a contract of a kind and a term, in the period and on the pay date.
func under(kind, months string) func(*vn.PayInput) {
	return func(x *vn.PayInput) {
		for _, s := range []*vn.Stated{x.Stated, x.StatedOnPayDate} {
			s.Choices["relationship"], s.Choices["contract_term"] = kind, "fixed"
			s.Facts["contract_months"], s.Facts["shortest_months"] = dec(months), dec(months)
		}
		if x.StatedOnPayDate.Facts["longest_months"] = dec(months); kind == "service" {
			x.StatedOnPayDate.Facts["longest_months"] = dec("0")
		}
	}
}

func worked(days string) func(*vn.PayInput) {
	return func(x *vn.PayInput) {
		x.Segments[0].PaidDays, x.UnpaidDays = dec(days), dec("22").Sub(dec(days))
	}
}

func untaxed(name string, amount int64) func(*vn.PayInput) {
	return func(x *vn.PayInput) {
		no := false
		x.Segments[0].Terms.Lines = append(x.Segments[0].Terms.Lines, pay.ContractLine{Kind: "support", Name: name, Amount: amount, Insured: &no})
	}
}

func unused(days, beyond string) func(*vn.PayInput) {
	return func(x *vn.PayInput) {
		x.UnusedLeave = &vn.UnusedLeave{Salary: x.InsuredTerms.Salary, StandardDays: 22, Days: dec(days), Beyond: dec(beyond)}
	}
}

// A bonus paid beside the month's payroll owes the tax and no insurance, and asks nothing the
// insurance turns on: not the question of 2027 either.
func TestPaymentApartOwesTaxAlone(t *testing.T) {
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	p, err := b.Resolve(vn.Extension, pay.Period{Start: "2027-02-01", End: "2027-02-28", PayDate: "2027-02-05", Apart: true}, "vn.r1")
	if err != nil {
		t.Fatal(err)
	}
	if q := p.Questions(); len(q) != 0 {
		t.Errorf("asks %v", q)
	}
	r := p.Resolved()
	if len(r.Elements) != 1 || r.Elements[0].ID != vn.IncomeTax || len(r.Classifications) != 1 || r.Classifications[0].ID != "vn.tax_class" {
		t.Errorf("made of %+v and %+v", r.Elements, r.Classifications)
	}
	x := paidOn(30_000_000)
	x.Segments, x.Entries = nil, []vn.Entry{{Component: 7, Name: "Thưởng", Amount: 30_000_000}}
	x.Registered = &vn.Registered{Personal: vn.Place{Here: true}, Dependents: vn.Place{Here: true}}
	got, err := vn.Calc(p, platform.RoundLine, []vn.PayInput{x})
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range got[0].Items {
		if slices.Contains([]pay.ItemClass{pay.ContributionBaseItem, pay.ContributionItem, pay.EmployerItem}, i.Class) {
			t.Errorf("a line of %s, %s", i.Code, i.Class)
		}
	}
	// 30,000,000 − 15,500,000 = 14,500,000: 500,000 and a tenth of 4,500,000.
	if tax := got[0].Of(vn.IncomeTax, pay.TaxItem); tax != 950_000 || got[0].Net != 29_050_000 {
		t.Errorf("tax %d, net %d", tax, got[0].Net)
	}
}

func octoberPolicy(t *testing.T, paid string) *pay.Policy {
	t.Helper()
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	p, err := b.Resolve(vn.Extension, pay.Period{Start: "2026-10-01", End: "2026-10-31", PayDate: paid}, "vn.r1")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// How the pay of October 2026 is taxed on 5 November, at the edge of every condition: the rule, its
// class and the tax. "?" is what the law leaves open, or nobody stated, computed on trial.
func TestTaxByClass(t *testing.T) {
	left, service := says("contract_standing", "ended"), under("service", "6")
	given, foreign := says("vn.tax_commitment", "given"), says("vn.nationality", "foreign")
	for _, c := range []struct {
		name string
		in   vn.PayInput
		want string
		tax  int64
	}{
		{"an ordinary contract", paidOn(30_000_000), "progressive/progressive", 635_000},
		{"left, insured", paidOn(20_000_000, left, worked("14")), "flat/flat_insured?", 1_272_727},
		{"left, not insured for the month", paidOn(22_000_000, left, worked("8")), "flat/flat", 800_000},
		{"left, was for services", paidOn(12_000_000, service, left), "flat/flat", 1_200_000},
		{"on the last day", paidOn(20_000_000, says("contract_standing", "last_day"), worked("14")), "progressive?/progressive", 0},
		{"on the last day, for services", paidOn(12_000_000, service, says("contract_standing", "last_day")), "flat/flat", 1_200_000},
		{"contract over, still at work", paidOn(30_000_000, says("contract_standing", "lapsed")), "progressive?/progressive", 635_000},
		{"two months", paidOn(12_000_000, under("employment", "2")), "flat/flat_insured?", 1_200_000},
		{"exactly three months", paidOn(12_000_000, under("employment", "3")), "progressive/progressive", 0},
		{"for services, a year", paidOn(12_000_000, under("service", "12")), "flat/flat", 1_200_000},
		{"services after another contract", paidOn(12_000_000, service, counts("mixed_relationships", "1"), counts("longest_months", "3")), "flat?/flat", 1_200_000},
		{"services after two months of another", paidOn(12_000_000, service, counts("mixed_relationships", "1"), counts("longest_months", "2")), "flat/flat", 1_200_000},
		{"a year, then two months", paidOn(12_000_000, under("employment", "2"), counts("longest_months", "12")), "flat?/flat_insured?", 1_200_000},
		{"a year, then two months of probation", paidOn(12_000_000, under("probation", "2"), counts("mixed_relationships", "1"), counts("longest_months", "12")), "flat?/flat_insured?", 1_200_000},
		{"probation, then a year", paidOn(30_000_000, counts("mixed_relationships", "1")), "progressive?/progressive", 635_000},
		{"two months, then a year", paidOn(30_000_000, counts("shortest_months", "2")), "progressive?/progressive", 635_000},
		{"committed", paidOn(12_000_000, service, given, counts("vn.progressive_paid", "0")), "flat/committed", 0},
		{"committed, with other income this year", paidOn(12_000_000, service, given, counts("vn.progressive_paid", "1")), "flat/flat", 1_200_000},
		{"committed, other income not known", paidOn(12_000_000, service, given), "flat/committed?", 0},
		{"committed, by the schedule", paidOn(30_000_000, given), "progressive/progressive", 635_000},
		{"a đồng under the threshold", paidOn(4_999_999, service), "flat/small", 0},
		{"at the threshold", paidOn(5_000_000, service), "flat/flat", 500_000},
		{"under it, and asks", paidOn(4_500_000, service, says("vn.tax_withhold_small", "yes")), "flat/flat", 450_000},
		{"only the taxable part under it", paidOn(4_000_000, service, untaxed("Điện thoại", 2_000_000)), "flat/small_taxable?", 400_000},
		{"no resident", paidOn(50_000_000, foreign, says("vn.tax_residence", "non_resident")), "non_resident/non_resident", 10_000_000},
		{"no resident, and left", paidOn(50_000_000, foreign, left, says("vn.tax_residence", "non_resident")), "non_resident/non_resident", 10_000_000},
		{"foreign, resident", paidOn(30_000_000, foreign, says("vn.tax_residence", "resident")), "progressive/progressive", 635_000},
		{"foreign, not determined", paidOn(30_000_000, foreign), "progressive?/progressive", 635_000},
		// A day's pay is 1,000,000: three of four days are the law's, one is taxed meanwhile.
		{"leave beyond the law's", paidOn(22_000_000, unused("4", "1")), "progressive/progressive_leave?", 259_500},
		{"leave within it", paidOn(22_000_000, unused("4", "0")), "progressive/progressive", 209_500},
		{"leave beyond it, left", paidOn(22_000_000, left, worked("8"), unused("4", "1")), "flat/flat_leave?", 900_000},
		{"leave beyond it, no resident", paidOn(22_000_000, unused("4", "1"), says("vn.tax_residence", "non_resident")), "non_resident/non_resident_leave?", 4_600_000},
	} {
		r, why, err := vn.CalcWhy(octoberPolicy(t, "2026-11-05"), "line", []vn.PayInput{c.in})
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		i := slices.IndexFunc(why[0], func(r pay.Result) bool { return r.Element == vn.IncomeTax })
		tax := why[0][i]
		class, rule := vn.TaxClassOf(tax.Why), tax.Rule
		for _, open := range tax.Why.Open(vn.IncomeTax) {
			if strings.HasPrefix(open, vn.TaxClass+"/") {
				class += "?"
			} else {
				rule += "?"
			}
		}
		if got := class + "/" + rule; got != c.want || r[0].Of(vn.IncomeTax, pay.TaxItem) != c.tax {
			t.Errorf("%s: %s, tax %d; want %s, tax %d", c.name, got, r[0].Of(vn.IncomeTax, pay.TaxItem), c.want, c.tax)
		}
		if class != "progressive" && class != "progressive?" && r[0].Of(vn.PersonalDeduction, pay.TaxBaseItem) != 0 {
			t.Errorf("%s: takes the personal deduction", c.name)
		}
	}
}

// What is said to be free of tax is what was not taxed, leave beyond the law's left out of it.
func TestExemptLeave(t *testing.T) {
	r, err := vn.Calc(octoberPolicy(t, "2026-11-05"), "line", []vn.PayInput{paidOn(22_000_000, unused("4", "1"))})
	if err != nil {
		t.Fatal(err)
	}
	if got := r[0].Of(vn.Exempt, pay.TaxBaseItem); got != 3_000_000 {
		t.Errorf("exempt %d", got)
	}
}

// Pay handed over before the decree goes by what came before it, whoever it is of.
func TestTaxBeforeTheDecree(t *testing.T) {
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	for paid, want := range map[string]int64{"2026-06-30": 0, "2026-07-01": 1_200_000} {
		p, err := b.Resolve(vn.Extension, pay.Period{Start: "2026-06-01", End: "2026-06-30", PayDate: paid}, "vn.r1")
		if err != nil {
			t.Fatal(err)
		}
		r, err := vn.Calc(p, "line", []vn.PayInput{paidOn(12_000_000, under("service", "6"))})
		if err != nil || r[0].Of(vn.IncomeTax, pay.TaxItem) != want {
			t.Errorf("paid %s: %v, want %d (%v)", paid, r, want, err)
		}
	}
}

// Two profiles of a person paid 3,000,000 each in one payroll get 6,000,000 at once, over the
// threshold; two people paid as much are each under it.
func TestThresholdOfOnePayment(t *testing.T) {
	service := under("service", "6")
	first, second, other := paidOn(3_000_000, service), paidOn(3_000_000, service), paidOn(3_000_000, service)
	b := *first.Before
	b.Seq = 2
	second.Before = &b
	r, err := vn.Calc(octoberPolicy(t, "2026-11-05"), "line", []vn.PayInput{first, second, other})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []int64{300_000, 300_000, 0} {
		if got := r[i].Of(vn.IncomeTax, pay.TaxItem); got != want {
			t.Errorf("line %d withholds %d, want %d", i, got, want)
		}
	}
}

// Two pays of 30,000,000 in one month are taxed as one of 60,000,000, less the deductions once.
func TestPaidTwiceInAMonth(t *testing.T) {
	first, second := paidOn(30_000_000), paidOn(30_000_000)
	b := *first.Before
	b.Seq = 2
	second.Before = &b
	r, err := vn.Calc(octoberPolicy(t, "2026-11-05"), "line", []vn.PayInput{first, second})
	if err != nil {
		t.Fatal(err)
	}
	if a, b := r[0].Of(vn.IncomeTax, pay.TaxItem), r[1].Of(vn.IncomeTax, pay.TaxItem); a != 635_000 || a+b != 4_140_000 {
		t.Errorf("%d, then %d", a, b)
	}
}

func TestMealWarning(t *testing.T) {
	for _, c := range []struct {
		name   string
		amount int64
		days   string
		want   bool
	}{
		{"Tiền ăn trưa", 1_200_000, "22", false}, {"Tiền ăn trưa", 1_200_001, "22", true}, {"Tiền ăn", 2_000_000, "11", false},
		{"Điện thoại", 3_000_000, "22", false}, {"Lunch", 1_500_000, "22", true},
	} {
		r, err := vn.Calc(octoberPolicy(t, "2026-11-05"), "line", []vn.PayInput{paidOn(20_000_000, untaxed(c.name, c.amount), worked(c.days))})
		if err != nil {
			t.Fatal(err)
		}
		if got := slices.Contains(r[0].Warnings, vn.MealAboveExempt); got != c.want {
			t.Errorf("%s of %d over %s days: warns %v", c.name, c.amount, c.days, got)
		}
	}
}
