package hrm

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// transferSubjects is the account of the employee, who never approves their own transfer.
func (s *Service) transferSubjects(ctx context.Context, id int64) ([]int64, error) {
	r, err := store.GetTransfer.Run(ctx, id)
	return subjectOf(r.EmployeeUserID), err
}

// Transfers lists the transfers in the actor's units.
func (s *Service) Transfers(ctx context.Context, f EmployeeTransferFilter) (EmployeeTransferList, error) {
	out := EmployeeTransferList{Items: []EmployeeTransferListItem{}}
	sc, err := s.d.IAM.DataScope(ctx, "hrm", PermTransferView)
	if err != nil {
		return out, err
	}
	page, err := transferList.Run(ctx, transferQuery(sc, f))
	if err != nil {
		return out, err
	}
	out.Total = page.Total
	for _, r := range page.Items {
		out.Items = append(out.Items, EmployeeTransferListItem{
			ID: r.ID, Number: r.Number, Status: r.Status, EmployeeID: r.EmployeeID, EmployeeCode: r.EmployeeCode, EmployeeName: r.EmployeeName,
			EffectiveDate: *platform.DatePtr(r.Date), OrgUnitName: r.OrgUnitName, JobTitleName: platform.TextPtr(r.JobTitleName),
			PreviousOrgUnitName: r.PreviousOrgUnitName, PreviousJobTitleName: platform.TextPtr(r.PreviousJobTitleName),
		})
	}
	return out, nil
}

// Transfer returns one transfer; one the actor may not view does not exist.
func (s *Service) Transfer(ctx context.Context, id int64) (EmployeeTransfer, error) {
	d, err := s.d.Record.Read(ctx, record.Ref{Type: transferType, ID: id})
	if err != nil {
		return EmployeeTransfer{}, err
	}
	r, err := store.GetTransfer.Run(ctx, id)
	if err != nil {
		return EmployeeTransfer{}, err
	}
	actions, err := s.d.Record.Actions(ctx, d)
	previous, next := transferPlaces(r)
	return EmployeeTransfer{
		ID: id, Number: d.Number, Status: string(d.Status), Version: d.Version, EmployeeID: r.EmployeeID,
		EmployeeCode: r.EmployeeCode, EmployeeName: r.EmployeeName, EmployeeTransferFields: transferFields(r), AllowedActions: actions,
		Next: next, Previous: previous,
	}, err
}

// transferPlaces names the place a transfer moves from and the one it moves to.
func transferPlaces(r store.GetTransferRow) (previous, next WorkPlace) {
	return WorkPlace{OrgUnitName: r.PreviousOrgUnitName, JobTitleName: platform.TextPtr(r.PreviousJobTitleName),
			ManagerCode: platform.TextPtr(r.PreviousManagerCode), ManagerName: platform.TextPtr(r.PreviousManagerName)},
		WorkPlace{OrgUnitName: r.OrgUnitName, JobTitleName: platform.TextPtr(r.JobTitleName),
			ManagerCode: platform.TextPtr(r.ManagerCode), ManagerName: platform.TextPtr(r.ManagerName)}
}

// CreateTransfer adds a draft transfer of an employee.
func (s *Service) CreateTransfer(ctx context.Context, in NewEmployeeTransfer) (int64, error) {
	var id int64
	err := platform.InTx(ctx, func(ctx context.Context) error {
		// An employee the actor cannot see does not exist, so ids cannot be probed.
		e, err := s.visible(ctx, in.EmployeeID)
		if err != nil {
			return err
		}
		h := record.Header{Date: in.EffectiveDate, OrgUnitID: e.OrgUnitID, Subject: e.UserID.Int64, RequestID: in.RequestID}
		if err := s.d.Record.MayCreate(ctx, transferType, h); err != nil {
			return err
		}
		d, err := s.d.Record.Create(ctx, transferType, h)
		id = d.ID
		if err != nil || d.Reused {
			return err
		}
		// After Create, so a retried create returns its document instead of refusing; under the
		// employee lock, so two creates at once leave one draft.
		locked, err := store.LockEmployee.Run(ctx, e.ID)
		if err != nil {
			return err
		}
		if err := checkNoOpenTransfer(ctx, e.ID, id); err != nil {
			return err
		}
		f := in.EmployeeTransferFields
		last, err := s.checkTransferDraft(ctx, d.LegalEntityID, locked, f)
		if err != nil {
			return err
		}
		if err := store.CreateTransfer.Run(ctx, store.CreateTransferParams{
			ID: id, EmployeeID: e.ID, OrgUnitID: f.OrgUnitID, JobTitleID: platform.NullInt8(f.JobTitleID), ManagerID: platform.NullInt8(f.ManagerID), Reason: platform.NullText(f.Reason),
			PreviousOrgUnitID: last.OrgUnitID, PreviousJobTitleID: last.JobTitleID, PreviousManagerID: last.ManagerID, PreviousDocumentID: last.DocumentID,
		}); err != nil {
			return err
		}
		return s.recordTransfer(ctx, "hrm.transfer_created", id, EmployeeTransferFields{}, f)
	})
	return id, err
}

