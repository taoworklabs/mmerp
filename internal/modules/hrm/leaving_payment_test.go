package hrm_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/approval"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// leavingPay creates and computes the leaving payment of someone.
func (f *payrollFixture) leavingPay(emp int64, date string) int64 {
	f.t.Helper()
	p, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{Kind: "leaving", EmployeeID: emp, PayDate: date})
	f.check(err)
	f.wantJob(p.JobID, "completed")
	return p.ID
}

func (f *payrollFixture) payLeavingErr(emp int64, date string) error {
	return failed(f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{Kind: "leaving", EmployeeID: emp, PayDate: date}))
}

// left is a legal entity whose July is closed and where G, there since 2024, leaves on 7 August with
// leave to be paid, an allowance and overtime.
func left(t *testing.T) (f *reportFixture, staff []int64, gone int64) {
	f, staff = staffed(t)
	gone = f.hire("G", f.a, "2024-01-05", 22_000_000)
	f.timesheet(f.a, "2026-07", attended("2026-07", append(slices.Clone(staff), gone)...))
	f.check(f.send(f.paidOn("2026-07", "2026-07-31")))
	f.check(f.hrm.AdjustLeaveBalance(f.pay, gone, 2026, hrm.BalanceAdjustment{Delta: "2", Reason: "đầu năm"}))
	in := ot("2026-08-05", "weekday", "2", "0")
	o := must(t)(f.hrm.CreateOvertime(f.hr, hrm.NewOvertime{EmployeeID: &gone, OvertimeFields: in}))
	f.post(record.Ref{Type: "hrm.overtime_request", ID: o}, 1)
	f.terminate(gone, "2026-08-07", "mutual_agreement", 7)
	return f, staff, gone
}

func (f *reportFixture) d02(month string) string {
	f.t.Helper()
	rows, _ := f.exportReport(f.rep, "hrm.report.d02lt", `{"legal_entity_id":`+itoa(f.c)+`,"month":"`+month+`"}`)
	return fmt.Sprint(rows)
}

// Paid as they leave, someone gets what the monthly payroll would have given them that day, and the
// month's ledger, insurance list and people come out the same.
func TestLeavingPaymentIsTheMonthlyPay(t *testing.T) {
	type outcome struct{ line, ledger, d02, d02Next, people string }
	outcomes := map[bool]outcome{}
	viewed := map[bool]string{}
	for _, early := range []bool{false, true} {
		f, staff, gone := left(t)
		week := workdays("2026-08-03", "2026-08-07")
		var o outcome
		var paid int64
		if early {
			f.ownTimesheet(gone, "2026-08", week)
			paid = f.leavingPay(gone, "2026-08-21")
			f.check(f.send(paid))
			if got := f.ledgered(paid); got != "" {
				t.Errorf("the ledger tells one person's pay: %s", got)
			}
			f.timesheet(f.a, "2026-08", attended("2026-08", staff...))
		} else {
			days := attended("2026-08", staff...)
			days[gone] = week
			f.timesheet(f.a, "2026-08", days)
		}
		august := f.paidOn("2026-08", "2026-08-21")
		if early {
			p := f.payrollDoc(august)
			if len(p.Lines) != 3 || len(p.Settled) != 1 || p.Settled[0].PayrollID != paid || p.Settled[0].Employee.Code != "G" || p.Settled[0].LastDay != "2026-08-07" || p.Settled[0].OtherRate {
				t.Errorf("%d lines, settled %+v", len(p.Lines), p.Settled)
			}
		} else {
			paid = august
		}
		// Who sees totals only reads the same month either way, as its ledger has it.
		v, err := f.hrm.Payroll(f.ctxFor("totals", "payroll_viewer@*"), august)
		f.check(err)
		d, err := f.rec.Get(f.admin, payrollRef(august))
		f.check(err)
		seen, err := json.Marshal([]any{v.Totals, *d.Amount})
		f.check(err)
		viewed[early] = string(seen)
		f.check(f.send(august))
		l := f.line(paid, gone)
		if l.Severance == 0 || l.UnusedLeave == 0 || l.Overtime == 0 || l.IncomeTax == 0 || l.SocialInsurance != 0 {
			t.Errorf("early %v: %+v", early, l)
		}
		raw, err := json.Marshal(l)
		f.check(err)
		o.line, o.ledger, o.d02 = string(raw), f.ledgered(august), f.d02("2026-08")
		var count []byte
		f.check(f.system.QueryRow(f.admin, `SELECT headcount FROM hrm.payrolls WHERE id = $1`, august).Scan(&count))
		if count != nil {
			plain, err := platform.Decrypt(f.admin, "hrm.payrolls.headcount", count)
			f.check(err)
			o.people = string(plain)
		}
		f.timesheet(f.a, "2026-09", attended("2026-09", staff...))
		f.check(f.send(f.paidOn("2026-09", "2026-09-30")))
		o.d02Next = f.d02("2026-09")
		rows, _ := f.exportReport(f.rep, "hrm.report.pit_05kk", quarterParams(f.c, "2026-Q3"))
		o.d02Next += fmt.Sprint(rows)
		outcomes[early] = o
	}
	if viewed[false] != viewed[true] {
		t.Errorf("totals tell of who left\n%s\n%s", viewed[false], viewed[true])
	}
	if a, b := outcomes[false], outcomes[true]; a != b {
		t.Errorf("by the monthly payroll\n%+v\nas they left\n%+v", a, b)
	}
}

