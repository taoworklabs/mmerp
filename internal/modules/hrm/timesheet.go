package hrm

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// timesheetTransition keeps posting and cancelling out of closed payroll periods; a
// cancelled timesheet frees its unit and period for a new one.
func (s *Service) timesheetTransition(ctx context.Context, d record.Doc, from record.Status) error {
	if _, ok := payrollEffect(d, from); !ok {
		return nil
	}
	t, err := store.GetTimesheet.Run(ctx, d.ID)
	if err != nil {
		return err
	}
	start, end := *platform.DatePtr(t.PeriodStart), platform.DatePtr(t.PeriodEnd)
	if t.EmployeeID.Valid {
		err = checkEmployeePeriods(ctx, d.LegalEntityID, t.EmployeeID.Int64, start, end)
	} else {
		err = checkUnitTimesheet(ctx, d, start, end)
	}
	if err != nil {
		return err
	}
	if d.Status == record.Cancelled {
		return store.DeactivateTimesheet.Run(ctx, d.ID)
	}
	return nil
}

// checkUnitTimesheet refuses to change a unit's timesheet its period was paid on, for all or for one.
func checkUnitTimesheet(ctx context.Context, d record.Doc, from string, to *string) error {
	if err := checkClosedPeriods(ctx, d.LegalEntityID, from, to); err != nil {
		return err
	}
	rows, err := store.SettledOnTimesheet.Run(ctx, d.ID)
	if err != nil || len(rows) == 0 {
		return err
	}
	numbers := make([]string, len(rows))
	for i, r := range rows {
		numbers[i] = r.Number
	}
	return ofPayrolls(ErrSettled, numbers)
}

// TimesheetActions lists what the actor may do before picking a timesheet: create.
func (s *Service) TimesheetActions(ctx context.Context) ([]string, error) {
	return s.d.Record.TypeActions(ctx, timesheetType)
}

// Timesheets lists the timesheets of the org units in the actor's scope, latest period first.
func (s *Service) Timesheets(ctx context.Context, f TimesheetFilter) (TimesheetList, error) {
	out := TimesheetList{Items: []TimesheetListItem{}}
	sc, err := s.d.IAM.DataScope(ctx, "hrm", PermTimesheetView)
	if err != nil {
		return out, err
	}
	var start pgtype.Date
	if f.Month != "" {
		if start, _, err = platform.MonthPeriod(f.Month); err != nil {
			return out, err
		}
	}
	page, err := timesheetList.Run(ctx, timesheetQuery(sc, f, start))
	if err != nil {
		return out, err
	}
	out.Total = page.Total
	for _, r := range page.Items {
		out.Items = append(out.Items, TimesheetListItem{
			ID: r.ID, Number: r.Number, Status: r.Status, OrgUnitID: r.OrgUnitID, OrgUnitName: r.OrgUnitName,
			Employee:    refOf(r.EmployeeID, r.EmployeeCode, r.EmployeeName),
			PeriodStart: *platform.DatePtr(r.PeriodStart), PeriodEnd: *platform.DatePtr(r.PeriodEnd),
		})
	}
	return out, nil
}