// UpdateTransfer replaces the fields of a draft at the version the actor saw.
func (s *Service) UpdateTransfer(ctx context.Context, id int64, in EmployeeTransferUpdate) error {
	return platform.InTx(ctx, func(ctx context.Context) error {
		ref := record.Ref{Type: transferType, ID: id}
		d, err := s.d.Record.Read(ctx, ref)
		if err != nil {
			return err
		}
		old, err := store.GetTransfer.Run(ctx, id)
		if err != nil {
			return err
		}
		if _, err := s.d.Record.Edit(ctx, ref, in.Version, record.Header{Date: in.EffectiveDate, OrgUnitID: old.FiledOrgUnitID}); err != nil {
			return err
		}
		e, err := store.LockEmployee.Run(ctx, old.EmployeeID)
		if err != nil {
			return err
		}
		f := in.EmployeeTransferFields
		last, err := s.checkTransferDraft(ctx, d.LegalEntityID, e, f)
		if err != nil {
			return err
		}
		if err := store.UpdateTransfer.Run(ctx, store.UpdateTransferParams{
			ID: id, OrgUnitID: f.OrgUnitID, JobTitleID: platform.NullInt8(f.JobTitleID), ManagerID: platform.NullInt8(f.ManagerID), Reason: platform.NullText(f.Reason),
		}); err != nil {
			return err
		}
		if err := setTransferPrevious(ctx, id, last); err != nil {
			return err
		}
		return s.recordTransfer(ctx, "hrm.transfer_updated", id, transferFields(old), f)
	})
}

// checkNoOpenTransfer refuses while the employee has a transfer not yet posted, other than except.
func checkNoOpenTransfer(ctx context.Context, employee, except int64) error {
	open, err := store.OpenTransferOf.Run(ctx, store.OpenTransferOfParams{EmployeeID: employee, ExceptID: except})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	} else if err != nil {
		return err
	}
	return &platform.Error{Status: ErrTransferExists.Status, Code: ErrTransferExists.Code, Params: map[string]any{"id": open.ID, "number": open.Number}}
}

func deleteTransfer(ctx context.Context, id int64) error {
	return store.DeleteTransfer.Run(ctx, id)
}

func setTransferPrevious(ctx context.Context, id int64, last store.HrmWorkHistory) error {
	return store.SetTransferPrevious.Run(ctx, store.SetTransferPreviousParams{ID: id, PreviousOrgUnitID: last.OrgUnitID,
		PreviousJobTitleID: last.JobTitleID, PreviousManagerID: last.ManagerID, PreviousDocumentID: last.DocumentID})
}

// mayMove tells whether the actor may move someone at the units from into the unit to.
func (s *Service) mayMove(ctx context.Context, to int64, from ...int64) (bool, error) {
	if ok, err := s.allowed(ctx, PermTransferEdit, to, from...); err != nil || !ok {
		return false, err
	}
	// Moving into a unit where the actor sees sensitive data from one where they do not would grant them access.
	if atNew, err := s.allowed(ctx, PermSensitive, to); err != nil || !atNew {
		return err == nil, err
	}
	return s.allowed(ctx, PermSensitive, to, from...)
}

// transferRefine: sending and cancelling move the employee too, and may be done by someone
// other than who wrote the draft, so they need the same rights.
func (s *Service) transferRefine(ctx context.Context, id int64, a record.Action) (bool, error) {
	if a != record.Post && a != record.Cancel {
		return true, nil
	}
	t, err := store.GetTransfer.Run(ctx, id)
	if err != nil {
		return false, err
	}
	e, err := store.GetEmployee.Run(ctx, t.EmployeeID)
	if err != nil {
		return false, err
	}
	last, err := store.LastWorkEntry.Run(ctx, t.EmployeeID)
	if err != nil {
		return false, err
	}
	to := t.OrgUnitID
	if a == record.Cancel {
		to = t.PreviousOrgUnitID
	}
	return s.mayMove(ctx, to, e.OrgUnitID, last.OrgUnitID)
}

