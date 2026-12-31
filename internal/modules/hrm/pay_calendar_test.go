package hrm_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// payRule has the legal entity pay on a day so many months after, earlier when it is off.
func (f *payrollFixture) payRule(entity int64, from string, after, day int) {
	f.t.Helper()
	f.check(f.hrm.SavePayDayRule(f.pay, entity, from, hrm.PayDayRuleInput{MonthsAfter: after, Day: &day, WhenOff: "earlier"}))
}

func (f *payrollFixture) ownPayDay(entity int64, month, date string) {
	f.t.Helper()
	f.check(f.hrm.SavePayDay(f.pay, entity, month, hrm.PayDayInput{PayDate: date, Reason: "Trả trước Tết"}))
}

// periodOf is what the calendar says of a period: when it pays, with which others, after which months.
func (f *payrollFixture) periodOf(entity int64, month string) string {
	f.t.Helper()
	year, err := strconv.Atoi(month[:4])
	f.check(err)
	c, err := f.hrm.PayCalendar(f.pay, entity, year)
	f.check(err)
	i := slices.IndexFunc(c.Periods, func(p hrm.PayPeriod) bool { return p.Month == month })
	p := c.Periods[i]
	out := deref(p.PayDate)
	if p.Reason != nil {
		out += " own"
	}
	if p.Payroll != nil {
		out += " payroll " + p.Payroll.Status + " " + p.Payroll.PayDate
	}
	if len(p.SharesMonthWith) > 0 {
		out += " with " + strings.Join(p.SharesMonthWith, ",")
	}
	if len(p.UnpaidBefore) > 0 {
		out += " after nothing in " + strings.Join(p.UnpaidBefore, ",")
	}
	return out
}

func TestPayCalendar(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	c2, _ := f.second()
	c, err := f.hrm.PayCalendar(f.pay, f.c, 2027)
	f.check(err)
	if len(c.Periods) != 12 || c.Periods[0].PayDate != nil || c.Suggested != nil || len(c.NoHolidays) != 0 || !slices.Equal(c.AllowedActions, []string{"manage"}) {
		t.Fatalf("without a rule: %+v", c)
	}
	f.payRule(f.c, "2026-12", 1, 5)
	wantTaxed(t, "February", f.periodOf(f.c, "2027-02"), "2027-03-05")
	wantTaxed(t, "May, a Saturday", f.periodOf(f.c, "2027-05"), "2027-06-04")
	if c, err = f.hrm.PayCalendar(f.pay, f.c, 2027); err != nil || !slices.Equal(c.NoHolidays, []int{2027, 2028}) {
		t.Errorf("holidays not entered: %v %v", c.NoHolidays, err)
	}
	f.check(f.hrm.SaveHoliday(f.pay, f.c, hrm.Holiday{Date: "2027-02-05", Name: "Tết"}))
	f.check(f.hrm.SavePayDayRule(f.pay, f.c, "2027-01", hrm.PayDayRuleInput{MonthsAfter: 1, Day: new(5), WhenOff: "keep"}))
	if c, err = f.hrm.PayCalendar(f.pay, f.c, 2027); err != nil || len(c.NoHolidays) != 0 {
		t.Errorf("asks for holidays that change nothing: %v %v", c.NoHolidays, err)
	}
	f.check(f.hrm.DeletePayDayRule(f.pay, f.c, "2027-01"))
	wantTaxed(t, "January, before Tết", f.periodOf(f.c, "2027-01"), "2027-02-04")

	// Paid in January, it shares the month with December and leaves February without pay.
	f.ownPayDay(f.c, "2027-01", "2027-01-29")
	wantTaxed(t, "January, brought forward", f.periodOf(f.c, "2027-01"), "2027-01-29 own with 2026-12")
	wantTaxed(t, "December", f.periodOf(f.c, "2026-12"), "2027-01-05 with 2027-01")
	wantTaxed(t, "February after it", f.periodOf(f.c, "2027-02"), "2027-03-05 after nothing in 2027-02")
	f.check(f.hrm.DeletePayDay(f.pay, f.c, "2027-01"))
	wantTaxed(t, "January, by the rule again", f.periodOf(f.c, "2027-01"), "2027-02-04")

	wantErr(t, f.hrm.SavePayDay(f.pay, f.c, "2027-02", hrm.PayDayInput{PayDate: "2027-01-31", Reason: "x"}), "invalid_pay_date")
	wantErr(t, f.hrm.SavePayDay(f.pay, f.c, "2027-02", hrm.PayDayInput{PayDate: "2028-03-01", Reason: "x"}), "invalid_pay_date")
	wantErr(t, f.hrm.SavePayDay(f.pay, f.c, "2027-02", hrm.PayDayInput{PayDate: "2027-02-26", Reason: " "}), "invalid_request")
	wantErr(t, f.hrm.DeletePayDay(f.pay, f.c, "2027-02"), "not_found")
	wantErr(t, f.hrm.DeletePayDayRule(f.pay, f.c, "2027-02"), "not_found")
	wantErr(t, f.hrm.SavePayDayRule(f.pay, f.a, "2027-01", hrm.PayDayRuleInput{WhenOff: "keep"}), "not_a_legal_entity")

	// Each legal entity has its own, for who may see its payrolls.
	wantTaxed(t, "the other legal entity", f.periodOf(c2, "2027-02"), "")
	atC := f.ctxFor("at_c", "payroll@C")
	_, err = f.hrm.PayCalendar(atC, f.c, 2027)
	f.check(err)
	_, err = f.hrm.PayCalendar(atC, c2, 2027)
	wantErr(t, err, "forbidden")
	_, err = f.hrm.SuggestPayDate(atC, c2, "2027-02")
	wantErr(t, err, "forbidden")
	wantErr(t, f.hrm.SavePayDayRule(atC, c2, "2027-01", hrm.PayDayRuleInput{WhenOff: "keep"}), "forbidden")
	wantErr(t, f.hrm.SavePayDay(atC, c2, "2027-01", hrm.PayDayInput{PayDate: "2027-01-29", Reason: "x"}), "forbidden")
	viewer := f.ctxFor("viewer", "payroll_viewer@*")
	if c, err = f.hrm.PayCalendar(viewer, f.c, 2027); err != nil || len(c.AllowedActions) != 0 {
		t.Errorf("a viewer may %v, %v", c.AllowedActions, err)
	}
	wantErr(t, f.hrm.DeletePayDayRule(viewer, f.c, "2026-12"), "forbidden")
}