// Both examples of someone on 22,000,000: insured when fewer than 14 working days are left of the
// month, and then waiting for the accountant's word on the tax.
func TestLeavingPaymentTax(t *testing.T) {
	for _, c := range []struct {
		last         string
		days         []string
		insured, tax int64
		net          int64
		sent         string
	}{
		{"2026-08-07", workdays("2026-08-03", "2026-08-07"), 0, 523_810, 4_714_285, ""},
		{"2026-08-14", workdays("2026-08-03", "2026-08-14"), 2_310_000, 1_047_619, 7_118_571, "policy_unsettled"},
	} {
		f, _ := staffed(t)
		x := f.hire("X", f.a, "2026-01-05", 22_000_000)
		f.terminate(x, c.last, "employee_resignation", 0)
		f.ownTimesheet(x, "2026-08", c.days)
		id := f.leavingPay(x, "2026-08-21")
		l := f.line(id, x)
		tax, insured := l.IncomeTax, l.SocialInsurance+l.HealthInsurance+l.UnemploymentIns
		if tax != c.tax || l.Net != c.net || insured != c.insured {
			t.Errorf("left %s: tax %d, insurance %d, net %d", c.last, tax, insured, l.Net)
		}
		if err := f.send(id); c.sent == "" {
			f.check(err)
		} else {
			wantErr(t, err, c.sent)
		}
	}
}