// checkTransferDraft checks what the actor enters, both what they may do and what will hold on
// posting, and returns the employee's last work entry.
func (s *Service) checkTransferDraft(ctx context.Context, legalEntity int64, e store.HrmEmployee, f EmployeeTransferFields) (store.HrmWorkHistory, error) {
	last, err := store.LastWorkEntry.Run(ctx, e.ID)
	if err != nil {
		return last, err
	}
	if ok, err := s.mayMove(ctx, f.OrgUnitID, e.OrgUnitID, last.OrgUnitID); err != nil || !ok {
		return last, platform.OrErr(err, platform.ErrForbidden)
	}
	if err := checkJobTitle(ctx, last.JobTitleID, f.JobTitleID); err != nil {
		return last, err
	}
	// A manager outside the actor's view scope is treated as missing, so ids cannot be probed.
	if f.ManagerID != nil && platform.NullInt8(f.ManagerID) != last.ManagerID {
		if _, err := s.visible(ctx, *f.ManagerID); errors.Is(err, platform.ErrNotFound) {
			return last, ErrManagerNotFound
		} else if err != nil {
			return last, err
		}
	}
	if err := s.checkTransfer(ctx, legalEntity, e, last, f); err != nil {
		return last, err
	}
	return last, checkManagerCycle(ctx, e.ID, platform.NullInt8(f.ManagerID), f.EffectiveDate)
}

// checkTransfer refuses a transfer that cannot follow the employee's last work entry.
func (s *Service) checkTransfer(ctx context.Context, legalEntity int64, e store.HrmEmployee, last store.HrmWorkHistory, f EmployeeTransferFields) error {
	if f.EffectiveDate < *platform.DatePtr(e.HireDate) {
		return ErrTransferBeforeHire
	}
	if from := platform.DatePtr(last.FromDate); from != nil && f.EffectiveDate <= *from {
		return &platform.Error{Status: ErrTransferBeforeLast.Status, Code: ErrTransferBeforeLast.Code, Params: map[string]any{"date": *from}}
	}
	if end := platform.DatePtr(e.TerminationDate); end != nil && f.EffectiveDate > *end {
		return ErrTransferAfterTermination
	}
	title, manager := platform.NullInt8(f.JobTitleID), platform.NullInt8(f.ManagerID)
	if f.OrgUnitID == last.OrgUnitID && title == last.JobTitleID && manager == last.ManagerID {
		return ErrTransferUnchanged
	}
	if manager.Valid && manager.Int64 == e.ID {
		return ErrManagerSelf
	}
	return s.sameLegalEntity(ctx, legalEntity, e.OrgUnitID, f.OrgUnitID)
}

// sameLegalEntity: contracts and pay belong to a legal entity, and only its payroll lock is held.
func (s *Service) sameLegalEntity(ctx context.Context, legalEntity int64, units ...int64) error {
	for _, u := range units {
		if le, err := s.d.IAM.LegalEntityOf(ctx, u); err != nil {
			return err
		} else if le != legalEntity {
			return ErrTransferLegalEntity
		}
	}
	return nil
}

// checkManagerCycle refuses manager over employee from date on when the employee is above the
// manager then or after any later move.
func checkManagerCycle(ctx context.Context, employee int64, manager pgtype.Int8, date string) error {
	if !manager.Valid {
		return nil
	}
	from := platform.NullDate(&date)
	later, err := store.MovesAfter.Run(ctx, from)
	if err != nil {
		return err
	}
	for _, on := range append([]pgtype.Date{from}, later...) {
		chain, err := store.ManagersOn.Run(ctx, store.ManagersOnParams{Start: manager.Int64, OnDate: on})
		if err != nil {
			return err
		}
		if slices.Contains(chain, employee) {
			m, err := store.GetEmployee.Run(ctx, manager.Int64)
			if err != nil {
				return err
			}
			return &platform.Error{Status: ErrManagerCycle.Status, Code: ErrManagerCycle.Code, Params: map[string]any{"name": m.Code + " · " + m.FullName}}
		}
	}
	return nil
}

func transferFields(r store.GetTransferRow) EmployeeTransferFields {
	return EmployeeTransferFields{EffectiveDate: *platform.DatePtr(r.EffectiveDate), OrgUnitID: r.OrgUnitID, JobTitleID: platform.Int8Ptr(r.JobTitleID),
		ManagerID: platform.Int8Ptr(r.ManagerID), Reason: platform.TextPtr(r.Reason)}
}

