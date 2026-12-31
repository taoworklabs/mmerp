package hrm_test

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// Someone who left comes back, or goes to another legal entity, on a new profile that follows the
// old one: it brings their papers and dependants, and the two never overlap.
func TestRehire(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	hr := f.ctxFor("both", "hr@*", "sensitive_viewer@*")
	in := employee("R1", f.a)
	in.HireDate = "2026-01-05"
	in.Sensitive = &hrm.SensitiveValues{NationalID: str("079123456789"), TaxCode: str("8001234567")}
	old := must(t)(f.hrm.CreateEmployee(hr, in))
	must(t)(f.hrm.SaveDependent(hr, old, 0, hrm.DependentInput{FullName: "Con", Relationship: "child", DeductionFrom: str("2026-01")}))

	again := func(unit int64, hire string) hrm.NewEmployee {
		n := employee("R2", unit)
		n.HireDate, n.PreviousID = hire, &old
		n.Sensitive = &hrm.SensitiveValues{TaxCode: str("8007654321")}
		return n
	}
	_, err := f.hrm.CreateEmployee(hr, again(f.b, "2026-07-01"))
	wantErr(t, err, "rehire_not_left")

	leave := must(t)(f.hrm.CreateTermination(f.hr, hrm.NewTermination{EmployeeID: old, TerminationFields: quit("2026-06-30", "mutual_agreement")}))
	f.check(f.postTermination(leave))
	e, err := f.hrm.Employee(hr, old)
	f.check(err)
	if !slices.Contains(e.AllowedActions, "rehire") || e.Next != nil {
		t.Fatalf("left: %v %v", e.AllowedActions, e.Next)
	}
	// Taking the papers along needs the right to see them at both units.
	for name, roles := range map[string][]string{"plain": {"hr@*"}, "sens_a": {"hr@*", "sensitive_viewer@A"}, "sens_b": {"hr@*", "sensitive_viewer@B"}} {
		_, err = f.hrm.CreateEmployee(f.ctxFor(name, roles...), again(f.b, "2026-07-01"))
		wantErr(t, err, "forbidden")
	}
	_, err = f.hrm.CreateEmployee(hr, again(f.b, "2026-06-30"))
	wantErr(t, err, "rehire_before_left")

	id := must(t)(f.hrm.CreateEmployee(hr, again(f.b, "2026-07-01")))
	n, err := f.hrm.Employee(hr, id)
	f.check(err)
	if n.Previous == nil || n.Previous.ID != old || n.Previous.Code != "R1" || !n.Sensitive.NationalID {
		t.Fatalf("new profile %+v", n)
	}
	for field, want := range map[string]string{"national_id": "079123456789", "tax_code": "8007654321"} {
		if v, err := f.hrm.RevealSensitive(hr, id, field); err != nil || v == nil || *v != want {
			t.Fatalf("%s: %v %v", field, v, err)
		}
	}
	if ds, err := f.hrm.Dependents(hr, id); err != nil || len(ds) != 1 || ds[0].FullName != "Con" {
		t.Fatalf("dependants %+v %v", ds, err)
	}
	e, err = f.hrm.Employee(hr, old)
	f.check(err)
	if slices.Contains(e.AllowedActions, "rehire") || e.Next == nil || e.Next.ID != id {
		t.Fatalf("followed: %v %v", e.AllowedActions, e.Next)
	}
	// Who may not view the other profile does not learn of it.
	if e, err = f.hrm.Employee(f.ctxFor("only_a", "hr@A"), old); err != nil || e.Next != nil {
		t.Fatalf("outside the scope: %v %v", e.Next, err)
	}

	twice := again(f.a, "2026-08-01")
	twice.Code = "R3"
	_, err = f.hrm.CreateEmployee(hr, twice)
	wantErr(t, err, "employee_rehired")
	// Neither end of the gap may close over the other.
	n.HireDate = "2026-06-30"
	wantErr(t, f.hrm.UpdateEmployee(hr, id, hrm.EmployeeInput{EmployeeFields: n.EmployeeFields}, n.Version), "rehire_before_left")
	hidden := f.hrm.UpdateEmployee(f.ctxFor("only_b", "hr@B"), id, hrm.EmployeeInput{EmployeeFields: n.EmployeeFields}, n.Version)
	wantErr(t, hidden, "rehire_overlaps")
	if p := hidden.(*platform.Error).Params; len(p) != 0 {
		t.Fatalf("tells the other profile's date: %v", p)
	}
	wantErr(t, f.cancelTermination(leave), "termination_rehired")
}

