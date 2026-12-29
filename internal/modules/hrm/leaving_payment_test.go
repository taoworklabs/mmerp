package hrm_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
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
	wantErr(t, f.payLeavingErr(gone, "2026-08-21"), "leaving_payment_exists")

	// A bonus of the month's payroll for them would be lost with them.
	f.timesheet(f.a, "2026-08", attended("2026-08", staff...))
	august := f.paidOn("2026-08", "2026-08-31")
	bonus := f.component("Thưởng", "")
	job, err := f.hrm.SavePayrollEntries(f.pay, august, hrm.PayrollEntries{Version: f.payrollDoc(august).Version, Items: bonuses(bonus, 1_000_000, gone)})
	f.check(err)
	f.wantJob(job, "payroll_employee_settled")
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
	if v.Employee == nil || v.Employee.Code != "G" || len(v.Totals) != 0 || len(v.Columns) != 0 || v.Lines != nil {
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
