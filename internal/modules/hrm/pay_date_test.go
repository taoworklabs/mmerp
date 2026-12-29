package hrm_test

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
	"github.com/taoworklabs/mmerp/internal/platform/pgtest"
	"github.com/taoworklabs/mmerp/migrations"
)

// paidOn creates the payroll of month paid on a date and works its job.
func (f *payrollFixture) paidOn(month, date string) int64 {
	f.t.Helper()
	p, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{LegalEntityID: f.c, Month: month, PayDate: date})
	f.check(err)
	f.wantJob(p.JobID, "completed")
	return p.ID
}

// failed is the error alone of a call that returns a value too.
func failed[T any](_ T, err error) error { return err }

func (f *payrollFixture) setPayDate(id int64, date string) {
	f.t.Helper()
	job, err := f.hrm.SetPayDate(f.pay, id, hrm.PayDateUpdate{Version: f.payrollDoc(id).Version, PayDate: date})
	f.check(err)
	f.wantJob(job, "completed")
}

func TestPayDate(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	for _, date := range []string{"", "2026-04", "2026-03-31", "2027-05-01"} {
		_, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{LegalEntityID: f.c, Month: "2026-04", PayDate: date})
		wantErr(t, err, "invalid_pay_date")
	}
	// Deducted from May on: April's pay counts the child only when it is paid in May.
	must(t)(f.hrm.SaveDependent(f.pay, f.emp, 0, hrm.DependentInput{FullName: "Con", Relationship: "child", DeductionFrom: str("2026-05")}))
	id := f.paidOn("2026-04", "2026-04-28")
	deducted := func() int64 { return f.lines(id)[0].DependentDeduction }
	if d := f.payrollDoc(id); d.PayDate != "2026-04-28" || d.PeriodEnd != "2026-04-30" || deducted() != 0 {
		t.Fatalf("paid %s, deducted %d", d.PayDate, deducted())
	}

	before := f.payrollDoc(id)
	job, err := f.hrm.SetPayDate(f.pay, id, hrm.PayDateUpdate{Version: before.Version, PayDate: "2026-05-05"})
	f.check(err)
	if d := f.payrollDoc(id); d.PayDate != "2026-05-05" || d.ComputedAt != nil || d.Version != before.Version+1 {
		t.Errorf("moved: %s, computed %v, version %d", d.PayDate, d.ComputedAt, d.Version)
	}
	wantErr(t, f.send(id), "payroll_not_computed")
	f.wantJob(job, "completed")
	if d := f.payrollDoc(id); deducted() != 6_200_000 || d.SourcesChanged {
		t.Errorf("paid in May: deducted %d, changed %v", deducted(), d.SourcesChanged)
	}
	if n := f.auditCount("hrm.payroll_pay_date_changed"); n != 1 {
		t.Errorf("%d audited", n)
	}
	list, err := f.hrm.Payrolls(f.pay, hrm.PayrollFilter{Paging: platform.Paging{Page: 1, PageSize: 50}})
	f.check(err)
	if list.Items[0].PayDate != "2026-05-05" {
		t.Errorf("listed as %s", list.Items[0].PayDate)
	}

	set := func(date string, version int32) error {
		return failed(f.hrm.SetPayDate(f.pay, id, hrm.PayDateUpdate{Version: version, PayDate: date}))
	}
	now := f.payrollDoc(id).Version
	wantErr(t, set("2026-03-31", now), "invalid_pay_date")
	wantErr(t, set("2026-05-06", now-1), "version_conflict")
	// Computing reads salaries: who may only edit payrolls elsewhere may not start it.
	if _, err := f.hrm.SetPayDate(f.ctxFor("viewer", "payroll_viewer@*"), id, hrm.PayDateUpdate{Version: now, PayDate: "2026-05-06"}); err == nil {
		t.Error("a viewer moved the pay date")
	}
	if d := f.payrollDoc(id); d.Version != now || d.PayDate != "2026-05-05" {
		t.Errorf("refused, yet %s at version %d", d.PayDate, d.Version)
	}
	f.check(f.send(id))
	wantErr(t, set("2026-05-06", f.payrollDoc(id).Version), "document_not_editable")
	// Accounting still books the cost in the month worked.
	d, err := f.rec.Get(f.admin, payrollRef(id))
	f.check(err)
	if d.Date != "2026-04-30" {
		t.Errorf("document dated %s", d.Date)
	}
}

