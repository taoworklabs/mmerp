package hrm_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// separate creates a separate payroll paid on a date, with nothing on it yet.
func (f *payrollFixture) separate(date string) int64 {
	f.t.Helper()
	p, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{Kind: "separate", LegalEntityID: f.c, PayDate: date})
	f.check(err)
	if p.JobID != 0 {
		f.t.Errorf("computes an empty payroll")
	}
	return p.ID
}

// bonuses is what each gets of one component.
func bonuses(component, amount int64, to ...int64) []hrm.PayrollEntryInput {
	var out []hrm.PayrollEntryInput
	for _, emp := range to {
		out = append(out, hrm.PayrollEntryInput{EmployeeID: emp, ComponentID: component, Amount: amount})
	}
	return out
}

// staffed is a legal entity of E, V and W on 30,000,000 a month.
func staffed(t *testing.T) (f *reportFixture, staff []int64) {
	f = newReportFixture(t)
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2027-12-31")
	staff = []int64{f.emp, f.hire("V", f.a, "2026-01-05", 30_000_000), f.hire("W", f.a, "2026-01-05", 30_000_000)}
	return f, staff
}

func attended(month string, staff ...int64) map[int64][]string {
	out := map[int64][]string{}
	for _, emp := range staff {
		out[emp] = full(month)
	}
	return out
}

func (f *payrollFixture) documentDate(id int64) string {
	f.t.Helper()
	d, err := f.rec.Get(f.admin, payrollRef(id))
	f.check(err)
	return d.Date
}

// ledgered is what stands in the ledger of a payroll: day, kind and amount.
func (f *payrollFixture) ledgered(id int64) string {
	f.t.Helper()
	var out string
	f.check(f.system.QueryRow(f.admin, `SELECT coalesce(string_agg(x, ', ' ORDER BY x), '') FROM (
		SELECT date || ' ' || kind || ' ' || sum(abs(amount)) AS x FROM posting.lines
		WHERE doc_type = 'hrm.payroll' AND doc_id = $1 AND voided_at IS NULL GROUP BY date, kind) l`, id).Scan(&out))
	return out
}

