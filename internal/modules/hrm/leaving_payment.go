package hrm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/platform"
)

var (
	// ErrNotLeft: only a posted termination dated in the period has a leaving payment.
	ErrNotLeft = &platform.Error{Status: http.StatusConflict, Code: "leaving_payment_not_left"}
	// ErrLeavingRehired: the legal entity employs them on another profile in the same month.
	ErrLeavingRehired = &platform.Error{Status: http.StatusConflict, Code: "leaving_payment_rehired"}
	// ErrLeavingExists: they have one that is not cancelled; params: payrolls.
	ErrLeavingExists = &platform.Error{Status: http.StatusConflict, Code: "leaving_payment_exists"}
	// ErrEntrySettled: a monthly payroll has something entered for someone a leaving payment paid; params: payrolls.
	ErrEntrySettled = &platform.Error{Status: http.StatusConflict, Code: "payroll_entry_settled"}
	// ErrLeavingUnsupported: the rules of the pay date do not add up the tax of a month; params: date.
	ErrLeavingUnsupported = &platform.Error{Status: http.StatusConflict, Code: "leaving_payment_unsupported"}
	// ErrSettlementBooked: the monthly payroll of the period has closed on top of it; params: payrolls.
	ErrSettlementBooked = &platform.Error{Status: http.StatusConflict, Code: "leaving_payment_booked"}
)

// payLeaving makes p the leaving payment of an employee: of the month of their last day, by the legal
// entity they leave.
func (s *Service) payLeaving(ctx context.Context, p *store.GetPayrollRow, employee int64) error {
	e, err := store.GetEmployee.Run(ctx, employee)
	if errors.Is(err, pgx.ErrNoRows) {
		return platform.ErrNotFound
	}
	if err != nil {
		return err
	}
	if p.LegalEntityID, err = s.d.IAM.LegalEntityOf(ctx, e.OrgUnitID); err != nil {
		return err
	}
	// Before anything is told of them.
	if err := s.require(ctx, PermSalaryView, p.LegalEntityID); err != nil {
		return err
	}
	if !e.TerminationDate.Valid {
		return ErrNotLeft
	}
	p.EmployeeID.Int64, p.EmployeeID.Valid = employee, true
	p.PeriodStart, p.PeriodEnd, err = platform.MonthPeriod(e.TerminationDate.Time.Format("2006-01"))
	return err
}

// settle checks who a payroll is of against the leaving payments of the period: a monthly one leaves
// out whom they paid, and refuses what is entered for them; a leaving payment needs someone who left
// in the period, not paid for it yet.
func (b *payrollBasis) settle(ctx context.Context, p store.GetPayrollRow, on []store.PayrollEmployeesRow) error {
	if b.separate() {
		return nil
	}
	settled, err := store.SettledIn.Run(ctx, store.SettledInParams{LegalEntityID: p.LegalEntityID, PeriodStart: p.PeriodStart})
	if err != nil {
		return err
	}
	for _, x := range settled {
		for _, e := range on {
			if e.ID != x.EmployeeID || x.PayrollID == p.ID {
				continue
			}
			if b.leaving() {
				return ofPayrolls(ErrSettled, []string{x.Number})
			}
			return ofPayrolls(ErrEntrySettled, []string{x.Number})
		}
		if !b.leaving() {
			b.Settled = append(b.Settled, x.PayrollID)
		}
	}
	if !b.leaving() {
		return nil
	}
	from, to := *platform.DatePtr(p.PeriodStart), platform.DatePtr(p.PeriodEnd)
	if err := closedPeriods(ctx, p.LegalEntityID, from, to); err != nil {
		return err
	}
	left, err := store.PayrollTerminations.Run(ctx, store.PayrollTerminationsParams{Ids: []int64{p.EmployeeID.Int64}, PeriodStart: p.PeriodStart, PeriodEnd: p.PeriodEnd})
	if err != nil {
		return err
	}
	if len(left) == 0 {
		return ErrNotLeft
	}
	again, err := store.OtherProfileInPeriod.Run(ctx, store.OtherProfileInPeriodParams{EmployeeID: p.EmployeeID.Int64, LegalEntityID: p.LegalEntityID,
		PeriodStart: p.PeriodStart, PeriodEnd: p.PeriodEnd})
	if err != nil || again {
		return platform.OrErr(err, ErrLeavingRehired)
	}
	return nil
}

// unitOf is the unit of the one employee of a leaving payment.
func unitOf(on []basisEmployee) int64 {
	if len(on) == 0 {
		return 0
	}
	return on[0].OrgUnitID
}

