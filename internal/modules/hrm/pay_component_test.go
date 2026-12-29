package hrm_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// component adds a pay component; one with a ground is exempt.
func (f *payrollFixture) component(name, ground string) int64 {
	f.t.Helper()
	in := hrm.PayComponentInput{Name: name, Taxable: ground == "", Active: true}
	if ground != "" {
		in.Basis = &ground
	}
	return must(f.t)(f.hrm.SavePayComponent(f.pay, 0, in))
}

// enter replaces what is entered on a payroll and computes it.
func (f *payrollFixture) enter(payroll int64, items ...hrm.PayrollEntryInput) {
	f.t.Helper()
	job, err := f.hrm.SavePayrollEntries(f.pay, payroll, hrm.PayrollEntries{Version: f.payrollDoc(payroll).Version, Items: items})
	f.check(err)
	f.wantJob(job, "completed")
}

func TestPayComponents(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	gift := "Quà hiện vật"
	_, err := f.hrm.SavePayComponent(f.hr, 0, hrm.PayComponentInput{Name: "Thưởng", Taxable: true, Active: true})
	wantErr(t, err, "forbidden")
	for _, ground := range []*string{nil, new("  ")} {
		_, err = f.hrm.SavePayComponent(f.pay, 0, hrm.PayComponentInput{Name: gift, Basis: ground, Active: true})
		wantErr(t, err, "invalid_request")
	}
	_, err = f.hrm.SavePayComponent(f.pay, 0, hrm.PayComponentInput{Name: "  ", Taxable: true, Active: true})
	wantErr(t, err, "invalid_request")
	bonus := f.component("Thưởng Tết", "")
	_, err = f.hrm.SavePayComponent(f.pay, 0, hrm.PayComponentInput{Name: " thưởng tết ", Taxable: true, Active: true})
	wantErr(t, err, "pay_component_taken")
	_, err = f.hrm.SavePayComponent(f.pay, 999, hrm.PayComponentInput{Name: "Không có", Taxable: true, Active: true})
	wantErr(t, err, "not_found")

	save := func(name string, taxable, active bool) error {
		_, err := f.hrm.SavePayComponent(f.pay, bonus, hrm.PayComponentInput{Name: name, Taxable: taxable, Basis: new("Điều 4"), Active: active})
		return err
	}
	// Until a payroll has it, anything about it may change.
	f.check(save("Thưởng Tết", false, true))
	f.check(save("Thưởng Tết", true, true))
	id := f.payroll("2026-04")
	f.enter(id, hrm.PayrollEntryInput{EmployeeID: f.emp, ComponentID: bonus, Amount: 1_000_000})
	wantErr(t, save("Thưởng Tết", false, true), "pay_component_used")
	f.check(save("Thưởng cuối năm", true, false))
	list, err := f.hrm.PayComponents(f.pay)
	f.check(err)
	if len(list) != 1 || list[0].Name != "Thưởng cuối năm" || !list[0].Taxable || list[0].Basis != nil || list[0].Active || !list[0].Used {
		t.Errorf("components %+v", list)
	}
	// Named otherwise since, a computed payroll keeps the name and needs no computing again: it may
	// be waiting for approval, in another company.
	if p := f.payrollDoc(id); p.SourcesChanged || p.Entries[0].ComponentName != "Thưởng Tết" {
		t.Errorf("changed %v, entries %+v", p.SourcesChanged, p.Entries)
	}
	// Retired, it stays where it is and goes on no other payroll.
	f.enter(id, hrm.PayrollEntryInput{EmployeeID: f.emp, ComponentID: bonus, Amount: 2_000_000})
	f.enter(id)
	_, err = f.hrm.SavePayrollEntries(f.pay, id, hrm.PayrollEntries{Version: f.payrollDoc(id).Version, Items: []hrm.PayrollEntryInput{{EmployeeID: f.emp, ComponentID: bonus, Amount: 1}}})
	wantErr(t, err, "pay_component_inactive")
	f.check(save("Thưởng cuối năm", false, true)) // on no payroll any more
}

