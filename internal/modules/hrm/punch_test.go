package hrm_test

import (
	"errors"
	"net/netip"
	"testing"
	"time"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

func vnTime(t *testing.T, s string) time.Time {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		t.Fatal(err)
	}
	v, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func (f *leaveFixture) punch(at string) int64 {
	f.t.Helper()
	return must(f.t)(f.hrm.AddPunch(f.hr, f.emp, vnTime(f.t, at)))
}

func TestAddAndDeletePunch(t *testing.T) {
	f := newLeaveFixture(t)
	id := f.punch("2026-03-02 08:00")
	_, err := f.hrm.AddPunch(f.hr, f.emp, vnTime(t, "2026-03-02 08:00"))
	wantErr(t, err, "punch_exists")
	f.check(f.hrm.DeletePunch(f.hr, id))
	var n int
	f.check(f.system.QueryRow(f.admin, `SELECT count(*) FROM audit.log WHERE action IN ('hrm.punch_added', 'hrm.punch_deleted')`).Scan(&n))
	if n != 2 {
		t.Fatalf("audit rows = %d, want 2", n)
	}
	viewer := f.ctxFor("viewer", "viewer@*")
	if _, err := f.hrm.AddPunch(viewer, f.emp, vnTime(t, "2026-03-02 09:00")); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("err = %v, want forbidden", err)
	}
}

func TestCheckIn(t *testing.T) {
	f := newLeaveFixture(t)
	ctx := platform.WithClient(f.e, platform.Client{IP: netip.MustParseAddr("192.168.1.20"), UserAgent: "phone"})
	p, err := f.hrm.CheckIn(ctx)
	f.check(err)
	if p.Source != "web" || p.EmployeeID != f.emp || p.IP == nil || *p.IP != "192.168.1.20" || p.UserAgent == nil || *p.UserAgent != "phone" {
		t.Fatalf("punch = %+v", p)
	}
	f.check(f.hrm.SavePunchNetworks(f.hr, f.c, []string{"10.0.0.0/8"}))
	_, err = f.hrm.CheckIn(ctx)
	wantErr(t, err, "punch_network_not_allowed")
	if _, err := f.hrm.CheckIn(f.hr); err == nil {
		t.Fatal("an actor without an employee record clocked in")
	}
}

func TestAttendance(t *testing.T) {
	f := newLeaveFixture(t)
	x := must(t)(f.hrm.SaveShiftType(f.hr, 0, officeShift()))
	f.check(f.hrm.SetDefaultShift(f.hr, []int64{f.emp}, &x))
	f.punch("2026-03-02 08:30")
	f.punch("2026-03-02 17:00")
	a, err := f.hrm.Attendance(f.hr, hrm.AttendanceFilter{OrgUnitID: f.a, Month: "2026-03"})
	f.check(err)
	var mon, tue *hrm.AttendanceDay
	for i, d := range a.Days {
		if d.EmployeeID != f.emp {
			continue
		}
		switch d.Date {
		case "2026-03-02":
			mon = &a.Days[i]
		case "2026-03-03":
			tue = &a.Days[i]
		}
	}
	if mon == nil || mon.Days != "0.5" || !mon.Late || mon.Early || len(mon.Punches) != 2 || mon.ShiftTypeID == nil || *mon.ShiftTypeID != x {
		t.Fatalf("monday = %+v", mon)
	}
	if tue == nil || tue.Days != "" || tue.Late || tue.Missing || len(tue.Punches) != 0 {
		t.Fatalf("tuesday = %+v", tue)
	}
}

func TestAttendanceNeedsView(t *testing.T) {
	f := newLeaveFixture(t)
	viewer := f.ctxFor("viewer", "viewer@*")
	if _, err := f.hrm.Attendance(viewer, hrm.AttendanceFilter{OrgUnitID: f.a, Month: "2026-03"}); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("err = %v, want forbidden", err)
	}
}

func TestMyDaysPunches(t *testing.T) {
	f := newLeaveFixture(t)
	f.punch("2026-03-02 08:00")
	d, err := f.hrm.MyDays(f.e, "2026-03")
	f.check(err)
	if len(d.Days[1].Punches) != 1 || len(d.Days[0].Punches) != 0 {
		t.Fatalf("days = %+v", d.Days[:2])
	}
}