// A bonus paid on a day of its own comes to the tax it would with the salary, whichever is first, and
// to that of its own month alone. It is not insured, and leaves the period open.
func TestSeparatePayrollAddsUp(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	bonus := f.component("Thưởng", "")

	early := f.separate("2026-08-10")
	if p := f.payrollDoc(early); p.Kind != "separate" || p.ComputedAt != nil || p.PeriodStart != "2026-08-01" || p.PeriodEnd != "2026-08-31" || f.documentDate(early) != "2026-08-10" {
		t.Errorf("created %+v", p)
	}
	wantErr(t, f.send(early), "payroll_not_computed")
	f.enter(early, bonuses(bonus, 30_000_000, staff...)...)
	p := f.payrollDoc(early)
	if len(p.Lines) != 3 || p.LegalEntity != nil || len(p.OpenQuestions) != 0 || len(p.PaidSameMonth) != 0 || p.SourcesChanged {
		t.Errorf("computed %+v", p)
	}
	for _, i := range p.Lines[0].Items {
		if slices.Contains([]pay.ItemClass{pay.ContributionItem, pay.ContributionBaseItem, pay.EmployerItem}, i.Class) || i.Code == vn.Earned || i.Code == vn.SeverancePay {
			t.Errorf("an item %s, %s", i.Code, i.Class)
		}
	}
	wantTaxed(t, "bonus first", f.taxed(early, f.emp), "15500000 0 14500000 950000")
	f.check(f.send(early))
	if f.heldBy(early) != 0 {
		t.Error("holds its period")
	}
	if got := f.ledgered(early); got != "2026-08-10 pit_payable 2850000, 2026-08-10 salary_expense 90000000, 2026-08-10 salary_payable 87150000" {
		t.Errorf("posted %s", got)
	}

	// The month's sources are still to come, and change what the bonus was closed on in nothing.
	f.appendix(staff[1], "2026-08-01", 31_000_000)
	f.timesheet(f.a, "2026-08", attended("2026-08", staff...))
	august := f.paidOn("2026-08", "2026-08-31")
	if tax := f.line(august, f.emp).IncomeTax; tax != 4_770_000-950_000 {
		t.Errorf("salary after the bonus: tax %d", tax)
	}
	f.check(f.send(august))
	wantErr(t, f.cancelPayroll(early), "payroll_added_up")

	f.timesheet(f.a, "2026-09", attended("2026-09", staff...))
	september := f.paidOn("2026-09", "2026-09-20")
	if l := f.line(september, f.emp); l.IncomeTax != 635_000 || l.SocialInsurance != 2_400_000 {
		t.Errorf("September %+v", l)
	}
	f.check(f.send(september))
	first, second := f.separate("2026-09-25"), f.separate("2026-09-25")
	f.enter(first, bonuses(bonus, 30_000_000, staff...)...)
	f.enter(second, bonuses(bonus, 10_000_000, staff...)...)
	if tax := f.line(first, f.emp).IncomeTax; tax != 4_770_000-635_000 {
		t.Errorf("bonus after the salary: tax %d", tax)
	}
	f.check(f.send(first))
	// The other of the same day was computed without it.
	if !f.payrollDoc(second).SourcesChanged {
		t.Error("the second does not see the first")
	}
	wantErr(t, f.send(second), "payroll_sources_changed")
	f.recompute(second, "completed")
	if tax := f.line(second, f.emp).IncomeTax; tax != 2_000_000 {
		t.Errorf("second bonus: tax %d", tax)
	}
	f.check(f.send(second))
	wantErr(t, f.cancelPayroll(first), "payroll_added_up")
	f.check(f.cancelPayroll(second))
	f.check(f.cancelPayroll(first))
	if got := f.ledgered(first); got != "" {
		t.Errorf("cancelled, it leaves %s", got)
	}
	if f.heldBy(september) != 1 {
		t.Error("cancelling it opened the period")
	}

	october := f.separate("2026-10-05")
	f.enter(october, bonuses(bonus, 30_000_000, staff...)...)
	wantTaxed(t, "next month", f.taxed(october, f.emp), "15500000 0 14500000 950000")
}

// It is refused before a payment already closed, says from which day it may be paid, and goes there
// with its period and its document.
func TestSeparatePayrollPaidEarlier(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	bonus := f.component("Thưởng", "")
	f.timesheet(f.a, "2026-08", attended("2026-08", staff...))
	august := f.paidOn("2026-08", "2026-09-05")
	f.check(f.send(august))
	id := f.separate("2026-09-03")
	job, err := f.hrm.SavePayrollEntries(f.pay, id, hrm.PayrollEntries{Version: f.payrollDoc(id).Version, Items: bonuses(bonus, 30_000_000, staff...)})
	f.check(err)
	f.wantJob(job, "payroll_paid_later")
	j, err := f.jobs.JobGet(f.admin, job)
	f.check(err)
	var out platform.JobOutput
	f.check(json.Unmarshal(j.Output(), &out))
	if out.Error.Params["payrolls"] != f.payrollDoc(august).Number || out.Error.Params["date"] != "2026-09-05" {
		t.Errorf("says %v", out.Error.Params)
	}
	f.setPayDate(id, "2026-09-05")
	if tax := f.line(id, f.emp).IncomeTax; tax != 4_770_000-635_000 {
		t.Errorf("tax %d", tax)
	}
	_, err = f.hrm.SetPayDate(f.pay, id, hrm.PayDateUpdate{Version: f.payrollDoc(id).Version, PayDate: "2026-06-15"})
	wantErr(t, err, "separate_payroll_unsupported")
	if p := f.payrollDoc(id); p.PayDate != "2026-09-05" || p.ComputedAt == nil {
		t.Errorf("refused, it became %+v", p)
	}
	f.setPayDate(id, "2026-10-02")
	if p := f.payrollDoc(id); p.PeriodStart != "2026-10-01" || p.PeriodEnd != "2026-10-31" || f.documentDate(id) != "2026-10-02" {
		t.Errorf("moved to %+v, document of %s", p, f.documentDate(id))
	}
	for _, date := range []string{"", "2026-09", f.day(370)} {
		_, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{Kind: "separate", LegalEntityID: f.c, PayDate: date})
		wantErr(t, err, "invalid_pay_date")
	}
	_, err = f.hrm.SavePayrollAdjustments(f.pay, id, hrm.PayrollAdjustments{Version: f.payrollDoc(id).Version, Items: []hrm.PayrollAdjustmentInput{}})
	wantErr(t, err, "invalid_payroll_adjustment")
}

