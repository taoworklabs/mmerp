package hrm

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// ErrSettled: a leaving payment has paid someone's period on what would change; params: payrolls.
var ErrSettled = &platform.Error{Status: http.StatusConflict, Code: "payroll_employee_settled"}

// checkPayrollPeriods refuses a change to what everyone's pay reads, such as the work calendar, in a
// range [from, to] (to nil: open-ended) that overlaps a closed payroll period of the legal entity, or
// one a leaving payment has closed for someone.
func checkPayrollPeriods(ctx context.Context, legalEntity int64, from string, to *string) error {
	if err := checkClosedPeriods(ctx, legalEntity, from, to); err != nil {
		return err
	}
	return checkSettled(ctx, legalEntity, pgtype.Int8{}, from, to)
}

// checkEmployeePeriods is checkPayrollPeriods for a document of one employee: what a leaving payment
// has closed for others is no matter.
func checkEmployeePeriods(ctx context.Context, legalEntity, employee int64, from string, to *string) error {
	if err := checkClosedPeriods(ctx, legalEntity, from, to); err != nil {
		return err
	}
	return checkSettled(ctx, legalEntity, pgtype.Int8{Int64: employee, Valid: true}, from, to)
}

func checkSettled(ctx context.Context, legalEntity int64, employee pgtype.Int8, from string, to *string) error {
	rows, err := store.Settlements.Run(ctx, store.SettlementsParams{LegalEntityID: legalEntity, EmployeeID: employee, FromDate: platform.NullDate(&from), ToDate: platform.NullDate(to)})
	if err != nil || len(rows) == 0 {
		return err
	}
	numbers := make([]string, len(rows))
	for i, r := range rows {
		numbers[i] = r.Number
	}
	return ofPayrolls(ErrSettled, numbers)
}

// checkClosedPeriods refuses a range that overlaps a period the legal entity's monthly payroll closed.
// It holds the legal entity's payroll lock FOR SHARE until commit, so the set of closed periods, and
// of leaving payments, cannot change under the caller.
func checkClosedPeriods(ctx context.Context, legalEntity int64, from string, to *string) error {
	if err := sharePayrollLock(ctx, legalEntity); err != nil {
		return err
	}
	return closedPeriods(ctx, legalEntity, from, to)
}

func closedPeriods(ctx context.Context, legalEntity int64, from string, to *string) error {
	rows, err := store.ClosedPeriods.Run(ctx, store.ClosedPeriodsParams{LegalEntityID: legalEntity, FromDate: platform.NullDate(&from), ToDate: platform.NullDate(to)})
	if err != nil || len(rows) == 0 {
		return err
	}
	periods := make([]Period, len(rows))
	for i, r := range rows {
		periods[i] = Period{Start: *platform.DatePtr(r.PeriodStart), End: *platform.DatePtr(r.PeriodEnd)}
	}
	return periodClosed(periods)
}

// checkPaidPeriods is checkClosedPeriods for what goes by the pay date: it refuses while a
// closed payroll was paid within [from, to], whether or not it is the one that closed its period.
func checkPaidPeriods(ctx context.Context, legalEntity int64, from string, to *string) error {
	if err := sharePayrollLock(ctx, legalEntity); err != nil {
		return err
	}
	rows, err := store.ClosedPeriodsPaid.Run(ctx, store.ClosedPeriodsPaidParams{LegalEntityID: legalEntity, FromDate: platform.NullDate(&from), ToDate: platform.NullDate(to)})
	if err != nil || len(rows) == 0 {
		return err
	}
	periods := make([]Period, len(rows))
	for i, r := range rows {
		periods[i] = Period{Start: *platform.DatePtr(r.PeriodStart), End: *platform.DatePtr(r.PeriodEnd)}
	}
	return periodClosed(periods)
}

func periodClosed(periods []Period) error {
	return &platform.Error{Status: http.StatusConflict, Code: "payroll_period_closed", Params: map[string]any{"periods": periods}}
}

// sharePayrollLock keeps the legal entity's payrolls from closing until the transaction ends.
func sharePayrollLock(ctx context.Context, legalEntity int64) error {
	if err := store.EnsurePayrollLock.Run(ctx, legalEntity); err != nil {
		return err
	}
	return store.SharePayrollLock.Run(ctx, legalEntity)
}
