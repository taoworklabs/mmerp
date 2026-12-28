package hrm

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// ShiftTypes lists every kind of shift, inactive ones included.
func (s *Service) ShiftTypes(ctx context.Context) ([]ShiftType, error) {
	rows, err := store.ShiftTypes.Run(ctx)
	out := make([]ShiftType, len(rows))
	for i, r := range rows {
		out[i] = shiftTypeOf(r)
	}
	return out, err
}

func shiftTypeOf(r store.HrmShiftType) ShiftType {
	t := ShiftType{ID: r.ID, ShiftTypeInput: ShiftTypeInput{Name: r.Name, StartTime: clockText(r.StartTime), EndTime: clockText(r.EndTime),
		BreakMinutes: int32(r.BreakMinutes), LateGraceMinutes: int32(r.LateGraceMinutes), EarlyGraceMinutes: int32(r.EarlyGraceMinutes), Active: r.Active}}
	if r.BreakStart.Valid {
		b := clockText(r.BreakStart)
		t.BreakStart = &b
	}
	return t
}

// clockText is a time of day as HH:MM.
func clockText(t pgtype.Time) string {
	m := t.Microseconds / int64(time.Minute/time.Microsecond)
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}

// clockOf reads HH:MM as the time since midnight.
func clockOf(s string) (time.Duration, bool) {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, false
	}
	return time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute, true
}

// SaveShiftType creates a kind of shift (id 0) or replaces one. Kinds are tenant-wide.
func (s *Service) SaveShiftType(ctx context.Context, id int64, in ShiftTypeInput) (int64, error) {
	if err := s.d.IAM.RequireTenantWide(ctx, "hrm", PermShiftManage); err != nil {
		return 0, err
	}
	if err := checkShiftType(in); err != nil {
		return 0, err
	}
	err := platform.InTx(ctx, func(ctx context.Context) error {
		var err error
		if id == 0 {
			id, err = store.CreateShiftType.Run(ctx, store.CreateShiftTypeParams{Name: in.Name, StartTime: in.StartTime, EndTime: in.EndTime,
				BreakStart: platform.NullText(in.BreakStart), BreakMinutes: int16(in.BreakMinutes), LateGraceMinutes: int16(in.LateGraceMinutes),
				EarlyGraceMinutes: int16(in.EarlyGraceMinutes), Active: in.Active})
		} else {
			var n int64
			n, err = store.UpdateShiftType.Run(ctx, store.UpdateShiftTypeParams{ID: id, Name: in.Name, StartTime: in.StartTime, EndTime: in.EndTime,
				BreakStart: platform.NullText(in.BreakStart), BreakMinutes: int16(in.BreakMinutes), LateGraceMinutes: int16(in.LateGraceMinutes),
				EarlyGraceMinutes: int16(in.EarlyGraceMinutes), Active: in.Active})
			if err == nil && n == 0 {
				return platform.ErrNotFound
			}
		}
		if err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, "hrm.shift_type_saved", map[string]any{"id": id, "name": in.Name, "start_time": in.StartTime,
			"end_time": in.EndTime, "break_start": in.BreakStart, "break_minutes": in.BreakMinutes,
			"late_grace_minutes": in.LateGraceMinutes, "early_grace_minutes": in.EarlyGraceMinutes, "active": in.Active})
	})
	return id, err
}

// checkShiftType keeps the break inside the shift, measured across midnight for a night shift.
func checkShiftType(in ShiftTypeInput) error {
	start, ok1 := clockOf(in.StartTime)
	end, ok2 := clockOf(in.EndTime)
	if !ok1 || !ok2 || start == end {
		return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_shift_times"}
	}
	if (in.BreakStart == nil) != (in.BreakMinutes == 0) {
		return ErrShiftBreak
	}
	if in.BreakStart == nil {
		return nil
	}
	b, ok := clockOf(*in.BreakStart)
	if !ok {
		return ErrShiftBreak
	}
	length := shiftLength(start, end)
	if b < start {
		b += 24 * time.Hour
	}
	if b-start+time.Duration(in.BreakMinutes)*time.Minute > length {
		return ErrShiftBreak
	}
	return nil
}