// monthCount is how many people a payroll's month insures: those on it, with those leaving payments
// paid. A leaving payment closes before that is known, and takes the last month that is.
func (s *Service) monthCount(ctx context.Context, b payrollBasis, in []vn.PayInput, ids []int64, last []string) (headcount, error) {
	if b.leaving() {
		months, err := monthsOf(ctx, b.LegalEntity)
		if err != nil {
			return headcount{}, err
		}
		for m, i := dayOf(b.Start).AddDate(0, -1, 0), 0; i < 12; m, i = m.AddDate(0, -1, 0), i+1 {
			if c, ok := months.count(m.Format(time.DateOnly)); ok {
				return c, nil
			}
		}
	}
	for _, id := range b.Settled {
		rows, err := store.PayrollLines.Run(ctx, id)
		if err != nil {
			return headcount{}, err
		}
		for _, r := range rows {
			l, err := openLine(ctx, r.Data)
			if err != nil {
				return headcount{}, err
			}
			in, ids, last = append(in[:len(in):len(in)], l.Input), append(ids[:len(ids):len(ids)], r.EmployeeID), append(last[:len(last):len(last)], l.Last)
		}
	}
	return counted(ctx, b.policy, in, ids, last, b.End)
}

// ofLeaving adds whom a leaving payment is of, or whom those of the period paid, as far as the actor
// may know who leaves.
func (s *Service) ofLeaving(ctx context.Context, p store.GetPayrollRow, out *Payroll) error {
	l, err := s.leaving(ctx)
	if err != nil || p.Kind == payrollSeparate {
		return err
	}
	if p.Kind == payrollLeaving {
		e, err := store.GetEmployee.Run(ctx, p.EmployeeID.Int64)
		if err == nil && (!l.coming(e.TerminationDate) || l.sc.Has(e.OrgUnitID)) {
			out.Employee = &PersonRef{ID: e.ID, Code: e.Code, FullName: e.FullName}
		}
		return err
	}
	rows, err := store.LeavingPayments.Run(ctx, p.Settled)
	if err != nil {
		return err
	}
	own, err := classesOf(ctx, p.Headcount)
	if err != nil {
		return err
	}
	for _, x := range rows {
		day := l.date(x.OrgUnitID, x.TerminationDate)
		if day == nil {
			continue
		}
		then, err := classesOf(ctx, x.Headcount)
		if err != nil {
			return err
		}
		out.Settled = append(out.Settled, SettledEmployee{Employee: PersonRef{ID: x.EmployeeID, Code: x.Code, FullName: x.FullName}, LastDay: *day,
			PayrollID: x.ID, Number: x.Number, PayDate: *platform.DatePtr(x.PayDate), OtherRate: own != "" && then != "" && own != then})
	}
	return nil
}

// classesOf is what a payroll made of its legal entity, empty when its rules turned on nothing of it.
func classesOf(ctx context.Context, sealed []byte) (string, error) {
	if sealed == nil {
		return "", nil
	}
	raw, err := platform.Decrypt(ctx, headcountAAD, sealed)
	if err != nil {
		return "", err
	}
	var c headcount
	err = json.Unmarshal(raw, &c)
	return c.classes(), err
}

// payWithin is how many working days after the last day the law gives to pay all that is owed.
const payWithin = 14

// payBy is the day someone whose last day is given is to be paid by, on their legal entity's calendar.
func payBy(ctx context.Context, legalEntity int64, last time.Time) (string, error) {
	// Far enough for any week with a working day in it.
	cal, err := workCalendar(ctx, legalEntity, last.Format(time.DateOnly), last.AddDate(0, 6, 0).Format(time.DateOnly))
	if err != nil {
		return "", err
	}
	day := last
	for n := 0; n < payWithin && day.Before(last.AddDate(0, 6, 0)); {
		if day = day.AddDate(0, 0, 1); !cal.weeklyOff(day) && !cal.holiday(day) {
			n++
		}
	}
	return day.Format(time.DateOnly), nil
}

