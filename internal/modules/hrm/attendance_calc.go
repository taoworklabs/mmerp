package hrm

import (
	"time"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
)

// shiftDef is a shift as times since midnight; an end not after the start is the next day.
type shiftDef struct {
	start, end                      time.Duration
	breakStart                      *time.Duration
	breakLen, lateGrace, earlyGrace time.Duration
}

func shiftDefOf(t store.HrmShiftType) shiftDef {
	minute := int64(time.Minute / time.Microsecond)
	at := func(us int64) time.Duration { return time.Duration(us/minute) * time.Minute }
	d := shiftDef{start: at(t.StartTime.Microseconds), end: at(t.EndTime.Microseconds), breakLen: time.Duration(t.BreakMinutes) * time.Minute,
		lateGrace: time.Duration(t.LateGraceMinutes) * time.Minute, earlyGrace: time.Duration(t.EarlyGraceMinutes) * time.Minute}
	if t.BreakStart.Valid {
		b := at(t.BreakStart.Microseconds)
		d.breakStart = &b
	}
	return d
}

// punchWindow: punches this long before the start or after the end still belong to the shift.
const punchWindow = 4 * time.Hour

// on is the instant at offset from date's midnight, as a wall clock in date's location.
func on(date time.Time, offset time.Duration) time.Time {
	m := int(offset / time.Minute)
	return time.Date(date.Year(), date.Month(), date.Day(), m/60, m%60, 0, 0, date.Location())
}

// bounds are the shift's start and end instants on date.
func (sh shiftDef) bounds(date time.Time) (time.Time, time.Time) {
	start := on(date, sh.start)
	return start, start.Add(shiftLength(sh.start, sh.end))
}

type dayResult struct {
	Days                 string // "", "0.5" or "1"
	In, Out              *time.Time
	Late, Early, Missing bool
}

// attendDay turns one day's punches (sorted) into days worked: the first is the clock-in,
// the last the clock-out, and time worked inside the shift outside its break decides.
func attendDay(sh shiftDef, date time.Time, punches []time.Time) dayResult {
	if len(punches) == 0 {
		return dayResult{}
	}
	in, out := punches[0], punches[len(punches)-1]
	if len(punches) == 1 {
		return dayResult{In: &in, Missing: true}
	}
	start, end := sh.bounds(date)
	from, to := later(in, start), earlier(out, end)
	worked := max(to.Sub(from), 0)
	if sh.breakStart != nil && worked > 0 {
		bs := on(date, *sh.breakStart)
		if bs.Before(start) {
			bs = on(date.AddDate(0, 0, 1), *sh.breakStart)
		}
		worked -= max(earlier(to, bs.Add(sh.breakLen)).Sub(later(from, bs)), 0)
	}
	net := end.Sub(start) - sh.breakLen
	r := dayResult{In: &in, Out: &out, Late: in.After(start.Add(sh.lateGrace)), Early: out.Before(end.Add(-sh.earlyGrace))}
	switch {
	case worked >= net-sh.lateGrace-sh.earlyGrace:
		r.Days = "1"
	case worked >= net/2:
		r.Days = "0.5"
	}
	return r
}

// splitPunches gives each day (midnights, in order) the punches of its shift's window; each
// punch goes to the first day whose window holds it, and a day without a shift takes none.
func splitPunches(days []time.Time, shifts []*shiftDef, punches []time.Time) [][]time.Time {
	out := make([][]time.Time, len(days))
	for _, p := range punches {
		for i, d := range days {
			if shifts[i] == nil {
				continue
			}
			start, end := shifts[i].bounds(d)
			if !p.Before(start.Add(-punchWindow)) && !p.After(end.Add(punchWindow)) {
				out[i] = append(out[i], p)
				break
			}
		}
	}
	return out
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func earlier(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