func TestPayrollEntryRules(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	bonus := f.component("Thưởng", "")
	id := f.payroll("2026-04")
	other := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{Kind: "company", Name: "C2"}))
	stranger := must(t)(f.hrm.CreateEmployee(f.pay, employee("X", other)))
	one := hrm.PayrollEntryInput{EmployeeID: f.emp, ComponentID: bonus, Amount: 1}
	with := func(change func(*hrm.PayrollEntryInput)) hrm.PayrollEntryInput { x := one; change(&x); return x }
	for want, items := range map[string][][]hrm.PayrollEntryInput{
		"invalid_payroll_entry": {
			{with(func(x *hrm.PayrollEntryInput) { x.Amount = 0 })}, {with(func(x *hrm.PayrollEntryInput) { x.Amount = -5 })},
			{with(func(x *hrm.PayrollEntryInput) { x.ComponentID = 999 })}, {with(func(x *hrm.PayrollEntryInput) { x.EmployeeID = 999 })},
			{with(func(x *hrm.PayrollEntryInput) { x.EmployeeID = stranger })},
		},
		"payroll_entry_twice": {{one, one}},
	} {
		for _, in := range items {
			_, err := f.hrm.SavePayrollEntries(f.pay, id, hrm.PayrollEntries{Version: f.payrollDoc(id).Version, Items: in})
			wantErr(t, err, want)
		}
	}
	_, err := f.hrm.SavePayrollEntries(f.pay, id, hrm.PayrollEntries{Version: 1, Items: []hrm.PayrollEntryInput{one}})
	wantErr(t, err, "version_conflict")
	// Who edits payrolls but may not see pay enters none.
	if _, err := f.hrm.SavePayrollEntries(f.hr, id, hrm.PayrollEntries{Version: f.payrollDoc(id).Version, Items: []hrm.PayrollEntryInput{one}}); err == nil {
		t.Error("hr entered pay")
	}

	job, err := f.hrm.SavePayrollEntries(f.pay, id, hrm.PayrollEntries{Version: f.payrollDoc(id).Version, Items: []hrm.PayrollEntryInput{one}})
	f.check(err)
	if f.payrollDoc(id).ComputedAt != nil {
		t.Error("still counts as computed")
	}
	wantErr(t, f.send(id), "payroll_not_computed")
	f.wantJob(job, "completed")
	if n := f.auditCount("hrm.payroll_entries_changed"); n != 1 {
		t.Errorf("audited %d", n)
	}
	var stored string
	f.check(f.system.QueryRow(f.admin, `SELECT string_agg(row_to_json(e)::text, '') FROM hrm.payroll_entries e`).Scan(&stored))
	if strings.Contains(stored, "amount") {
		t.Errorf("in clear: %s", stored)
	}
	f.check(f.send(id))
	_, err = f.hrm.SavePayrollEntries(f.pay, id, hrm.PayrollEntries{Version: f.payrollDoc(id).Version, Items: []hrm.PayrollEntryInput{}})
	if err == nil {
		t.Error("a closed payroll was changed")
	}
}

// A bonus paid with the salary is taxed with it and insured not at all; an exempt one adds to what
// is paid only. Someone who left is paid one too, and taxed as one with no contract any more.
func TestPayrollEntriesPaid(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2027-12-31")
	gone := f.hire("G", f.a, "2026-01-05", 20_000_000)
	f.terminate(gone, "2026-08-14", "mutual_agreement", 0)
	// Paid with August, whatever the balance still says.
	f.check(f.hrm.AdjustLeaveBalance(f.pay, gone, 2026, hrm.BalanceAdjustment{Delta: "5", Reason: "đầu năm"}))
	f.timesheet(f.a, "2026-09", map[int64][]string{f.emp: full("2026-09")})
	id := f.payroll("2026-09")
	plain := f.payrollDoc(id)
	if len(plain.Lines) != 1 || len(plain.Entries) != 0 || plain.Entries == nil {
		t.Fatalf("plain %+v", plain)
	}
	bonus, meal := f.component("Thưởng năm", ""), f.component("Trợ cấp khó khăn", "Khoản không chịu thuế")
	f.enter(id, hrm.PayrollEntryInput{EmployeeID: gone, ComponentID: bonus, Amount: 12_000_000}, hrm.PayrollEntryInput{EmployeeID: f.emp, ComponentID: meal, Amount: 3_000_000, Note: "Tai nạn"},
		hrm.PayrollEntryInput{EmployeeID: f.emp, ComponentID: bonus, Amount: 30_000_000})
	p := f.payrollDoc(id)
	if len(p.Lines) != 2 {
		t.Fatalf("%d lines", len(p.Lines))
	}
	was, now, left := plain.Lines[0], line(p, f.emp), line(p, gone)
	of := func(l hrm.PayrollLine, component int64) int64 { return l.Of(vn.EntryCode(component), pay.EarningItem) }
	if of(now, bonus) != 30_000_000 || of(now, meal) != 3_000_000 || now.Gross != 63_000_000 || of(left, bonus) != 12_000_000 {
		t.Errorf("paid %+v and %+v", now.Amounts, left.Amounts)
	}
	for _, x := range was.Items {
		if x.Class == pay.ContributionItem || x.Class == pay.EmployerItem || x.Class == pay.ContributionBaseItem {
			if got := now.Of(x.Code, x.Class); got != x.Amount {
				t.Errorf("%s %s moved from %d to %d", x.Code, x.Class, x.Amount, got)
			}
		}
	}
	// 60.000.000 less 15.500.000 and 3.150.000 of insurance: 5% of 10, 10% of 20, 20% of 11,35 million.
	if tax := now.Of(vn.IncomeTax, pay.TaxItem); tax != 4_770_000 {
		t.Errorf("tax %d", tax)
	}
	if exempt := now.Of(vn.Exempt, pay.TaxBaseItem); exempt != 3_000_000 {
		t.Errorf("exempt %d", exempt)
	}
	if left.Of(vn.IncomeTax, pay.TaxItem) != 1_200_000 || left.Net != 10_800_000 || left.Of(vn.InsuredSalary, pay.ContributionBaseItem) != 0 {
		t.Errorf("left %+v", left.Amounts)
	}
	if len(p.Entries) != 3 || p.Entries[1].Note != "Tai nạn" || p.Entries[1].Taxable || p.Entries[0].EmployeeCode != "G" {
		t.Errorf("entries %+v", p.Entries)
	}

	// Each has a column of its own, before the gross, in the file too.
	header, _ := f.exportReport(f.pay, "hrm.payroll", `{"payroll_id":`+itoa(id)+`}`)
	if at := slices.Index(header[0], "Thưởng năm"); at < 0 || at > slices.Index(header[0], "Tổng thu nhập") || !slices.Contains(header[0], "Trợ cấp khó khăn") {
		t.Errorf("columns %q", header[0])
	}

	// Who sees totals only learns neither what was entered nor what it adds up to.
	v, err := f.hrm.Payroll(f.ctxFor("totals", "payroll_viewer@*"), id)
	f.check(err)
	raw, err := json.Marshal(v)
	f.check(err)
	if v.Entries != nil || strings.Contains(string(raw), "entry.") || strings.Contains(string(raw), "Thưởng") || slices.ContainsFunc(v.Columns, func(c hrm.PayColumn) bool {
		return !slices.Contains([]pay.ItemClass{pay.ContributionItem, pay.TaxItem, pay.EmployerItem}, c.Class)
	}) || strings.Contains(string(raw), `"exempt"`) {
		t.Errorf("viewer sees %s", raw)
	}

	// The payslip names what its own employee got, and only that; notes stay with HR.
	f.check(f.send(id))
	parts, err := f.hrm.Payslips(f.pay, id)
	f.check(err)
	for _, x := range parts {
		slip := string(x.Data)
		if !strings.Contains(slip, "Thưởng năm") || strings.Contains(slip, "Trợ cấp khó khăn") != (x.Key == f.emp) || strings.Contains(slip, "Tai nạn") {
			t.Errorf("payslip of %d: %s", x.Key, slip)
		}
	}
	// Closed, it keeps the name it was paid under.
	_, err = f.hrm.SavePayComponent(f.pay, bonus, hrm.PayComponentInput{Name: "Thưởng khác", Taxable: true, Active: true})
	f.check(err)
	if x := f.payrollDoc(id).Entries[0]; x.ComponentName != "Thưởng năm" {
		t.Errorf("entry named %s", x.ComponentName)
	}
	if c := f.payrollDoc(id).Columns; !slices.ContainsFunc(c, func(c hrm.PayColumn) bool { return c.Name != nil && *c.Name == "Thưởng năm" }) {
		t.Errorf("columns %+v", c)
	}
}

