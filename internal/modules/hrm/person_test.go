package hrm_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
)

// papers is an employee input with the numbers of someone's papers.
func papers(code string, unit int64, hire, national, tax string) hrm.NewEmployee {
	in := employee(code, unit)
	in.HireDate, in.Sensitive = hire, &hrm.SensitiveValues{NationalID: &national, TaxCode: &tax}
	return in
}

// jobsOf is what a profile tells of the person's other jobs, and what may be done about them.
func (f *payrollFixture) jobsOf(emp int64) string {
	f.t.Helper()
	e, err := f.hrm.Employee(f.pay, emp)
	f.check(err)
	var out []string
	for _, j := range e.Jobs {
		out = append(out, j.Code+" at "+j.LegalEntityName+" "+j.Status)
	}
	for _, a := range []string{"add_job", "join_person", "split_person"} {
		if slices.Contains(e.AllowedActions, a) {
			out = append(out, a)
		}
	}
	return strings.Join(out, ", ")
}

// Someone keeps their job and takes another at a second legal entity: two profiles, one person.
func TestJobBeside(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	c2, d2 := f.second()
	_ = c2
	one := must(t)(f.hrm.CreateEmployee(f.pay, papers("L1", f.a, "2026-01-05", "079123456789", "8001234567")))
	must(t)(f.hrm.SaveDependent(f.pay, one, 0, hrm.DependentInput{FullName: "Con", Relationship: "child", DeductionFrom: str("2026-01")}))
	add := func(code string, unit int64, hire string, beside int64) hrm.NewEmployee {
		in := employee(code, unit)
		in.HireDate, in.BesideID = hire, &beside
		return in
	}
	_, err := f.hrm.CreateEmployee(f.pay, add("L2", f.b, "2026-03-02", one))
	wantErr(t, err, "person_employed") // b is at the same legal entity
	for name, roles := range map[string][]string{"plain": {"hr@*"}, "sens_a": {"hr@*", "sensitive_viewer@A"}} {
		_, err = f.hrm.CreateEmployee(f.ctxFor(name, roles...), add("L2", d2, "2026-03-02", one))
		wantErr(t, err, "forbidden")
	}
	both := add("L2", d2, "2026-03-02", one)
	both.PreviousID = &one
	_, err = f.hrm.CreateEmployee(f.pay, both)
	wantErr(t, err, "invalid_request")

	two := must(t)(f.hrm.CreateEmployee(f.pay, add("L2", d2, "2026-03-02", one)))
	if v, err := f.hrm.RevealSensitive(f.pay, two, "national_id"); err != nil || v == nil || *v != "079123456789" {
		t.Fatalf("national ID %v %v", v, err)
	}
	if d, err := f.hrm.Dependents(f.pay, two); err != nil || len(d) != 1 {
		t.Fatalf("dependants %v %v", d, err)
	}
	wantTaxed(t, "the first", f.jobsOf(one), "L2 at C2 active, add_job, join_person, split_person")
	wantTaxed(t, "the second", f.jobsOf(two), "L1 at C active, add_job, join_person, split_person")

	// Who may not view the other profile is not told of it, or only that there is one.
	for name, want := range map[string]int{"hr@A": 0, "sensitive_viewer@A": 1} {
		ctx := f.ctxFor("at_a_"+name[:2], slices.Compact([]string{"hr@A", name})...)
		if e, err := f.hrm.Employee(ctx, one); err != nil || len(e.Jobs) != 0 || e.HiddenJobs != want {
			t.Errorf("%s reads %+v, %d hidden, %v", name, e.Jobs, e.HiddenJobs, err)
		}
	}

	// The second job ends and is taken up again at the first legal entity: it cannot, the first is there.
	f.terminate(two, "2026-06-30", "mutual_agreement", 0)
	again := employee("L3", f.b)
	again.HireDate, again.PreviousID = "2026-07-01", &two
	_, err = f.hrm.CreateEmployee(f.pay, again)
	wantErr(t, err, "person_employed")
	_, err = f.hrm.CreateEmployee(f.pay, add("L3", d2, "2026-08-03", two))
	wantErr(t, err, "job_left")
	again.OrgUnitID = d2
	three := must(t)(f.hrm.CreateEmployee(f.pay, again))
	wantTaxed(t, "the one who came back", f.jobsOf(three), "L1 at C active, add_job, join_person, split_person")
	// Taken apart, the job goes with the one before it.
	f.check(f.hrm.SplitPerson(f.pay, two))
	wantTaxed(t, "apart", f.jobsOf(three), "add_job, join_person")
	wantTaxed(t, "the first, apart", f.jobsOf(one), "add_job, join_person")
	wantErr(t, f.hrm.SplitPerson(f.pay, one), "person_alone")
}