// Two months paid in one: each takes the month's deductions, and the payroll says so.
func TestPaidSameMonth(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	f.timesheet(f.a, "2026-03", map[int64][]string{f.emp: full("2026-03")})
	march, april := f.paidOn("2026-03", "2026-04-05"), f.paidOn("2026-04", "2026-05-05")
	same := func(id int64) []string {
		out := []string{}
		for _, o := range f.payrollDoc(id).PaidSameMonth {
			out = append(out, o.PeriodStart)
		}
		return out
	}
	if a, b := same(march), same(april); len(a)+len(b) != 0 {
		t.Errorf("apart: %v, %v", a, b)
	}
	f.setPayDate(april, "2026-04-29")
	if a, b := same(march), same(april); !slices.Equal(a, []string{"2026-04-01"}) || !slices.Equal(b, []string{"2026-03-01"}) {
		t.Errorf("both in April: %v, %v", a, b)
	}
	// Another draft of the same month is a second try, not a second pay.
	if a := same(f.paidOn("2026-04", "2026-05-05")); len(a) != 0 {
		t.Errorf("a second draft: %v", a)
	}
	f.check(f.send(march))
	if a, b := same(march), same(april); len(a) != 0 || len(b) != 1 {
		t.Errorf("after March closed: %v, %v", a, b)
	}
}

// The deduction rises on 1 May. April's pay takes the old one or the new one by the day it is
// paid; once paid under the old one, that change can no longer come in.
func TestTaxValuesGoByPayDate(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	personal := func(id int64) int64 { return f.lines(id)[0].PersonalDeduction }
	id := f.paidOn("2026-04", "2026-05-05")
	if got := personal(id); got != 15_500_000 {
		t.Fatalf("deducted %d", got)
	}
	// Waiting for approval, it holds up the payroll it would move, and not one paid before it.
	change := must(t)(f.hrm.ProposePolicyChange(f.pay, law("personal_deduction", "2026-05-01", "16000000")))
	if d := f.payrollDoc(id); len(d.PolicyUpdates) != 1 {
		t.Errorf("paid in May, waits for %+v", d.PolicyUpdates)
	}
	early := f.paidOn("2026-04", "2026-04-30")
	if d := f.payrollDoc(early); len(d.PolicyUpdates) != 0 {
		t.Errorf("paid in April, waits for %+v", d.PolicyUpdates)
	}
	f.check(f.hrm.DecidePolicyChange(f.approver(), change, approve))
	if !f.payrollDoc(id).SourcesChanged || f.payrollDoc(early).SourcesChanged {
		t.Error("the change moved the wrong payroll")
	}
	f.check(f.payrollJob(id))
	if got := personal(id); got != 16_000_000 {
		t.Errorf("paid in May, deducted %d", got)
	}
	f.check(f.send(id))

	propose := func(key, from, value string) error {
		return failed(f.hrm.ProposePolicyChange(f.pay, law(key, from, value)))
	}
	// Closed and paid on 5 May: a tax value from then or before would have moved it...
	wantErr(t, propose("personal_deduction", "2026-05-02", "17000000"), "payroll_period_closed")
	f.check(propose("personal_deduction", "2026-05-06", "17000000"))
	// ...a contribution's goes by the month worked, so May is free and April is not.
	wantErr(t, propose("si_employee", "2026-04-30", "0.09"), "payroll_period_closed")
	f.check(propose("si_employee", "2026-05-01", "0.09"))
}

// Paid on 28 April, before the month ends: a tax value of the 29th reaches nothing closed, a
// contribution's still does.
func TestTaxValueAfterPayDate(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	f.check(f.send(f.paidOn("2026-04", "2026-04-28")))
	f.check(failed(f.hrm.ProposePolicyChange(f.pay, law("personal_deduction", "2026-04-29", "17000000"))))
	wantErr(t, failed(f.hrm.ProposePolicyChange(f.pay, law("si_employee", "2026-04-29", "0.09"))), "payroll_period_closed")
}

// The bundle that brings the pay date in moves no payroll paid within its month.
func TestRecognitionUpdate(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	old := before(t, func(b *pay.Bundle) {
		b.Revision = "2026-07"
		for i := range b.Elements {
			b.Elements[i].Recognition = ""
		}
	})
	f.hrm.Ship(old)
	id := f.payroll("2026-04")
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))
	if p := f.policy(f.pay); p.Update == nil || len(p.Update.Changes) != 1 || p.Update.Changes[0].Key != "vn.pit" {
		t.Fatalf("update %+v", p.Update)
	}
	if d := f.payrollDoc(id); len(d.PolicyUpdates) != 0 || d.SourcesChanged {
		t.Errorf("waits for %+v, changed %v", d.PolicyUpdates, d.SourcesChanged)
	}
	f.check(f.send(id))
}