// Closed, it locks what it was computed on for that person and for everyone, and nothing of others.
func TestLeavingPaymentLocks(t *testing.T) {
	f, staff, gone := left(t)
	own := f.ownTimesheet(gone, "2026-08", workdays("2026-08-03", "2026-08-07"))
	id := f.leavingPay(gone, "2026-08-21")
	overtime := func(emp int64, date string) error {
		o := must(t)(f.hrm.CreateOvertime(f.hr, hrm.NewOvertime{EmployeeID: &emp, OvertimeFields: ot(date, "weekday", "1", "0")}))
		return errOf(f.rec.Transition(f.pay, record.Ref{Type: "hrm.overtime_request", ID: o}, 1, record.Posted))
	}
	// What another does leaves the draft as it is; what they did does not.
	f.check(overtime(staff[0], "2026-08-05"))
	if f.payrollDoc(id).SourcesChanged {
		t.Error("another's overtime makes it out of date")
	}
	f.check(overtime(gone, "2026-08-06"))
	if !f.payrollDoc(id).SourcesChanged {
		t.Error("their own overtime does not make it out of date")
	}
	wantErr(t, f.send(id), "payroll_sources_changed")
	f.recompute(id, "completed")
	f.check(f.send(id))

	wantErr(t, overtime(gone, "2026-08-04"), "payroll_employee_settled")
	f.check(overtime(staff[0], "2026-08-04"))
	wantErr(t, f.cancelTimesheet(own), "payroll_employee_settled")
	wantErr(t, f.hrm.SaveHoliday(f.pay, f.c, hrm.Holiday{Date: "2026-08-20", Name: "Nghỉ bù"}), "payroll_employee_settled")
	f.check(f.hrm.SaveHoliday(f.pay, f.c, hrm.Holiday{Date: "2026-09-02", Name: "Quốc khánh"}))
	var term, contract int64
	f.check(f.system.QueryRow(f.admin, `SELECT id FROM hrm.terminations WHERE employee_id = $1`, gone).Scan(&term))
	f.check(f.system.QueryRow(f.admin, `SELECT id FROM hrm.contracts WHERE employee_id = $1`, gone).Scan(&contract))
	d, err := f.rec.Get(f.admin, terminationRef(term))
	f.check(err)
	wantErr(t, errOf(f.rec.Transition(f.pay, terminationRef(term), d.Version, record.Cancelled)), "payroll_employee_settled")
	raise := must(t)(f.hrm.CreateContract(f.pay, hrm.NewContract{EmployeeID: gone, ParentID: &contract, ContractFields: hrm.ContractFields{StartDate: "2026-08-03",
		Terms: hrm.ContractTerms{Salary: 50_000_000, Lines: []hrm.ContractLine{}}}}))
	wantErr(t, errOf(f.rec.Transition(f.pay, record.Ref{Type: "hrm.contract", ID: raise}, 1, record.Posted)), "payroll_employee_settled")
	wantErr(t, f.payLeavingErr(gone, "2026-08-21"), "payroll_employee_settled")

	// A bonus of the month's payroll for them would be lost with them.
	f.timesheet(f.a, "2026-08", attended("2026-08", staff...))
	august := f.paidOn("2026-08", "2026-08-31")
	bonus := f.component("Thưởng", "")
	job, err := f.hrm.SavePayrollEntries(f.pay, august, hrm.PayrollEntries{Version: f.payrollDoc(august).Version, Items: bonuses(bonus, 1_000_000, gone)})
	f.check(err)
	f.wantJob(job, "payroll_entry_settled")
	f.enter(august)
	f.check(f.send(august))

	// The month closed over it: that goes first.
	wantErr(t, f.cancelPayroll(id), "leaving_payment_booked")
	f.check(f.cancelPayroll(august))
	f.check(f.cancelPayroll(id))
	f.check(overtime(gone, "2026-08-03"))
	again := f.paidOn("2026-08", "2026-08-31")
	if n := len(f.payrollDoc(again).Lines); n != 4 {
		t.Errorf("cancelled, the month pays %d people", n)
	}
	f.check(f.send(again))
	wantErr(t, f.payLeavingErr(gone, "2026-08-21"), "payroll_period_closed")
}

func TestLeavingPaymentRefused(t *testing.T) {
	f, staff, gone := left(t)
	wantErr(t, f.payLeavingErr(staff[0], "2026-08-21"), "leaving_payment_not_left")
	wantErr(t, f.payLeavingErr(gone, "2026-08-21"), "payroll_timesheets_missing")
	f.ownTimesheet(gone, "2026-08", workdays("2026-08-03", "2026-08-07"))
	for _, date := range []string{"", "2026-08-06", "2027-09-01"} {
		wantErr(t, f.payLeavingErr(gone, date), "invalid_pay_date")
	}
	_, err := f.hrm.CreatePayroll(f.hr, hrm.NewPayroll{Kind: "leaving", EmployeeID: gone, PayDate: "2026-08-21"})
	wantErr(t, err, "forbidden")
	id := f.leavingPay(gone, "2026-08-21")
	wantErr(t, f.payLeavingErr(gone, "2026-08-24"), "leaving_payment_exists")
	bonus := f.component("Thưởng", "")
	_, err = f.hrm.SavePayrollEntries(f.pay, id, hrm.PayrollEntries{Version: f.payrollDoc(id).Version, Items: bonuses(bonus, 1, staff[0])})
	wantErr(t, err, "invalid_payroll_entry")
	f.enter(id, bonuses(bonus, 1_000_000, gone)...)
	if l := f.line(id, gone); l.Gross < 6_000_000 {
		t.Errorf("with a bonus %+v", l)
	}
	// Hired again within the month, their insurance is of both profiles.
	again := f.hired("G2", "2026-08-20", f.a, &gone)
	f.contract(again, sample{salary: 20_000_000}, "2026-08-20", "2026-12-31")
	if !f.payrollDoc(id).SourcesChanged {
		t.Error("hired again changes nothing")
	}
	f.recompute(id, "leaving_payment_rehired")
}

