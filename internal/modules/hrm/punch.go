package hrm

import (
	"context"
	"errors"
	"net/netip"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/setting"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// netipUnspecified stands for a request without a known address: no listed network holds it.
var netipUnspecified = netip.IPv4Unspecified()

// AddPunch records a punch HR enters for an employee.
func (s *Service) AddPunch(ctx context.Context, employeeID int64, at time.Time) (int64, error) {
	if err := s.requireShiftEdit(ctx, employeeID); err != nil {
		return 0, err
	}
	var id int64
	err := platform.InTx(ctx, func(ctx context.Context) error {
		var err error
		if id, err = insertPunch(ctx, employeeID, at, "manual", platform.Client{}); err != nil {
			return err
		}
		return s.d.Audit.RecordFor(ctx, "hrm.punch_added", audit.Ref{Type: employeeType, ID: employeeID}, map[string]any{"id": id, "at": at})
	})
	return id, err
}

// DeletePunch removes a punch of any source; punches are never edited.
func (s *Service) DeletePunch(ctx context.Context, id int64) error {
	p, err := store.GetPunch.Run(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return platform.ErrNotFound
	}
	if err != nil {
		return err
	}
	if err := s.requireShiftEdit(ctx, p.EmployeeID); err != nil {
		return err
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		if err := store.DeletePunch.Run(ctx, id); err != nil {
			return err
		}
		return s.d.Audit.RecordFor(ctx, "hrm.punch_deleted", audit.Ref{Type: employeeType, ID: p.EmployeeID},
			map[string]any{"id": id, "at": p.At.Time, "source": p.Source})
	})
}

// CheckIn records the actor's own punch now, from where the request came. The row is the
// record; it is not audited.
func (s *Service) CheckIn(ctx context.Context, job int64) (Punch, error) {
	self, err := s.me(ctx, job)
	if err != nil {
		return Punch{}, err
	}
	if employed, err := s.employedToday(ctx, self.TerminationDate); err != nil {
		return Punch{}, err
	} else if !employed {
		return Punch{}, ErrEmployeeTerminated
	}
	le, err := s.d.IAM.LegalEntityOf(ctx, self.OrgUnitID)
	if err != nil {
		return Punch{}, err
	}
	client, _ := platform.ClientFrom(ctx)
	if !client.IP.IsValid() {
		// Without an address only an unrestricted legal entity accepts it.
		client.IP = netipUnspecified
	}
	if ok, err := punchAllowed(ctx, le, client.IP); err != nil {
		return Punch{}, err
	} else if !ok {
		return Punch{}, ErrPunchNetworkNotAllowed
	}
	at := time.Now().Truncate(time.Microsecond)
	var id int64
	err = platform.InTx(ctx, func(ctx context.Context) error {
		id, err = insertPunch(ctx, self.ID, at, "web", client)
		return err
	})
	p := Punch{ID: id, EmployeeID: self.ID, At: at, Source: "web"}
	if client.IP != netipUnspecified {
		ip := client.IP.String()
		p.IP = &ip
	}
	if client.UserAgent != "" {
		p.UserAgent = &client.UserAgent
	}
	return p, err
}

func insertPunch(ctx context.Context, employeeID int64, at time.Time, source string, c platform.Client) (int64, error) {
	actor, _ := platform.ActorFrom(ctx)
	p := store.InsertPunchParams{EmployeeID: employeeID, At: pgtype.Timestamptz{Time: at, Valid: true}, Source: source, CreatedBy: actor}
	if c.IP.IsValid() && c.IP != netipUnspecified {
		p.Ip = pgtype.Text{String: c.IP.String(), Valid: true}
	}
	if c.UserAgent != "" {
		p.UserAgent = pgtype.Text{String: c.UserAgent, Valid: true}
	}
	id, err := store.InsertPunch.Run(ctx, p)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.ConstraintName == "punches_employee_at_key" {
		return 0, errors.Join(ErrPunchExists, err)
	}
	return id, err
}

func punchOf(r store.PunchesBetweenRow) Punch {
	p := Punch{ID: r.ID, EmployeeID: r.EmployeeID, At: r.At.Time, Source: r.Source, UserAgent: platform.TextPtr(r.UserAgent)}
	if r.Ip != nil {
		ip := r.Ip.String()
		p.IP = &ip
	}
	return p
}

// location is the tenant time zone, in which shifts are wall-clock times.
func (s *Service) location(ctx context.Context) (*time.Location, error) {
	tz, err := s.d.Setting.Get(ctx, setting.Timezone)
	if err != nil {
		return nil, err
	}
	return time.LoadLocation(tz)
}

// punchesByEmployee reads punches around the dates start..end (YYYY-MM-DD) in loc: from the
// window before the first day's midnight to the window after the day following the last,
// so a night shift's clock-out is there.
func punchesByEmployee(ctx context.Context, ids []int64, start, end string, loc *time.Location) (map[int64][]store.PunchesBetweenRow, error) {
	from, _ := time.ParseInLocation(time.DateOnly, start, loc)
	to, _ := time.ParseInLocation(time.DateOnly, end, loc)
	rows, err := store.PunchesBetween.Run(ctx, store.PunchesBetweenParams{EmployeeIds: ids,
		FromAt: pgtype.Timestamptz{Time: from.Add(-punchWindow), Valid: true},
		ToAt:   pgtype.Timestamptz{Time: to.AddDate(0, 0, 2).Add(punchWindow), Valid: true}})
	out := map[int64][]store.PunchesBetweenRow{}
	for _, r := range rows {
		out[r.EmployeeID] = append(out[r.EmployeeID], r)
	}
	return out, err
}

// employedToday: the termination date, if any, is not before today in the tenant time zone.
func (s *Service) employedToday(ctx context.Context, termination pgtype.Date) (bool, error) {
	if !termination.Valid {
		return true, nil
	}
	today, err := s.d.Setting.Today(ctx)
	return !termination.Time.Before(today.Time), err
}