// The account and the time clock code follow the person to the new profile on its hire date, once;
// punches from before it stay with the old one.
func TestRehireTakesAccountAndCode(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	hr := f.ctxFor("both", "hr@*", "sensitive_viewer@*")
	f.check(f.hrm.SetEmployeeAttendance(f.hr, f.emp, hrm.EmployeeAttendance{AttendanceCode: str("0012"), Version: f.version(f.emp)}))
	f.check(f.postTermination(must(t)(f.hrm.CreateTermination(f.hr, hrm.NewTermination{EmployeeID: f.emp, TerminationFields: quit("2026-06-30", "mutual_agreement")}))))
	again := employee("E2", f.b)
	again.HireDate, again.PreviousID = "2099-03-10", &f.emp
	id := must(t)(f.hrm.CreateEmployee(hr, again))
	holder := func(want int64) {
		t.Helper()
		p, err := f.hrm.MyProfile(f.e, 0)
		f.check(err)
		var code int64
		f.check(f.system.QueryRow(f.admin, `SELECT id FROM hrm.employees WHERE attendance_code = '0012'`).Scan(&code))
		if p.EmployeeID != want || code != want {
			t.Fatalf("account on %d, code on %d, want %d", p.EmployeeID, code, want)
		}
	}
	f.check(f.hrm.PlaceEmployees(f.admin, "2099-03-09"))
	holder(f.emp)

	// What is put on the old profile now moves on to the new one, so it needs rights there too;
	// taking the account off does not.
	onlyA := f.ctxFor("only_a", "hr@A")
	link := func(login *string) error {
		e, err := f.hrm.Employee(onlyA, f.emp)
		f.check(err)
		e.UserLogin = login
		return f.hrm.UpdateEmployee(onlyA, f.emp, hrm.EmployeeInput{EmployeeFields: e.EmployeeFields}, e.Version)
	}
	wantErr(t, link(str("only_a")), "identity_rehired")
	wantErr(t, f.hrm.SetEmployeeAttendance(onlyA, f.emp, hrm.EmployeeAttendance{AttendanceCode: str("0099"), Version: f.version(f.emp)}), "identity_rehired")
	f.check(link(str("e")))
	f.check(link(nil))
	wantErr(t, link(str("e")), "identity_rehired")
	e, err := f.hrm.Employee(hr, f.emp)
	f.check(err)
	e.UserLogin = str("e")
	f.check(f.hrm.UpdateEmployee(hr, f.emp, hrm.EmployeeInput{EmployeeFields: e.EmployeeFields}, e.Version))
	old, version := f.version(f.emp), f.version(id)
	f.check(f.hrm.PlaceEmployees(f.admin, "2099-03-10"))
	f.check(f.hrm.PlaceEmployees(f.admin, "2099-03-11"))
	holder(id)
	if f.version(f.emp) != old+1 || f.version(id) != version+1 {
		t.Fatalf("versions %d after %d, %d after %d", f.version(f.emp), old, f.version(id), version)
	}

	f.importPunches("completed", []any{"0012", "2026-06-30 17:00"}, []any{"0012", "2099-03-09 23:59"}, []any{"0012", "2099-03-10 00:00"})
	var before, after int
	f.check(f.system.QueryRow(f.admin, `SELECT count(*) FILTER (WHERE employee_id = $1), count(*) FILTER (WHERE employee_id = $2) FROM hrm.punches`, f.emp, id).Scan(&before, &after))
	if before != 2 || after != 1 {
		t.Fatalf("punches: %d on the old profile, %d on the new", before, after)
	}
}

