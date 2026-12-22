package hrm_test

import (
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// moves adds a row to emp's work history from date.
func (f *fixture) moves(emp int64, date string, unit int64, title *int64) {
	f.t.Helper()
	if _, err := f.system.Exec(f.admin, `INSERT INTO hrm.work_history (employee_id, from_date, org_unit_id, job_title_id) VALUES ($1, $2, $3, $4)`,
		emp, date, unit, title); err != nil {
		f.t.Fatal(err)
	}
}

func TestWorkHistory(t *testing.T) {
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*")
	title := must(t)(f.hrm.SaveJobTitle(hr, 0, hrm.JobTitleInput{Name: "Kế toán", Active: true}))
	boss := must(t)(f.hrm.CreateEmployee(hr, employee("M1", f.a)))
	in := employee("E1", f.a)
	in.ManagerID = &boss
	id := must(t)(f.hrm.CreateEmployee(hr, in))
	history := func() []hrm.WorkHistoryItem {
		t.Helper()
		h, err := f.hrm.WorkHistory(hr, id)
		f.check(err)
		return h
	}
	if h := history(); len(h) != 1 || h[0].FromDate != in.HireDate || h[0].ToDate != nil || h[0].OrgUnitName != "A" || h[0].JobTitleName != nil || *h[0].ManagerCode != "M1" {
		t.Fatalf("on hiring: %+v", h)
	}

	// An edit corrects the latest entry and leaves the earlier ones alone.
	f.moves(id, "2026-06-10", f.a, nil)
	_, err := f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: 1, OrgUnitID: &f.b, JobTitleID: &title}, map[string]bool{"org_unit_id": true, "job_title_id": true})
	f.check(err)
	h := history()
	if len(h) != 2 || h[0].FromDate != "2026-06-10" || h[0].ToDate != nil || h[0].OrgUnitName != "B" || h[0].JobTitleName == nil || *h[0].JobTitleName != "Kế toán" {
		t.Fatalf("latest: %+v", h)
	}
	if h[1].FromDate != in.HireDate || h[1].ToDate == nil || *h[1].ToDate != "2026-06-09" || h[1].OrgUnitName != "A" || h[1].JobTitleName != nil {
		t.Fatalf("first: %+v", h[1])
	}

	// Seen by who sees the employee now.
	_, err = f.hrm.WorkHistory(f.ctxFor("a", "viewer@A"), id)
	wantErr(t, err, platform.ErrNotFound.Code)
}

// E moves from A to B on 10 June and is given another title on 1 July: the unit at the end of a
// month has them for all of it, and a report shows the title of its own month.
func TestWorkHistoryDecidesPayAndReports(t *testing.T) {
	f := newReportFixture(t)
	titles := f.ctxFor("titles", "hr@*")
	clerk := must(t)(f.hrm.SaveJobTitle(titles, 0, hrm.JobTitleInput{Name: "Nhân viên kho", Active: true}))
	lead := must(t)(f.hrm.SaveJobTitle(titles, 0, hrm.JobTitleInput{Name: "Thủ kho", Active: true}))
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	f.appendix(f.emp, "2026-06-01", 24_000_000)
	stay := f.hire("S", f.a, "2026-01-05", 9_000_000)
	f.moves(f.emp, "2026-06-10", f.b, &clerk)
	f.moves(f.emp, "2026-07-01", f.b, &lead)

	grid := func(unit int64, month string) map[int64]bool {
		t.Helper()
		out := map[int64]bool{}
		for _, e := range f.leaveFixture.timesheet(must(t)(f.hrm.CreateTimesheet(f.hr, hrm.NewTimesheet{OrgUnitID: unit, Month: month}))).Employees {
			out[e.ID] = true
		}
		return out
	}
	if g := grid(f.b, "2026-04"); g[f.emp] {
		t.Error("April in B lists E")
	}
	if g := grid(f.a, "2026-07"); g[f.emp] || !g[stay] {
		t.Errorf("July in A = %v", g)
	}
	for _, c := range []struct {
		unit  int64
		month string
		want  bool
	}{{f.a, "2026-05", true}, {f.a, "2026-06", false}, {f.b, "2026-06", true}} {
		a, err := f.hrm.Attendance(f.hr, hrm.AttendanceFilter{OrgUnitID: c.unit, Month: c.month})
		f.check(err)
		got := false
		for _, e := range a.Employees {
			got = got || e.ID == f.emp
		}
		if got != c.want {
			t.Errorf("attendance of unit %d in %s lists E: %v", c.unit, c.month, got)
		}
	}

	may := f.close(f.c, "2026-05", map[int64]map[int64][]string{f.a: {f.emp: full("2026-05"), stay: full("2026-05")}})
	june := f.close(f.c, "2026-06", map[int64]map[int64][]string{f.a: {stay: full("2026-06")}, f.b: {f.emp: full("2026-06")}})
	for payroll, want := range map[int64]int64{may: f.a, june: f.b} {
		var unit int64
		f.check(f.system.QueryRow(f.admin, `SELECT org_unit_id FROM hrm.payroll_lines WHERE payroll_id = $1 AND employee_id = $2`, payroll, f.emp).Scan(&unit))
		if unit != want {
			t.Errorf("payroll %d has E in unit %d, want %d", payroll, unit, want)
		}
	}
	rows, _ := f.exportReport(f.rep, "hrm.report.d02lt", `{"legal_entity_id":`+itoa(f.c)+`,"month":"2026-06"}`)
	wantCells(t, rowOf(t, rows, dName, "Nhân viên E"), map[int]string{dKind: "Điều chỉnh tiền lương", dJob: "Nhân viên kho"})
}