// The whole payment is one person's pay: who may not see pay sees whose it is, and nothing of it.
func TestLeavingPaymentHidden(t *testing.T) {
	f, _, gone := left(t)
	f.ownTimesheet(gone, "2026-08", workdays("2026-08-03", "2026-08-07"))
	id := f.leavingPay(gone, "2026-08-21")
	v, err := f.hrm.Payroll(f.ctxFor("totals", "payroll_viewer@*"), id)
	f.check(err)
	if v.Employee == nil || v.Employee.Code != "G" || len(v.Totals) != 0 || len(v.Columns) != 0 || len(v.OpenItems) != 0 || v.Lines != nil {
		raw, _ := json.Marshal(v)
		t.Errorf("sees %s", raw)
	}
	d, err := f.rec.Get(f.admin, payrollRef(id))
	f.check(err)
	if d.Amount != nil || d.Fields["kind"] != "leaving" || d.Date != "2026-08-31" {
		t.Errorf("document %+v", d)
	}
	parts, err := f.hrm.Payslips(f.pay, id)
	f.check(err)
	if len(parts) != 1 || !strings.Contains(string(parts[0].Data), `"kind":"leaving"`) {
		t.Errorf("payslips %+v", parts)
	}
	l, err := f.hrm.Payrolls(f.pay, hrm.PayrollFilter{Kind: "leaving", Paging: platform.Paging{Page: 1, PageSize: 50}})
	f.check(err)
	if len(l.Items) != 1 || l.Items[0].Employee == nil || l.Items[0].Employee.Code != "G" {
		t.Errorf("lists %+v", l.Items)
	}
	// A last day still to come is for who may read terminations.
	f.exec(`UPDATE hrm.employees SET termination_date = $2 WHERE id = $1`, gone, f.day(5))
	if v, err = f.hrm.Payroll(f.ctxFor("totals2", "payroll_viewer@*"), id); err != nil || v.Employee != nil {
		t.Errorf("tells who is about to leave: %+v (%v)", v.Employee, err)
	}
}

// The month's payroll and the leaving payment closed at once pay them once.
func TestLeavingPaymentAndMonthAtOnce(t *testing.T) {
	f, staff, gone := left(t)
	days := attended("2026-08", staff...)
	days[gone] = workdays("2026-08-03", "2026-08-07")
	f.timesheet(f.a, "2026-08", days)
	early, august := f.leavingPay(gone, "2026-08-21"), f.paidOn("2026-08", "2026-08-31")
	v := f.payrollDoc(august).Version
	wantErr(t, f.closing(early, func() error { return errOf(f.rec.Transition(f.pay, payrollRef(august), v, record.Posted)) }), "payroll_sources_changed")
	f.check(f.cancelPayroll(early))
	third := f.leavingPay(gone, "2026-08-21")
	f.recompute(august, "completed")
	v = f.payrollDoc(third).Version
	wantErr(t, f.closing(august, func() error { return errOf(f.rec.Transition(f.pay, payrollRef(third), v, record.Posted)) }), "payroll_already_posted")
}

// The last to leave leaves a month with nobody on it, which still closes and books their pay.
func TestLeavingPaymentOfTheLast(t *testing.T) {
	f := newReportFixture(t)
	only := f.hire("G", f.a, "2026-01-05", 22_000_000)
	f.exec(`UPDATE hrm.employees SET termination_date = '2026-01-31' WHERE id <> $1`, only)
	f.terminate(only, "2026-08-07", "employee_resignation", 0)
	f.timesheet(f.a, "2026-08", map[int64][]string{only: workdays("2026-08-03", "2026-08-07")})
	id := f.leavingPay(only, "2026-08-21")
	f.check(f.send(id))
	august := f.paidOn("2026-08", "2026-08-31")
	if n := len(f.payrollDoc(august).Lines); n != 0 {
		t.Errorf("%d lines", n)
	}
	f.check(f.send(august))
	if got := f.ledgered(august); !strings.Contains(got, "salary_payable") {
		t.Errorf("books %q", got)
	}
}