// Paid a bonus after the contract ran out, someone left the insured staff all the same: they are not
// on leave without pay.
func TestD02LTOfBonusAfterContract(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2027-12-31")
	h := f.hired("H", "2026-01-05", f.a, nil)
	f.contract(h, sample{salary: 20_000_000}, "2026-01-05", "2026-08-31")
	f.timesheet(f.a, "2026-08", map[int64][]string{f.emp: full("2026-08"), h: full("2026-08")})
	f.timesheet(f.a, "2026-09", map[int64][]string{f.emp: full("2026-09")})
	f.check(f.send(f.payroll("2026-08")))
	id := f.payroll("2026-09")
	f.enter(id, hrm.PayrollEntryInput{EmployeeID: h, ComponentID: f.component("Thưởng", ""), Amount: 1_000_000})
	f.check(f.send(id))
	rows, _ := f.exportReport(f.rep, "hrm.report.d02lt", `{"legal_entity_id":`+itoa(f.c)+`,"month":"2026-09"}`)
	if got := fmt.Sprint(rows); !strings.Contains(got, "Chuyển đơn vị") || !strings.Contains(got, "31/08/2026") || strings.Contains(got, "Nghỉ không lương") {
		t.Errorf("rows %s", got)
	}
}

func line(p hrm.Payroll, emp int64) hrm.PayrollLine {
	return p.Lines[slices.IndexFunc(p.Lines, func(l hrm.PayrollLine) bool { return l.EmployeeID == emp })]
}

// A component retired or made exempt while someone enters it is one or the other, never both.
func TestPayComponentChangedWhileEntered(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	bonus := f.component("Thưởng", "")
	id := f.payroll("2026-04")
	version := f.payrollDoc(id).Version
	done := make(chan error, 1)
	f.check(platform.InTx(f.pay, func(ctx context.Context) error {
		if _, err := f.hrm.SavePayrollEntries(ctx, id, hrm.PayrollEntries{Version: version, Items: []hrm.PayrollEntryInput{{EmployeeID: f.emp, ComponentID: bonus, Amount: 5}}}); err != nil {
			return err
		}
		go func() {
			_, err := f.hrm.SavePayComponent(f.pay, bonus, hrm.PayComponentInput{Name: "Thưởng", Basis: new("Điều 4"), Active: true})
			done <- err
		}()
		select {
		case err := <-done:
			t.Errorf("did not wait: %v", err)
			done <- err
		case <-time.After(300 * time.Millisecond):
		}
		return nil
	}))
	wantErr(t, <-done, "pay_component_used")
}
