package hrm

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

var (
	// ErrRehireNotLeft: the previous profile has no termination date, so it is still the current one.
	ErrRehireNotLeft = &platform.Error{Status: http.StatusConflict, Code: "rehire_not_left"}
	// ErrRehired: another profile already follows the previous one.
	ErrRehired = &platform.Error{Status: http.StatusConflict, Code: "employee_rehired"}
	// ErrRehireOverlaps is rehire_before_left for who may not view the previous profile.
	ErrRehireOverlaps = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "rehire_overlaps"}
	// ErrTerminationRehired: the date would reach into the profile that follows.
	ErrTerminationRehired = &platform.Error{Status: http.StatusConflict, Code: "termination_rehired"}
	// ErrIdentityRehired: the account or time clock code would move on to a profile the actor may not edit.
	ErrIdentityRehired = &platform.Error{Status: http.StatusForbidden, Code: "identity_rehired"}
)

// EmployeeRef names another profile of the same person.
type EmployeeRef struct {
	ID          int64  `json:"id"`
	Code        string `json:"code"`
	OrgUnitName string `json:"org_unit_name"`
}

// mayRehire: the new profile takes the old one's sensitive values and dependants along, so it
// needs edit and the sensitive permission at both units.
func (s *Service) mayRehire(ctx context.Context, unit int64, more ...int64) (bool, error) {
	ok, err := s.allowed(ctx, PermEdit, unit, more...)
	if err != nil || !ok {
		return false, err
	}
	return s.allowed(ctx, PermSensitive, unit, more...)
}

// follow makes row, a new employee, follow the profile id: what in leaves out of the sensitive
// values comes from there.
func (s *Service) follow(ctx context.Context, row *store.HrmEmployee, in EmployeeInput, id int64) error {
	if _, err := s.visible(ctx, id); err != nil {
		return err
	}
	// Locked, so its termination date cannot change under this check.
	if err := store.LockPeople.Run(ctx, []int64{id}); err != nil {
		return err
	}
	prev, err := store.LockEmployee.Run(ctx, id)
	if err != nil {
		return err
	}
	if ok, err := s.mayRehire(ctx, prev.OrgUnitID, in.OrgUnitID); err != nil || !ok {
		return platform.OrErr(err, platform.ErrForbidden)
	}
	if !prev.TerminationDate.Valid {
		return ErrRehireNotLeft
	}
	if err := hiredAfter(row.HireDate, prev); err != nil {
		return err
	}
	if _, err := store.FollowingEmployee.Run(ctx, pgtype.Int8{Int64: id, Valid: true}); err == nil {
		return ErrRehired
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	row.PreviousID, row.PersonID, row.JoinedAt = pgtype.Int8{Int64: id, Valid: true}, prev.PersonID, prev.JoinedAt
	if err := s.onlyJobThere(ctx, *row); err != nil {
		return err
	}
	fillSealed(row, in, prev)
	return nil
}

// fillSealed gives row the sensitive values of another profile of the person that in leaves out.
func fillSealed(row *store.HrmEmployee, in EmployeeInput, prev store.HrmEmployee) {
	typed := SensitiveValues{}
	if in.Sensitive != nil {
		typed = *in.Sensitive
	}
	// Sealed per column, not per row, so a value moves as it is.
	from := sealedOf(prev)
	for field, v := range map[string]*string{"national_id": typed.NationalID, "social_insurance_no": typed.SocialInsuranceNo, "tax_code": typed.TaxCode, "bank_account": typed.BankAccount} {
		if v == nil {
			*sealedRef(row, field) = from[field]
		}
	}
}

func hiredAfter(hire pgtype.Date, prev store.HrmEmployee) error {
	if prev.TerminationDate.Valid && !hire.Time.After(prev.TerminationDate.Time) {
		return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "rehire_before_left", Params: map[string]any{"date": *platform.DatePtr(prev.TerminationDate)}}
	}
	return nil
}

// takeOver moves the account and the time clock code of the profile id follows to it, those it
// has none of its own of, once it is hired by date.
func (s *Service) takeOver(ctx context.Context, id int64, date pgtype.Date) error {
	e, err := store.LockEmployee.Run(ctx, id)
	if err != nil {
		return err
	}
	if !e.PreviousID.Valid || e.HireDate.Time.After(date.Time) {
		return nil
	}
	prev, err := store.LockEmployee.Run(ctx, e.PreviousID.Int64)
	if err != nil {
		return err
	}
	to, from := e, prev
	if !e.UserID.Valid && prev.UserID.Valid {
		to.UserID, from.UserID, from.FormerUserID = prev.UserID, pgtype.Int8{}, prev.UserID
	}
	if !e.AttendanceCode.Valid {
		to.AttendanceCode, from.AttendanceCode = prev.AttendanceCode, pgtype.Text{}
	}
	if to.UserID == e.UserID && to.AttendanceCode == e.AttendanceCode {
		return nil
	}
	// Both are unique, so the old profile lets go first.
	for _, c := range []struct{ old, row store.HrmEmployee }{{prev, from}, {e, to}} {
		if err := store.SetEmployeeIdentity.Run(ctx, store.SetEmployeeIdentityParams{ID: c.row.ID, UserID: c.row.UserID, AttendanceCode: c.row.AttendanceCode, FormerUserID: c.row.FormerUserID}); err != nil {
			return err
		}
		if err := s.recordChanges(ctx, "hrm.employee_updated", c.row.ID, c.old, c.row); err != nil {
			return err
		}
	}
	return nil
}