// Timesheet returns a timesheet with its grid; one the actor may not view does not exist.
func (s *Service) Timesheet(ctx context.Context, id int64) (Timesheet, error) {
	d, err := s.d.Record.Read(ctx, record.Ref{Type: timesheetType, ID: id})
	if err != nil {
		return Timesheet{}, err
	}
	t, err := store.GetTimesheet.Run(ctx, id)
	if err != nil {
		return Timesheet{}, err
	}
	actions, err := s.d.Record.Actions(ctx, d)
	if err != nil {
		return Timesheet{}, err
	}
	// Importing replaces the lines of a draft: whoever may edit it may import into it.
	if slices.Contains(actions, "edit") {
		actions = append(actions, "import", "fill")
	}
	emps, err := s.timesheetEmployees(ctx, t)
	if err != nil {
		return Timesheet{}, err
	}
	lines, err := timesheetLines(ctx, id)
	if err != nil {
		return Timesheet{}, err
	}
	start, end := *platform.DatePtr(t.PeriodStart), *platform.DatePtr(t.PeriodEnd)
	cal, err := workCalendar(ctx, d.LegalEntityID, start, end)
	if err != nil {
		return Timesheet{}, err
	}
	apart := []ApartEmployee{}
	if !t.EmployeeID.Valid {
		rows, err := store.ApartFromUnit.Run(ctx, store.ApartFromUnitParams{PeriodStart: t.PeriodStart, PeriodEnd: t.PeriodEnd, OrgUnitID: t.OrgUnitID})
		if err != nil {
			return Timesheet{}, err
		}
		for _, r := range rows {
			x := ApartEmployee{Employee: PersonRef{ID: r.EmployeeID, Code: r.Code, FullName: r.FullName}}
			if r.ID.Valid {
				x.Timesheet = &LeavingDocument{ID: r.ID.Int64, Number: r.Number.String, Status: r.Status.String, Own: true}
			}
			apart = append(apart, x)
		}
	}
	warnings, err := timesheetWarnings(ctx, cal, t, emps, lines)
	return Timesheet{
		ID: id, Number: d.Number, Status: string(d.Status), Version: d.Version, OrgUnitID: t.OrgUnitID, OrgUnitName: t.OrgUnitName,
		Employee: refOf(t.EmployeeID, t.EmployeeCode, t.EmployeeName), PeriodStart: start, PeriodEnd: end, Employees: emps, Lines: lines,
		OffDays: cal.offDays(t.PeriodStart.Time, t.PeriodEnd.Time), Warnings: warnings, Apart: apart, AllowedActions: actions,
	}, err
}

// timesheetWarnings flags the lines the payroll treats differently from what they say: work
// on a day off earns nothing without an overtime request, and work on a day of approved leave
// earns nothing on top of the leave, which has already taken the balance.
func timesheetWarnings(ctx context.Context, cal calendar, t store.GetTimesheetRow, emps []TimesheetEmployee, lines []TimesheetLine) ([]TimesheetWarning, error) {
	ids := make([]int64, len(emps))
	for i, e := range emps {
		ids[i] = e.ID
	}
	rows, err := store.PayrollLeaves.Run(ctx, store.PayrollLeavesParams{Ids: ids, PeriodStart: t.PeriodStart, PeriodEnd: t.PeriodEnd})
	if err != nil {
		return nil, err
	}
	leaves := make([]basisLeave, len(rows))
	for i, r := range rows {
		leaves[i] = basisLeave{EmployeeID: r.EmployeeID, Start: *platform.DatePtr(r.StartDate), End: *platform.DatePtr(r.EndDate), Days: decimal.RequireFromString(r.Days), StartHalf: r.StartHalf}
	}
	onLeave := map[int64]map[string]decimal.Decimal{}
	out := []TimesheetWarning{}
	for _, l := range lines {
		day := dayOf(l.Date)
		code := ""
		switch {
		case cal.weeklyOff(day) || cal.holiday(day):
			code = "work_on_day_off"
		default:
			if onLeave[l.EmployeeID] == nil {
				onLeave[l.EmployeeID] = leaveOn(cal, leaves, l.EmployeeID, false)
			}
			if onLeave[l.EmployeeID][l.Date].IsPositive() {
				code = "work_on_leave_day"
			}
		}
		if code != "" {
			out = append(out, TimesheetWarning{EmployeeID: l.EmployeeID, Date: l.Date, Code: code})
		}
	}
	return out, nil
}

// CreateTimesheet adds a draft for an org unit and month, empty, or for one person who leaves in it,
// with the days other timesheets already have of them.
func (s *Service) CreateTimesheet(ctx context.Context, in NewTimesheet) (int64, error) {
	start, end, err := platform.MonthPeriod(in.Month)
	if err != nil {
		return 0, err
	}
	var id int64
	err = platform.InTx(ctx, func(ctx context.Context) error {
		if in.EmployeeID != 0 {
			if in.OrgUnitID, err = s.ownTimesheetUnit(ctx, in.EmployeeID, start, end); err != nil {
				return err
			}
		}
		d, err := s.d.Record.Create(ctx, timesheetType, record.Header{Date: *platform.DatePtr(end), OrgUnitID: in.OrgUnitID, RequestID: in.RequestID})
		id = d.ID
		if err != nil || d.Reused {
			return err
		}
		own := pgtype.Int8{Int64: in.EmployeeID, Valid: in.EmployeeID != 0}
		if err := store.CreateTimesheet.Run(ctx, store.CreateTimesheetParams{ID: id, OrgUnitID: in.OrgUnitID, PeriodStart: start, PeriodEnd: end, EmployeeID: own}); err != nil || !own.Valid {
			return err
		}
		if err := store.MarkOwnTimesheet.Run(ctx, store.MarkOwnTimesheetParams{EmployeeID: in.EmployeeID, PeriodStart: start}); err != nil {
			return err
		}
		e, err := store.GetEmployee.Run(ctx, in.EmployeeID)
		if err != nil {
			return err
		}
		return store.CopyTimesheetLines.Run(ctx, store.CopyTimesheetLinesParams{TimesheetID: id, EmployeeID: in.EmployeeID, PeriodStart: start, LastDay: e.TerminationDate})
	})
	return id, err
}