func (s *Service) recordTransfer(ctx context.Context, action string, id int64, old, n EmployeeTransferFields) error {
	var oldUnit any
	if old.OrgUnitID != 0 {
		oldUnit = old.OrgUnitID
	}
	changes := []audit.Change{
		{Field: "effective_date", Old: old.EffectiveDate, New: n.EffectiveDate},
		{Field: "org_unit_id", Old: oldUnit, New: n.OrgUnitID},
		{Field: "manager_id", Old: old.ManagerID, New: n.ManagerID},
		{Field: "reason", Old: old.Reason, New: n.Reason},
	}
	was, err := jobTitleName(ctx, platform.NullInt8(old.JobTitleID))
	if err != nil {
		return err
	}
	now, err := jobTitleName(ctx, platform.NullInt8(n.JobTitleID))
	if err != nil {
		return err
	}
	changes = append(changes, audit.Change{Field: "job_title", Old: was, New: now})
	return s.d.Audit.RecordChanges(ctx, action, audit.Ref{Type: transferType, ID: id}, changes)
}

// transferTransition adds the transfer to the work history when posted and takes it out when
// cancelled, then puts what is in force today on the profile. The unit decides whose payroll a
// month is in, so a closed period from the date on refuses both.
func (s *Service) transferTransition(ctx context.Context, d record.Doc, from record.Status) error {
	posted, ok := payrollEffect(d, from)
	if !ok {
		return nil
	}
	t, err := store.GetTransfer.Run(ctx, d.ID)
	if err != nil {
		return err
	}
	if err := checkEmployeePeriods(ctx, d.LegalEntityID, t.EmployeeID, d.Date, nil); err != nil {
		return err
	}
	e, err := store.LockEmployee.Run(ctx, t.EmployeeID)
	if err != nil {
		return err
	}
	if err := store.LockManagerTree.Run(ctx); err != nil {
		return err
	}
	last, err := store.LastWorkEntry.Run(ctx, e.ID)
	if err != nil {
		return err
	}
	manager := t.ManagerID
	if posted {
		err = s.enterTransfer(ctx, d, t, e, last)
	} else {
		manager = t.PreviousManagerID
		err = s.leaveTransfer(ctx, d, t, e, last)
	}
	if err != nil {
		return err
	}
	if err := checkManagerCycle(ctx, e.ID, manager, d.Date); err != nil {
		return err
	}
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return err
	}
	return s.placeEmployee(ctx, e, today)
}

func (s *Service) enterTransfer(ctx context.Context, d record.Doc, t store.GetTransferRow, e store.HrmEmployee, last store.HrmWorkHistory) error {
	if err := s.checkTransfer(ctx, d.LegalEntityID, e, last, transferFields(t)); err != nil {
		return err
	}
	if err := setTransferPrevious(ctx, d.ID, last); err != nil {
		return err
	}
	doc := pgtype.Int8{Int64: d.ID, Valid: true}
	// From the hire date on, there is nothing before it to keep.
	if d.Date == *platform.DatePtr(e.HireDate) {
		return store.RewriteWorkEntry.Run(ctx, store.RewriteWorkEntryParams{ID: last.ID, OrgUnitID: t.OrgUnitID, JobTitleID: t.JobTitleID, ManagerID: t.ManagerID, DocumentID: doc})
	}
	return store.AddWorkEntry.Run(ctx, store.AddWorkEntryParams{EmployeeID: e.ID, FromDate: platform.NullDate(&d.Date), OrgUnitID: t.OrgUnitID,
		JobTitleID: t.JobTitleID, ManagerID: t.ManagerID, DocumentID: doc})
}

func (s *Service) leaveTransfer(ctx context.Context, d record.Doc, t store.GetTransferRow, e store.HrmEmployee, last store.HrmWorkHistory) error {
	if !last.DocumentID.Valid || last.DocumentID.Int64 != d.ID {
		return ErrTransferNotLast
	}
	// A transfer waiting for approval was allowed from the place this one gave.
	if err := checkNoOpenTransfer(ctx, e.ID, d.ID); err != nil {
		return err
	}
	if err := s.sameLegalEntity(ctx, d.LegalEntityID, e.OrgUnitID, t.PreviousOrgUnitID); err != nil {
		return err
	}
	if last.FromDate.Valid {
		return store.DeleteWorkEntry.Run(ctx, last.ID)
	}
	// The hire date may have moved back since. The payroll lock is already held, so checking
	// again keeps the lock order.
	if err := checkEmployeePeriods(ctx, d.LegalEntityID, e.ID, min(d.Date, *platform.DatePtr(e.HireDate)), nil); err != nil {
		return err
	}
	return store.RewriteWorkEntry.Run(ctx, store.RewriteWorkEntryParams{ID: last.ID, OrgUnitID: t.PreviousOrgUnitID,
		JobTitleID: t.PreviousJobTitleID, ManagerID: t.PreviousManagerID, DocumentID: t.PreviousDocumentID})
}