// The termination says by when they are to be paid and by what, and the list who still waits.
func TestLeavingPayBy(t *testing.T) {
	f, staff, gone := left(t)
	f.check(f.hrm.SaveHoliday(f.pay, f.c, hrm.Holiday{Date: "2026-08-20", Name: "Nghỉ bù"}))
	var term int64
	f.check(f.system.QueryRow(f.admin, `SELECT id FROM hrm.terminations WHERE employee_id = $1`, gone).Scan(&term))
	pay := func(ctx context.Context) *hrm.LeavingPay {
		x, err := f.hrm.Termination(ctx, term)
		f.check(err)
		return x.Payment
	}
	// 14 working days after the 7th, less a holiday.
	if p := pay(f.pay); p.PayBy != "2026-08-28" || p.Extended || p.Payroll != nil || p.Timesheet != nil || !slices.Equal(p.AllowedActions, []string{"timesheet"}) {
		t.Errorf("nothing yet: %+v", p)
	}
	waiting := func() string {
		l, err := f.hrm.Terminations(f.pay, hrm.TerminationFilter{Unpaid: true, Paging: platform.Paging{Page: 1, PageSize: 50}})
		f.check(err)
		var out []string
		for _, x := range l.Items {
			out = append(out, x.EmployeeCode+" "+*x.PayBy)
		}
		return strings.Join(out, ", ")
	}
	if got := waiting(); got != "G 2026-08-28" {
		t.Errorf("waiting %q", got)
	}
	own := f.ownTimesheet(gone, "2026-08", workdays("2026-08-03", "2026-08-07"))
	if p := pay(f.pay); p.Timesheet == nil || p.Timesheet.ID != own || !p.Timesheet.Own || !slices.Equal(p.AllowedActions, []string{"pay"}) {
		t.Errorf("with a timesheet: %+v", p)
	}
	if p := pay(f.hr); p.Payroll != nil || len(p.AllowedActions) != 0 {
		t.Errorf("hr: %+v", p)
	}
	id := f.leavingPay(gone, "2026-08-21")
	if p := pay(f.pay); p.Payroll == nil || p.Payroll.ID != id || p.Payroll.Status != "draft" || *p.Payroll.PayDate != "2026-08-21" || len(p.AllowedActions) != 0 {
		t.Errorf("with a draft: %+v", p)
	}
	if got := waiting(); got != "G 2026-08-28" {
		t.Errorf("a draft pays nobody: %q", got)
	}
	f.check(f.send(id))
	if got := waiting(); got != "" {
		t.Errorf("paid, still waiting %q", got)
	}
	f.check(f.cancelPayroll(id))
	days := attended("2026-08", staff...)
	f.timesheet(f.a, "2026-08", days)
	august := f.paidOn("2026-08", "2026-09-10")
	f.check(f.send(august))
	if p := pay(f.pay); p.Payroll == nil || p.Payroll.ID != august || p.Payroll.Own || waiting() != "" {
		t.Errorf("by the month: %+v", p)
	}
}

