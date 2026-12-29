package hrm_test

import (
	"errors"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

func TestEmployeeAttendance(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	x := must(t)(f.hrm.SaveShiftType(f.hr, 0, officeShift()))
	f.check(f.hrm.SetEmployeeAttendance(f.hr, f.emp, hrm.EmployeeAttendance{ShiftTypeID: &x, AttendanceCode: str(" 0012 "), Version: f.version(f.emp)}))
	e, err := f.hrm.Employee(f.hr, f.emp)
	f.check(err)
	if e.ShiftTypeID == nil || *e.ShiftTypeID != x || e.AttendanceCode == nil || *e.AttendanceCode != "0012" || !contains(e.AllowedActions, "edit_attendance") {
		t.Fatalf("employee = %v %v %v", e.ShiftTypeID, e.AttendanceCode, e.AllowedActions)
	}
	// A profile edit leaves both alone.
	f.check(f.hrm.UpdateEmployee(f.hr, f.emp, hrm.EmployeeInput{EmployeeFields: e.EmployeeFields}, f.version(f.emp)))
	if e, _ = f.hrm.Employee(f.hr, f.emp); e.ShiftTypeID == nil || e.AttendanceCode == nil {
		t.Fatal("a profile edit cleared the attendance fields")
	}
	other := must(t)(f.hrm.CreateEmployee(f.hr, employee("B1", f.a)))
	wantErr(t, f.hrm.SetEmployeeAttendance(f.hr, other, hrm.EmployeeAttendance{AttendanceCode: str("0012"), Version: f.version(other)}), "attendance_code_taken")
	// Null clears both.
	f.check(f.hrm.SetEmployeeAttendance(f.hr, f.emp, hrm.EmployeeAttendance{Version: f.version(f.emp)}))
	if e, _ = f.hrm.Employee(f.hr, f.emp); e.ShiftTypeID != nil || e.AttendanceCode != nil {
		t.Fatalf("not cleared: %v %v", e.ShiftTypeID, e.AttendanceCode)
	}
	// Who may edit the profile but not timekeeping may not change them.
	editor := f.ctxFor("editor", "viewer@*")
	if err := f.hrm.SetEmployeeAttendance(editor, f.emp, hrm.EmployeeAttendance{Version: f.version(f.emp)}); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("err = %v, want forbidden", err)
	}
	if e, _ = f.hrm.Employee(editor, f.emp); contains(e.AllowedActions, "edit_attendance") {
		t.Fatal("edit_attendance offered without the timesheet permission")
	}
}

func TestSetDefaultShift(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	x := must(t)(f.hrm.SaveShiftType(f.hr, 0, officeShift()))
	other := must(t)(f.hrm.CreateEmployee(f.hr, employee("O1", f.a)))
	f.check(f.hrm.SetDefaultShift(f.hr, []int64{f.emp, other}, &x))
	for _, id := range []int64{f.emp, other} {
		e, err := f.hrm.Employee(f.hr, id)
		f.check(err)
		if e.ShiftTypeID == nil || *e.ShiftTypeID != x {
			t.Fatalf("employee %d shift = %v", id, e.ShiftTypeID)
		}
	}
	in := officeShift()
	in.Active = false
	must(t)(f.hrm.SaveShiftType(f.hr, x, in))
	y := must(t)(f.hrm.SaveShiftType(f.hr, 0, in))
	wantErr(t, f.hrm.SetDefaultShift(f.hr, []int64{f.emp}, &y), "shift_type_inactive")
	f.check(f.hrm.SetDefaultShift(f.hr, []int64{f.emp}, nil))
}

func TestSetShiftDays(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	y := must(t)(f.hrm.SaveShiftType(f.hr, 0, officeShift()))
	f.check(f.hrm.SetShiftDays(f.hr, []hrm.ShiftDay{
		{EmployeeID: f.emp, Date: "2026-03-05", ShiftTypeID: &y},
		{EmployeeID: f.emp, Date: "2026-03-06"},
	}))
	rows := func() map[string]*int64 {
		out := map[string]*int64{}
		r, err := f.system.Query(f.admin, `SELECT date::text, shift_type_id FROM hrm.shift_days WHERE employee_id = $1`, f.emp)
		f.check(err)
		for r.Next() {
			var d string
			var s *int64
			f.check(r.Scan(&d, &s))
			out[d] = s
		}
		return out
	}
	got := rows()
	if len(got) != 2 || got["2026-03-05"] == nil || *got["2026-03-05"] != y || got["2026-03-06"] != nil {
		t.Fatalf("rows = %v", got)
	}
	f.check(f.hrm.SetShiftDays(f.hr, []hrm.ShiftDay{{EmployeeID: f.emp, Date: "2026-03-05", Default: true}}))
	if got = rows(); len(got) != 1 {
		t.Fatalf("rows after reset = %v", got)
	}
}

func TestShiftDaysOutOfScope(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	hrB := f.ctxFor("hrb", "hr@B")
	if err := f.hrm.SetShiftDays(hrB, []hrm.ShiftDay{{EmployeeID: f.emp, Date: "2026-03-05"}}); !errors.Is(err, platform.ErrForbidden) && errCode(err) != "not_found" {
		t.Fatalf("err = %v, want forbidden", err)
	}
	if err := f.hrm.SetDefaultShift(hrB, []int64{f.emp}, nil); !errors.Is(err, platform.ErrForbidden) && errCode(err) != "not_found" {
		t.Fatalf("err = %v, want forbidden", err)
	}
}