// ownTimesheetUnit is the unit whose timesheet someone leaving in a period would be on: the one their
// own is filed under. It is refused once that one is posted, which pays them as it is. Who had one for
// the period gets another whatever has become of their leaving: no other timesheet counts for them.
func (s *Service) ownTimesheetUnit(ctx context.Context, employee int64, start, end pgtype.Date) (int64, error) {
	e, err := s.visible(ctx, employee)
	if err != nil {
		return 0, err
	}
	// Who keeps timesheets may know who leaves, nobody else.
	if err := s.require(ctx, PermTimesheetEdit, e.OrgUnitID); err != nil {
		return 0, err
	}
	at, err := store.PlaceOn.Run(ctx, store.PlaceOnParams{EmployeeID: employee, OnDate: end})
	if err != nil {
		return 0, err
	}
	if had, err := store.HasOwnTimesheets.Run(ctx, store.HasOwnTimesheetsParams{EmployeeID: employee, PeriodStart: start}); err != nil || had {
		return at.OrgUnitID, err
	}
	if !e.TerminationDate.Valid || e.TerminationDate.Time.Before(start.Time) || e.TerminationDate.Time.After(end.Time) {
		return 0, ErrTimesheetNotLeaving
	}
	posted, err := store.PostedTimesheetOver.Run(ctx, store.PostedTimesheetOverParams{OrgUnitID: at.OrgUnitID, PeriodStart: start, EmployeeID: employee})
	if err != nil || posted {
		return 0, platform.OrErr(err, ErrTimesheetExists)
	}
	return at.OrgUnitID, nil
}

// refOf is who a row is of alone, null for none.
func refOf(id pgtype.Int8, code, name pgtype.Text) *PersonRef {
	if !id.Valid {
		return nil
	}
	return &PersonRef{ID: id.Int64, Code: code.String, FullName: name.String}
}

// SaveTimesheet replaces a draft's period and all its lines, at the version the actor saw.
func (s *Service) SaveTimesheet(ctx context.Context, id int64, in TimesheetUpdate) error {
	start, end, err := platform.MonthPeriod(in.Month)
	if err != nil {
		return err
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.d.Record.Read(ctx, record.Ref{Type: timesheetType, ID: id}); err != nil {
			return err
		}
		t, err := store.GetTimesheet.Run(ctx, id)
		if err != nil {
			return err
		}
		if t.EmployeeID.Valid && !t.PeriodStart.Time.Equal(start.Time) {
			return ErrTimesheetNotLeaving // the month they leave in is the only one
		}
		if _, err := s.d.Record.Edit(ctx, record.Ref{Type: timesheetType, ID: id}, in.Version,
			record.Header{Date: *platform.DatePtr(end), OrgUnitID: t.OrgUnitID}); err != nil {
			return err
		}
		t.PeriodStart, t.PeriodEnd = start, end
		emps, err := s.timesheetEmployees(ctx, t)
		if err != nil {
			return err
		}
		p := store.InsertTimesheetLinesParams{TimesheetID: id}
		if p.EmployeeIds, p.Dates, p.Days, err = checkLines(t, emps, in.Lines); err != nil {
			return err
		}
		if err := store.UpdateTimesheetPeriod.Run(ctx, store.UpdateTimesheetPeriodParams{ID: id, PeriodStart: start, PeriodEnd: end}); err != nil {
			return err
		}
		if err := store.DeleteTimesheetLines.Run(ctx, id); err != nil {
			return err
		}
		if err := store.InsertTimesheetLines.Run(ctx, p); err != nil {
			return err
		}
		return s.d.Audit.RecordFor(ctx, "hrm.timesheet_saved", audit.Ref{Type: timesheetType, ID: id},
			map[string]any{"month": in.Month, "lines": len(in.Lines)})
	})
}