// The day it may go to is after every payment in the way of anyone on it.
func TestSeparatePayrollPaidAfterEveryone(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	bonus := f.component("Thưởng", "")
	pays := func(date string, to ...int64) int64 {
		id := f.separate(date)
		f.enter(id, bonuses(bonus, 1_000_000, to...)...)
		return id
	}
	pair := pays("2026-09-05", f.emp, staff[1], staff[2])
	f.check(f.send(pair))
	// W alone is paid again later, as a payroll from before there was a least number would be.
	alone := pays("2026-09-12", staff...)
	f.exec(`DELETE FROM hrm.payroll_lines WHERE payroll_id = $1 AND employee_id <> $2`, alone, staff[2])
	f.exec(`UPDATE record.documents SET status = 'posted' WHERE id = $1`, alone)
	id := f.separate("2026-09-03")
	job, err := f.hrm.SavePayrollEntries(f.pay, id, hrm.PayrollEntries{Version: f.payrollDoc(id).Version, Items: bonuses(bonus, 1_000_000, staff...)})
	f.check(err)
	f.wantJob(job, "payroll_paid_later")
	j, err := f.jobs.JobGet(f.admin, job)
	f.check(err)
	var out platform.JobOutput
	f.check(json.Unmarshal(j.Output(), &out))
	if want := f.payrollDoc(pair).Number + ", " + f.payrollDoc(alone).Number; out.Error.Params["date"] != "2026-09-12" || out.Error.Params["payrolls"] != want {
		t.Errorf("says %v", out.Error.Params)
	}
}

// With nothing entered there is nothing to compute, whatever else is changed on it.
func TestSeparatePayrollEmpty(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	bonus := f.component("Thưởng", "")
	id := f.separate("2026-08-10")
	empty := func(did string, job int64, err error) {
		t.Helper()
		f.check(err)
		if p := f.payrollDoc(id); job != 0 || p.ComputedAt != nil || len(p.Lines) != 0 || len(p.Totals) != 0 || f.documentDate(id) != p.PayDate {
			t.Errorf("%s: job %d, %+v, document of %s", did, job, p, f.documentDate(id))
		}
		wantErr(t, f.send(id), "payroll_not_computed")
	}
	job, err := f.hrm.SetPayDate(f.pay, id, hrm.PayDateUpdate{Version: f.payrollDoc(id).Version, PayDate: "2026-09-04"})
	empty("moved", job, err)
	job, err = f.hrm.RecomputePayroll(f.pay, id, f.payrollDoc(id).Version)
	empty("computed", job, err)
	f.enter(id, bonuses(bonus, 1_000_000, staff...)...)
	job, err = f.hrm.SavePayrollEntries(f.pay, id, hrm.PayrollEntries{Version: f.payrollDoc(id).Version, Items: []hrm.PayrollEntryInput{}})
	empty("emptied", job, err)
}

