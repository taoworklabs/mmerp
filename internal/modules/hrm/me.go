package hrm

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// The personal space: what the actor's own employee record holds. "Own" is the employee
// linked to the actor's account; no endpoint takes an employee id.

// me is the actor's own employee record: that of the job asked for, or for 0 of the one they still
// have, the first they took.
func (s *Service) me(ctx context.Context, job int64) (store.EmployeesByUserRow, error) {
	all, _, err := s.myJobs(ctx)
	switch {
	case err != nil:
		return store.EmployeesByUserRow{}, err
	case len(all) == 0:
		return store.EmployeesByUserRow{}, ErrNotAnEmployee
	case job == 0:
		return all[0], nil
	}
	if i := slices.IndexFunc(all, func(e store.EmployeesByUserRow) bool { return e.ID == job }); i >= 0 {
		return all[i], nil
	}
	return store.EmployeesByUserRow{}, platform.ErrNotFound
}

// myJobs are the profiles of the actor's account, those they still work under first, and what tells
// these apart when there are several.
func (s *Service) myJobs(ctx context.Context) ([]store.EmployeesByUserRow, []MyJob, error) {
	jobs := []MyJob{}
	actor, _ := platform.ActorFrom(ctx)
	all, err := store.EmployeesByUser.Run(ctx, pgtype.Int8{Int64: actor, Valid: true})
	if err != nil || len(all) < 2 {
		return all, jobs, err
	}
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return nil, nil, err
	}
	left := func(e store.EmployeesByUserRow) int { return boolIndex(status(e.TerminationDate, today) != "active") }
	slices.SortStableFunc(all, func(a, b store.EmployeesByUserRow) int { return left(a) - left(b) })
	for _, e := range all {
		if left(e) == 1 {
			continue
		}
		le, err := s.d.IAM.LegalEntityOf(ctx, e.OrgUnitID)
		if err != nil {
			return nil, nil, err
		}
		names, err := store.OrgUnitNames.Run(ctx, []int64{le})
		if err != nil {
			return nil, nil, err
		}
		for _, n := range names {
			jobs = append(jobs, MyJob{EmployeeID: e.ID, Code: e.Code, OrgUnitName: e.OrgUnitName, LegalEntityName: n.Name})
		}
	}
	if len(jobs) < 2 {
		jobs = []MyJob{}
	}
	return all, jobs, nil
}

// myProfiles are the actor's own employee record and the earlier ones their account has held,
// newest first.
func myProfiles(ctx context.Context) ([]int64, error) {
	actor, _ := platform.ActorFrom(ctx)
	ids, err := store.OwnProfiles.Run(ctx, actor)
	if err == nil && len(ids) == 0 {
		return nil, ErrNotAnEmployee
	}
	return ids, err
}

