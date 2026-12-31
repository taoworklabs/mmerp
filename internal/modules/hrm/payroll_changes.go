package hrm

import (
	"slices"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

// PayChanges is what differs between two months of one employee's pay.
type PayChanges struct {
	Month     string      `json:"month" doc:"The month before, YYYY-MM"`
	PayrollID int64       `json:"payroll_id"`
	Net       int64       `json:"net" doc:"By how much what is paid out changed"`
	Items     []PayChange `json:"items" nullable:"false" doc:"The items that changed: their amounts add up to net"`
}

// PayChange is one item that changed.
type PayChange struct {
	Code   string        `json:"code"`
	Class  pay.ItemClass `json:"class" enum:"earning,contribution,tax"`
	Name   *string       `json:"name"`
	Amount int64         `json:"amount" doc:"What it did to the pay paid out: below 0 when more is withheld"`
	// Only what the data shows; none when it shows nothing.
	Reasons []ChangeReason `json:"reasons" nullable:"false"`
}

// ChangeReason is something the item goes by that differs.
type ChangeReason struct {
	What string `json:"what" enum:"days,monthly,hours,insured_on,coverage,rate,cap,taxed_on,deduction,dependents,schedule,earlier" doc:"days: paid of standard days, as 22/23; monthly: one after another, with ; between, where it changed within the month"`
	Was  string `json:"was"`
	Now  string `json:"now"`
}

// changesOf compares two months of one employee.
func changesOf(now, was PaySteps, before store.GetPayrollRow) *PayChanges {
	out := &PayChanges{Month: before.PeriodStart.Time.Format(isoMonth), PayrollID: before.ID, Net: now.Amounts.Net - was.Amounts.Net, Items: []PayChange{}}
	for _, c := range mergedColumns(now.Columns, was.Columns) {
		n := now.Amounts.Of(c.Code, c.Class) - was.Amounts.Of(c.Code, c.Class)
		switch c.Class {
		case pay.EarningItem:
		case pay.ContributionItem, pay.TaxItem:
			n = -n
		default:
			continue
		}
		if n == 0 {
			continue
		}
		x := PayChange{Code: c.Code, Class: c.Class, Name: c.Name, Amount: n, Reasons: []ChangeReason{}}
		if now.Known && was.Known {
			x.Reasons = append(x.Reasons, now.since(was, c)...)
		}
		out.Items = append(out.Items, x)
	}
	return out
}

// mergedColumns are the items of both, those only the other has after.
func mergedColumns(a, b []PayColumn) []PayColumn {
	out := slices.Clone(a)
	for _, c := range b {
		if !slices.ContainsFunc(a, func(o PayColumn) bool { return o.Code == c.Code && o.Class == c.Class }) {
			out = append(out, c)
		}
	}
	return out
}

// since tells what an item goes by that differs from another month.
func (p PaySteps) since(was PaySteps, c PayColumn) (out []ChangeReason) {
	add := func(what, before, now string) {
		if before != now {
			out = append(out, ChangeReason{What: what, Was: before, Now: now})
		}
	}
	money := func(what string, before, now int64) {
		add(what, strconv.FormatInt(before, 10), strconv.FormatInt(now, 10))
	}
	switch {
	case c.Code == vn.Earned:
		// All the days of a month are its pay, however many they are.
		if !was.worked().Equal(p.worked()) {
			add("days", was.PaidDays+"/"+strconv.Itoa(was.StandardDays), p.PaidDays+"/"+strconv.Itoa(p.StandardDays))
		}
		add("monthly", was.monthly(), p.monthly())
	case c.Code == vn.Overtime:
		add("hours", was.hours(), p.hours())
		if a, b := was.overtimeOn(), p.overtimeOn(); a != 0 && b != 0 {
			money("monthly", a, b)
		}
	case c.Class == pay.ContributionItem:
		a, b := was.fund(c.Code), p.fund(c.Code)
		if a == nil || b == nil {
			return nil
		}
		if x, y := coveredBy(a.Coverage), coveredBy(b.Coverage); x != y {
			add("coverage", x, y)
			return out
		}
		money("insured_on", a.PaidOn, b.PaidOn)
		add("rate", deref(a.EmployeeRate), deref(b.EmployeeRate))
		if a.Cap != nil && b.Cap != nil {
			money("cap", deref(a.Cap), deref(b.Cap))
		}
	case c.Class == pay.TaxItem && p.Tax != nil && was.Tax != nil && !p.Tax.Withheld && !was.Tax.Withheld:
		a, b := was.Tax, p.Tax
		if x, y := coveredBy(a.Coverage), coveredBy(b.Coverage); x != y {
			add("coverage", x, y)
			return out
		}
		money("taxed_on", a.Base, b.Base)
		for _, per := range []struct{ fact, what string }{{vn.PersonalAllowances, "deduction"}, {vn.Dependants, "dependents"}} {
			money(per.what, a.deducts(per.fact), b.deducts(per.fact))
		}
		add("schedule", deref(a.Rate), deref(b.Rate)) // empty: by the schedule
		if a.Earlier != nil || b.Earlier != nil {
			money("earlier", earlierOf(a), earlierOf(b))
		}
	}
	return out
}

// worked is the part of the month's days that is paid.
func (p PaySteps) worked() decimal.Decimal {
	return decimal.RequireFromString(p.PaidDays).Div(decimal.NewFromInt(int64(max(p.StandardDays, 1))))
}

// monthly is the pay of a whole month, one after another where it changed within the month.
func (p PaySteps) monthly() string {
	var out []string
	for _, s := range p.Segments {
		if n := strconv.FormatInt(s.Monthly, 10); len(out) == 0 || out[len(out)-1] != n {
			out = append(out, n)
		}
	}
	return strings.Join(out, ";")
}

// overtimeOn is the monthly pay the last overtime went by.
func (p PaySteps) overtimeOn() (n int64) {
	for _, o := range p.Overtime {
		n = o.Monthly
	}
	return n
}

func (p PaySteps) hours() string {
	sum := decimal.Zero
	for _, o := range p.Overtime {
		sum = sum.Add(decimal.RequireFromString(o.Hours))
	}
	return sum.String()
}

func (p PaySteps) fund(element string) *StepFund {
	if i := slices.IndexFunc(p.Funds, func(f StepFund) bool { return f.Element == element }); i >= 0 {
		return &p.Funds[i]
	}
	return nil
}

func coveredBy(c *LineCoverage) string {
	if c == nil {
		return string(pay.Covered)
	}
	return c.Coverage
}

func (t StepTax) deducts(per string) (n int64) {
	for _, d := range t.Deductions {
		if d.Per == per {
			n = d.Amount
		}
	}
	return n
}

func earlierOf(t *StepTax) int64 {
	if t.Earlier == nil {
		return 0
	}
	return t.Earlier.Income
}