// The rules add it up, so it is nothing to warn a monthly payroll of, computed or not.
func TestSeparatePayrollIsNoOtherPeriod(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	apart := f.separate("2026-08-10")
	f.enter(apart, bonuses(f.component("Thưởng", ""), 1_000_000, staff...)...)
	f.check(f.send(apart))
	for _, m := range []string{"2026-07", "2026-08"} {
		f.timesheet(f.a, m, attended(m, staff...))
		p, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{LegalEntityID: f.c, Month: m, PayDate: "2026-08-05"})
		f.check(err)
		f.wantJob(p.JobID, "payroll_paid_later")
		got := f.payrollDoc(p.ID).PaidSameMonth
		if slices.ContainsFunc(got, func(o hrm.OtherPayroll) bool { return o.ID == apart }) {
			t.Errorf("%s warns of %+v", m, got)
		}
	}
}

// Of two legal entities paying a person in a month, a separate payroll takes no deduction the other
// took.
func TestSeparatePayrollOfTwoEntities(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	bonus := f.component("Thưởng", "")
	c2, d2 := f.second()
	f.terminate(f.emp, "2026-08-14", "mutual_agreement", 0)
	again := f.hired("E2", "2026-08-15", d2, &f.emp)
	f.contract(again, sample{salary: 30_000_000}, "2026-08-15", "2027-12-31")
	first := f.separate("2026-08-10")
	f.enter(first, bonuses(bonus, 30_000_000, staff...)...)
	f.check(f.send(first))
	p, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{Kind: "separate", LegalEntityID: c2, PayDate: "2026-08-20"})
	f.check(err)
	f.enter(p.ID, bonuses(bonus, 30_000_000, again)...)
	if l := f.line(p.ID, again); l.PersonalDeduction != 0 || l.IncomeTax <= 950_000 || !slices.Contains(l.Warnings, "deducted_elsewhere") {
		t.Errorf("the second deducts too: %+v", l)
	}
}

// What a legal entity has not answered is of its insurance, which a separate payroll owes nothing to.
func TestSeparatePayrollAsksNothingOfTheEntity(t *testing.T) {
	t.Parallel()
	f := newFactFixture(t)
	monthly, apart := f.draft(f.c, f.a, "2027-03"), f.separate("2027-03-15")
	f.enter(apart, bonuses(f.component("Thưởng", ""), 1_000_000, f.people[f.a])...)
	if a, b := f.payrollDoc(monthly).OpenQuestions, f.payrollDoc(apart).OpenQuestions; len(a) == 0 || len(b) != 0 {
		t.Errorf("the monthly payroll asks %+v, the separate one %+v", a, b)
	}
}