// E leaves C on 15 April and starts at C2 on the 16th. April's deductions are C's; E reads both
// payslips from the new profile, and one legal entity finalises the year.
func TestRehirePay(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	c2 := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{Kind: "company", Name: "C2"}))
	d2 := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{ParentID: &c2, Kind: "department", Name: "D2"}))
	if _, err := f.system.Exec(f.admin, `INSERT INTO hrm.payroll_locks (legal_entity_id) VALUES ($1)`, c2); err != nil {
		t.Fatal(err)
	}
	f.contract(f.emp, sample{salary: 40_000_000}, "2026-01-01", "2026-12-31")
	must(t)(f.hrm.SaveDependent(f.pay, f.emp, 0, hrm.DependentInput{FullName: "Con E", Relationship: "child", DeductionFrom: str("2026-01")}))
	f.terminate(f.emp, "2026-04-15", "mutual_agreement", 0)
	again := employee("E2", d2)
	again.HireDate, again.PreviousID = "2026-04-16", &f.emp
	id := must(t)(f.hrm.CreateEmployee(f.pay, again))
	f.contract(id, sample{salary: 40_000_000}, "2026-04-16", "2026-12-31")
	x := f.hire("X", d2, "2026-01-05", 9_000_000)

	april := f.close(f.c, "2026-04", map[int64]map[int64][]string{f.a: {f.emp: april1to15}})
	var there int64
	for m := 1; m <= 12; m++ {
		month := "2026-" + pad2(m)
		days := map[int64][]string{x: worked(month)}
		if m == 4 {
			days[id] = workdays("2026-04-16", "2026-04-30")
		} else if m > 4 {
			days[id] = worked(month)
		}
		p := f.close(c2, month, map[int64]map[int64][]string{d2: days})
		if m < 4 {
			continue
		}
		l := f.line(p, id)
		if deducted := l.PersonalDeduction > 0 && l.DependentDeduction > 0; deducted != (m > 4) || slices.Contains(l.Warnings, "deducted_at_previous") == deducted {
			t.Fatalf("%s at C2: %+v", month, l)
		}
		if m == 4 {
			there = p
		}
	}
	if l := f.line(april, f.emp); l.PersonalDeduction == 0 || l.DependentDeduction == 0 || len(l.Warnings) != 0 {
		t.Fatalf("April at C: %+v", l)
	}

	list, err := f.hrm.MyPayslips(f.e)
	f.check(err)
	if len(list) != 10 {
		t.Fatalf("payslips %+v", list)
	}
	for payroll, emp := range map[int64]int64{april: f.emp, there: id} {
		if p, err := f.hrm.MyPayslip(f.e, payroll, 0); err != nil || p.EmployeeID != emp {
			t.Fatalf("payslip of %d: %+v %v", payroll, p, err)
		}
		if b := f.printPayslip(f.e, payroll, emp, "completed"); !bytes.HasPrefix(b, []byte("%PDF")) {
			t.Fatal("no PDF")
		}
	}
	f.printPayslip(f.e, there, x, "not_found")
	if _, err := f.hrm.MyPayslip(f.e, there, x); !errors.Is(err, platform.ErrNotFound) {
		t.Fatalf("another's payslip: %v", err)
	}

	rows, _ := f.exportReport(f.rep, "hrm.report.pit_05_3bk", `{"legal_entity_id":`+itoa(c2)+`,"year":2026}`)
	wantCells(t, rowOf(t, rows, bk(9), "Con E"), map[int]string{bk(15): "05/2026", bk(16): "12/2026"})

	// Two employers paid them, so neither may finalise the year.
	wantErr(t, f.hrm.SavePITAuthorisations(f.rep, f.c, 2026, authorise(f.emp)), "pit_authorisation_unsupported")
	wantErr(t, f.hrm.SavePITAuthorisations(f.rep, c2, 2026, authorise(id)), "pit_authorisation_unsupported")
	f.exec(`INSERT INTO hrm.pit_authorisations (employee_id, year, legal_entity_id, finalised_on, other_income) VALUES ($1, 2026, $2, '2027-03-20', 'none')`, f.emp, f.c)
	wantErr(t, f.hrm.SavePITAuthorisations(f.rep, c2, 2026, authorise(id)), "pit_authorised_elsewhere")
	a, err := f.hrm.PITAuthorisations(f.rep, c2, 2026, str("2027-03-20"))
	f.check(err)
	for _, p := range a.People {
		if p.Elsewhere != (p.EmployeeID == id) || p.Authorised || slices.Contains(p.Reasons, "other_legal_entity") != (p.EmployeeID == id) {
			t.Fatalf("C2 lists %+v", p)
		}
	}
	// One recorded before the other legal entity paid them is not finalised on part of the year.
	f.exec(`UPDATE hrm.pit_authorisations SET employee_id = $1, legal_entity_id = $2`, id, c2)
	for _, kind := range []string{"hrm.report.pit_05_1bk", "hrm.report.pit_05qtt", "hrm.report.pit_05_3bk"} {
		f.reportJob(f.rep, kind, f.yearParams(c2), "pit_authorisation_unsupported")
	}

	// Linking another account to the new profile does not open the old one's payslips.
	other := f.ctxFor("other")
	e, err := f.hrm.Employee(f.pay, id)
	f.check(err)
	e.UserLogin = str("other")
	f.check(f.hrm.UpdateEmployee(f.pay, id, hrm.EmployeeInput{EmployeeFields: e.EmployeeFields}, e.Version))
	if list, err := f.hrm.MyPayslips(other); err != nil || len(list) != 9 {
		t.Fatalf("another account: %d payslips, %v", len(list), err)
	}
	if _, err := f.hrm.MyPayslip(other, april, f.emp); !errors.Is(err, platform.ErrNotFound) {
		t.Fatalf("another account on the old profile: %v", err)
	}
	f.printPayslip(other, april, f.emp, "not_found")
}