// Two profiles made before anyone could say they are one person are found by the national ID, and
// neither legal entity pays them before they are joined.
func TestJoinPerson(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	c2, d2 := f.second()
	one := must(t)(f.hrm.CreateEmployee(f.pay, papers("L1", f.a, "2026-01-05", "079 123 456 789", "8001234567")))
	two := must(t)(f.hrm.CreateEmployee(f.pay, papers("L2", d2, "2026-03-02", "079123456789", "8007654321")))
	bare := f.hired("L3", "2026-03-02", d2, nil)
	twin := must(t)(f.hrm.CreateEmployee(f.pay, papers("L4", f.b, "2026-02-02", "079123456789", "8001234567")))
	same, err := f.hrm.SameNationalID(f.pay, one)
	f.check(err)
	if len(same.Employees) != 2 || same.Employees[0].Code != "L2" || same.Employees[1].Code != "L4" || same.Hidden != 0 {
		t.Fatalf("same national ID %+v", same)
	}
	if same, err := f.hrm.SameNationalID(f.ctxFor("at_a", "hr@A", "sensitive_viewer@A"), one); err != nil || len(same.Employees) != 0 || same.Hidden != 2 {
		t.Fatalf("seen from A: %+v %v", same, err)
	}
	_, err = f.hrm.SameNationalID(f.ctxFor("plain", "hr@*"), one)
	wantErr(t, err, "forbidden")

	f.contract(one, sample{salary: 30_000_000}, "2026-01-05", "2026-12-31")
	f.contract(two, sample{salary: 20_000_000}, "2026-03-02", "2026-12-31")
	f.timesheet(f.a, "2026-05", map[int64][]string{one: full("2026-05")})
	f.timesheet(d2, "2026-05", map[int64][]string{two: full("2026-05"), bare: nil})
	a := f.paidBy(f.c, "2026-05", "2026-05-29", "completed")
	if got := f.payrollDoc(a).NotJoined; !slices.Equal(got, []string{"L1"}) {
		t.Errorf("not joined: %v", got)
	}
	wantErr(t, f.send(a), "person_not_joined")
	if seen, err := f.hrm.Payroll(f.ctxFor("totals", "payroll_viewer@*"), a); err != nil || len(seen.NotJoined) != 0 {
		t.Errorf("told to who sees totals: %v %v", seen.NotJoined, err)
	}

	m, err := f.hrm.MatchPerson(f.pay, one, two)
	f.check(err)
	if m.Employee.Code != "L2" || !slices.Equal(m.Same, []string{"national_id"}) || !slices.Equal(m.Differs, []string{"tax_code"}) || m.DeductedTwice {
		t.Fatalf("match %+v", m)
	}
	wantErr(t, f.hrm.JoinPerson(f.pay, one, two), "person_differs")
	wantErr(t, f.hrm.JoinPerson(f.pay, one, bare), "person_unproven")
	wantErr(t, f.hrm.JoinPerson(f.pay, one, twin), "person_employed")
	wantErr(t, f.hrm.JoinPerson(f.ctxFor("half", "hr@*", "sensitive_viewer@A"), one, two), "forbidden")
	e, err := f.hrm.Employee(f.pay, two)
	f.check(err)
	f.check(f.hrm.UpdateEmployee(f.pay, two, hrm.EmployeeInput{EmployeeFields: e.EmployeeFields, Sensitive: &hrm.SensitiveValues{TaxCode: str("8001234567")}}, e.Version))
	f.check(f.hrm.JoinPerson(f.pay, two, one))
	wantErr(t, f.hrm.JoinPerson(f.pay, one, two), "person_joined")
	wantTaxed(t, "joined", f.jobsOf(one), "L2 at C2 active, add_job, join_person, split_person")
	var people int
	f.check(f.system.QueryRow(f.admin, `SELECT count(*) FROM hrm.persons p WHERE NOT EXISTS (SELECT 1 FROM hrm.employees e WHERE e.person_id = p.id)`).Scan(&people))
	if people != 0 {
		t.Errorf("%d people without a profile", people)
	}

	// The twin at the same legal entity has no contract, so nobody pays them twice.
	if got := f.payrollDoc(a).NotJoined; len(got) != 0 {
		t.Errorf("not joined after joining: %v", got)
	}
	f.recompute(a, "completed")
	f.check(f.send(a))
	wantErr(t, f.hrm.SplitPerson(f.pay, two), "person_paid")
	_ = c2
	if n := f.auditCount("hrm.employee_joined"); n != 2 {
		t.Errorf("%d audit entries", n)
	}
}

