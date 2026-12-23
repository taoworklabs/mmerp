package hrm

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// WorkHistoryItem is where an employee worked, as what and under whom, over a span of days.
type WorkHistoryItem struct {
	ID           int64   `json:"id"`
	FromDate     string  `json:"from_date"`
	ToDate       *string `json:"to_date" doc:"The last day of the span; null while it goes on, and for a last day employed still to come without hrm.termination.view"`
	OrgUnitID    int64   `json:"org_unit_id"`
	OrgUnitName  string  `json:"org_unit_name"`
	JobTitleID   *int64  `json:"job_title_id"`
	JobTitleName *string `json:"job_title_name"`
	ManagerID    *int64  `json:"manager_id"`
	ManagerCode  *string `json:"manager_code"`
	ManagerName  *string `json:"manager_name"`
	// The transfer it comes from; null without one or without the right to view it.
	Transfer *EmployeeTransferRef `json:"transfer"`
}

// WorkHistory lists an employee's work history, the latest first.
func (s *Service) WorkHistory(ctx context.Context, employeeID int64) ([]WorkHistoryItem, error) {
	e, err := s.visible(ctx, employeeID)
	if err != nil {
		return nil, err
	}
	l, err := s.leaving(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := store.WorkHistory.Run(ctx, employeeID)
	if err != nil {
		return nil, err
	}
	out := make([]WorkHistoryItem, len(rows))
	for i, r := range rows {
		out[i] = WorkHistoryItem{ID: r.ID, FromDate: *platform.DatePtr(r.FromDate), ToDate: platform.DatePtr(r.ToDate), OrgUnitID: r.OrgUnitID, OrgUnitName: r.OrgUnitName,
			JobTitleID: platform.Int8Ptr(r.JobTitleID), JobTitleName: platform.TextPtr(r.JobTitleName), ManagerID: platform.Int8Ptr(r.ManagerID), ManagerCode: platform.TextPtr(r.ManagerCode), ManagerName: platform.TextPtr(r.ManagerName)}
		// The latest span ends on the employee's last day.
		if i == 0 && e.TerminationDate.Valid {
			out[i].ToDate = l.date(e.OrgUnitID, e.TerminationDate)
		}
		if !r.DocumentID.Valid {
			continue
		}
		if ok, err := s.d.Record.Can(ctx, transferType, r.DocumentID.Int64, record.View); err != nil {
			return nil, err
		} else if ok {
			out[i].Transfer = &EmployeeTransferRef{ID: r.DocumentID.Int64, Number: r.DocumentNumber.String}
		}
	}
	return out, nil
}

// jobTitlesOn names the job title each employee had on date; "" for none.
func jobTitlesOn(ctx context.Context, ids []int64, date pgtype.Date) (map[int64]string, error) {
	rows, err := store.JobTitlesOn.Run(ctx, store.JobTitlesOnParams{Ids: ids, OnDate: date})
	out := make(map[int64]string, len(rows))
	for _, r := range rows {
		out[r.EmployeeID] = r.Name.String
	}
	return out, err
}
