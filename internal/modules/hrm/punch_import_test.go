package hrm_test

import (
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"

	"github.com/xuri/excelize/v2"
)

// importPunches imports rows under the punch header as HR; the job must end as want.
func (f *leaveFixture) importPunches(want string, rows ...[]any) []string {
	f.t.Helper()
	x := excelize.NewFile()
	for r, row := range append([][]any{{"Mã chấm công", "Thời điểm"}}, rows...) {
		cell, _ := excelize.CoordinatesToCellName(1, r+1)
		f.check(x.SetSheetRow("Sheet1", cell, &row))
	}
	b, err := x.WriteToBuffer()
	f.check(err)
	job, err := f.core.DataIO.StartImport(f.hr, "hrm.punch", "p.xlsx", b, nil)
	f.check(err)
	f.wantJob(job, want)
	j, err := f.core.DataIO.Job(f.hr, job)
	f.check(err)
	var msgs []string
	for _, e := range j.RowErrors {
		msgs = append(msgs, e.Message)
	}
	if want != "completed" {
		wantRowError(f.t, j, 4, "9999")
		wantRowError(f.t, j, 5, "nope")
	}
	return msgs
}

func (f *leaveFixture) punchCount() int {
	f.t.Helper()
	var n int
	f.check(f.system.QueryRow(f.admin, `SELECT count(*) FROM hrm.punches WHERE employee_id = $1 AND source = 'import'`, f.emp).Scan(&n))
	return n
}

func TestImportPunches(t *testing.T) {
	f := newLeaveFixture(t)
	e, err := f.hrm.Employee(f.hr, f.emp)
	f.check(err)
	e.AttendanceCode = str("0012")
	f.check(f.hrm.UpdateEmployee(f.hr, f.emp, hrm.EmployeeInput{EmployeeFields: e.EmployeeFields}))

	good := [][]any{{"0012", "2026-03-02 08:00"}, {"0012", "02/03/2026 17:00"}}
	f.importPunches("import_rows_invalid", append(good, []any{"9999", "2026-03-02 08:00"}, []any{"0012", "nope"})...)
	if n := f.punchCount(); n != 0 {
		t.Fatalf("a file with bad rows stored %d punches", n)
	}
	f.importPunches("completed", good...)
	f.importPunches("completed", good...)
	if n := f.punchCount(); n != 2 {
		t.Fatalf("punches = %d, want 2", n)
	}
	var at string
	f.check(f.system.QueryRow(f.admin, `SELECT to_char(at AT TIME ZONE 'Asia/Ho_Chi_Minh', 'YYYY-MM-DD HH24:MI') FROM hrm.punches WHERE employee_id = $1 ORDER BY at DESC LIMIT 1`, f.emp).Scan(&at))
	if at != "2026-03-02 17:00" {
		t.Fatalf("last punch at %s", at)
	}
}