// Who is paid approves neither their payment nor the days it goes by.
func TestLeavingPaymentNotByThemself(t *testing.T) {
	f, _, gone := left(t)
	for _, doc := range []string{"hrm.payroll", "hrm.timesheet"} {
		f.check(f.appr.SaveRule(f.admin, doc, record.Post, approval.RuleInput{MaxLevels: 1, FallbackProduct: "hrm", FallbackRole: "payroll",
			Flow: approval.Flow{{Step: &approval.StepDef{Approver: approval.Approver{Kind: "role", Product: "hrm", Role: "payroll"}}}}}))
	}
	self := f.ctxFor("g", "payroll@*", "hr@*")
	f.exec(`UPDATE hrm.employees SET user_id = (SELECT id FROM iam.users WHERE login = 'g') WHERE id = $1`, gone)
	boss := f.ctxFor("boss", "payroll@*", "hr@*")
	approve := func(ref record.Ref) {
		t.Helper()
		d, err := f.rec.Get(f.admin, ref)
		f.check(err)
		if d.Status != "pending_approval" || d.ApprovalTicket == nil {
			t.Fatalf("%s is %s", ref.Type, d.Status)
		}
		if err := f.appr.Approve(self, *d.ApprovalTicket, 1); err == nil {
			t.Errorf("approved their own %s", ref.Type)
		}
		f.check(f.appr.Approve(boss, *d.ApprovalTicket, 1))
	}
	approve(record.Ref{Type: "hrm.timesheet", ID: f.ownTimesheet(gone, "2026-08", workdays("2026-08-03", "2026-08-07"))})
	id := f.leavingPay(gone, "2026-08-21")
	f.check(f.send(id))
	approve(payrollRef(id))
}

// A payroll shows who sees totals only what it was computed as, whatever was paid beside it since: the
// difference would be one person's pay.
func TestLeavingPaymentNotByDifference(t *testing.T) {
	f, staff, gone := left(t)
	viewer := f.ctxFor("totals", "payroll_viewer@*")
	seen := func(id int64) string {
		v, err := f.hrm.Payroll(viewer, id)
		f.check(err)
		raw, err := json.Marshal(v.Totals)
		f.check(err)
		return string(raw)
	}
	days := attended("2026-08", staff...)
	days[gone] = workdays("2026-08-03", "2026-08-07")
	f.timesheet(f.a, "2026-08", days)
	stale, dropped := f.paidOn("2026-08", "2026-08-31"), f.paidOn("2026-08", "2026-08-31")
	was := seen(stale)
	f.check(f.send(dropped))
	f.check(f.cancelPayroll(dropped))
	id := f.leavingPay(gone, "2026-08-21")
	f.check(f.send(id))
	if seen(stale) != was || seen(dropped) != was {
		t.Errorf("computed before, it moved from\n%s\nto\n%s\nand\n%s", was, seen(stale), seen(dropped))
	}
	p, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{LegalEntityID: f.c, Month: "2026-08", PayDate: "2026-08-31"})
	f.check(err)
	if got := seen(p.ID); got != "[]" {
		t.Errorf("not computed, it shows %s", got)
	}
	f.wantJob(p.JobID, "completed")
	after := seen(p.ID)
	f.check(f.cancelPayroll(id))
	if got := seen(p.ID); got != after {
		t.Errorf("with the payment cancelled it moved from\n%s\nto\n%s", after, got)
	}
}

// Sent again, the same form returns the payment it made.
func TestLeavingPaymentRetried(t *testing.T) {
	f, _, gone := left(t)
	f.ownTimesheet(gone, "2026-08", workdays("2026-08-03", "2026-08-07"))
	in := hrm.NewPayroll{RequestID: "0b8e7f7e-5d0c-4f0e-9c55-0d5a6d1b1c11", Kind: "leaving", EmployeeID: gone, PayDate: "2026-08-21"}
	a, err := f.hrm.CreatePayroll(f.pay, in)
	f.check(err)
	b, err := f.hrm.CreatePayroll(f.pay, in)
	f.check(err)
	if a.ID != b.ID {
		t.Errorf("made %d and %d", a.ID, b.ID)
	}
}