// Back at the same legal entity in the month they left, a person has two payslips on one payroll.
func TestRehireSamePayroll(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 40_000_000}, "2026-01-01", "2026-12-31")
	f.terminate(f.emp, "2026-04-15", "mutual_agreement", 0)
	again := employee("E2", f.b)
	again.HireDate, again.PreviousID = "2026-04-20", &f.emp
	id := must(t)(f.hrm.CreateEmployee(f.pay, again))
	f.contract(id, sample{salary: 40_000_000}, "2026-04-20", "2026-12-31")
	p := f.close(f.c, "2026-04", map[int64]map[int64][]string{f.a: {f.emp: april1to15}, f.b: {id: workdays("2026-04-20", "2026-04-29", "2026-04-27")}})
	if a, b := f.line(p, f.emp), f.line(p, id); a.PersonalDeduction == 0 || b.PersonalDeduction != 0 {
		t.Fatalf("deductions %d and %d", a.PersonalDeduction, b.PersonalDeduction)
	}
	if list, err := f.hrm.MyPayslips(f.e); err != nil || len(list) != 2 || list[0].EmployeeID != id || list[1].EmployeeID != f.emp {
		t.Fatalf("payslips %+v %v", list, err)
	}
	for ask, want := range map[int64]int64{0: id, id: id, f.emp: f.emp} {
		if s, err := f.hrm.MyPayslip(f.e, p, ask); err != nil || s.EmployeeID != want {
			t.Fatalf("asked %d: %+v %v", ask, s, err)
		}
	}
	for _, emp := range []int64{f.emp, id} {
		f.printPayslip(f.e, p, emp, "completed")
	}
}
