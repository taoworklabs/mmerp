package vn

import (
	"fmt"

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
	Dependents          int             `json:"dependents"`
	// Days with both work and approved leave: the leave takes the balance, the work earns nothing.
	WorkOnLeaveDays int `json:"work_on_leave_days,omitempty"`
	// An earlier profile of the same person is paid for the month too and takes the personal
	// and dependent deductions; Dependents is then 0.
	DeductedAtPrevious bool `json:"deducted_at_previous,omitempty"`
}

// PayResult is one employee's pay, with the overtime hours and the warnings it raised.
type PayResult struct {
	PayrollAmounts
	PaidDays      decimal.Decimal `json:"paid_days"`
	OvertimeHours decimal.Decimal `json:"overtime_hours"`
	// overtime_month_limit, overtime_year_limit: hours past the tax-free limits;
	// work_on_leave_day: a day both worked and on approved leave; deducted_at_previous: the
	// personal and dependent deductions of the month are on the person's earlier profile.
	Warnings []string `json:"warnings"`
}

var (
	dayRates   = map[string]decimal.Decimal{"weekday": decimal.RequireFromString("1.5"), "weekly_off": decimal.NewFromInt(2), "holiday": decimal.NewFromInt(3)}
	nightRates = map[string]decimal.Decimal{"weekday": decimal.NewFromInt(2), "weekly_off": decimal.RequireFromString("2.7"), "holiday": decimal.RequireFromString("3.9")}
	// Night hours of a weekday that also had day overtime: 150% + 30% + 20% × 150%.
	weekdayNightAfterDay = decimal.RequireFromString("2.1")
)

// Insured is the salary and the allowances: what insurance and the overtime rate go by.
func Insured(t pay.ContractTerms) decimal.Decimal {
	n := t.Salary
	for _, l := range t.Lines {
		if l.Kind == "allowance" {
			n += l.Amount
		}
	}
	return decimal.NewFromInt(n)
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
	limits, err := overtimeLimits(policy)
	if err != nil {
		return nil, err
	}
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
		otPay[i], otExempt[i], out[i].OvertimeHours, out[i].Warnings = overtime(limits, x, std[i])
		if x.WorkOnLeaveDays > 0 {
			out[i].Warnings = append(out[i].Warnings, "work_on_leave_day")
		}
		if x.DeductedAtPrevious {
			out[i].Warnings = append(out[i].Warnings, "deducted_at_previous")
		}
	}
	ot := col(func(i int) decimal.Decimal { return otPay[i] })
	exemptOT := col(func(i int) decimal.Decimal { return otExempt[i] })
	leave := col(func(i int) decimal.Decimal {
		l := in[i].UnusedLeave
		if l == nil || l.StandardDays == 0 {
			return decimal.Zero
		}
		return decimal.NewFromInt(l.Salary).Mul(l.Days).Div(decimal.NewFromInt(int64(l.StandardDays)))
	})

	// Severance or job-loss allowance: neither insured nor taxed.
	sev := col(func(i int) decimal.Decimal {
		if x := in[i].Severance; x != nil {
			return AllowanceAmount(x.Kind, x.Years, x.Average)
		}
		return decimal.Zero
	})

	cases := make([]pay.Case, len(in))
	for i, x := range in {
		a := &out[i].PayrollAmounts
		a.Earned, a.Overtime, a.UnusedLeave, a.Adjustment, a.Severance = earned[i], ot[i], leave[i], x.Adjustment, sev[i]
		a.Gross = a.Earned + a.Overtime + a.UnusedLeave + a.Adjustment + a.Severance
		a.Exempt = exemptOT[i] + a.UnusedLeave + taxFree[i] + a.Severance
		for _, s := range x.Segments {
			out[i].PaidDays = out[i].PaidDays.Add(s.PaidDays)
		}
		personal := decimal.NewFromInt(1)
		if x.DeductedAtPrevious {
			personal = decimal.Zero
		}
		cases[i] = pay.Case{Jurisdiction: policy.Jurisdiction(),
			Amounts: map[string]decimal.Decimal{"vn.insured": Insured(x.InsuredTerms), "vn.taxable": decimal.NewFromInt(a.Gross - a.Exempt)},
			Facts: map[string]decimal.Decimal{"unpaid_days": x.UnpaidDays, "personal_allowances": personal,
				"dependents": decimal.NewFromInt(int64(x.Dependents))}}
	}
	results, err := policy.Compute(mode, cases)
	if err != nil {
		return nil, err
	}
	for i := range out {
		a := &out[i].PayrollAmounts
		for _, r := range results[i] {
			if err := a.set(r); err != nil {
				return nil, err
			}
		}
		a.Net = a.Gross - a.EmployeeInsurance() - a.IncomeTax
		a.Cost = a.Gross + a.EmployerInsurance()
	}
	return out, nil
}

// set puts one element's result in its column.
func (a *PayrollAmounts) set(r pay.Result) error {
	switch r.Element {
	case "vn.si":
		// The insured salary, before the cap; none in a month without contributions.
		if r.Coverage == pay.Covered {
			a.InsuranceBase = platform.Round(r.Amount)
		}
		a.SocialInsurance, a.EmployerSocial = r.Employee, r.Employer
	case "vn.hi":
		a.HealthInsurance, a.EmployerHealth = r.Employee, r.Employer
	case "vn.ui":
		a.UnemploymentIns, a.EmployerUnemploy = r.Employee, r.Employer
	case "vn.union":
		a.EmployerUnion = r.Employer
	case "vn.pit":
		a.PersonalDeduction, a.DependentDeduction = r.Allowances[0], r.Allowances[1]
		a.Taxable, a.IncomeTax = platform.Round(r.Base), r.Employee
	default:
		return fmt.Errorf("vn: no column for %s", r.Element)
	}
	return nil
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
	return l, nil
}

// overtime prices an employee's overtime of the month and the part of it that is tax-free:
// the first hours in date order, up to the monthly limit and what is left of the yearly one.
func overtime(l otLimits, x PayInput, std decimal.Decimal) (amount, exempt, hours decimal.Decimal, warnings []string) {
	free := decimal.Max(decimal.Zero, decimal.Min(l.month, l.year.Sub(x.OvertimeHoursBefore)))
	amount, exempt = decimal.Zero, decimal.Zero
	for _, o := range x.Overtime {
		// Hourly rate = insured / standard days / hours per day; multiplied out before dividing, so it stays exact.
		insured, perMonth := Insured(termsOn(x.Segments, o.Date)), std.Mul(l.perDay)
		night := nightRates[o.DayKind]
		if o.DayKind == "weekday" && o.DayHours.IsPositive() {
			night = weekdayNightAfterDay
		}
		for _, part := range []struct{ h, rate decimal.Decimal }{{o.DayHours, dayRates[o.DayKind]}, {o.NightHours, night}} {
			amount = amount.Add(insured.Mul(part.rate).Mul(part.h).Div(perMonth))
			taken := decimal.Min(part.h, free)
			exempt = exempt.Add(insured.Mul(part.rate).Mul(taken).Div(perMonth))
			free = free.Sub(taken)
			hours = hours.Add(part.h)
		}
	}
	if hours.GreaterThan(l.month) {
		warnings = append(warnings, "overtime_month_limit")
	}
	if x.OvertimeHoursBefore.Add(hours).GreaterThan(l.year) {
		warnings = append(warnings, "overtime_year_limit")
	}
	return amount, exempt, hours, warnings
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