// Someone who left is taxed as of the pay date, and paid their allowance by the month they left in:
// until that is closed the payroll says so.
func TestSeparatePayrollOfWhoLeft(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	bonus := f.component("Thưởng", "")
	f.terminate(staff[1], "2026-08-14", "mutual_agreement", 0)
	f.terminate(staff[2], "2026-08-14", "mutual_agreement", 0)
	id := f.separate("2026-09-10")
	f.enter(id, append(bonuses(bonus, 12_000_000, f.emp, staff[1]), bonuses(bonus, 4_000_000, staff[2])...)...)
	if a, b := f.line(id, staff[1]), f.line(id, staff[2]); a.IncomeTax != 1_200_000 || b.IncomeTax != 0 || a.Severance != 0 || a.UnusedLeave != 0 {
		t.Errorf("taxed %+v and %+v", a, b)
	}
	leaving := func() string {
		var out []string
		for _, x := range f.payrollDoc(id).Leaving {
			out = append(out, x.EmployeeCode+" "+x.LastDay)
		}
		return strings.Join(out, ", ")
	}
	if got := leaving(); got != "V 2026-08-14, W 2026-08-14" {
		t.Errorf("warns of %q", got)
	}
	f.timesheet(f.a, "2026-08", map[int64][]string{f.emp: full("2026-08")})
	f.check(f.send(f.paidOn("2026-08", "2026-08-31")))
	if got := leaving(); got != "" {
		t.Errorf("still warns of %q", got)
	}
	f.check(f.send(id))
	if p := f.payrollDoc(id); len(p.PaidOnOtherFacts) != 0 {
		t.Errorf("paid on other facts: %+v", p.PaidOnOtherFacts)
	}
	// A later month closed does not pay what an open one owes; nor does a later profile.
	f.appendix(f.emp, "2026-10-01", 30_000_000)
	again := f.hired("V2", "2026-11-02", f.a, &staff[1])
	f.contract(again, sample{salary: 30_000_000}, "2026-11-02", "2027-12-31")
	next := f.separate("2026-12-10")
	f.enter(next, bonuses(bonus, 1_000_000, f.emp, again)...)
	f.exec(`UPDATE hrm.employees SET termination_date = '2026-10-14' WHERE id = $1`, staff[1])
	f.exec(`INSERT INTO hrm.payroll_periods (legal_entity_id, period_start, period_end, posted_payroll_id) VALUES ($1, '2026-11-01', '2026-11-30', $2)`, f.c, id)
	id, next = next, id
	if got := leaving(); got != "V 2026-10-14" {
		t.Errorf("with November closed, warns of %q", got)
	}
	// Before the first month closed here someone else paid them.
	f.exec(`UPDATE hrm.employees SET termination_date = '2026-07-14' WHERE id = $1`, staff[1])
	if got := leaving(); got != "" {
		t.Errorf("warns of %q, paid elsewhere", got)
	}
	// A last day still to come is for who may read terminations.
	f.exec(`UPDATE hrm.employees SET termination_date = $2 WHERE id = $1`, again, f.day(5))
	for name, ctx := range map[string]context.Context{"reads": f.ctxFor("both", "payroll@*", "hr@*"), "blind": f.ctxFor("blind", "payroll@*")} {
		p, err := f.hrm.Payroll(ctx, id)
		f.check(err)
		if told := len(p.Leaving) == 1; told != (name == "reads") || p.Lines == nil {
			t.Errorf("%s: %+v", name, p.Leaving)
		}
	}
	id = next
	// Closed and still to be paid, it stands in the way of a last day that would change its tax.
	f.exec(`UPDATE hrm.payrolls SET pay_date = $2, period_start = date_trunc('month', $2::date), period_end = $2 WHERE id = $1`, id, f.day(10))
	wantErr(t, f.move(f.leaving(f.day(5)), "posted"), "payroll_turns_on_leaving")
}

// Too few people would tell the ledger what each was paid.
func TestSeparatePayrollOfFew(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	bonus := f.component("Thưởng", "")
	id := f.separate("2026-08-10")
	few := func(want int, to ...int64) {
		t.Helper()
		f.enter(id, bonuses(bonus, 1_000_000, to...)...)
		err := f.send(id)
		wantErr(t, err, "separate_payroll_too_few")
		if errParams(err)["min"] != want {
			t.Errorf("at least %v, want %d", errParams(err)["min"], want)
		}
	}
	few(3, staff[:2]...)
	// Hired again, one person is not two.
	again := f.hired("V2", "2026-08-03", f.a, nil)
	f.exec(`UPDATE hrm.employees SET termination_date = '2026-08-02' WHERE id = $1`, staff[1])
	f.exec(`UPDATE hrm.employees SET previous_id = $2, person_id = (SELECT person_id FROM hrm.employees WHERE id = $2) WHERE id = $1`, again, staff[1])
	f.contract(again, sample{salary: 20_000_000}, "2026-08-03", "2027-12-31")
	few(3, f.emp, staff[1], again)

	// A legal entity whose own payroll has two people pays two.
	f.exec(`UPDATE hrm.employees SET termination_date = '2026-07-31' WHERE id IN ($1, $2)`, staff[1], staff[2])
	f.timesheet(f.a, "2026-08", attended("2026-08", f.emp))
	f.check(f.send(f.paidOn("2026-08", "2026-08-10")))
	few(2, f.emp)
	f.enter(id, bonuses(bonus, 1_000_000, f.emp, again)...)
	f.check(f.send(id))
}

