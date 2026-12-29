package hrm

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// leaving is what the actor may know of who is about to leave. Seeing an employee is not seeing
// that: a last day still to come needs hrm.termination.view at their unit. One already past is
// what their status says.
type leaving struct {
	sc    iam.Scope
	today pgtype.Date
}

func (s *Service) leaving(ctx context.Context) (leaving, error) {
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return leaving{}, err
	}
	sc, err := s.d.IAM.Scope(ctx, "hrm", PermTerminationView)
	return leaving{sc: sc, today: today}, err
}

// coming tells a last day not yet past.
func (l leaving) coming(date pgtype.Date) bool {
	return date.Valid && status(date, l.today) == "active"
}

// date is the last day of an employee of unit as the actor may read it.
func (l leaving) date(unit int64, date pgtype.Date) *string {
	if l.coming(date) && !l.sc.Has(unit) {
		return nil
	}
	return platform.DatePtr(date)
}

// who names the one a leaving payment is of, but while their last day is still to come to who may not
// know of it.
func (l leaving) who(id pgtype.Int8, code, name pgtype.Text, unit pgtype.Int8, last pgtype.Date) *PersonRef {
	if l.coming(last) && !l.sc.Has(unit.Int64) {
		return nil
	}
	return refOf(id, code, name)
}

// employeeHistoryHides keeps the last day out of the history of someone still here, a termination
// since cancelled included, for who may not know of it.
func (s *Service) employeeHistoryHides(ctx context.Context, id int64) ([]string, error) {
	e, err := s.visible(ctx, id)
	if err != nil {
		return nil, err
	}
	l, err := s.leaving(ctx)
	if err != nil || l.sc.Has(e.OrgUnitID) || status(e.TerminationDate, l.today) == "terminated" {
		return nil, err
	}
	return []string{"termination_date"}, nil
}