// One account sees both jobs: it asks for leave at either, reads both, and approves as a manager at the
// second. It stays one person's.
func TestAccountOfSeveralJobs(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	hr := f.ctxFor("both", "hr@*", "sensitive_viewer@*", "leave_admin@*")
	c2 := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{Kind: "company", Name: "C2"}))
	d2 := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{ParentID: &c2, Kind: "department", Name: "D2"}))
	if p, err := f.hrm.MyProfile(f.e, 0); err != nil || len(p.Jobs) != 0 {
		t.Fatalf("one job: %+v %v", p.Jobs, err)
	}
	second := employee("E2", d2)
	second.HireDate, second.BesideID = "2026-03-02", &f.emp
	two := must(t)(f.hrm.CreateEmployee(hr, second))
	under := employee("U", d2)
	under.ManagerID = &two
	report := must(t)(f.hrm.CreateEmployee(hr, under))

	for job, want := range map[int64]string{0: "E", f.emp: "E", two: "E2"} {
		p, err := f.hrm.MyProfile(f.e, job)
		if err != nil || p.Code != want || len(p.Jobs) != 2 || p.Jobs[0].LegalEntityName != "C" || p.Jobs[1].LegalEntityName != "C2" {
			t.Errorf("job %d: %s %+v %v", job, p.Code, p.Jobs, err)
		}
	}
	_, err := f.hrm.MyProfile(f.e, report)
	wantErr(t, err, "not_found")
	_, err = f.hrm.MyDays(f.e, "2026-06", report)
	wantErr(t, err, "not_found")
	if p, err := f.hrm.CheckIn(f.e, two); err != nil || p.EmployeeID != two {
		t.Errorf("checked in at %d: %v", p.EmployeeID, err)
	}
	acts, err := f.hrm.LeaveActions(f.e)
	if err != nil || acts.SelfEmployeeID == nil || *acts.SelfEmployeeID != f.emp || len(acts.SelfJobs) != 2 || !acts.HasReports {
		t.Errorf("may file for %+v, %v", acts, err)
	}
	id := must(t)(f.hrm.CreateLeave(f.e, hrm.NewLeave{EmployeeID: &two, LeaveFields: f.fields("2026-04-01", "2026-04-02", "2")}))
	if l, err := f.hrm.Leave(f.e, id); err != nil || l.EmployeeID != two {
		t.Errorf("leave at the second: %+v %v", l, err)
	}
	theirs := must(t)(f.hrm.CreateLeave(hr, hrm.NewLeave{EmployeeID: &report, LeaveFields: f.fields("2026-04-01", "2026-04-02", "2")}))
	if _, err := f.hrm.Leave(f.e, theirs); err != nil {
		t.Errorf("a manager at the second job does not see their people: %v", err)
	}

	other := employee("O", f.a)
	other.UserLogin = str("e")
	_, err = f.hrm.CreateEmployee(hr, other)
	wantErr(t, err, "user_already_linked")
	wantErr(t, f.hrm.SplitPerson(hr, two), "person_account")
	patch := func(login *string) error {
		_, err := f.hrm.PatchEmployee(hr, two, hrm.EmployeePatch{Version: f.version(two), UserLogin: login}, map[string]bool{"user_login": true})
		return err
	}
	f.check(patch(nil))
	f.check(f.hrm.SplitPerson(hr, two))
	if p, err := f.hrm.MyProfile(f.e, 0); err != nil || p.Code != "E" || len(p.Jobs) != 0 {
		t.Errorf("once apart: %+v %v", p, err)
	}
	wantErr(t, patch(str("e")), "user_already_linked")
}