// shiftLength is from start to end, past midnight when end is not after start.
func shiftLength(start, end time.Duration) time.Duration {
	if end <= start {
		end += 24 * time.Hour
	}
	return end - start
}

// checkShiftActive refuses a missing or inactive kind of shift for a new assignment.
func checkShiftActive(ctx context.Context, id int64) error {
	active, err := store.ShiftTypeActive.Run(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return platform.ErrNotFound
	}
	if err == nil && !active {
		return ErrShiftTypeInactive
	}
	return err
}

// requireShiftEdit: an employee's shifts are timekeeping, edited with the timesheet permission
// at their unit; an employee the actor cannot view does not exist.
func (s *Service) requireShiftEdit(ctx context.Context, employeeID int64) error {
	e, err := s.visible(ctx, employeeID)
	if err != nil {
		return err
	}
	return s.require(ctx, PermTimesheetEdit, e.OrgUnitID)
}

// SetDefaultShift gives employees one default shift, or none.
func (s *Service) SetDefaultShift(ctx context.Context, employeeIDs []int64, shiftTypeID *int64) error {
	return platform.InTx(ctx, func(ctx context.Context) error {
		if shiftTypeID != nil {
			if err := checkShiftActive(ctx, *shiftTypeID); err != nil {
				return err
			}
		}
		// The newest first, as whoever locks several profiles does.
		ids := slices.Compact(slices.Sorted(slices.Values(employeeIDs)))
		slices.Reverse(ids)
		for _, id := range ids {
			if err := s.requireShiftEdit(ctx, id); err != nil {
				return err
			}
			old, err := store.LockEmployee.Run(ctx, id)
			if err != nil {
				return err
			}
			if err := store.SetEmployeeShift.Run(ctx, store.SetEmployeeShiftParams{ID: id, ShiftTypeID: platform.NullInt8(shiftTypeID)}); err != nil {
				return err
			}
			if err := s.d.Audit.RecordChanges(ctx, "hrm.default_shift_set", audit.Ref{Type: employeeType, ID: id},
				[]audit.Change{{Field: "shift_type_id", Old: platform.Int8Ptr(old.ShiftTypeID), New: shiftTypeID}}); err != nil {
				return err
			}
		}
		return nil
	})
}

// SetShiftDays sets the shift of single days, one audit entry per employee.
func (s *Service) SetShiftDays(ctx context.Context, days []ShiftDay) error {
	return platform.InTx(ctx, func(ctx context.Context) error {
		byEmployee := map[int64][]ShiftDay{}
		checked := map[int64]bool{}
		for _, d := range days {
			if !checked[d.EmployeeID] {
				if err := s.requireShiftEdit(ctx, d.EmployeeID); err != nil {
					return err
				}
				checked[d.EmployeeID] = true
			}
			if d.ShiftTypeID != nil && !d.Default {
				if err := checkShiftActive(ctx, *d.ShiftTypeID); err != nil {
					return err
				}
			}
			date := platform.NullDate(&d.Date)
			var err error
			if d.Default {
				err = store.DeleteShiftDay.Run(ctx, store.DeleteShiftDayParams{EmployeeID: d.EmployeeID, Date: date})
			} else {
				err = store.UpsertShiftDay.Run(ctx, store.UpsertShiftDayParams{EmployeeID: d.EmployeeID, Date: date, ShiftTypeID: platform.NullInt8(d.ShiftTypeID)})
			}
			if err != nil {
				return err
			}
			byEmployee[d.EmployeeID] = append(byEmployee[d.EmployeeID], d)
		}
		for _, id := range slices.Sorted(maps.Keys(byEmployee)) {
			if err := s.d.Audit.RecordFor(ctx, "hrm.shift_days_set", audit.Ref{Type: employeeType, ID: id}, map[string]any{"days": byEmployee[id]}); err != nil {
				return err
			}
		}
		return nil
	})
}