// Where the rules do not add payments up, it would knowingly withhold too little.
func TestSeparatePayrollUnsupported(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))
	refused := func(date string) {
		t.Helper()
		_, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{Kind: "separate", LegalEntityID: f.c, PayDate: date})
		wantErr(t, err, "separate_payroll_unsupported")
		if errParams(err)["date"] != date {
			t.Errorf("says %v", errParams(err))
		}
	}
	refused("2026-08-10")
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2027-12-31")
	f.timesheet(f.a, "2026-07", map[int64][]string{f.emp: full("2026-07")})
	f.paidOn("2026-07", "2026-07-31") // puts a bundle in force
	f.shipTaxClasses()
	refused("2026-06-30")
	f.separate("2026-08-10")
}

// Every payment is on the tax return, which still misses a month with no payroll of its own; the
// insured of a month and their number are those of its monthly payroll.
func TestReturnsOfSeparatePayrolls(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	bonus := f.component("Thưởng", "")
	var tax int64
	closed := func(id int64) {
		f.check(f.send(id))
		for _, emp := range staff {
			tax += f.line(id, emp).IncomeTax
		}
	}
	d02 := func() string {
		rows, _ := f.exportReport(f.rep, "hrm.report.d02lt", `{"legal_entity_id":`+itoa(f.c)+`,"month":"2026-11"}`)
		return fmt.Sprint(rows)
	}
	for _, m := range []string{"2026-10", "2026-11", "2026-12"} {
		f.timesheet(f.a, m, attended(m, staff...))
	}
	closed(f.paidOn("2026-10", "2026-10-31"))
	apart := f.separate("2026-11-15")
	f.enter(apart, bonuses(bonus, 30_000_000, staff...)...)
	closed(apart)
	closed(f.paidOn("2026-12", "2026-12-31"))
	params := quarterParams(f.c, "2026-Q4")
	f.reportJob(f.rep, "hrm.report.pit_05kk", params, "report_payroll_missing")
	november := f.paidOn("2026-11", "2026-11-30")
	closed(november)
	rows, _ := f.exportReport(f.rep, "hrm.report.pit_05kk", params)
	// Three people paid four times: 90,000,000 of salary three times and as much of bonuses once.
	got := indicators(t, rows)
	if tax == 0 || got["[35]"] != itoa(tax) || got["[15]"] != "3" || got["[21]"] != "360000000" {
		t.Errorf("%v, want tax %d", got, tax)
	}
	a, err := f.hrm.PITAuthorisations(f.rep, f.c, 2026, nil)
	f.check(err)
	if len(a.People) != 3 || a.People[0].MonthsPaid != 3 {
		t.Errorf("paid in the year: %+v", a.People)
	}
	was := d02()
	more := f.separate("2026-11-30")
	f.enter(more, bonuses(bonus, 5_000_000, staff...)...)
	f.check(f.send(more))
	if now := d02(); now != was {
		t.Errorf("insured %s, were %s", now, was)
	}
}

