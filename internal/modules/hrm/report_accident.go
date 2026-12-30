package hrm

import (
	"context"
	"errors"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// AccidentOnly are whom a legal entity insures against work accidents only, another employer paying
// the rest: D02-LT follows social insurance, so it does not list them.
type AccidentOnly struct {
	Employees []OpenPerson `json:"employees" nullable:"false"`
	Withheld  bool         `json:"withheld" doc:"There are some, whom the actor may not know of without hrm.employee.sensitive at each one's unit"`
}

// AccidentOnly reads them from the posted payroll of a month; without one there is nobody to name.
func (s *Service) AccidentOnly(ctx context.Context, entity int64, month string) (AccidentOnly, error) {
	out := AccidentOnly{Employees: []OpenPerson{}}
	start, err := reportMonthOf(month)
	if err != nil {
		return out, err
	}
	b, err := s.reportBasis(ctx, entity, start, 1)
	var refused *platform.Error
	if errors.As(err, &refused) && refused.Code == ErrReportPayrollMissing.Code {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	var ids []int64
	for id, l := range b.Months[0].Lines {
		social, accident := l.of(vn.SocialInsurance), l.of(vn.AccidentInsurance)
		if social != nil && social.Coverage == pay.CoveredElsewhere && accident != nil && accident.Coverage == pay.Covered {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := reportEmployees(ctx, ids)
	if err != nil {
		return out, err
	}
	if err := s.requireReportSensitive(ctx, rows); errors.Is(err, platform.ErrForbidden) {
		out.Withheld = true
		return out, nil
	} else if err != nil {
		return out, err
	}
	for _, r := range rows {
		out.Employees = append(out.Employees, OpenPerson{ID: r.ID, Code: r.Code, FullName: r.FullName})
	}
	return out, s.auditFacts(ctx, ids)
}
