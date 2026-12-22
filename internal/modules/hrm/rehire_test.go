package hrm_test

import (
	"slices"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// Someone who left comes back, or goes to another legal entity, on a new profile that follows the
// old one: it brings their papers and dependants, and the two never overlap.
func TestRehire(t *testing.T) {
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
