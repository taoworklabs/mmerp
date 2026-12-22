package hrm

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// WorkHistoryItem is where an employee worked, as what and under whom, over a span of days.
type WorkHistoryItem struct {
	ID           int64   `json:"id"`
	FromDate     string  `json:"from_date"`
	ToDate       *string `json:"to_date" doc:"The last day of the span; null while it goes on"`
	OrgUnitName  string  `json:"org_unit_name"`
	JobTitleName *string `json:"job_title_name"`
	ManagerCode  *string `json:"manager_code"`
	ManagerName  *string `json:"manager_name"`
}

// WorkHistory lists an employee's work history, the latest first.
func (s *Service) WorkHistory(ctx context.Context, employeeID int64) ([]WorkHistoryItem, error) {
	if _, err := s.visible(ctx, employeeID); err != nil {
		return nil, err
	}
	rows, err := store.WorkHistory.Run(ctx, employeeID)
	out := make([]WorkHistoryItem, len(rows))
	for i, r := range rows {
		out[i] = WorkHistoryItem{ID: r.ID, FromDate: *platform.DatePtr(r.FromDate), ToDate: platform.DatePtr(r.ToDate), OrgUnitName: r.OrgUnitName,
			JobTitleName: platform.TextPtr(r.JobTitleName), ManagerCode: platform.TextPtr(r.ManagerCode), ManagerName: platform.TextPtr(r.ManagerName)}
	}
	return out, err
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