// Payrolls start on the calendar's day, keep theirs when it changes, and drafts tell the difference.
func TestPayrollByCalendar(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2027-12-31")
	for _, m := range []string{"2026-08", "2026-09"} {
		f.timesheet(f.a, m, map[int64][]string{f.emp: full(m)})
	}
	suggested := func(month string) string {
		t.Helper()
		d, err := f.hrm.SuggestPayDate(f.pay, f.c, month)
		f.check(err)
		return d.PayDate + " " + d.From
	}
	_, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{LegalEntityID: f.c, Month: "2026-08"})
	wantErr(t, err, "invalid_pay_date")
	wantTaxed(t, "for the first payroll", suggested("2026-08"), "2026-08-31 month_end")

	f.payRule(f.c, "2026-08", 1, 5) // a Saturday in September
	wantTaxed(t, "by the calendar", suggested("2026-08"), "2026-09-04 calendar")
	p, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{LegalEntityID: f.c, Month: "2026-08"})
	f.check(err)
	f.wantJob(p.JobID, "completed")
	date := func(id int64) string {
		t.Helper()
		d := f.payrollDoc(id)
		return d.PayDate + ", calendar " + deref(d.CalendarDate)
	}
	wantTaxed(t, "created without a date", date(p.ID), "2026-09-04, calendar 2026-09-04")
	wantTaxed(t, "tax of August", f.taxed(p.ID, f.emp), "15500000 0 11350000 635000")

	f.payRule(f.c, "2026-08", 1, 10)
	wantTaxed(t, "the draft after a change", date(p.ID), "2026-09-04, calendar 2026-09-10")
	if f.payrollDoc(p.ID).SourcesChanged {
		t.Error("the calendar put a draft out of date")
	}
	f.check(f.send(p.ID))
	wantTaxed(t, "once closed", date(p.ID), "2026-09-04, calendar ")
	wantTaxed(t, "in the calendar", f.periodOf(f.c, "2026-08"), "2026-09-10 payroll posted 2026-09-04")

	// September's brought forward is taxed with August's: 4,140,000 in all instead of 1,270,000.
	early := f.paidBy(f.c, "2026-09", "2026-09-29", "completed")
	wantTaxed(t, "tax of September, paid in the same month", f.taxed(early, f.emp), "0 0 26850000 3505000")
	wantTaxed(t, "what the calendar says of it", f.periodOf(f.c, "2026-09"), "2026-10-09 payroll draft 2026-09-29 with 2026-08")

	// Without its rules, the calendar offers what the last closed payroll went by.
	f.check(f.hrm.DeletePayDayRule(f.pay, f.c, "2026-08"))
	c, err := f.hrm.PayCalendar(f.pay, f.c, 2026)
	f.check(err)
	if s := c.Suggested; s == nil || s.FromMonth != "2026-09" || s.MonthsAfter != 1 || s.Day == nil || *s.Day != 4 || s.WhenOff != "earlier" {
		t.Errorf("suggests %+v", s)
	}
	wantTaxed(t, "as the last payroll", suggested("2026-10"), "2026-10-29 last_payroll")
}

