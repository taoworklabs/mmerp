package hrm

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/dataio"
	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// punchImport reads a time clock's log: attendance code and time per row.
const punchImport = "hrm.punch"

// requirePunchImport refuses whoever may not enter punches anywhere.
func (s *Service) requirePunchImport(ctx context.Context) (iam.Scope, error) {
	sc, err := s.d.IAM.Scope(ctx, "hrm", PermTimesheetEdit)
	if err == nil && !sc.Any() {
		err = platform.ErrForbidden
	}
	return sc, err
}

func (s *Service) punchHeader(ctx context.Context, _ json.RawMessage) ([]string, error) {
	if _, err := s.requirePunchImport(ctx); err != nil {
		return nil, err
	}
	loc, err := s.locale(ctx)
	if err != nil {
		return nil, err
	}
	return []string{platform.Translate(loc, "hrm.import.header.attendance_code", nil), platform.Translate(loc, "hrm.import.header.punch_time", nil)}, nil
}

// importPunches stores every row's punch, or none when a row is wrong.
func (s *Service) importPunches(ctx context.Context, _ json.RawMessage, rows [][]string) ([]dataio.RowError, error) {
	sc, err := s.requirePunchImport(ctx)
	if err != nil {
		return nil, err
	}
	loc, err := s.location(ctx)
	if err != nil {
		return nil, err
	}
	var codes []string
	for _, r := range rows {
		if r != nil {
			codes = append(codes, strings.TrimSpace(r[0]))
		}
	}
	found, err := store.EmployeesByAttendanceCodes.Run(ctx, codes)
	if err != nil {
		return nil, err
	}
	byCode := map[string][]store.EmployeesByAttendanceCodesRow{}
	for _, e := range found {
		byCode[e.Code] = append(byCode[e.Code], e)
	}
	var errs []dataio.RowError
	var ids []int64
	var ats []pgtype.Timestamptz
	for i, r := range rows {
		if r == nil {
			continue
		}
		code := strings.TrimSpace(r[0])
		profiles := byCode[code]
		at, valid := cellTime(r[1], loc)
		// A code moves to the next profile on its hire date; a punch from before is the earlier one's.
		held := 0
		if valid {
			day := at.In(loc).Format(time.DateOnly)
			held = max(0, slices.IndexFunc(profiles, func(e store.EmployeesByAttendanceCodesRow) bool { return *platform.DatePtr(e.HireDate) <= day }))
		}
		// Outside the actor's scope an employee does not exist, as everywhere else.
		if len(profiles) == 0 || !sc.Has(profiles[held].OrgUnitID) {
			errs = append(errs, dataio.RowError{Row: i, Code: "unknown_attendance_code", Params: map[string]any{"code": code}})
			continue
		}
		if !valid {
			errs = append(errs, dataio.RowError{Row: i, Code: "invalid_punch_time", Params: map[string]any{"value": r[1]}})
			continue
		}
		ids, ats = append(ids, profiles[held].ID), append(ats, pgtype.Timestamptz{Time: at, Valid: true})
	}
	if len(errs) > 0 {
		return errs, nil
	}
	actor, _ := platform.ActorFrom(ctx)
	return nil, platform.InTx(ctx, func(ctx context.Context) error {
		n, err := store.ImportPunches.Run(ctx, store.ImportPunchesParams{EmployeeIds: ids, Ats: ats, CreatedBy: actor})
		if err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, "hrm.punches_imported", map[string]any{"rows": len(ids), "added": n})
	})
}

// cellTime reads a date and time in loc: YYYY-MM-DD or D/M/YYYY, then HH:MM[:SS], or an
// Excel serial number.
func cellTime(cell string, loc *time.Location) (time.Time, bool) {
	cell = strings.Join(strings.Fields(cell), " ")
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04", "2/1/2006 15:04:05", "2/1/2006 15:04"} {
		if t, err := time.ParseInLocation(layout, cell, loc); err == nil {
			return t, true
		}
	}
	// Excel counts days from 30/12/1899; the fraction is the time of day.
	if n, err := decimal.NewFromString(cell); err == nil && n.GreaterThanOrEqual(decimal.NewFromInt(3653)) && n.LessThan(decimal.NewFromInt(2958466)) {
		day := n.IntPart()
		secs := n.Sub(decimal.NewFromInt(day)).Mul(decimal.NewFromInt(86400)).Round(0).IntPart()
		return time.Date(1899, 12, 30, 0, 0, int(secs), 0, loc).AddDate(0, 0, int(day)), true
	}
	return time.Time{}, false
}
