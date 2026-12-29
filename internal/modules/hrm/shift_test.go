package hrm_test

import (
	"errors"
	"net/netip"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

func officeShift() hrm.ShiftTypeInput {
	return hrm.ShiftTypeInput{Name: "Hành chính", StartTime: "08:00", EndTime: "17:00", BreakStart: str("12:00"), BreakMinutes: 60,
		LateGraceMinutes: 10, EarlyGraceMinutes: 10, Active: true}
}

func TestShiftTypeSaveAndList(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	in := officeShift()
	id := must(t)(f.hrm.SaveShiftType(f.hr, 0, in))
	list, err := f.hrm.ShiftTypes(f.hr)
	f.check(err)
	if len(list) != 1 || list[0].ID != id || list[0].Name != in.Name || list[0].StartTime != "08:00" || list[0].EndTime != "17:00" ||
		*list[0].BreakStart != "12:00" || list[0].BreakMinutes != 60 || list[0].LateGraceMinutes != 10 || list[0].EarlyGraceMinutes != 10 || !list[0].Active {
		t.Fatalf("list = %+v", list)
	}
	in.Name = "Ca ngày"
	must(t)(f.hrm.SaveShiftType(f.hr, id, in))
	list, err = f.hrm.ShiftTypes(f.hr)
	f.check(err)
	if list[0].Name != "Ca ngày" {
		t.Fatalf("name = %q", list[0].Name)
	}
}

func TestShiftTypeBreakOutsideShift(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	in := officeShift()
	in.BreakStart = str("18:00")
	_, err := f.hrm.SaveShiftType(f.hr, 0, in)
	wantErr(t, err, "invalid_shift_break")

	in = officeShift()
	in.BreakMinutes = 0
	_, err = f.hrm.SaveShiftType(f.hr, 0, in)
	wantErr(t, err, "invalid_shift_break")

	night := hrm.ShiftTypeInput{Name: "Ca đêm", StartTime: "22:00", EndTime: "06:00", BreakStart: str("02:00"), BreakMinutes: 30, Active: true}
	must(t)(f.hrm.SaveShiftType(f.hr, 0, night))
}

func TestShiftTypeNeedsPermission(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	viewer := f.ctxFor("viewer", "viewer@*")
	if _, err := f.hrm.SaveShiftType(viewer, 0, officeShift()); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("err = %v, want forbidden", err)
	}
	if _, err := f.hrm.ShiftTypes(viewer); err != nil {
		t.Fatal(err)
	}
}

func TestPunchNetworks(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	f.check(f.hrm.SavePunchNetworks(f.hr, f.c, []string{"192.168.1.0/24"}))
	got, err := f.hrm.PunchNetworks(f.hr, f.c)
	f.check(err)
	if len(got) != 1 || got[0] != "192.168.1.0/24" {
		t.Fatalf("networks = %v", got)
	}
	wantErr(t, f.hrm.SavePunchNetworks(f.hr, f.c, []string{"abc"}), "invalid_network")
	for ip, want := range map[string]bool{"192.168.1.20": true, "8.8.8.8": false} {
		ok, err := hrm.PunchAllowed(f.hr, f.c, netip.MustParseAddr(ip))
		f.check(err)
		if ok != want {
			t.Errorf("%s allowed = %v, want %v", ip, ok, want)
		}
	}
	f.check(f.hrm.SavePunchNetworks(f.hr, f.c, nil))
	if ok, err := hrm.PunchAllowed(f.hr, f.c, netip.MustParseAddr("8.8.8.8")); err != nil || !ok {
		t.Fatalf("no networks: allowed = %v, %v", ok, err)
	}
	viewer := f.ctxFor("viewer", "viewer@*")
	if err := f.hrm.SavePunchNetworks(viewer, f.c, nil); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("err = %v, want forbidden", err)
	}
}
