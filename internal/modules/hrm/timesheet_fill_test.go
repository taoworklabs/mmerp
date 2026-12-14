package hrm_test

import (
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
)

type fillFixture struct {
	*leaveFixture
	shift int64
}

// newFillFixture: E (department A) works the office shift 08:00–17:00 by default.
func newFillFixture(t *testing.T) *fillFixture {
	f := &fillFixture{leaveFixture: newLeaveFixture(t)}
	f.shift = must(t)(f.hrm.SaveShiftType(f.hr, 0, officeShift()))
	f.check(f.hrm.SetDefaultShift(f.hr, []int64{f.emp}, &f.shift))
	return f
}

func (f *fillFixture) punchFor(employee int64, ats ...string) {
	f.t.Helper()
	for _, at := range ats {
		must(f.t)(f.hrm.AddPunch(f.hr, employee, vnTime(f.t, at)))
	}
}

func (f *fillFixture) move(employee, unit int64) {
	f.t.Helper()
	e, err := f.hrm.Employee(f.hr, employee)
	f.check(err)
	e.OrgUnitID = unit
	f.check(f.hrm.UpdateEmployee(f.hr, employee, hrm.EmployeeInput{EmployeeFields: e.EmployeeFields}, f.version(employee)))
}

func (f *fillFixture) sheet(unit int64, month string) int64 {
	f.t.Helper()
	return must(f.t)(f.hrm.CreateTimesheet(f.hr, hrm.NewTimesheet{OrgUnitID: unit, Month: month}))
}

// fill fills the timesheet at its current version and returns its lines as employee → date → days.
func (f *fillFixture) fill(id int64) map[int64]map[string]string {
	f.t.Helper()
	f.check(f.hrm.FillTimesheet(f.hr, id, f.timesheet(id).Version))
	out := map[int64]map[string]string{}
	for _, l := range f.timesheet(id).Lines {
		if out[l.EmployeeID] == nil {
			out[l.EmployeeID] = map[string]string{}
		}
		out[l.EmployeeID][l.Date] = l.Days
	}
	return out
}