// FillTimesheet replaces the lines of the unit's employees at the end of the period with what their shifts and
// punches give, at the version the actor saw. Lines of employees who left the unit by then stay,
// and a day an employee has on another timesheet of the period is left out, so a mid-month
// move is not counted twice.
func (s *Service) FillTimesheet(ctx context.Context, id int64, version int32) error {
	return platform.InTx(ctx, func(ctx context.Context) error {
		d, err := s.d.Record.Read(ctx, record.Ref{Type: timesheetType, ID: id})
		if err != nil {
			return err
		}
		t, err := store.GetTimesheet.Run(ctx, id)
		if err != nil {
			return err
		}
		if _, err := s.d.Record.Edit(ctx, record.Ref{Type: timesheetType, ID: id}, version,
			record.Header{Date: *platform.DatePtr(t.PeriodEnd), OrgUnitID: t.OrgUnitID}); err != nil {
			return err
		}
		current, err := store.AttendanceEmployees.Run(ctx, store.AttendanceEmployeesParams{OrgUnitID: t.OrgUnitID, PeriodStart: t.PeriodStart, PeriodEnd: t.PeriodEnd})
		if err != nil {
			return err
		}
		if current, err = onTimesheet(ctx, t, current); err != nil {
			return err
		}
		ids := make([]int64, len(current))
		employed := map[int64][2]string{}
		for i, e := range current {
			ids[i] = e.ID
			term := "9999-12-31"
			if e.TerminationDate.Valid {
				term = *platform.DatePtr(e.TerminationDate)
			}
			employed[e.ID] = [2]string{*platform.DatePtr(e.HireDate), term}
		}
		start, end := *platform.DatePtr(t.PeriodStart), *platform.DatePtr(t.PeriodEnd)
		cal, err := workCalendar(ctx, d.LegalEntityID, start, end)
		if err != nil {
			return err
		}
		// One's own timesheet goes before every other.
		var elsewhere []store.LinesElsewhereRow
		if !t.EmployeeID.Valid {
			elsewhere, err = store.LinesElsewhere.Run(ctx, store.LinesElsewhereParams{PeriodStart: t.PeriodStart, TimesheetID: id, EmployeeIds: ids})
		}
		if err != nil {
			return err
		}
		taken := map[TimesheetLine]bool{}
		for _, l := range elsewhere {
			taken[TimesheetLine{EmployeeID: l.EmployeeID, Date: *platform.DatePtr(l.Date)}] = true
		}
		days, err := s.attendanceDays(ctx, ids, start, end)
		if err != nil {
			return err
		}
		var lines []TimesheetLine
		for _, eid := range ids {
			for _, day := range days[eid] {
				date, _ := time.Parse(time.DateOnly, day.Date)
				span := employed[eid]
				if day.Days == "" || cal.weeklyOff(date) || cal.holiday(date) || day.Date < span[0] || day.Date > span[1] ||
					taken[TimesheetLine{EmployeeID: eid, Date: day.Date}] {
					continue
				}
				lines = append(lines, TimesheetLine{EmployeeID: eid, Date: day.Date, Days: day.Days})
			}
		}
		emps, err := s.timesheetEmployees(ctx, t)
		if err != nil {
			return err
		}
		p := store.InsertTimesheetLinesParams{TimesheetID: id}
		if p.EmployeeIds, p.Dates, p.Days, err = checkLines(t, emps, lines); err != nil {
			return err
		}
		if err := store.DeleteTimesheetLinesOf.Run(ctx, store.DeleteTimesheetLinesOfParams{TimesheetID: id, EmployeeIds: ids}); err != nil {
			return err
		}
		if err := store.InsertTimesheetLines.Run(ctx, p); err != nil {
			return err
		}
		return s.d.Audit.RecordFor(ctx, "hrm.timesheet_filled", audit.Ref{Type: timesheetType, ID: id}, map[string]any{"lines": len(lines)})
	})
}

