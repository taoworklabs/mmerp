package hrm_test

import (
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

// unlock leaves a closed payroll closed and its period open, as after a payment that is not the
// period's own.
func (f *payrollFixture) unlock(id int64) {
	f.t.Helper()
	f.exec(`UPDATE hrm.payroll_periods SET posted_payroll_id = NULL WHERE posted_payroll_id = $1`, id)
	if f.heldBy(id) != 0 || f.payrollDoc(id).Status != "posted" {
		f.t.Fatal("still holds its period, or is no longer closed")
	}
}

// What was paid counts whether or not it locked the period: what it added up, and what was added
// on top of it.
func TestClosedPayrollAddsUpWithoutItsPeriod(t *testing.T) {
	t.Parallel()
	f := adding(t)
	april, may := f.paidBy(f.c, "2026-04", "2026-05-05", "completed"), f.paidBy(f.c, "2026-05", "2026-05-29", "completed")
	f.check(f.send(april))
	f.unlock(april)
	f.recompute(may, "completed")
	wantTaxed(t, "May", f.taxed(may, f.emp), "0 0 26850000 3505000")
	f.check(f.send(may))
	f.unlock(may)
	f.exec(`UPDATE hrm.payroll_periods SET posted_payroll_id = $1 WHERE period_start = '2026-04-01'`, april)
	err := f.cancelPayroll(april)
	wantErr(t, err, "payroll_added_up")
	if got := errParams(err)["payrolls"]; got != f.payrollDoc(may).Number {
		t.Errorf("held by %v", got)
	}
}

// Rules that add nothing up cannot take over a month in which something was.
func TestRulesChangeAfterAPaymentWithoutItsPeriod(t *testing.T) {
	t.Parallel()
	f := adding(t)
	april := f.paidBy(f.c, "2026-04", "2026-05-05", "completed")
	f.check(f.send(april))
	f.unlock(april)
	f.hrm.Ship(before(t, func(b *pay.Bundle) { b.Revision = "2027-02" }))
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: f.policy(f.pay).Update.Digest, Decision: "approve"}))
	f.paidBy(f.c, "2026-05", "2026-05-29", "policy_changes_within_window")
}

// A value that goes by the pay date is fixed by any payment made under it, one that goes by the
// month only by the payroll that locked it.
func TestPaidPeriodsWithoutALock(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-12-31")
	f.timesheet(f.a, "2026-04", map[int64][]string{f.emp: full("2026-04")})
	april := f.paidBy(f.c, "2026-04", "2026-05-05", "completed")
	f.check(f.send(april))
	_, err := f.hrm.ProposePolicyChange(f.pay, law("hi_employee", "2026-04-01", "0.02"))
	wantErr(t, err, "payroll_period_closed")
	f.unlock(april)
	again := f.paidBy(f.c, "2026-04", "2026-05-05", "completed")
	f.check(f.send(again))
	f.unlock(again)
	_, err = f.hrm.ProposePolicyChange(f.pay, law("personal_deduction", "2026-05-01", "16000000"))
	wantErr(t, err, "payroll_period_closed")
	if p := errParams(err)["periods"].([]hrm.Period); len(p) != 1 || p[0] != (hrm.Period{Start: "2026-04-01", End: "2026-04-30"}) {
		t.Errorf("names %v", p)
	}
	f.change("hi_employee", "2026-04-01", "0.02")
}

func TestLeavingBeforeAPaymentWithoutItsPeriod(t *testing.T) {
	t.Parallel()
	f, id := paying(t, true)
	f.paidIn(id, 10)
	f.unlock(id)
	wantErr(t, f.move(f.leaving(f.day(5)), "posted"), "payroll_turns_on_leaving")
}

func TestRulesFromBeforeBundlesWithoutALock(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	f.unlock(f.close(f.c, "2026-04", map[int64]map[int64][]string{f.a: {f.emp: full("2026-04")}}))
	f.exec(`TRUNCATE hrm.policy_reviews, hrm.policy_bundles CASCADE`)
	if got := f.policy(f.pay); got.Revision != "2026-12.4" {
		t.Errorf("goes on with %s", got.Revision)
	}
}

// The returns report every payment, and still miss a period that has none of its own.
func TestReturnsOfPaymentsWithoutAPeriod(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-12-31")
	var tax int64
	closed := func(month, date string) int64 {
		id := f.paidOn(month, date)
		f.check(f.send(id))
		tax += f.line(id, f.emp).IncomeTax
		return id
	}
	for _, m := range []string{"2026-10", "2026-11", "2026-12"} {
		f.timesheet(f.a, m, map[int64][]string{f.emp: full(m)})
	}
	closed("2026-10", "2026-10-31")
	f.unlock(closed("2026-11", "2026-11-15"))
	closed("2026-11", "2026-11-30")
	december := closed("2026-12", "2026-12-31")
	params := quarterParams(f.c, "2026-Q4")
	rows, _ := f.exportReport(f.rep, "hrm.report.pit_05kk", params)
	if got := indicators(t, rows)["[35]"]; tax == 0 || got != itoa(tax) {
		t.Errorf("tax %s, want %d", got, tax)
	}

	f.unlock(december)
	f.reportJob(f.rep, "hrm.report.pit_05kk", params, "report_payroll_missing")
	a, err := f.hrm.PITAuthorisations(f.rep, f.c, 2026, nil)
	f.check(err)
	if len(a.People) != 1 || a.People[0].MonthsPaid != 3 || a.People[0].December {
		t.Errorf("paid in the year: %+v", a.People)
	}
}