// mayHandOver refuses giving the locked employee an account or time clock code unless the actor
// has perm at the unit of every profile that follows: takeOver would move it on to them.
func (s *Service) mayHandOver(ctx context.Context, id int64, perm string) error {
	for {
		next, err := store.FollowingEmployee.Run(ctx, pgtype.Int8{Int64: id, Valid: true})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if ok, err := s.allowed(ctx, perm, next.OrgUnitID); err != nil || !ok {
			return platform.OrErr(err, ErrIdentityRehired)
		}
		id = next.ID
	}
}

// copyDependents gives the new profile the dependants of the one it follows.
func (s *Service) copyDependents(ctx context.Context, from, to int64) error {
	rows, err := store.ListDependents.Run(ctx, from)
	if err != nil {
		return err
	}
	for _, r := range rows {
		id, err := store.CreateDependent.Run(ctx, store.CreateDependentParams{EmployeeID: to, Data: r.Data})
		if err != nil {
			return err
		}
		d, err := openDependent(ctx, r.Data)
		if err != nil {
			return err
		}
		if err := s.d.Audit.RecordChanges(ctx, "hrm.dependent_saved", audit.Ref{Type: employeeType, ID: to},
			[]audit.Change{{Field: "dependent", Old: nil, New: Dependent{ID: id, DependentInput: d}, Sensitive: true}}); err != nil {
			return err
		}
	}
	return nil
}

// checkRehireDate keeps a changed hire date after the previous profile's last day.
func (s *Service) checkRehireDate(ctx context.Context, row store.HrmEmployee) error {
	if !row.PreviousID.Valid {
		return nil
	}
	prev, err := store.LockEmployee.Run(ctx, row.PreviousID.Int64)
	if err != nil {
		return err
	}
	before := hiredAfter(row.HireDate, prev)
	if before == nil {
		return nil
	}
	// The date is the other profile's, told only to who may view it.
	if ok, err := s.d.Record.Can(ctx, employeeType, prev.ID, record.View); err != nil {
		return err
	} else if !ok {
		return ErrRehireOverlaps
	}
	return before
}

// checkNotRehired refuses end as the last day of the locked employee when the profile that
// follows has started by then, or when it would leave both open.
func checkNotRehired(ctx context.Context, id int64, end pgtype.Date) error {
	next, err := store.FollowingEmployee.Run(ctx, pgtype.Int8{Int64: id, Valid: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if !end.Valid || !next.HireDate.Time.After(end.Time) {
		return ErrTerminationRehired
	}
	return nil
}

// otherProfiles are the profiles before and after e of the same person, each only for who may
// view it, and adds rehire once e has a last day and nothing follows it.
func (s *Service) otherProfiles(ctx context.Context, e store.GetEmployeeRow, actions []string) (previous, next *EmployeeRef, _ []string, err error) {
	ref := func(id int64) (*EmployeeRef, error) {
		if ok, err := s.d.Record.Can(ctx, employeeType, id, record.View); err != nil || !ok {
			return nil, err
		}
		r, err := store.GetEmployee.Run(ctx, id)
		return &EmployeeRef{ID: r.ID, Code: r.Code, OrgUnitName: r.OrgUnitName}, err
	}
	if e.PreviousID.Valid {
		if previous, err = ref(e.PreviousID.Int64); err != nil {
			return nil, nil, actions, err
		}
	}
	following, err := store.FollowingEmployee.Run(ctx, pgtype.Int8{Int64: e.ID, Valid: true})
	if err == nil {
		next, err = ref(following.ID)
		return previous, next, actions, err
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, actions, err
	}
	if !e.TerminationDate.Valid || platform.ProductGate(ctx, "hrm", platform.ClassWrite) != nil {
		return previous, nil, actions, nil
	}
	ok, err := s.mayRehire(ctx, e.OrgUnitID)
	if ok {
		actions = append(actions, "rehire")
	}
	return previous, nil, actions, err
}