// onTimesheet keeps of the unit's employees those its timesheet is of: the one whose own it is, or
// everyone without one of their own.
func onTimesheet(ctx context.Context, t store.GetTimesheetRow, unit []store.AttendanceEmployeesRow) ([]store.AttendanceEmployeesRow, error) {
	if t.EmployeeID.Valid {
		// Wherever they have moved since it was filed.
		e, err := store.GetEmployee.Run(ctx, t.EmployeeID.Int64)
		return []store.AttendanceEmployeesRow{{ID: e.ID, Code: e.Code, FullName: e.FullName, HireDate: e.HireDate, TerminationDate: e.TerminationDate}}, err
	}
	ids := make([]int64, len(unit))
	for i, e := range unit {
		ids[i] = e.ID
	}
	own, err := store.OwnTimesheets.Run(ctx, store.OwnTimesheetsParams{PeriodStart: t.PeriodStart, Ids: ids})
	return slices.DeleteFunc(unit, func(e store.AttendanceEmployeesRow) bool {
		return slices.ContainsFunc(own, func(o store.OwnTimesheetsRow) bool { return o.EmployeeID == e.ID })
	}), err
}

func deleteTimesheet(ctx context.Context, id int64) error {
	return store.DeleteTimesheet.Run(ctx, id)
}

func (s *Service) timesheetEmployees(ctx context.Context, t store.GetTimesheetRow) ([]TimesheetEmployee, error) {
	rows, err := store.TimesheetEmployees.Run(ctx, store.TimesheetEmployeesParams{
		OrgUnitID: t.OrgUnitID, PeriodStart: t.PeriodStart, PeriodEnd: t.PeriodEnd, TimesheetID: t.ID, EmployeeID: t.EmployeeID,
	})
	out := make([]TimesheetEmployee, len(rows))
	for i, r := range rows {
		out[i] = TimesheetEmployee{ID: r.ID, Code: r.Code, FullName: r.FullName, HireDate: *platform.DatePtr(r.HireDate), TerminationDate: platform.DatePtr(r.TerminationDate)}
	}
	return out, err
}

func timesheetLines(ctx context.Context, id int64) ([]TimesheetLine, error) {
	rows, err := store.TimesheetLines.Run(ctx, id)
	out := make([]TimesheetLine, len(rows))
	for i, r := range rows {
		out[i] = TimesheetLine{EmployeeID: r.EmployeeID, Date: *platform.DatePtr(r.Date), Days: platform.PlainDecimal(r.Days)}
	}
	return out, err
}

var half, one = decimal.RequireFromString("0.5"), decimal.NewFromInt(1)

// lineProblem names what is wrong with e working days (ok: a number was read) on date
// of the period, or "" when nothing is; the API and the import share it.
func lineProblem(e TimesheetEmployee, date string, days decimal.Decimal, ok bool) string {
	switch {
	case !ok || (!days.Equal(half) && !days.Equal(one)):
		return "invalid_timesheet_days"
	case date < e.HireDate || (e.TerminationDate != nil && date > *e.TerminationDate):
		return "timesheet_date_outside_employment"
	}
	return ""
}

// checkLines keeps each line inside the period, on an employee of the grid while
// employed, at a half or a full day, once per employee and day.
func checkLines(t store.GetTimesheetRow, emps []TimesheetEmployee, lines []TimesheetLine) ([]int64, []pgtype.Date, []string, error) {
	byID := make(map[int64]TimesheetEmployee, len(emps))
	for _, e := range emps {
		byID[e.ID] = e
	}
	start, end := *platform.DatePtr(t.PeriodStart), *platform.DatePtr(t.PeriodEnd)
	seen := map[TimesheetLine]bool{}
	ids, dates, days := make([]int64, len(lines)), make([]pgtype.Date, len(lines)), make([]string, len(lines))
	for i, l := range lines {
		date, err := time.Parse(time.DateOnly, l.Date)
		if err != nil || l.Date < start || l.Date > end {
			return nil, nil, nil, errTimesheetLine("timesheet_date_outside_period", l)
		}
		e, ok := byID[l.EmployeeID]
		if !ok {
			return nil, nil, nil, errTimesheetLine("timesheet_employee_not_in_unit", l)
		}
		d, ok := record.ParseNumber(l.Days)
		if code := lineProblem(e, l.Date, d, ok); code != "" {
			return nil, nil, nil, errTimesheetLine(code, l)
		}
		key := TimesheetLine{EmployeeID: l.EmployeeID, Date: l.Date}
		if seen[key] {
			return nil, nil, nil, errTimesheetLine("timesheet_line_duplicate", l)
		}
		seen[key] = true
		ids[i], dates[i], days[i] = l.EmployeeID, pgtype.Date{Time: date, Valid: true}, d.String()
	}
	return ids, dates, days, nil
}