// leavingPay is what becomes of the last month's pay of a termination in force, and what the actor may
// do for it.
func (s *Service) leavingPay(ctx context.Context, d record.Doc, r store.GetTerminationRow) (*LeavingPay, error) {
	last := dayOf(d.Date)
	start := pgDate(time.Date(last.Year(), last.Month(), 1, 0, 0, 0, 0, time.UTC))
	out := &LeavingPay{Extended: r.Reason == "restructuring" || r.Reason == "employer_ceased", AllowedActions: []string{}}
	who := pgtype.Int8{Int64: r.EmployeeID, Valid: true}
	var err error
	if out.PayBy, err = payBy(ctx, d.LegalEntityID, last); err != nil {
		return nil, err
	}
	paid, err := store.LastMonthPaidBy.Run(ctx, store.LastMonthPaidByParams{PeriodStart: start, LegalEntityID: d.LegalEntityID, EmployeeID: who})
	if err != nil {
		return nil, err
	}
	sees, err := s.allowed(ctx, PermPayrollView, d.LegalEntityID)
	if err != nil {
		return nil, err
	}
	if sees {
		for _, p := range paid {
			out.Payroll = &LeavingDocument{ID: p.ID, Number: p.Number, Status: p.Status, Own: p.Kind == payrollLeaving, PayDate: platform.DatePtr(p.PayDate)}
		}
	}
	closed, err := store.PostedPayroll.Run(ctx, store.PostedPayrollParams{LegalEntityID: d.LegalEntityID, PeriodStart: start})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	open := !closed.Valid && len(paid) == 0
	at, err := store.PlaceOn.Run(ctx, store.PlaceOnParams{EmployeeID: r.EmployeeID, OnDate: pgDate(start.Time.AddDate(0, 1, -1))})
	if err != nil {
		return nil, err
	}
	sheets, err := store.TimesheetsOf.Run(ctx, store.TimesheetsOfParams{PeriodStart: start, EmployeeID: who, OrgUnitID: at.OrgUnitID})
	if err != nil {
		return nil, err
	}
	// Their own does; of the units', the one they end the month on, and any that has days of theirs.
	ready := len(sheets) > 0 && sheets[0].Own && sheets[0].Status == string(record.Posted)
	if len(sheets) > 0 && !sheets[0].Own {
		ready = slices.ContainsFunc(sheets, func(x store.TimesheetsOfRow) bool { return x.OrgUnitID == at.OrgUnitID }) &&
			!slices.ContainsFunc(sheets, func(x store.TimesheetsOfRow) bool { return x.Status != string(record.Posted) })
	}
	if len(sheets) > 0 {
		x := sheets[0]
		// After a move it may be another unit's than theirs.
		if ok, err := s.allowed(ctx, PermTimesheetView, x.OrgUnitID); err != nil {
			return nil, err
		} else if ok {
			out.Timesheet = &LeavingDocument{ID: x.ID, Number: x.Number, Status: x.Status, Own: x.Own}
		}
	}
	if !open {
		return out, nil
	}
	if !ready && (len(sheets) == 0 || !sheets[0].Own) {
		if ok, err := s.allowed(ctx, PermTimesheetEdit, at.OrgUnitID); err != nil {
			return nil, err
		} else if ok {
			out.AllowedActions = append(out.AllowedActions, "timesheet")
		}
	}
	for _, perm := range []string{PermPayrollEdit, PermSalaryView} {
		if ok, err := s.allowed(ctx, perm, d.LegalEntityID); err != nil || !ok {
			return out, err
		}
	}
	if ready {
		out.AllowedActions = append(out.AllowedActions, "pay")
	}
	return out, nil
}

// linesOf are the lines of the leaving payments a monthly payroll was computed around: the month's cost
// and its ledger have them, though the payroll does not pay them.
func (s *Service) linesOf(ctx context.Context, payments []int64) ([]PayrollLine, error) {
	var out []PayrollLine
	for _, id := range payments {
		lines, err := s.payrollLines(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, lines...)
	}
	return out, nil
}

func (b payrollBasis) settledIDs() []int64 {
	if b.Settled == nil {
		return []int64{}
	}
	return b.Settled
}

// payrollSubjects is the account a leaving payment pays, which does not approve it.
func (s *Service) payrollSubjects(ctx context.Context, id int64) ([]int64, error) {
	p, err := store.GetPayroll.Run(ctx, id)
	if err != nil {
		return nil, err
	}
	return accountOf(ctx, p.EmployeeID)
}

// timesheetSubjects is the same of a timesheet of one person.
func (s *Service) timesheetSubjects(ctx context.Context, id int64) ([]int64, error) {
	t, err := store.GetTimesheet.Run(ctx, id)
	if err != nil {
		return nil, err
	}
	return accountOf(ctx, t.EmployeeID)
}

func accountOf(ctx context.Context, employee pgtype.Int8) ([]int64, error) {
	if !employee.Valid {
		return nil, nil
	}
	e, err := store.GetEmployee.Run(ctx, employee.Int64)
	// Hired again, their account is on the newer profile.
	return append(subjectOf(e.UserID), subjectOf(e.FormerUserID)...), err
}