// A return by pay date misses the period the calendar pays in it, not where the last payroll paid.
func TestReturnMissesByCalendar(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	for _, m := range []string{"2026-06", "2026-07", "2026-08"} {
		f.close(f.c, m, map[int64]map[int64][]string{f.a: {f.emp: full(m)}})
	}
	const third = `,"quarter":"2026-Q3"}`
	export := func(want string) {
		t.Helper()
		f.reportJob(f.rep, "hrm.report.pit_05kk", `{"legal_entity_id":`+itoa(f.c)+third, want)
	}
	export("report_payroll_missing") // September, paid as August was
	f.ownPayDay(f.c, "2026-09", "2026-10-05")
	export("completed")
	f.ownPayDay(f.c, "2026-09", "2026-09-30")
	export("report_payroll_missing")
	// By a rule from September on: the months before it have their payrolls.
	f.check(f.hrm.DeletePayDay(f.pay, f.c, "2026-09"))
	f.payRule(f.c, "2026-09", 1, 5)
	export("completed")
}

// The preview of new rules pays the months to come when the calendar does.
func TestImpactByCalendar(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-12-31")
	f.close(f.c, "2026-04", map[int64]map[int64][]string{f.a: {f.emp: full("2026-04")}})
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		b.Params = append(b.Params, pay.Param{ID: "vn.personal_deduction", Kind: pay.Amount, From: "2026-10-01", Value: "16500000"},
			pay.Param{ID: "vn.personal_deduction", Kind: pay.Amount, From: "2026-11-03", Value: "17500000"})
	}))
	was := f.impact(f.pay, 0, f.c)
	f.ownPayDay(f.c, "2026-10", "2026-11-05")
	if now := f.impact(f.pay, 0, f.c); now == was {
		t.Errorf("October paid in November comes to the same: %s", now)
	}
}

// The overview tells the next pay day of each legal entity whose payroll is not closed.
func TestComingPayDays(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	mc, err := f.hrm.MonthClose(f.pay)
	f.check(err)
	last := must3(t)(time.Parse(time.DateOnly, mc.PeriodStart))
	month := last.Format("2006-01")
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2099-12-31")
	coming := func() string {
		t.Helper()
		mc, err := f.hrm.MonthClose(f.pay)
		f.check(err)
		var out []string
		for _, p := range mc.PayDays {
			out = append(out, p.LegalEntityName+" "+p.Month+" "+p.PayDate+" "+p.State)
		}
		return strings.Join(out, ", ")
	}
	wantTaxed(t, "without a calendar", coming(), "")
	today := time.Now().UTC().Add(7 * time.Hour).Truncate(24 * time.Hour) // as in Vietnam
	// ahead is the day so many working days after today.
	ahead := func(n int) time.Time {
		d := today
		for n > 0 {
			if d = d.AddDate(0, 0, 1); d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
				n--
			}
		}
		return d
	}
	for _, c := range []struct {
		state string
		day   time.Time
	}{{"coming", ahead(4)}, {"near", ahead(3)}, {"near", today}, {"late", last}} {
		f.ownPayDay(f.c, month, c.day.Format(time.DateOnly))
		wantTaxed(t, c.state, coming(), "C "+month+" "+c.day.Format(time.DateOnly)+" "+c.state)
	}
	// Told of their own legal entities only.
	c2, _ := f.second()
	atC2 := f.ctxFor("at_c2")
	user, _ := platform.ActorFrom(atC2)
	must(t)(f.iam.GrantRole(f.admin, user, "hrm", "payroll", &c2))
	if mc, err := f.hrm.MonthClose(atC2); err != nil || mc.PayDays == nil || len(mc.PayDays) > 0 {
		t.Errorf("at the other legal entity: %v %v", mc.PayDays, err)
	}
	// A period open longer is told first, unless it was paid before mmerp.
	before := last.AddDate(0, -1, 0).Format("2006-01")
	f.ownPayDay(f.c, before, last.Format(time.DateOnly))
	wantTaxed(t, "an earlier one", coming(), "C "+before+" "+last.Format(time.DateOnly)+" late")
	f.statePays(f.c, month, nil, nil)
	wantTaxed(t, "with that one paid before mmerp", coming(), "C "+month+" "+last.Format(time.DateOnly)+" late")
	f.timesheet(f.a, month, map[int64][]string{f.emp: full(month)})
	draft := f.payroll(month) // pays on the last day of its month
	if got, want := coming(), "C "+month+" "+lastDay(month); !strings.HasPrefix(got, want) {
		t.Errorf("with a payroll made: %s, want %s", got, want)
	}
	f.check(f.send(draft))
	wantTaxed(t, "once closed", coming(), "")
	if mc, err := f.hrm.MonthClose(f.e); err != nil || mc.PayDays != nil {
		t.Errorf("told to who sees no payroll: %v %v", mc.PayDays, err)
	}
}

func must3(t *testing.T) func(time.Time, error) time.Time {
	return func(v time.Time, err error) time.Time {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}