// What it pays is for who may see salaries, on paper too, where nothing speaks of attendance.
func TestSeparatePayrollShown(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	bonus := f.component("Thưởng Tết", "")
	id := f.separate("2026-08-10")
	f.enter(id, bonuses(bonus, 30_000_000, staff...)...)
	f.terminate(staff[1], "2026-08-31", "mutual_agreement", 0)
	f.recompute(id, "completed")
	v, err := f.hrm.Payroll(f.ctxFor("totals", "payroll_viewer@*"), id)
	f.check(err)
	raw, err := json.Marshal(v)
	f.check(err)
	if v.Entries != nil || v.Leaving != nil || v.Lines != nil || strings.Contains(string(raw), "entry.") || strings.Contains(string(raw), "Thưởng") {
		t.Errorf("viewer sees %s", raw)
	}
	header := f.exportedPayroll(id)[0]
	if !slices.Contains(header, "Thưởng Tết") || slices.Contains(header, "Công chuẩn") || slices.Contains(header, "Giờ tăng ca") || slices.Contains(header, "Lương theo công") {
		t.Errorf("columns %q", header)
	}
	f.check(f.send(id))
	parts, err := f.hrm.Payslips(f.pay, id)
	f.check(err)
	if slip := string(parts[0].Data); len(parts) != 3 || !strings.Contains(slip, `"kind":"separate"`) || strings.Contains(slip, "earned") {
		t.Errorf("%d payslips, %s", len(parts), slip)
	}
	f.printPayslip(f.e, id, f.emp, "completed")
	mine, err := f.hrm.MyPayslips(f.e)
	f.check(err)
	if len(mine) != 1 || mine[0].Kind != "separate" || mine[0].PayDate != "2026-08-10" {
		t.Errorf("own payslips %+v", mine)
	}
	if s, err := f.hrm.MyPayslip(f.e, id, 0); err != nil || s.Kind != "separate" || s.Amounts.Net != 29_050_000 {
		t.Errorf("own payslip %+v (%v)", s, err)
	}
	for kind, want := range map[string]int{"": 1, "separate": 1, "monthly": 0} {
		if l, err := f.hrm.Payrolls(f.pay, hrm.PayrollFilter{Kind: kind, Paging: platform.Paging{Page: 1, PageSize: 50}}); err != nil || len(l.Items) != want {
			t.Errorf("%q lists %+v (%v)", kind, l, err)
		}
	}
}

// Rules that come to ask a fund of every payment move a separate payroll and no monthly one.
func TestWaitingRulesOfSeparatePayrolls(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	bonus := f.component("Thưởng", "")
	f.timesheet(f.a, "2026-08", attended("2026-08", staff...))
	monthly, apart := f.paidOn("2026-08", "2026-08-31"), f.separate("2026-08-10")
	f.enter(apart, bonuses(bonus, 30_000_000, staff...)...)
	b, err := vn.Bundle()
	f.check(err)
	b.Revision, b.Elements = "2027-01", slices.Clone(b.Elements)
	for i := range b.Elements {
		if b.Elements[i].ID == vn.HealthInsurance {
			b.Elements[i].Due = pay.EveryPayment
		}
	}
	f.hrm.Ship(b)
	if n := len(f.payrollDoc(monthly).PolicyUpdates); n != 0 {
		t.Errorf("%d updates hold the monthly payroll up", n)
	}
	if n := len(f.payrollDoc(apart).PolicyUpdates); n != 1 {
		t.Errorf("%d updates hold the separate payroll up", n)
	}
}

// A fund that adds up a month's payments misses nothing on a payment that owed it nothing.
func TestSeparatePayrollLeavesFundsAlone(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	b, err := vn.Bundle()
	f.check(err)
	b.Elements = slices.Clone(b.Elements)
	i := slices.IndexFunc(b.Elements, func(e pay.Element) bool { return e.ID == vn.UnionFee })
	who := slices.Clone(b.Elements[i].Who)
	for j := range who {
		if who[j].Method != "" {
			who[j].Accumulate = &pay.Accumulation{Pool: "fee", Window: pay.Window{Every: pay.EveryMonth}, OverWithheld: pay.ManualReview, PolicyChange: pay.Refuse}
		}
	}
	b.Elements[i].Who = who
	f.hrm.Ship(b)
	apart := f.separate("2026-08-10")
	f.enter(apart, bonuses(f.component("Thưởng", ""), 30_000_000, staff...)...)
	f.check(f.send(apart))
	f.timesheet(f.a, "2026-08", attended("2026-08", staff...))
	if p := f.payrollDoc(f.paidOn("2026-08", "2026-08-31")); len(p.Unadded) != 0 {
		t.Errorf("not added up: %+v", p.Unadded)
	}
}