// The quarter's return takes what was paid in it: June to August, paid on the 5th after.
func TestPIT05KKByPayDate(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-12-31")
	raise := map[string]int64{"2026-07": 31_000_000, "2026-08": 32_000_000, "2026-09": 33_000_000}
	next := map[string]string{"2026-06": "2026-07-05", "2026-07": "2026-08-05", "2026-08": "2026-09-05", "2026-09": "2026-10-05"}
	taxed := map[string]int64{}
	var september int64
	for _, m := range []string{"2026-06", "2026-07", "2026-08", "2026-09"} {
		if raise[m] != 0 {
			f.appendix(f.emp, m+"-01", raise[m])
		}
		f.timesheet(f.a, m, map[int64][]string{f.emp: full(m)})
		id := f.paidOn(m, next[m])
		l := f.lines(id)[0]
		taxed[m] = l.Gross - l.Exempt
		if m == "2026-09" {
			september = id
			continue
		}
		f.check(f.send(id))
	}
	params := `{"legal_entity_id":` + itoa(f.c) + `,"quarter":"2026-Q3"}`
	report := func() string {
		rows, _ := f.exportReport(f.rep, "hrm.report.pit_05kk", params)
		return indicators(t, rows)["[20]"]
	}
	// September is a draft paid in October, so the third quarter is whole without it.
	if got, want := report(), itoa(taxed["2026-06"]+taxed["2026-07"]+taxed["2026-08"]); got != want {
		t.Errorf("taxable income %s, want %s", got, want)
	}
	f.setPayDate(september, "2026-09-30")
	job := f.reportJob(f.rep, "hrm.report.pit_05kk", params, "report_payroll_missing")
	if out := f.jobError(job); !strings.Contains(out, `"months":"09/2026"`) {
		t.Errorf("September paid in September and not posted: %s", out)
	}
	f.check(f.send(september))
	if got, want := report(), itoa(taxed["2026-06"]+taxed["2026-07"]+taxed["2026-08"]+taxed["2026-09"]); got != want {
		t.Errorf("four paid in the quarter: %s, want %s", got, want)
	}
	// The insurance list goes on by the month worked.
	f.reportJob(f.rep, "hrm.report.d02lt", `{"legal_entity_id":`+itoa(f.c)+`,"month":"2026-09"}`, "completed")
}

// Who may authorise the year's finalisation are those paid in it; being on December's payroll
// is told whenever that one pays.
func TestAuthorisationsByPayDate(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7")) // L's first contract is of a month: how it is taxed is not what this is about
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	f.timesheet(f.a, "2026-11", map[int64][]string{f.emp: full("2026-11")})
	f.check(f.send(f.paidOn("2026-11", "2026-12-05")))
	late := f.hire("L", f.a, "2026-12-01", 9_000_000)
	f.timesheet(f.a, "2026-12", map[int64][]string{f.emp: full("2026-12"), late: full("2026-12")})
	f.check(f.send(f.paidOn("2026-12", "2027-01-05")))
	people := func(year int) string {
		a, err := f.hrm.PITAuthorisations(f.rep, f.c, year, nil)
		f.check(err)
		var out []string
		for _, p := range a.People {
			s := p.Code
			if p.December {
				s += " december"
			}
			out = append(out, s)
		}
		return strings.Join(out, ", ")
	}
	if got := people(2026); got != "E december" {
		t.Errorf("2026: %s", got)
	}
	if got := people(2027); got != "E, L" {
		t.Errorf("2027: %s", got)
	}
}

func TestPayslipShowsPayDate(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	f.exec(`UPDATE hrm.employees SET user_id = (SELECT id FROM iam.users WHERE login = 'pay') WHERE id = $1`, f.emp)
	id := f.paidOn("2026-04", "2026-05-05")
	f.check(f.send(id))
	s, err := f.hrm.MyPayslip(f.pay, id, 0)
	f.check(err)
	if s.PayDate != "2026-05-05" {
		t.Errorf("paid %s", s.PayDate)
	}
}

// Payrolls from before were taxed in their own month, and stay there.
func TestPayDateOfOldPayrolls(t *testing.T) {
	t.Parallel()
	const added = "20261225080000_hrm_payroll_pay_date.sql"
	pool, ctx := pgtest.Empty(t), t.Context()
	before, all := fstest.MapFS{}, fstest.MapFS{}
	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		raw, err := migrations.FS.ReadFile(e.Name())
		if err != nil {
			t.Fatal(err)
		}
		all[e.Name()] = &fstest.MapFile{Data: raw}
		if e.Name() < added {
			before[e.Name()] = all[e.Name()]
		}
	}
	if err := platform.Migrate(ctx, pool, before); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		WITH c AS (INSERT INTO iam.org_units (kind, name) VALUES ('company', 'C') RETURNING id),
		d AS (INSERT INTO record.documents (doc_type, number, status, version, date, legal_entity_id, org_unit_id)
			SELECT 'hrm.payroll', 'BL-' || m, 'posted', 1, m::date, c.id, c.id FROM c, unnest(ARRAY['2026-02-28', '2026-03-31']) m RETURNING id, date)
		INSERT INTO hrm.payrolls (id, period_start, period_end) SELECT id, date_trunc('month', date), date FROM d`); err != nil {
		t.Fatal(err)
	}
	if err := platform.Migrate(ctx, pool, all); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := pool.QueryRow(ctx, `SELECT string_agg(pay_date::text, ' ' ORDER BY pay_date) FROM hrm.payrolls`).Scan(&got); err != nil || got != "2026-02-28 2026-03-31" {
		t.Errorf("paid %s (%v)", got, err)
	}
}
