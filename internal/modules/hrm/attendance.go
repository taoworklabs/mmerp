package hrm

import (
	"context"
	"slices"
	"time"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// Attendance shows a unit's month (YYYY-MM): each current employee's shift, punches and what
// they give, day by day.
func (s *Service) Attendance(ctx context.Context, f AttendanceFilter) (Attendance, error) {
	if err := s.require(ctx, PermTimesheetView, f.OrgUnitID); err != nil {
		return Attendance{}, err
	}
	start, end, err := platform.MonthPeriod(f.Month)
	if err != nil {
		return Attendance{}, err
	}
	rows, err := store.AttendanceEmployees.Run(ctx, store.AttendanceEmployeesParams{OrgUnitID: f.OrgUnitID, PeriodStart: start, PeriodEnd: end})
	if err != nil {
		return Attendance{}, err
	}
	out := Attendance{Employees: make([]TimesheetEmployee, len(rows)), Days: []AttendanceDay{}, AllowedActions: []string{}}
	ids := make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
		out.Employees[i] = TimesheetEmployee{ID: r.ID, Code: r.Code, FullName: r.FullName, HireDate: *platform.DatePtr(r.HireDate), TerminationDate: platform.DatePtr(r.TerminationDate)}
	}
	from, to := *platform.DatePtr(start), *platform.DatePtr(end)
	days, err := s.attendanceDays(ctx, ids, from, to)
	if err != nil {
		return Attendance{}, err
	}
	for _, id := range ids {
		out.Days = append(out.Days, days[id]...)
	}
	if out.ShiftTypes, err = s.ShiftTypes(ctx); err != nil {
		return Attendance{}, err
	}
	le, err := s.d.IAM.LegalEntityOf(ctx, f.OrgUnitID)
	if err != nil {
		return Attendance{}, err
	}
	cal, err := workCalendar(ctx, le, from, to)
	if err != nil {
		return Attendance{}, err
	}
	out.OffDays = cal.offDays(start.Time, end.Time)
	if ok, err := s.allowed(ctx, PermTimesheetEdit, f.OrgUnitID); err != nil {
		return Attendance{}, err
	} else if ok && platform.ProductGate(ctx, "hrm", platform.ClassWrite) == nil {
		out.AllowedActions = append(out.AllowedActions, "edit", "import")
	}
	return out, nil
}

// attendanceDays gives, for each employee, every date from start to end (YYYY-MM-DD) with its
// shift (the day's own, else the default), its punches and the days they make.
func (s *Service) attendanceDays(ctx context.Context, employeeIDs []int64, start, end string) (map[int64][]AttendanceDay, error) {
	loc, err := s.location(ctx)
	if err != nil {
		return nil, err
	}
	types, err := store.ShiftTypes.Run(ctx)
	if err != nil {
		return nil, err
	}
	defs := make(map[int64]shiftDef, len(types))
	for _, t := range types {
		defs[t.ID] = shiftDefOf(t)
	}
	defaults, err := store.EmployeeShifts.Run(ctx, employeeIDs)
	if err != nil {
		return nil, err
	}
	shiftOf := map[int64]map[string]*int64{}
	for _, d := range defaults {
		shiftOf[d.ID] = map[string]*int64{"": platform.Int8Ptr(d.ShiftTypeID)}
	}
	from, _ := time.ParseInLocation(time.DateOnly, start, loc)
	to, _ := time.ParseInLocation(time.DateOnly, end, loc)
	// One day either side: the day before may hold a night shift ending on the first day, and
	// the day after must not take the last day's night clock-out.
	overrides, err := store.ShiftOverrides.Run(ctx, store.ShiftOverridesParams{EmployeeIds: employeeIDs,
		FromDate: platform.NullDate(new(from.AddDate(0, 0, -1).Format(time.DateOnly))), ToDate: platform.NullDate(new(to.AddDate(0, 0, 1).Format(time.DateOnly)))})
	if err != nil {
		return nil, err
	}
	for _, o := range overrides {
		if m := shiftOf[o.EmployeeID]; m != nil {
			m[*platform.DatePtr(o.Date)] = platform.Int8Ptr(o.ShiftTypeID)
		}
	}
	punches, err := punchesByEmployee(ctx, employeeIDs, from.AddDate(0, 0, -1).Format(time.DateOnly), end, loc)
	if err != nil {
		return nil, err
	}
	var dates []time.Time
	for d := from.AddDate(0, 0, -1); !d.After(to.AddDate(0, 0, 1)); d = time.Date(d.Year(), d.Month(), d.Day()+1, 0, 0, 0, 0, loc) {
		dates = append(dates, d)
	}
	out := make(map[int64][]AttendanceDay, len(employeeIDs))
	for _, id := range employeeIDs {
		shifts := make([]*shiftDef, len(dates))
		ids := make([]*int64, len(dates))
		owns := make([]bool, len(dates))
		for i, d := range dates {
			key := d.Format(time.DateOnly)
			sid, own := shiftOf[id][key]
			owns[i] = own
			if !own {
				sid = shiftOf[id][""]
			}
			if sid != nil {
				if def, ok := defs[*sid]; ok {
					shifts[i] = &def
				}
			}
			ids[i] = sid
		}
		rows := punches[id]
		ats := make([]time.Time, len(rows))
		for i, r := range rows {
			ats[i] = r.At.Time
		}
		split := splitPunches(dates, shifts, ats)
		claimed := func(r store.PunchesBetweenRow) bool {
			return slices.ContainsFunc(split, func(day []time.Time) bool { return slices.ContainsFunc(day, r.At.Time.Equal) })
		}
		// The days before and after the range only claim their punches.
		for i := 1; i < len(dates)-1; i++ {
			day := AttendanceDay{EmployeeID: id, Date: dates[i].Format(time.DateOnly), ShiftTypeID: ids[i], Own: owns[i], Punches: []Punch{}}
			for _, r := range rows {
				// A punch no shift claims still shows on its own date, so HR can see and delete it.
				if slices.ContainsFunc(split[i], r.At.Time.Equal) || (!claimed(r) && r.At.Time.In(loc).Format(time.DateOnly) == day.Date) {
					day.Punches = append(day.Punches, punchOf(r))
				}
			}
			if shifts[i] != nil {
				r := attendDay(*shifts[i], dates[i], split[i])
				day.Days, day.Late, day.Early, day.Missing = r.Days, r.Late, r.Early, r.Missing
			}
			out[id] = append(out[id], day)
		}
	}
	return out, nil
}
