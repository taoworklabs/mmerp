package hrm

import (
	"testing"
	"time"
)

func hm(h, m int) time.Duration { return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute }

func office() shiftDef {
	b := hm(12, 0)
	return shiftDef{start: hm(8, 0), end: hm(17, 0), breakStart: &b, breakLen: time.Hour, lateGrace: 10 * time.Minute, earlyGrace: 10 * time.Minute}
}

func saigon(t *testing.T) *time.Location {
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestAttendDay(t *testing.T) {
	t.Parallel()
	loc := saigon(t)
	date := time.Date(2026, 3, 2, 0, 0, 0, 0, loc)
	at := func(h, m int) time.Time { return date.Add(hm(h, m)) }
	utc := func(h, m int) time.Time { return time.Date(2026, 3, 2, h, m, 0, 0, time.UTC) }
	cases := []struct {
		name                 string
		punches              []time.Time
		days                 string
		late, early, missing bool
	}{
		{"on_time", []time.Time{at(7, 55), at(17, 5)}, "1", false, false, false},
		{"within_grace", []time.Time{at(8, 9), at(16, 52)}, "1", false, false, false},
		{"late_half", []time.Time{at(8, 30), at(17, 0)}, "0.5", true, false, false},
		{"morning_only", []time.Time{at(8, 0), at(12, 0)}, "0.5", false, true, false},
		{"too_short", []time.Time{at(8, 0), at(11, 0)}, "", false, true, false},
		{"one_punch", []time.Time{at(8, 0)}, "", false, false, true},
		{"middle_punches_ignored", []time.Time{at(8, 0), at(12, 1), at(12, 59), at(17, 0)}, "1", false, false, false},
		{"utc_storage", []time.Time{utc(1, 5), utc(10, 0)}, "1", false, false, false},
		{"none", nil, "", false, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := attendDay(office(), date, c.punches)
			if r.Days != c.days || r.Late != c.late || r.Early != c.early || r.Missing != c.missing {
				t.Fatalf("got %+v, want days %q late %v early %v missing %v", r, c.days, c.late, c.early, c.missing)
			}
		})
	}
}

func TestAttendDayNightShift(t *testing.T) {
	t.Parallel()
	loc := saigon(t)
	date := time.Date(2026, 3, 2, 0, 0, 0, 0, loc)
	night := shiftDef{start: hm(22, 0), end: hm(6, 0)}
	r := attendDay(night, date, []time.Time{date.Add(hm(21, 58)), date.Add(hm(30, 1))})
	if r.Days != "1" || r.Late || r.Early {
		t.Fatalf("got %+v", r)
	}
}

func TestSplitPunches(t *testing.T) {
	t.Parallel()
	loc := saigon(t)
	d1 := time.Date(2026, 3, 2, 0, 0, 0, 0, loc)
	d2 := d1.AddDate(0, 0, 1)
	sh := office()
	punches := []time.Time{d1.Add(hm(3, 59)), d1.Add(hm(8, 0)), d1.Add(hm(17, 0)), d2.Add(hm(8, 0))}
	got := splitPunches([]time.Time{d1, d2}, []*shiftDef{&sh, &sh}, punches)
	if len(got) != 2 || len(got[0]) != 2 || !got[0][0].Equal(d1.Add(hm(8, 0))) || !got[0][1].Equal(d1.Add(hm(17, 0))) ||
		len(got[1]) != 1 || !got[1][0].Equal(d2.Add(hm(8, 0))) {
		t.Fatalf("got %v", got)
	}
	got = splitPunches([]time.Time{d1, d2}, []*shiftDef{&sh, nil}, punches)
	if len(got[0]) != 2 || len(got[1]) != 0 {
		t.Fatalf("no shift: got %v", got)
	}
}

func TestCellTime(t *testing.T) {
	t.Parallel()
	loc := saigon(t)
	want := time.Date(2026, 3, 2, 18, 0, 0, 0, loc)
	for _, cell := range []string{"2026-03-02 18:00", "2/3/2026 18:00:00", " 02/03/2026  18:00 ", "46083.75"} {
		if got, ok := cellTime(cell, loc); !ok || !got.Equal(want) {
			t.Errorf("%q = %v, %v", cell, got, ok)
		}
	}
	if _, ok := cellTime("18:00", loc); ok {
		t.Error("a time without a date was read")
	}
}
