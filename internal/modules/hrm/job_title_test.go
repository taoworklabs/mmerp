package hrm_test

import (
	"slices"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

func TestJobTitles(t *testing.T) {
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*")
	id := must(t)(f.hrm.SaveJobTitle(hr, 0, hrm.JobTitleInput{Name: "Kế toán trưởng", Active: true}))
	_, err := f.hrm.SaveJobTitle(hr, 0, hrm.JobTitleInput{Name: "KẾ TOÁN TRƯỞNG", Active: true})
	wantErr(t, err, "job_title_taken")
	// Titles are tenant-wide: HR of one department does not manage them.
	_, err = f.hrm.SaveJobTitle(f.ctxFor("hra", "hr@A"), id, hrm.JobTitleInput{Name: "Khác", Active: true})
	wantErr(t, err, platform.ErrForbidden.Code)
	_, err = f.hrm.SaveJobTitle(hr, id+1000, hrm.JobTitleInput{Name: "Khác", Active: true})
	wantErr(t, err, platform.ErrNotFound.Code)
}

func TestEmployeeJobTitle(t *testing.T) {
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*")
	accountant := must(t)(f.hrm.SaveJobTitle(hr, 0, hrm.JobTitleInput{Name: "Kế toán", Active: true}))
	driver := must(t)(f.hrm.SaveJobTitle(hr, 0, hrm.JobTitleInput{Name: "Lái xe", Active: true}))
	in := employee("E1", f.a)
	in.JobTitleID = &accountant
	id := must(t)(f.hrm.CreateEmployee(hr, in))
	must(t)(f.hrm.SaveJobTitle(hr, accountant, hrm.JobTitleInput{Name: "Kế toán", Active: false}))
	must(t)(f.hrm.SaveJobTitle(hr, driver, hrm.JobTitleInput{Name: "Lái xe", Active: false}))

	// Who has a retired title keeps it through other edits; nobody else can be given one.
	e, err := f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: 1, Phone: str("0900000001")}, map[string]bool{"phone": true})
	f.check(err)
	if e.JobTitleID == nil || *e.JobTitleID != accountant || e.JobTitleName == nil || *e.JobTitleName != "Kế toán" {
		t.Fatalf("title %v %v", e.JobTitleID, e.JobTitleName)
	}
	list, err := f.hrm.Employees(hr, hrm.EmployeeFilter{Paging: platform.Paging{Page: 1, PageSize: 20}})
	f.check(err)
	if got := list.Items[0].JobTitleName; got == nil || *got != "Kế toán" {
		t.Fatalf("listed title %v", got)
	}
	sent := map[string]bool{"job_title_id": true}
	_, err = f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: e.Version, JobTitleID: &driver}, sent)
	wantErr(t, err, "job_title_inactive")
	missing := driver + 1000
	_, err = f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: e.Version, JobTitleID: &missing}, sent)
	wantErr(t, err, platform.ErrNotFound.Code)

	e, err = f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: e.Version}, sent)
	f.check(err)
	if e.JobTitleID != nil || e.JobTitleName != nil {
		t.Fatalf("not cleared: %v %v", e.JobTitleID, e.JobTitleName)
	}
	// The history names the title rather than its id.
	var n int
	f.check(f.system.QueryRow(f.admin, `SELECT count(*) FROM audit.log WHERE action = 'hrm.employee_updated' AND doc_id = $1 AND data::text LIKE '%job_title%Kế toán%'`, id).Scan(&n))
	if n != 1 {
		t.Fatalf("audited %d", n)
	}
}

func TestEmployeeImportJobTitle(t *testing.T) {
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*")
	id := must(t)(f.hrm.SaveJobTitle(hr, 0, hrm.JobTitleInput{Name: "Kế toán", Active: true}))
	must(t)(f.hrm.SaveJobTitle(hr, 0, hrm.JobTitleInput{Name: "Lái xe", Active: false}))
	emp := must(t)(f.hrm.CreateEmployee(hr, employee("E1", f.a)))
	row := func(title string) []any { return eRow("E1", map[int]any{15: title}) }
	f.importEmployees(hr, "completed", row(" kế TOÁN "))
	// An empty cell keeps the title.
	f.importEmployees(hr, "completed", row(""))
	e, err := f.hrm.Employee(hr, emp)
	f.check(err)
	if e.JobTitleID == nil || *e.JobTitleID != id {
		t.Fatalf("title %v", e.JobTitleID)
	}
	if got := f.exportEmployees(hr, `{}`)[1]; !slices.Equal(got[15:], []string{"Kế toán"}) {
		t.Fatalf("exported %q", got)
	}
	wantRowError(t, f.importEmployees(hr, "import_rows_invalid", row("Phi công")), 2, "Phi công")
	wantRowError(t, f.importEmployees(hr, "import_rows_invalid", row("Lái xe")), 2, "ngừng dùng")
}
