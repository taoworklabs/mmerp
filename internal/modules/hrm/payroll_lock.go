package hrm

import (
	"context"
	"net/http"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// checkPayrollPeriods refuses a change to a source document whose affected range
// [from, to] (to nil: open-ended) overlaps a closed payroll period of the legal entity.
// It holds the legal entity's payroll lock FOR SHARE until commit, so the set of
// closed periods cannot change under the caller.
func checkPayrollPeriods(ctx context.Context, legalEntity int64, from string, to *string) error {
	if err := sharePayrollLock(ctx, legalEntity); err != nil {
		return err
	}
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

// checkPaidPeriods is checkPayrollPeriods for what goes by the pay date: it refuses while a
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