// PunchNetworks lists the networks a legal entity's web clock-ins must come from; none: anywhere.
func (s *Service) PunchNetworks(ctx context.Context, legalEntity int64) ([]string, error) {
	if err := s.checkLegalEntity(ctx, legalEntity); err != nil {
		return nil, err
	}
	if err := s.require(ctx, PermShiftManage, legalEntity); err != nil {
		return nil, err
	}
	return store.PunchNetworks.Run(ctx, legalEntity)
}

// SavePunchNetworks replaces a legal entity's networks.
func (s *Service) SavePunchNetworks(ctx context.Context, legalEntity int64, networks []string) error {
	if err := s.checkLegalEntity(ctx, legalEntity); err != nil {
		return err
	}
	if err := s.require(ctx, PermShiftManage, legalEntity); err != nil {
		return err
	}
	clean := make([]string, len(networks))
	for i, n := range networks {
		p, err := netip.ParsePrefix(strings.TrimSpace(n))
		if err != nil {
			// A bare address is a network of one.
			a, aerr := netip.ParseAddr(strings.TrimSpace(n))
			if aerr != nil {
				return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_network", Params: map[string]any{"network": n}}
			}
			p = netip.PrefixFrom(a.WithZone(""), a.BitLen())
		}
		clean[i] = p.Masked().String()
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		if err := store.DeletePunchNetworks.Run(ctx, legalEntity); err != nil {
			return err
		}
		if err := store.InsertPunchNetworks.Run(ctx, store.InsertPunchNetworksParams{Entity: legalEntity, Networks: clean}); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, "hrm.punch_networks_saved", map[string]any{"legal_entity_id": legalEntity, "networks": clean})
	})
}

// punchAllowed: a web clock-in from ip is accepted for an employee of legalEntity.
func punchAllowed(ctx context.Context, legalEntity int64, ip netip.Addr) (bool, error) {
	return store.PunchAllowed.Run(ctx, store.PunchAllowedParams{Entity: legalEntity, Ip: ip.String()})
}

// SetEmployeeAttendance sets an employee's default shift and attendance code together.
func (s *Service) SetEmployeeAttendance(ctx context.Context, id int64, in EmployeeAttendance) error {
	if err := s.requireShiftEdit(ctx, id); err != nil {
		return err
	}
	code := pgtype.Text{}
	if in.AttendanceCode != nil && strings.TrimSpace(*in.AttendanceCode) != "" {
		code = pgtype.Text{String: strings.TrimSpace(*in.AttendanceCode), Valid: true}
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		old, err := store.LockEmployee.Run(ctx, id)
		if err != nil {
			return err
		}
		if in.Version != old.Version {
			return record.ErrVersionConflict
		}
		if in.ShiftTypeID != nil && (!old.ShiftTypeID.Valid || old.ShiftTypeID.Int64 != *in.ShiftTypeID) {
			if err := checkShiftActive(ctx, *in.ShiftTypeID); err != nil {
				return err
			}
		}
		if code.Valid && code != old.AttendanceCode {
			if err := s.mayHandOver(ctx, id, PermTimesheetEdit); err != nil {
				return err
			}
		}
		if err := store.SetEmployeeAttendance.Run(ctx, store.SetEmployeeAttendanceParams{ID: id, ShiftTypeID: platform.NullInt8(in.ShiftTypeID), AttendanceCode: code}); err != nil {
			return writeErr(err)
		}
		return s.d.Audit.RecordChanges(ctx, "hrm.employee_attendance_set", audit.Ref{Type: employeeType, ID: id}, []audit.Change{
			{Field: "shift_type_id", Old: platform.Int8Ptr(old.ShiftTypeID), New: in.ShiftTypeID},
			{Field: "attendance_code", Old: platform.TextPtr(old.AttendanceCode), New: platform.TextPtr(code)},
		})
	})
}