// After a move within the month, days on the first unit's open timesheet are waited for.
func TestLeavingPaymentAfterMove(t *testing.T) {
	f, _ := staffed(t)
	x := f.hire("X", f.a, "2026-01-05", 22_000_000)
	first := must(t)(f.hrm.CreateTimesheet(f.hr, hrm.NewTimesheet{OrgUnitID: f.a, Month: "2026-08"}))
	lines := []hrm.TimesheetLine{}
	for _, d := range []string{"2026-08-03", "2026-08-04", "2026-08-05"} {
		lines = append(lines, hrm.TimesheetLine{EmployeeID: x, Date: d, Days: "1"})
	}
	f.check(f.hrm.SaveTimesheet(f.hr, first, hrm.TimesheetUpdate{Version: 1, Month: "2026-08", Lines: lines}))
	f.exec(`INSERT INTO hrm.work_history (employee_id, from_date, org_unit_id) VALUES ($1, '2026-08-06', $2)`, x, f.b)
	f.exec(`UPDATE hrm.employees SET org_unit_id = $2 WHERE id = $1`, x, f.b)
	f.terminate(x, "2026-08-07", "employee_resignation", 0)
	f.timesheet(f.b, "2026-08", map[int64][]string{x: {"2026-08-06", "2026-08-07"}})
	wantErr(t, f.payLeavingErr(x, "2026-08-21"), "payroll_timesheets_missing")
	f.ownTimesheet(x, "2026-08", nil) // copies the days of both
	id := f.leavingPay(x, "2026-08-21")
	if l := f.line(id, x); l.PaidDays != "5" {
		t.Errorf("paid %s days", l.PaidDays)
	}
}

// settledTax is the bundle with what the law leaves open of income tax taken as it is computed.
func settledTax(t *testing.T) pay.Bundle {
	t.Helper()
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	b.Elements = slices.Clone(b.Elements)
	for i := range b.Elements {
		if b.Elements[i].ID != vn.IncomeTax {
			continue
		}
		b.Elements[i].Who = slices.Clone(b.Elements[i].Who)
		for j := range b.Elements[i].Who {
			b.Elements[i].Who[j].Unsettled = nil
		}
	}
	return b
}

// Insured in their last month, by rules that leave the tax of it settled, and by a legal entity whose
// rate turns on how many it insures: the month lists and counts them as it would have.
func TestLeavingPaymentInsured(t *testing.T) {
	type outcome struct{ d02, next, people string }
	outcomes := map[bool]outcome{}
	for _, early := range []bool{false, true} {
		f := newFactFixture(t)
		f.hrm.Ship(settledTax(t))
		f.check(f.answer("existing", str("2020-05-06"), f.c))
		stays, gone := f.people[f.a], f.hire("G", f.a, "2026-12-01", 20_000_000)
		f.exec(`UPDATE hrm.employees SET termination_date = '2026-12-01' WHERE id NOT IN ($1, $2, $3)`, stays, gone, f.people[f.d2])
		f.contract(gone, sample{salary: 20_000_000}, "2027-01-01", "2027-12-31")
		f.timesheet(f.a, "2027-02", attended("2027-02", stays, gone))
		f.check(f.send(f.paidOn("2027-02", "2027-02-28")))
		f.terminate(gone, "2027-03-24", "employee_resignation", 3)
		days := map[int64][]string{stays: full("2027-03"), gone: workdays("2027-03-01", "2027-03-24")}
		if early {
			f.ownTimesheet(gone, "2027-03", days[gone])
			id := f.leavingPay(gone, "2027-04-05")
			if l := f.line(id, gone); l.SocialInsurance == 0 {
				t.Errorf("not insured: %+v", l)
			}
			f.check(f.send(id))
			delete(days, gone)
		}
		f.timesheet(f.a, "2027-03", days)
		march := f.paidOn("2027-03", "2027-04-05")
		var count []byte
		f.check(f.system.QueryRow(f.admin, `SELECT headcount FROM hrm.payrolls WHERE id = $1`, march).Scan(&count))
		plain, err := platform.Decrypt(f.admin, "hrm.payrolls.headcount", count)
		f.check(err)
		f.check(f.send(march))
		f.timesheet(f.a, "2027-04", attended("2027-04", stays))
		f.check(f.send(f.paidOn("2027-04", "2027-04-30")))
		outcomes[early] = outcome{f.d02("2027-03"), f.d02("2027-04"), string(plain)}
	}
	if a, b := outcomes[false], outcomes[true]; a != b || !strings.Contains(a.next, "G") || !strings.Contains(a.people, "2") {
		t.Errorf("by the monthly payroll\n%+v\nas they left\n%+v", a, b)
	}
}