// MyProfile returns the actor's ordinary fields and the contract in force today.
func (s *Service) MyProfile(ctx context.Context, job int64) (MyProfile, error) {
	self, err := s.me(ctx, job)
	if err != nil {
		return MyProfile{}, err
	}
	e, err := store.GetEmployee.Run(ctx, self.ID)
	if err != nil {
		return MyProfile{}, err
	}
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return MyProfile{}, err
	}
	out := MyProfile{EmployeeID: e.ID, Code: e.Code, FullName: e.FullName, DateOfBirth: platform.DatePtr(e.DateOfBirth),
		Gender: platform.TextPtr(e.Gender), Phone: platform.TextPtr(e.Phone), Email: platform.TextPtr(e.Email), Address: platform.TextPtr(e.Address),
		OrgUnitName: e.OrgUnitName, ManagerName: platform.TextPtr(e.ManagerName), HireDate: *platform.DatePtr(e.HireDate),
		TerminationDate: platform.DatePtr(e.TerminationDate)}
	if _, out.Jobs, err = s.myJobs(ctx); err != nil {
		return MyProfile{}, err
	}
	c, err := store.CurrentContract.Run(ctx, store.CurrentContractParams{EmployeeID: e.ID, At: today, AllUnits: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err == nil {
		out.Contract = &MyContract{TypeName: c.ContractTypeName, StartDate: *platform.DatePtr(c.StartDate), EndDate: platform.DatePtr(c.EndDate)}
	}
	return out, err
}

// myDayKinds names the calendar's day kinds as the personal space shows them.
var myDayKinds = map[string]string{"weekday": "work", "weekly_off": "rest", "holiday": "holiday"}

// MyDays returns the actor's month (YYYY-MM): worked days from its timesheets that are not
// cancelled, posted leave and overtime, and the calendar of their legal entity.
func (s *Service) MyDays(ctx context.Context, month string, job int64) (MyDays, error) {
	self, err := s.me(ctx, job)
	if err != nil {
		return MyDays{}, err
	}
	start, end, err := platform.MonthPeriod(month)
	if err != nil {
		return MyDays{}, err
	}
	le, err := s.d.IAM.LegalEntityOf(ctx, self.OrgUnitID)
	if err != nil {
		return MyDays{}, err
	}
	// A leave request stays within one year, so the year's calendar places all of it.
	year := start.Time.Year()
	cal, err := workCalendar(ctx, le, fmt.Sprintf("%d-01-01", year), fmt.Sprintf("%d-12-31", year))
	if err != nil {
		return MyDays{}, err
	}
	out := MyDays{Month: month, StandardDays: cal.standardDays(start.Time, end.Time), Days: []MyDay{}, AllowedActions: []string{}}
	if employed, err := s.employedToday(ctx, self.TerminationDate); err != nil {
		return MyDays{}, err
	} else if employed && platform.ProductGate(ctx, "hrm", platform.ClassWrite) == nil {
		out.AllowedActions = append(out.AllowedActions, "check_in")
	}
	at := map[string]*MyDay{}
	for d := start.Time; !d.After(end.Time); d = d.AddDate(0, 0, 1) {
		out.Days = append(out.Days, MyDay{Date: d.Format(time.DateOnly), Kind: myDayKinds[cal.dayKind(d)], Punches: []Punch{}})
	}
	for i := range out.Days {
		at[out.Days[i].Date] = &out.Days[i]
	}

	worked, err := store.MyTimesheetLines.Run(ctx, store.MyTimesheetLinesParams{EmployeeID: self.ID, PeriodStart: start})
	if err != nil {
		return out, err
	}
	for _, w := range worked {
		d := at[*platform.DatePtr(w.Date)]
		if d == nil {
			continue
		}
		v := decimal.RequireFromString(w.Days).String()
		d.Worked, d.WorkedClosed = &v, w.Status == "posted"
	}

	leaves, err := store.MyLeaves.Run(ctx, store.MyLeavesParams{EmployeeID: self.ID, FromDate: start, ToDate: end})
	if err != nil {
		return out, err
	}
	for _, l := range leaves {
		for date, days := range halfAllocation(cal, *platform.DatePtr(l.StartDate), *platform.DatePtr(l.EndDate), decimal.RequireFromString(l.Days), l.StartHalf) {
			// ponytail: one leave per day shown; a second half-day request on the same date is left out.
			if d := at[date]; d != nil && d.Leave == nil {
				d.Leave = &MyDayLeave{TypeName: l.TypeName, Days: days.String(), Paid: l.Paid}
			}
		}
	}

	ot, err := store.MyOvertime.Run(ctx, store.MyOvertimeParams{EmployeeID: self.ID, FromDate: start, ToDate: end})
	if err != nil {
		return out, err
	}
	for _, o := range ot {
		d := at[*platform.DatePtr(o.Date)]
		sum := decimal.RequireFromString(o.Hours)
		if d.OvertimeHours != nil {
			sum = sum.Add(decimal.RequireFromString(*d.OvertimeHours))
		}
		v := sum.String()
		d.OvertimeHours = &v
	}

	loc, err := s.location(ctx)
	if err != nil {
		return out, err
	}
	from, _ := time.ParseInLocation(time.DateOnly, *platform.DatePtr(start), loc)
	to, _ := time.ParseInLocation(time.DateOnly, *platform.DatePtr(end), loc)
	punches, err := store.PunchesBetween.Run(ctx, store.PunchesBetweenParams{EmployeeIds: []int64{self.ID},
		FromAt: pgtype.Timestamptz{Time: from, Valid: true}, ToAt: pgtype.Timestamptz{Time: to.AddDate(0, 0, 1), Valid: true}})
	for _, p := range punches {
		if d := at[p.At.Time.In(loc).Format(time.DateOnly)]; d != nil {
			d.Punches = append(d.Punches, punchOf(p))
		}
	}
	return out, err
}

// MyPayslips lists the actor's payslips of posted payrolls, newest first; the read is audited.
func (s *Service) MyPayslips(ctx context.Context) ([]MyPayslipSummary, error) {
	out := []MyPayslipSummary{}
	err := platform.InTx(ctx, func(ctx context.Context) error {
		ids, err := myProfiles(ctx)
		if err != nil {
			return err
		}
		if err := s.d.Audit.RecordFor(ctx, "hrm.own_payslips_viewed", audit.Ref{Type: employeeType, ID: ids[0]}, nil); err != nil {
			return err
		}
		rows, err := store.MyPostedPayrollLines.Run(ctx, ids)
		if err != nil {
			return err
		}
		for _, r := range rows {
			l, err := openLine(ctx, r.Data)
			if err != nil {
				return err
			}
			out = append(out, MyPayslipSummary{PayrollID: r.ID, EmployeeID: r.EmployeeID, Employer: r.Employer, Kind: r.Kind, PeriodStart: *platform.DatePtr(r.PeriodStart), PayDate: *platform.DatePtr(r.PayDate), Net: l.Result.Net})
		}
		return nil
	})
	return out, err
}

// myLine is the actor's line on a posted payroll, of one of their profiles, 0 the newest on it.
func myLine(ctx context.Context, payrollID, employee int64) (store.MyPayrollLineRow, error) {
	ids, err := myProfiles(ctx)
	if err != nil {
		return store.MyPayrollLineRow{}, err
	}
	if employee != 0 {
		ids = slices.DeleteFunc(ids, func(id int64) bool { return id != employee })
	}
	r, err := store.MyPayrollLine.Run(ctx, store.MyPayrollLineParams{Ids: ids, PayrollID: payrollID})
	if errors.Is(err, pgx.ErrNoRows) {
		return r, platform.ErrNotFound
	}
	return r, err
}

// MyPayslip returns the actor's part of a posted payroll; the read is audited on the payroll.
// employee picks one of their profiles, 0 the newest on it.
func (s *Service) MyPayslip(ctx context.Context, payrollID, employee int64) (MyPayslip, error) {
	var out MyPayslip
	err := platform.InTx(ctx, func(ctx context.Context) error {
		r, err := myLine(ctx, payrollID, employee)
		if err != nil {
			return err
		}
		if err := s.d.Audit.RecordFor(ctx, "hrm.own_payslip_viewed", audit.Ref{Type: payrollType, ID: payrollID}, map[string]any{"employee_id": r.EmployeeID}); err != nil {
			return err
		}
		l, err := openLine(ctx, r.Data)
		if err != nil {
			return err
		}
		adjustments, err := s.adjustments(ctx, payrollID)
		if err != nil {
			return err
		}
		out = MyPayslip{PayrollID: payrollID, EmployeeID: r.EmployeeID, Employer: r.Employer, Number: r.Number, Kind: r.Kind, PeriodStart: *platform.DatePtr(r.PeriodStart), PayDate: *platform.DatePtr(r.PayDate), StandardDays: l.Input.StandardDays,
			PaidDays: l.Result.PaidDays.String(), OvertimeHours: l.Result.OvertimeHours.String(), Amounts: l.Result.Amounts,
			Adjustments: []PayrollAdjustmentInput{}}
		names, err := elementNames(r.Policy)
		if err != nil {
			return err
		}
		loc, err := s.locale(ctx)
		if err != nil {
			return err
		}
		out.Columns = payColumns(withEntryNames(names, l), loc, out.Amounts)
		why, err := s.reasonsOf(ctx, r.Policy)
		if err != nil {
			return err
		}
		out.Coverage = why.coverage(l, true) // their own statements
		for _, a := range adjustments {
			if a.EmployeeID == r.EmployeeID {
				out.Adjustments = append(out.Adjustments, a.PayrollAdjustmentInput)
			}
		}
		return nil
	})
	return out, err
}
