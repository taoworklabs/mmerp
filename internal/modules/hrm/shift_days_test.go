package hrm_test

import (
	"errors"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

func TestEmployeeAttendanceCodeUnique(t *testing.T) {
	f := newLeaveFixture(t)
	a := employee("A1", f.a)
	a.AttendanceCode = str("0012")
	id := must(t)(f.hrm.CreateEmployee(f.hr, a))
	if e, err := f.hrm.Employee(f.hr, id); err != nil || e.AttendanceCode == nil || *e.AttendanceCode != "0012" {
		t.Fatalf("employee = %+v, %v", e.AttendanceCode, err)
	}
	b := employee("B1", f.a)
	b.AttendanceCode = str("0012")
	_, err := f.hrm.CreateEmployee(f.hr, b)
	wantErr(t, err, "attendance_code_taken")

	// Left out, the code stays; "" clears it.
	e, err := f.hrm.Employee(f.hr, id)
	f.check(err)
	e.AttendanceCode = nil
	f.check(f.hrm.UpdateEmployee(f.hr, id, hrm.EmployeeInput{EmployeeFields: e.EmployeeFields}))
	if e, _ = f.hrm.Employee(f.hr, id); e.AttendanceCode == nil {
		t.Fatal("code cleared by an edit that left it out")
	}
	e.AttendanceCode = str("")
	f.check(f.hrm.UpdateEmployee(f.hr, id, hrm.EmployeeInput{EmployeeFields: e.EmployeeFields}))
	if e, _ = f.hrm.Employee(f.hr, id); e.AttendanceCode != nil {
		t.Fatalf("code = %q, want cleared", *e.AttendanceCode)
	}
}

func TestSetDefaultShift(t *testing.T) {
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
	// A profile edit that leaves the shift out keeps it.
	e, err := f.hrm.Employee(f.hr, other)
	f.check(err)
	e.ShiftTypeID = nil
	f.check(f.hrm.UpdateEmployee(f.hr, other, hrm.EmployeeInput{EmployeeFields: e.EmployeeFields}))
	if e, err = f.hrm.Employee(f.hr, other); err != nil || e.ShiftTypeID == nil || *e.ShiftTypeID != x {
		t.Fatalf("shift after edit = %v, %v", e.ShiftTypeID, err)
	}

	in := officeShift()
	in.Active = false
	must(t)(f.hrm.SaveShiftType(f.hr, x, in))
	y := must(t)(f.hrm.SaveShiftType(f.hr, 0, in))
	wantErr(t, f.hrm.SetDefaultShift(f.hr, []int64{f.emp}, &y), "shift_type_inactive")
	f.check(f.hrm.SetDefaultShift(f.hr, []int64{f.emp}, nil))
}

func TestSetShiftDays(t *testing.T) {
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
	f := newLeaveFixture(t)
	hrB := f.ctxFor("hrb", "hr@B")
	if err := f.hrm.SetShiftDays(hrB, []hrm.ShiftDay{{EmployeeID: f.emp, Date: "2026-03-05"}}); !errors.Is(err, platform.ErrForbidden) && errCode(err) != "not_found" {
		t.Fatalf("err = %v, want forbidden", err)
	}
	if err := f.hrm.SetDefaultShift(hrB, []int64{f.emp}, nil); !errors.Is(err, platform.ErrForbidden) && errCode(err) != "not_found" {
		t.Fatalf("err = %v, want forbidden", err)
	}
}
