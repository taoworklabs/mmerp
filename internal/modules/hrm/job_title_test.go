package hrm_test

import (
	"slices"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

func TestJobTitles(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
	move := func(date string, title *int64) (int64, error) {
		return f.hrm.CreateTransfer(hr, hrm.NewEmployeeTransfer{EmployeeID: id, EmployeeTransferFields: hrm.EmployeeTransferFields{EffectiveDate: date, OrgUnitID: f.a, JobTitleID: title}})
	}
	_, err = move("2026-02-01", &driver)
	wantErr(t, err, "job_title_inactive")
	missing := driver + 1000
	_, err = move("2026-02-01", &missing)
	wantErr(t, err, platform.ErrNotFound.Code)

	f.check(f.postTransfer(must(t)(move("2026-02-01", nil))))
	e, err = f.hrm.Employee(hr, id)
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
	t.Parallel()
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*")
	id := must(t)(f.hrm.SaveJobTitle(hr, 0, hrm.JobTitleInput{Name: "Kế toán", Active: true}))
	must(t)(f.hrm.SaveJobTitle(hr, 0, hrm.JobTitleInput{Name: "Lái xe", Active: false}))
	row := func(code, title string) []any {
		return eRow(code, map[int]any{1: "Nhân viên", 7: "A", 9: "05/01/2026", 15: title})
	}
	f.importEmployees(hr, "completed", row("E1", " kế TOÁN "))
	// An empty cell keeps the title.
	f.importEmployees(hr, "completed", row("E1", ""))
	if e := f.employeeByCode(hr, "E1"); e.JobTitleID == nil || *e.JobTitleID != id {
		t.Fatalf("title %v", e.JobTitleID)
	}
	if got := f.exportEmployees(hr, `{}`)[1]; !slices.Equal(got[15:], []string{"Kế toán"}) {
		t.Fatalf("exported %q", got)
	}
	wantRowError(t, f.importEmployees(hr, "import_rows_invalid", row("E2", "Phi công")), 2, "Phi công")
	wantRowError(t, f.importEmployees(hr, "import_rows_invalid", row("E2", "Lái xe")), 2, "ngừng dùng")
}