func TestFillTimesheet(t *testing.T) {
	f := newFillFixture(t)
	f.punchFor(f.emp, "2026-03-02 08:00", "2026-03-02 17:00", "2026-03-03 08:30", "2026-03-03 17:00")
	// O was in A with a hand-entered day, then moved to B: the line stays.
	o := must(t)(f.hrm.CreateEmployee(f.hr, employee("O1", f.a)))
	ts := f.sheet(f.a, "2026-03")
	f.check(f.hrm.SaveTimesheet(f.hr, ts, hrm.TimesheetUpdate{Version: 1, Month: "2026-03",
		Lines: []hrm.TimesheetLine{{EmployeeID: o, Date: "2026-03-04", Days: "1"}, {EmployeeID: f.emp, Date: "2026-03-05", Days: "1"}}}))
	f.move(o, f.b)
	before := f.timesheet(ts).Version

	got := f.fill(ts)
	if len(got[f.emp]) != 2 || got[f.emp]["2026-03-02"] != "1" || got[f.emp]["2026-03-03"] != "0.5" {
		t.Fatalf("E = %v", got[f.emp])
	}
	if len(got[o]) != 1 || got[o]["2026-03-04"] != "1" {
		t.Fatalf("O = %v", got[o])
	}
	if v := f.timesheet(ts).Version; v != before+1 {
		t.Fatalf("version %d, want %d", v, before+1)
	}
	if a := f.timesheet(ts).AllowedActions; !contains(a, "fill") {
		t.Fatalf("allowed actions %v lack fill", a)
	}
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

func TestFillRefusesStaleAndPosted(t *testing.T) {
	f := newFillFixture(t)
	ts := f.sheet(f.a, "2026-03")
	v := f.timesheet(ts).Version
	f.check(f.hrm.FillTimesheet(f.hr, ts, v))
	stale := f.hrm.FillTimesheet(f.hr, ts, v)
	same := f.hrm.SaveTimesheet(f.hr, ts, hrm.TimesheetUpdate{Version: v, Month: "2026-03", Lines: []hrm.TimesheetLine{}})
	if stale == nil || errCode(stale) != errCode(same) {
		t.Fatalf("stale fill = %v, want %v", stale, same)
	}
	ref := record.Ref{Type: "hrm.timesheet", ID: ts}
	f.check(errOf(f.rec.Transition(f.hr, ref, v+1, record.Posted)))
	posted := f.hrm.FillTimesheet(f.hr, ts, v+2)
	same = f.hrm.SaveTimesheet(f.hr, ts, hrm.TimesheetUpdate{Version: v + 2, Month: "2026-03", Lines: []hrm.TimesheetLine{}})
	if posted == nil || errCode(posted) != errCode(same) {
		t.Fatalf("posted fill = %v, want %v", posted, same)
	}
}

func TestFillNightShiftAcrossMonthEnd(t *testing.T) {
	f := newFillFixture(t)
	night := must(t)(f.hrm.SaveShiftType(f.hr, 0, hrm.ShiftTypeInput{Name: "Ca đêm", StartTime: "22:00", EndTime: "06:00", Active: true}))
	f.check(f.hrm.SetDefaultShift(f.hr, []int64{f.emp}, &night))
	f.punchFor(f.emp, "2026-03-31 21:58", "2026-04-01 06:02")
	got := f.fill(f.sheet(f.a, "2026-03"))
	if len(got[f.emp]) != 1 || got[f.emp]["2026-03-31"] != "1" {
		t.Fatalf("E = %v", got[f.emp])
	}
	// April's first day takes nothing of March's last night.
	if got := f.fill(f.sheet(f.a, "2026-04")); len(got[f.emp]) != 0 {
		t.Fatalf("April = %v", got[f.emp])
	}
}

func TestFillSkipsOutsideEmployment(t *testing.T) {
	f := newFillFixture(t)
	in := employee("T1", f.a)
	in.TerminationDate = str("2026-03-10")
	gone := must(t)(f.hrm.CreateEmployee(f.hr, in))
	f.check(f.hrm.SetDefaultShift(f.hr, []int64{gone}, &f.shift))
	f.punchFor(gone, "2026-03-10 08:00", "2026-03-10 17:00", "2026-03-11 08:00", "2026-03-11 17:00")
	got := f.fill(f.sheet(f.a, "2026-03"))
	if len(got[gone]) != 1 || got[gone]["2026-03-10"] != "1" {
		t.Fatalf("leaver = %v", got[gone])
	}
}

func TestFillNoShiftDay(t *testing.T) {
	f := newFillFixture(t)
	f.check(f.hrm.SetShiftDays(f.hr, []hrm.ShiftDay{{EmployeeID: f.emp, Date: "2026-03-04"}}))
	f.punchFor(f.emp, "2026-03-04 08:00", "2026-03-04 17:00")
	if got := f.fill(f.sheet(f.a, "2026-03")); len(got[f.emp]) != 0 {
		t.Fatalf("E = %v", got[f.emp])
	}
}

func TestFillSkipsDaysOff(t *testing.T) {
	f := newFillFixture(t)
	f.punchFor(f.emp, "2026-03-07 08:00", "2026-03-07 17:00")
	if got := f.fill(f.sheet(f.a, "2026-03")); len(got[f.emp]) != 0 {
		t.Fatalf("E = %v", got[f.emp])
	}
}

func TestFillSkipsLinesElsewhere(t *testing.T) {
	f := newFillFixture(t)
	mover := must(t)(f.hrm.CreateEmployee(f.hr, employee("M2", f.b)))
	f.check(f.hrm.SetDefaultShift(f.hr, []int64{mover}, &f.shift))
	b := f.sheet(f.b, "2026-03")
	f.check(f.hrm.SaveTimesheet(f.hr, b, hrm.TimesheetUpdate{Version: 1, Month: "2026-03",
		Lines: []hrm.TimesheetLine{{EmployeeID: mover, Date: "2026-03-02", Days: "1"}}}))
	f.move(mover, f.a)
	f.punchFor(mover, "2026-03-02 08:00", "2026-03-02 17:00", "2026-03-03 08:00", "2026-03-03 17:00")
	got := f.fill(f.sheet(f.a, "2026-03"))
	if len(got[mover]) != 1 || got[mover]["2026-03-03"] != "1" {
		t.Fatalf("mover = %v", got[mover])
	}
}
