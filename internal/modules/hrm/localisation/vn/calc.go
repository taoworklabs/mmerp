package vn

import (
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// PaySegment is a run of days under one set of contract terms, with the paid days in it.
type PaySegment struct {
	From     string            `json:"from"`
	To       string            `json:"to"`
	Terms    pay.ContractTerms `json:"terms"`
	PaidDays decimal.Decimal   `json:"paid_days"`
	// The contract the terms come from, while the segments are being built.
	Contract int64 `json:"-"`
}

// OvertimeDay is one approved overtime request.
type OvertimeDay struct {
	Date       string          `json:"date"`
	DayKind    string          `json:"day_kind"`
	DayHours   decimal.Decimal `json:"day_hours"`
	NightHours decimal.Decimal `json:"night_hours"`
}

// UnusedLeave is the leave left when an employee leaves during the period, paid at the
// contract salary of the month before over that month's standard days.
type UnusedLeave struct {
	Salary       int64           `json:"salary"`
	StandardDays int             `json:"standard_days"`
	Days         decimal.Decimal `json:"days"`
	// Of Days, those not sure to be of the leave the law gives, when the policy asks: given by the
	// company on top, or carried over.
	Beyond decimal.Decimal `json:"beyond,omitzero"`
}

// Entry is what someone entered for an employee of a pay component: income, never insured.
type Entry struct {
	Component int64  `json:"component"`
	Name      string `json:"name"`
	Exempt    bool   `json:"exempt,omitempty"`
	Amount    int64  `json:"amount"`
}

// PayInput is everything one employee's pay is computed from; it is kept, encrypted, with the result.
type PayInput struct {
	StandardDays int          `json:"standard_days"`
	Segments     []PaySegment `json:"segments"`
	// Terms in force on the last employed day of the period: they set the insured salary.
	InsuredTerms pay.ContractTerms `json:"insured_terms"`
	// Working days neither worked nor paid, before hiring and after leaving included.
	UnpaidDays          decimal.Decimal `json:"unpaid_days"`
	Overtime            []OvertimeDay   `json:"overtime"`
	OvertimeHoursBefore decimal.Decimal `json:"overtime_hours_before" doc:"earlier this year"`
	UnusedLeave         *UnusedLeave    `json:"unused_leave"`
	Severance           *Severance      `json:"severance,omitempty"`
	Adjustment          int64           `json:"adjustment"`
	Entries             []Entry         `json:"entries,omitempty"`
	Dependents          int             `json:"dependents"`
	// Days with both work and approved leave: the leave takes the balance, the work earns nothing.
	WorkOnLeaveDays int `json:"work_on_leave_days,omitempty"`
	// An earlier profile of the same person is paid for the month too and takes the personal
	// and dependent deductions; Dependents is then 0.
	DeductedAtPrevious bool `json:"deducted_at_previous,omitempty"`
	// Where the person's deductions are taken, when the policy adds payments up: it then decides
	// alone, whatever DeductedAtPrevious says.
	Registered *Registered `json:"registered,omitempty"`
	// Which job insures who has several at once; nil for anyone else.
	Insured *InsuringJob `json:"insured,omitempty"`
	// What was recognised for them earlier, when the policy adds payments up.
	Before *pay.Before `json:"before,omitempty"`
	// What the contract is and what the employee stated, as far as the policy asked.
	Stated *Stated `json:"stated,omitempty"`
	// The same as of the day of payment, for what goes by that day; nil when the policy asked
	// nothing that way.
	StatedOnPayDate *Stated `json:"stated_on_pay_date,omitempty"`
}

// Registered says of each deduction whether it is taken from the pay of this legal entity. The law
// lets a person choose one place for their own, and one for that of their dependants.
type Registered struct {
	Personal   Place `json:"personal"`
	Dependents Place `json:"dependents"`
}

// Place is whether a deduction is taken here, and how that is known.
type Place struct {
	Here bool  `json:"here"`
	By   Known `json:"by"`
}

// InsuringJob is which of the legal entities someone works for at once insures them, as far as contracts
// and statements tell.
type InsuringJob struct {
	Here   bool  `json:"here"`
	By     Known `json:"by"`
	Entity int64 `json:"entity,omitempty"` // 0: an employer that is not here
	// When its contract started.
	Since string `json:"since,omitempty"`
	// Stated for this very month, knowing what became of it.
	Decided bool `json:"decided,omitempty"`
	// What the other legal entities' payrolls of the month did, by legal entity: only what may matter.
	Others map[int64]pay.Coverage `json:"others,omitempty"`
}

type Known string

const (
	Used      Known = "used"      // a closed payroll of the window already took it, here or elsewhere
	Told      Known = "stated"    // the person registered it
	OnlyPayer Known = "only"      // nobody else here pays them in the window
	Suggested Known = "suggested" // two pay them and nobody said: a trial
	First     Known = "first"     // the contract that started first
)

// Deducts tells whether the personal and the dependent deductions are taken from this pay.
func (x PayInput) Deducts() (personal, dependents bool) {
	if x.Registered != nil {
		return x.Registered.Personal.Here, x.Registered.Dependents.Here
	}
	return !x.DeductedAtPrevious, !x.DeductedAtPrevious
}

// Stated are the facts of a case that come from no calculation.
type Stated struct {
	Facts   map[string]decimal.Decimal `json:"facts,omitempty"`
	Choices map[string]string          `json:"choices,omitempty"`
	// Stated under a question that has since come to ask something else.
	Lapsed []string `json:"lapsed,omitempty"`
	// The employee's statements it was read from, by fact: only those as of the day of payment.
	Statements map[string]int64 `json:"statements,omitempty"`
}

// PayResult is one employee's pay, with the overtime hours and the warnings it raised.
type PayResult struct {
	pay.Amounts
	PaidDays      decimal.Decimal `json:"paid_days"`
	OvertimeHours decimal.Decimal `json:"overtime_hours"`
	// overtime_month_limit, overtime_year_limit: hours past the tax-free limits;
	// work_on_leave_day: a day both worked and on approved leave; deducted_at_previous: the
	// personal and dependent deductions of the month are on the person's earlier profile;
	// deducted_elsewhere: a deduction of theirs is registered with another payer;
	// insurance_in_lieu: outside an insurance here, so what the employer would pay may be owed
	// to them with their pay; meal_above_exempt: untaxed meal money over what is free of tax.
	Warnings []string `json:"warnings"`
}

var (
	dayRates   = map[string]decimal.Decimal{"weekday": decimal.RequireFromString("1.5"), "weekly_off": decimal.NewFromInt(2), "holiday": decimal.NewFromInt(3)}
	nightRates = map[string]decimal.Decimal{"weekday": decimal.NewFromInt(2), "weekly_off": decimal.RequireFromString("2.7"), "holiday": decimal.RequireFromString("3.9")}
	// Night hours of a weekday that also had day overtime: 150% + 30% + 20% × 150%.
	weekdayNightAfterDay = decimal.RequireFromString("2.1")
)

// Insured is the salary and the allowances: what the overtime rate goes by, and insurance did
// under the bundles before 2026-12.5.
func Insured(t pay.ContractTerms) decimal.Decimal {
	n := t.Salary
	for _, l := range t.Lines {
		if l.Kind == "allowance" {
			n += l.Amount
		}
	}
	return decimal.NewFromInt(n)
}

// Insurable is what contributions are paid on: the salary, the allowances, and the supports said
// to count when the contract was written.
func Insurable(t pay.ContractTerms) decimal.Decimal {
	n := Insured(t)
	for _, l := range t.Lines {
		if l.Kind != "allowance" && l.Insured != nil && *l.Insured {
			n = n.Add(decimal.NewFromInt(l.Amount))
		}
	}
	return n
}

// total is every amount of the terms; taxFree the supports exempt from tax.
func total(t pay.ContractTerms) (total, taxFree decimal.Decimal) {
	n, free := t.Salary, int64(0)
	for _, l := range t.Lines {
		n += l.Amount
		if l.Kind == "support" && !l.Taxable {
			free += l.Amount
		}
	}
	return decimal.NewFromInt(n), decimal.NewFromInt(free)
}

// Calc computes every employee's pay of one payroll: what was earned here, contributions and
// tax by the policy. In line mode each employee's amount of each item is rounded on its own;
// in total mode each item is summed unrounded over the payroll and allocated back, item by
// item, so later items (insurance, then tax) build on amounts already rounded.
func Calc(policy *pay.Policy, mode platform.Rounding, in []PayInput) ([]PayResult, error) {
	out, _, err := CalcWhy(policy, mode, in)
	return out, err
}

// CalcWhy is Calc with what the policy made of each employee, element by element.
func CalcWhy(policy *pay.Policy, mode platform.Rounding, in []PayInput) ([]PayResult, [][]pay.Result, error) {
	out, why, _, err := CalcSteps(policy, mode, in)
	return out, why, err
}

// Working is how what an employee earned came about, before the policy.
type Working struct {
	Segments []SegmentPay
	Overtime []OvertimePart
	// The part of each that is free of tax.
	TaxFree, ExemptOvertime int64
	HoursPerDay             decimal.Decimal
}

// SegmentPay is the pay for the paid days of one segment: Monthly times its days over the standard ones,
// rounded for reading where the payroll is rounded in total.
type SegmentPay struct {
	Monthly, Amount int64
}

// OvertimePart is the hours of one request paid at one rate. Amount is Monthly over the standard days
// and the hours of a day, times Hours and Rate, unrounded.
type OvertimePart struct {
	Date, DayKind string
	Night         bool
	Monthly       decimal.Decimal
	Hours, Rate   decimal.Decimal
	ExemptHours   decimal.Decimal
	Amount        decimal.Decimal
}

// CalcSteps is CalcWhy with the workings of what was earned: they are the sums the amounts come from, not
// told apart from them.
func CalcSteps(policy *pay.Policy, mode platform.Rounding, in []PayInput) ([]PayResult, [][]pay.Result, []Working, error) {
	limits, err := overtimeLimits(policy)
	if err != nil {
		return nil, nil, nil, err
	}
	steps := make([]Working, len(in))
	out := make([]PayResult, len(in))
	col := func(f func(i int) decimal.Decimal) []int64 {
		raw := make([]decimal.Decimal, len(in))
		for i := range raw {
			raw[i] = f(i)
		}
		return pay.Column(mode, raw)
	}

	// Pay for the paid days: in line mode each segment rounds on its own, as payslips show it.
	std := make([]decimal.Decimal, len(in))
	for i, x := range in {
		std[i] = decimal.NewFromInt(int64(max(x.StandardDays, 1)))
	}
	segment := func(i int, part func(pay.ContractTerms) decimal.Decimal) decimal.Decimal {
		sum := decimal.Zero
		for _, s := range in[i].Segments {
			v := part(s.Terms).Mul(s.PaidDays).Div(std[i])
			if mode == platform.RoundLine {
				v = decimal.NewFromInt(platform.Round(v))
			}
			sum = sum.Add(v)
		}
		return sum
	}
	earned := col(func(i int) decimal.Decimal {
		return segment(i, func(t pay.ContractTerms) decimal.Decimal { a, _ := total(t); return a })
	})
	taxFree := col(func(i int) decimal.Decimal {
		return segment(i, func(t pay.ContractTerms) decimal.Decimal { _, f := total(t); return f })
	})

	otPay, otExempt := make([]decimal.Decimal, len(in)), make([]decimal.Decimal, len(in))
	for i, x := range in {
		steps[i].Overtime, otExempt[i], out[i].Warnings = overtime(limits, x, std[i])
		steps[i].HoursPerDay = limits.perDay
		for _, o := range steps[i].Overtime {
			otPay[i], out[i].OvertimeHours = otPay[i].Add(o.Amount), out[i].OvertimeHours.Add(o.Hours)
		}
		if x.WorkOnLeaveDays > 0 {
			out[i].Warnings = append(out[i].Warnings, "work_on_leave_day")
		}
		if x.DeductedAtPrevious {
			out[i].Warnings = append(out[i].Warnings, "deducted_at_previous")
		}
		if r := x.Registered; r != nil && (!r.Personal.Here || !r.Dependents.Here && x.Dependents > 0) {
			out[i].Warnings = append(out[i].Warnings, DeductedElsewhere)
		}
	}
	for i, x := range in {
		if over, err := mealAbove(policy, x, std[i]); err != nil {
			return nil, nil, nil, err
		} else if over {
			out[i].Warnings = append(out[i].Warnings, MealAboveExempt)
		}
	}
	ot := col(func(i int) decimal.Decimal { return otPay[i] })
	exemptOT := col(func(i int) decimal.Decimal { return otExempt[i] })
	leavePay := func(days func(*UnusedLeave) decimal.Decimal) []int64 {
		return col(func(i int) decimal.Decimal {
			l := in[i].UnusedLeave
			if l == nil || l.StandardDays == 0 {
				return decimal.Zero
			}
			return decimal.NewFromInt(l.Salary).Mul(days(l)).Div(decimal.NewFromInt(int64(l.StandardDays)))
		})
	}
	leave := leavePay(func(l *UnusedLeave) decimal.Decimal { return l.Days })
	beyond := leavePay(func(l *UnusedLeave) decimal.Decimal { return l.Beyond })

	// Severance or job-loss allowance: neither insured nor taxed.
	sev := col(func(i int) decimal.Decimal {
		if x := in[i].Severance; x != nil {
			return AllowanceAmount(x.Kind, x.Years, x.Average)
		}
		return decimal.Zero
	})

	for i, x := range in {
		steps[i].TaxFree, steps[i].ExemptOvertime = taxFree[i], exemptOT[i]
		for _, s := range x.Segments {
			all, _ := total(s.Terms)
			steps[i].Segments = append(steps[i].Segments, SegmentPay{Monthly: all.IntPart(), Amount: platform.Round(all.Mul(s.PaidDays).Div(std[i]))})
		}
	}

	cases := make([]pay.Case, len(in))
	gross, exempt := make([]int64, len(in)), make([]int64, len(in))
	for i, x := range in {
		gross[i] = earned[i] + ot[i] + leave[i] + x.Adjustment + sev[i]
		exempt[i] = exemptOT[i] + leave[i] + taxFree[i] + sev[i]
		for _, e := range x.Entries {
			gross[i] += e.Amount
			if e.Exempt {
				exempt[i] += e.Amount
			}
		}
		for _, s := range x.Segments {
			out[i].PaidDays = out[i].PaidDays.Add(s.PaidDays)
		}
		personal, dependents := decimal.Zero, decimal.Zero
		own, others := x.Deducts()
		if own {
			personal = decimal.NewFromInt(1)
		}
		if others || x.Registered == nil { // none are given then
			dependents = decimal.NewFromInt(int64(x.Dependents))
		}
		cases[i] = caseOf(policy, x)
		// Free of tax as far as this knows; whether pay for the leave beyond the law's is, a policy says.
		cases[i].Amounts["vn.taxable"] = decimal.NewFromInt(gross[i] - exempt[i])
		cases[i].Amounts["vn.leave_beyond"] = decimal.NewFromInt(min(beyond[i], leave[i]))
		all := []map[string]decimal.Decimal{cases[i].Facts}
		if on := cases[i].OnPayDate; on != nil {
			all = append(all, on.Facts)
		}
		for _, facts := range all {
			facts[PersonalAllowances], facts[Dependants] = personal, dependents
		}
	}
	paidAtOnce(cases, gross)
	results, err := policy.Compute(mode, cases)
	if err != nil {
		return nil, nil, nil, err
	}
	for i, x := range in {
		for _, r := range results[i] {
			if r.Element == IncomeTax {
				exempt[i] = gross[i] - r.Amount.IntPart() // whole đồng, like what it is made of
			}
		}
		// What the contract, the attendance and leaving come to is on the period's own payroll.
		var items []pay.PayItem
		if !policy.Apart() {
			items = append(items, pay.PayItem{Code: Earned, Class: pay.EarningItem, Amount: earned[i]}, pay.PayItem{Code: Overtime, Class: pay.EarningItem, Amount: ot[i]},
				pay.PayItem{Code: UnusedLeavePay, Class: pay.EarningItem, Amount: leave[i]}, pay.PayItem{Code: Adjustment, Class: pay.EarningItem, Amount: x.Adjustment})
		}
		for _, e := range x.Entries {
			items = append(items, pay.PayItem{Code: EntryCode(e.Component), Class: pay.EarningItem, Amount: e.Amount})
		}
		items = append(items, pay.PayItem{Code: Exempt, Class: pay.TaxBaseItem, Amount: exempt[i]})
		var employer []pay.PayItem
		for _, r := range results[i] {
			items, employer = append(items, withheld(r)...), append(employer, onTop(r)...)
		}
		items = append(items, employer...)
		if !policy.Apart() {
			items = append(items, pay.PayItem{Code: SeverancePay, Class: pay.EarningItem, Amount: sev[i]})
		}
		out[i].Amounts = pay.NewAmounts(items)
		if inLieu(x, results[i]) {
			out[i].Warnings = append(out[i].Warnings, InLieu)
		}
	}
	return out, results, steps, nil
}

// paidAtOnce gives each case what the person is paid at once, all and the taxable part: someone on
// two profiles of a payroll gets one payment.
func paidAtOnce(cases []pay.Case, gross []int64) {
	for i, c := range cases {
		all, taxable := decimal.Zero, decimal.Zero
		for j, o := range cases {
			if i == j || c.Before != nil && o.Before != nil && c.Before.Account == o.Before.Account {
				all, taxable = all.Add(decimal.NewFromInt(gross[j])), taxable.Add(o.Amounts["vn.taxable"])
			}
		}
		c.Amounts["vn.paid"], c.Amounts["vn.paid_taxable"] = all, taxable
	}
}

// caseOf is what a policy may ask of an employee before anything of their pay is computed.
func caseOf(policy *pay.Policy, x PayInput) pay.Case {
	c := pay.Case{Jurisdiction: policy.Jurisdiction(), Facts: map[string]decimal.Decimal{}, Before: x.Before,
		Amounts: map[string]decimal.Decimal{"vn.insured": Insured(x.InsuredTerms), "vn.insurable": Insurable(x.InsuredTerms)}}
	if x.Stated != nil {
		maps.Copy(c.Facts, x.Stated.Facts)
		c.Choices, c.Lapsed = x.Stated.Choices, x.Stated.Lapsed
	}
	c.Facts["unpaid_days"] = x.UnpaidDays
	if s := x.StatedOnPayDate; s != nil {
		c.OnPayDate = &pay.Said{Facts: map[string]decimal.Decimal{"unpaid_days": x.UnpaidDays}, Choices: s.Choices, Lapsed: s.Lapsed}
		maps.Copy(c.OnPayDate.Facts, s.Facts)
	}
	return c
}

// Worker is whom an input is of: the person, whatever profile it is, and whether they were under
// the contract the month goes by, and to its last day.
type Worker struct {
	Person         int64
	Employed, Last bool
}

// Headcount is how many people take part in compulsory social insurance through the employer in a
// month. The law does not say how to count them, so most has everyone who may count, and least only
// those who do on every reading: insured here for sure, not on leave without pay, and still there
// on the month's last day.
func Headcount(policy *pay.Policy, in []PayInput, who []Worker) (least, most int, err error) {
	some, sure := map[int64]bool{}, map[int64]bool{}
	for i, x := range in {
		if !who[i].Employed {
			continue
		}
		c, why, err := policy.Judge(SocialInsurance, caseOf(policy, x))
		if err != nil {
			return 0, 0, err
		}
		open := len(why.Open(SocialInsurance)) > 0
		if c == pay.NotCovered && !open {
			continue
		}
		some[who[i].Person] = true
		if c == pay.Covered && !open && who[i].Last {
			sure[who[i].Person] = true
		}
	}
	return len(sure), len(some), nil
}

// inLieu tells that an employee is outside one of the three insurances here, and not because
// another employer pays it: the employer then owes them as much as it would pay in (Labour Code
// 2019, Article 168.3), unless their pay already holds it. A contract for services is no employment.
func inLieu(x PayInput, results []pay.Result) bool {
	if x.Stated != nil && x.Stated.Choices["relationship"] == "service" {
		return false
	}
	return slices.ContainsFunc(results, func(r pay.Result) bool {
		return slices.Contains([]string{SocialInsurance, HealthInsurance, UnemploymentInsurance}, r.Element) &&
			(r.Coverage == pay.NotCovered || r.Coverage == pay.CoveredElsewhere && r.By != otherEmployer)
	})
}

// InLieu is the warning that pay may be owed in place of an insurance.
const InLieu = "insurance_in_lieu"

// DeductedElsewhere warns that another payer takes a deduction of theirs.
const DeductedElsewhere = "deducted_elsewhere"

// MealAboveExempt is the warning that untaxed meal money is over what is free of tax.
const MealAboveExempt = "meal_above_exempt"

// mealNames find meal money among the supports, which only have the name HR gave them.
var mealNames = []string{"tiền ăn", "ăn ca", "ăn trưa", "ăn giữa ca", "suất ăn", "phụ cấp ăn", "hỗ trợ ăn", "meal", "lunch"}

// mealAbove tells that the meal money of a period not marked as taxed is over what is free of tax. It
// only warns: nothing says for sure what a support is for.
func mealAbove(p *pay.Policy, x PayInput, std decimal.Decimal) (bool, error) {
	limit, err := p.Number("$vn.meal_exempt")
	if u, ok := errors.AsType[*pay.Unsupported](err); ok && u.Code == pay.ParamMissing {
		return false, nil // rules from before it was one of theirs
	}
	sum := decimal.Zero
	for _, s := range x.Segments {
		for _, l := range s.Terms.Lines {
			name := strings.ToLower(l.Name)
			if l.Kind == "support" && !l.Taxable && slices.ContainsFunc(mealNames, func(m string) bool { return strings.Contains(name, m) }) {
				sum = sum.Add(decimal.NewFromInt(l.Amount).Mul(s.PaidDays).Div(std))
			}
		}
	}
	return sum.GreaterThan(limit), err
}

// otherEmployer is who covers someone insured under another contract.
const otherEmployer = "vn.other_employer"

// The facts what a tax takes off is per.
const (
	PersonalAllowances = "personal_allowances"
	Dependants         = "dependents"
)

// withheld is what the employee pays of an element, after what explains it: this payment's part,
// so that the payments of a month add up to it.
func withheld(r pay.Result) []pay.PayItem {
	own := pay.PayItem{Code: r.Element, Class: pay.ContributionItem, Amount: r.Employee}
	switch {
	case r.Element == SocialInsurance:
		// The insured salary, before the cap; none in a month without contributions.
		base := pay.PayItem{Code: InsuredSalary, Class: pay.ContributionBaseItem}
		if r.Coverage == pay.Covered {
			base.Amount = platform.Round(r.Amount)
		}
		return []pay.PayItem{base, own}
	case r.Element == UnionFee, r.Element == AccidentInsurance:
		return nil // the employer's alone
	case r.Element == IncomeTax:
		return []pay.PayItem{{Code: PersonalDeduction, Class: pay.TaxBaseItem, Amount: r.Taken[PersonalAllowances]},
			{Code: DependentDeduction, Class: pay.TaxBaseItem, Amount: r.Taken[Dependants]},
			{Code: Taxable, Class: pay.TaxBaseItem, Amount: platform.Round(r.Given)},
			{Code: r.Element, Class: pay.TaxItem, Amount: r.Employee}}
	case r.Class == pay.Tax:
		own.Class = pay.TaxItem
	}
	return []pay.PayItem{own}
}

// onTop is what the employer pays of an element.
func onTop(r pay.Result) []pay.PayItem {
	if r.Class == pay.Tax {
		return nil
	}
	return []pay.PayItem{{Code: r.Element, Class: pay.EmployerItem, Amount: r.Employer}}
}

// otLimits are the overtime hours free of tax and the hours a day's pay is for.
type otLimits struct{ month, year, perDay decimal.Decimal }

func overtimeLimits(p *pay.Policy) (l otLimits, err error) {
	for _, x := range []struct {
		into *decimal.Decimal
		id   pay.Operand
	}{{&l.month, "$vn.ot_exempt_hours_month"}, {&l.year, "$vn.ot_exempt_hours_year"}, {&l.perDay, "$vn.ot_hours_per_day"}} {
		if *x.into, err = p.Number(x.id); err != nil {
			return l, err
		}
	}
	if l.perDay.IsZero() {
		return l, errors.New("vn: a day of no hours has no hourly rate")
	}
	return l, nil
}

// overtime prices an employee's overtime of the month, by request and rate, and the part of it that is
// tax-free: the first hours in date order, up to the monthly limit and what is left of the yearly one.
func overtime(l otLimits, x PayInput, std decimal.Decimal) (parts []OvertimePart, exempt decimal.Decimal, warnings []string) {
	free := decimal.Max(decimal.Zero, decimal.Min(l.month, l.year.Sub(x.OvertimeHoursBefore)))
	exempt = decimal.Zero
	hours := decimal.Zero
	for _, o := range x.Overtime {
		// Hourly rate = insured / standard days / hours per day; multiplied out before dividing, so it stays exact.
		insured, perMonth := Insured(termsOn(x.Segments, o.Date)), std.Mul(l.perDay)
		night := nightRates[o.DayKind]
		if o.DayKind == "weekday" && o.DayHours.IsPositive() {
			night = weekdayNightAfterDay
		}
		for _, part := range []OvertimePart{{Hours: o.DayHours, Rate: dayRates[o.DayKind]}, {Night: true, Hours: o.NightHours, Rate: night}} {
			if part.Hours.IsZero() {
				continue
			}
			part.Date, part.DayKind, part.Monthly = o.Date, o.DayKind, insured
			part.Amount = insured.Mul(part.Rate).Mul(part.Hours).Div(perMonth)
			part.ExemptHours = decimal.Min(part.Hours, free)
			exempt = exempt.Add(insured.Mul(part.Rate).Mul(part.ExemptHours).Div(perMonth))
			free = free.Sub(part.ExemptHours)
			hours = hours.Add(part.Hours)
			parts = append(parts, part)
		}
	}
	if hours.GreaterThan(l.month) {
		warnings = append(warnings, "overtime_month_limit")
	}
	if x.OvertimeHoursBefore.Add(hours).GreaterThan(l.year) {
		warnings = append(warnings, "overtime_year_limit")
	}
	return parts, exempt, warnings
}

// termsOn picks the terms of the segment holding date, else the last segment's.
func termsOn(segments []PaySegment, date string) pay.ContractTerms {
	if len(segments) == 0 {
		return pay.ContractTerms{}
	}
	for _, s := range segments {
		if s.From <= date && date <= s.To {
			return s.Terms
		}
	}
	return segments[len(segments)-1].Terms
}