// placeEmployee puts the place the work history gives on date on the profile of the locked
// employee e.
func (s *Service) placeEmployee(ctx context.Context, e store.HrmEmployee, date pgtype.Date) error {
	p, err := store.PlaceOn.Run(ctx, store.PlaceOnParams{EmployeeID: e.ID, OnDate: date})
	if err != nil {
		return err
	}
	row := e
	row.OrgUnitID, row.JobTitleID, row.ManagerID = p.OrgUnitID, p.JobTitleID, p.ManagerID
	if row.OrgUnitID == e.OrgUnitID && row.JobTitleID == e.JobTitleID && row.ManagerID == e.ManagerID {
		return nil
	}
	if err := store.PlaceEmployee.Run(ctx, store.PlaceEmployeeParams{ID: e.ID, OrgUnitID: row.OrgUnitID, JobTitleID: row.JobTitleID, ManagerID: row.ManagerID}); err != nil {
		return err
	}
	return s.recordChanges(ctx, "hrm.employee_updated", e.ID, e, row)
}

type placementArgs struct{}

func (placementArgs) Kind() string           { return "hrm.placement" }
func (placementArgs) Spec() platform.JobSpec { return platform.JobSpec{System: true} }

type placementWorker struct {
	river.WorkerDefaults[placementArgs]
	s *Service
}

func (w *placementWorker) Work(ctx context.Context, _ *river.Job[placementArgs]) error {
	today, err := w.s.d.Setting.Today(ctx)
	if err != nil {
		return err
	}
	return w.s.PlaceEmployees(ctx, *platform.DatePtr(today))
}

// PlaceEmployees puts the transfers whose date has come on the profiles, and moves the account
// and time clock code to the new profile of who is hired again by then, each employee in its
// own transaction. A failing one does not stop the others; the next run retries it.
func (s *Service) PlaceEmployees(ctx context.Context, today string) error {
	// A disabled product stays read-only.
	if platform.ProductGate(ctx, "hrm", platform.ClassWrite) != nil {
		return nil
	}
	on := platform.NullDate(&today)
	ids, err := store.EmployeesToPlace.Run(ctx, on)
	if err != nil {
		return err
	}
	var errs []error
	for _, id := range ids {
		if err := platform.InTx(ctx, func(ctx context.Context) error {
			e, err := store.LockEmployee.Run(ctx, id)
			if err != nil {
				return err
			}
			return s.placeEmployee(ctx, e, on)
		}); err != nil {
			errs = append(errs, fmt.Errorf("transfer of employee %d: %w", id, err))
		}
	}
	rehired, err := store.ProfilesToTakeOver.Run(ctx, on)
	if err != nil {
		return errors.Join(append(errs, err)...)
	}
	for _, id := range rehired {
		if err := platform.InTx(ctx, func(ctx context.Context) error { return s.takeOver(ctx, id, on) }); err != nil {
			errs = append(errs, fmt.Errorf("take over by employee %d: %w", id, err))
		}
	}
	return errors.Join(errs...)
}

// employeeTransfer is the employee's transfer not yet posted when the actor may view it, and
// adds create_transfer while there is none and the actor may create one.
func (s *Service) employeeTransfer(ctx context.Context, employee, unit int64, actions []string) (*EmployeeTransferRef, []string, error) {
	r, err := store.OpenTransferOf.Run(ctx, store.OpenTransferOfParams{EmployeeID: employee})
	if err == nil {
		ok, err := s.d.Record.Can(ctx, transferType, r.ID, record.View)
		if err != nil || !ok {
			return nil, actions, err
		}
		return &EmployeeTransferRef{ID: r.ID, Number: r.Number}, actions, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, actions, err
	}
	if ok, err := s.allowed(ctx, PermTransferEdit, unit); err != nil || !ok || platform.ProductGate(ctx, "hrm", platform.ClassWrite) != nil {
		return nil, actions, err
	}
	return nil, append(actions, "create_transfer"), nil
}
