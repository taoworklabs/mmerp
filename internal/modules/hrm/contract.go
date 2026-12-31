package hrm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

const termsAAD = "hrm.contracts.terms"

func (s *Service) contractTypeOptions(ctx context.Context) ([]record.Option, error) {
	rows, err := store.ListContractTypes.Run(ctx)
	out := make([]record.Option, len(rows))
	for i, r := range rows {
		out[i] = record.Option{Value: strconv.FormatInt(r.ID, 10), Label: r.Name}
	}
	return out, err
}

// ContractTypes lists every kind of contract, inactive ones included.
func (s *Service) ContractTypes(ctx context.Context) ([]ContractType, error) {
	rows, err := store.ListContractTypes.Run(ctx)
	out := make([]ContractType, len(rows))
	for i, r := range rows {
		out[i] = ContractType{ID: r.ID, Name: r.Name, FixedTerm: r.FixedTerm, Active: r.Active, Category: platform.TextPtr(r.Category)}
	}
	return out, err
}

// SaveContractType creates a kind of contract (id 0) or replaces one. Kinds are tenant-wide.
func (s *Service) SaveContractType(ctx context.Context, id int64, in ContractTypeInput) (int64, error) {
	if err := s.d.IAM.RequireTenantWide(ctx, "hrm", PermContractTypeManage); err != nil {
		return 0, err
	}
	if in.Category == "" {
		return 0, &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_request", Params: map[string]any{"fields": []string{"category"}}}
	}
	category := pgtype.Text{String: in.Category, Valid: true}
	err := platform.InTx(ctx, func(ctx context.Context) error {
		var err error
		if id == 0 {
			id, err = store.CreateContractType.Run(ctx, store.CreateContractTypeParams{Name: in.Name, FixedTerm: in.FixedTerm, Active: in.Active, Category: category})
		} else {
			var n int64
			n, err = store.UpdateContractType.Run(ctx, store.UpdateContractTypeParams{ID: id, Name: in.Name, FixedTerm: in.FixedTerm, Active: in.Active, Category: category})
			if err == nil && n == 0 {
				return platform.ErrNotFound
			}
		}
		if err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, "hrm.contract_type_saved", map[string]any{"id": id, "name": in.Name, "fixed_term": in.FixedTerm, "active": in.Active, "category": in.Category})
	})
	return id, err
}

// canWriteContract: writing a contract means entering its money terms.
func (s *Service) canWriteContract(ctx context.Context, unit int64) (bool, error) {
	if ok, err := s.allowed(ctx, PermContractEdit, unit); err != nil || !ok {
		return false, err
	}
	return s.allowed(ctx, PermSalaryView, unit)
}

// contractSubjects is the account of the employee, who never approves their own contract.
func (s *Service) contractSubjects(ctx context.Context, id int64) ([]int64, error) {
	r, err := store.GetContract.Run(ctx, id)
	if err != nil || !r.EmployeeUserID.Valid {
		return nil, err
	}
	return []int64{r.EmployeeUserID.Int64}, nil
}

// contractTransition keeps posted originals of an employee from overlapping and appendices
// tied to a posted original. It locks the employee row, so the posts and cancels of one
// employee's contracts run one at a time.
func (s *Service) contractTransition(ctx context.Context, d record.Doc, from record.Status) error {
	posted, ok := payrollEffect(d, from)
	if !ok {
		return nil
	}
	r, err := store.GetContract.Run(ctx, d.ID)
	if err != nil {
		return err
	}
	appendix := r.ParentID.Valid
	// Affected range: an original runs to its end date or forever, an appendix to its original's end.
	end := platform.DatePtr(r.EndDate)
	if appendix {
		end = platform.DatePtr(r.ParentEnd)
	}
	// Before the payroll and employee locks, which cancelling the original takes after its own.
	if posted && appendix {
		if _, err := s.d.Record.LockToDepend(ctx, record.Ref{Type: contractType, ID: r.ParentID.Int64}); err != nil {
			return err
		}
	}
	if err := checkEmployeePeriods(ctx, d.LegalEntityID, r.EmployeeID, *platform.DatePtr(r.StartDate), end); err != nil {
		return err
	}
	// Another legal entity may be closing a payroll that goes by which of their contracts came first.
	if err := store.LockPersonProfiles.Run(ctx, []int64{r.EmployeeID}); err != nil {
		return err
	}
	if _, err := store.LockEmployee.Run(ctx, r.EmployeeID); err != nil {
		return err
	}
	switch {
	case posted && appendix:
		// Read again under the lock: the original may have just been cancelled.
		if r, err = store.GetContract.Run(ctx, d.ID); err != nil {
			return err
		}
		if r.ParentStatus.String != string(record.Posted) {
			return ErrContractParentDraft
		}
		if !within(r.StartDate, r.ParentStart, r.ParentEnd) {
			return ErrAppendixDate
		}
	case posted:
		overlaps, err := store.ContractOverlaps.Run(ctx, store.ContractOverlapsParams{EmployeeID: r.EmployeeID, ID: r.ID, StartDate: r.StartDate, EndDate: r.EndDate})
		if err != nil {
			return err
		}
		if overlaps {
			return ErrContractOverlaps
		}
	case !appendix:
		has, err := store.HasPostedAppendix.Run(ctx, pgtype.Int8{Int64: r.ID, Valid: true})
		if err != nil {
			return err
		}
		if has {
			return ErrContractHasAppendices
		}
	}
	return nil
}

func within(d, start, end pgtype.Date) bool {
	return !d.Time.Before(start.Time) && (!end.Valid || !d.Time.After(end.Time))
}

// contractAt returns the money terms in force for an employee at date (YYYY-MM-DD):
// those of the posted original covering it, or of its latest posted appendix effective
// by then. ok is false when no posted contract covers the date. The caller checks
// hrm.salary.view; the read is audited on the contract the terms came from.
func (s *Service) contractAt(ctx context.Context, employeeID int64, date string) (t ContractTerms, ok bool, err error) {
	err = platform.InTx(ctx, func(ctx context.Context) error {
		r, err := store.ContractTermsAt.Run(ctx, store.ContractTermsAtParams{EmployeeID: employeeID, At: platform.NullDate(&date)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := s.d.Audit.RecordFor(ctx, "hrm.contract_terms_viewed", audit.Ref{Type: contractType, ID: r.ID}, nil); err != nil {
			return err
		}
		t, err = openTerms(ctx, r.Terms)
		ok = err == nil
		return err
	})
	return t, ok, err
}

// EmployeeContracts lists an employee's contracts in the actor's scope, each original
// followed by its appendices, without their terms.
func (s *Service) EmployeeContracts(ctx context.Context, employeeID int64) ([]ContractListItem, error) {
	e, err := s.visible(ctx, employeeID)
	if err != nil {
		return nil, err
	}
	sc, err := s.d.IAM.Scope(ctx, "hrm", PermContractView)
	if err != nil {
		return nil, err
	}
	// An appendix is a new contract of the employee, so it needs what creating one needs.
	write, err := s.canWriteContract(ctx, e.OrgUnitID)
	if err != nil {
		return nil, err
	}
	write = write && platform.ProductGate(ctx, "hrm", platform.ClassWrite) == nil
	rows, err := store.ListEmployeeContracts.Run(ctx, store.ListEmployeeContractsParams{EmployeeID: employeeID, AllUnits: sc.All, Units: sc.Units})
	out := make([]ContractListItem, len(rows))
	numbers := map[int64]string{}
	for _, r := range rows {
		numbers[r.ID] = r.Number
	}
	for i, r := range rows {
		out[i] = ContractListItem{
			ID: r.ID, Number: r.Number, Status: r.Status, EmployeeID: e.ID, EmployeeCode: e.Code, EmployeeName: e.FullName,
			ParentID: platform.Int8Ptr(r.ParentID), ContractTypeName: r.ContractTypeName,
			StartDate: *platform.DatePtr(r.StartDate), EndDate: platform.DatePtr(r.EndDate), AllowedActions: []string{},
		}
		if n, ok := numbers[r.ParentID.Int64]; r.ParentID.Valid && ok {
			out[i].ParentNumber = &n
		}
		if write && !r.ParentID.Valid && r.Status != string(record.Cancelled) {
			out[i].AllowedActions = append(out[i].AllowedActions, "add_appendix")
		}
	}
	return out, err
}

// Contracts lists every contract and appendix in the actor's scope, without their terms.
func (s *Service) Contracts(ctx context.Context, f ContractFilter) (ContractList, error) {
	out := ContractList{Items: []ContractListItem{}}
	sc, err := s.d.IAM.DataScope(ctx, "hrm", PermContractView)
	if err != nil {
		return out, err
	}
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return out, err
	}
	page, err := contractList.Run(ctx, contractQuery(sc, f, today))
	if err != nil {
		return out, err
	}
	out.Total = page.Total
	for _, r := range page.Items {
		out.Items = append(out.Items, ContractListItem{
			ID: r.ID, Number: r.Number, Status: r.Status, EmployeeID: r.EmployeeID, EmployeeCode: r.EmployeeCode,
			EmployeeName: r.EmployeeName, ParentID: platform.Int8Ptr(r.ParentID), ParentNumber: platform.TextPtr(r.ParentNumber),
			ContractTypeName: r.ContractTypeName, StartDate: *platform.DatePtr(r.StartDate), EndDate: platform.DatePtr(r.EndDate),
			AllowedActions: []string{},
		})
	}
	return out, nil
}

// Contract returns one contract; one the actor may not view does not exist. The terms
// come only with hrm.salary.view, and returning them is audited.
func (s *Service) Contract(ctx context.Context, id int64) (Contract, error) {
	var out Contract
	err := platform.InTx(ctx, func(ctx context.Context) error {
		ref := record.Ref{Type: contractType, ID: id}
		d, err := s.d.Record.Read(ctx, ref)
		if err != nil {
			return err
		}
		r, err := store.GetContract.Run(ctx, id)
		if err != nil {
			return err
		}
		actions, err := s.d.Record.Actions(ctx, d)
		if err != nil {
			return err
		}
		out = Contract{
			ID: id, Number: d.Number, Status: string(d.Status), Version: d.Version, EmployeeID: r.EmployeeID,
			EmployeeCode: r.EmployeeCode, EmployeeName: r.EmployeeName, ParentID: platform.Int8Ptr(r.ParentID),
			ParentNumber: platform.TextPtr(r.ParentNumber), ContractTypeID: r.ContractTypeID, ContractTypeName: r.ContractTypeName,
			StartDate: *platform.DatePtr(r.StartDate), EndDate: platform.DatePtr(r.EndDate), PartTime: boolPtr(r.PartTime), AllowedActions: actions,
		}
		if ok, err := s.allowed(ctx, PermSalaryView, r.OrgUnitID); err != nil || !ok {
			return err
		}
		if err := s.d.Audit.RecordFor(ctx, "hrm.contract_terms_viewed", audit.Ref(ref), nil); err != nil {
			return err
		}
		t, err := openTerms(ctx, r.Terms)
		out.Terms = &t
		return err
	})
	return out, err
}

// CreateContract adds a draft contract, or an appendix when ParentID is set.
func (s *Service) CreateContract(ctx context.Context, in NewContract) (int64, error) {
	var id int64
	err := platform.InTx(ctx, func(ctx context.Context) error {
		// An employee the actor cannot see does not exist, so ids cannot be probed.
		if err := s.d.Record.Visible(ctx, record.Ref{Type: employeeType, ID: in.EmployeeID}, record.View); err != nil {
			return err
		}
		e, err := store.GetEmployee.Run(ctx, in.EmployeeID)
		if errors.Is(err, pgx.ErrNoRows) {
			return platform.ErrNotFound
		}
		if err != nil {
			return err
		}
		// Create checks the contract permission; writing one also means entering its money terms.
		if err := s.require(ctx, PermSalaryView, e.OrgUnitID); err != nil {
			return err
		}
		var parent *store.GetContractRow
		if in.ParentID != nil {
			p, err := store.GetContract.Run(ctx, *in.ParentID)
			if errors.Is(err, pgx.ErrNoRows) || err == nil && (p.EmployeeID != e.ID || p.ParentID.Valid) {
				return ErrContractParent
			}
			if err != nil {
				return err
			}
			parent = &p
		}
		h, row, typeName, err := s.contractHeader(ctx, e.OrgUnitID, parent, &in.ContractFields)
		if err != nil {
			return err
		}
		h.RequestID = in.RequestID
		d, err := s.d.Record.Create(ctx, contractType, h)
		id = d.ID
		if err != nil || d.Reused {
			return err
		}
		// After Create, so a create-once key's lock comes first; an original held by a
		// request takes no appendix.
		if parent != nil {
			if _, err := s.d.Record.LockToDepend(ctx, record.Ref{Type: contractType, ID: *in.ParentID}); err != nil {
				return err
			}
		}
		row.ID, row.EmployeeID, row.ParentID = id, e.ID, platform.NullInt8(in.ParentID)
		if err := store.CreateContract.Run(ctx, row); err != nil {
			return err
		}
		return s.d.Audit.RecordChanges(ctx, "hrm.contract_created", audit.Ref{Type: contractType, ID: id}, contractChanges(nil, "", &in.ContractFields, typeName))
	})
	return id, err
}

// UpdateContract replaces the fields of a draft at the version the actor saw.
func (s *Service) UpdateContract(ctx context.Context, id int64, in ContractUpdate) error {
	return platform.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.d.Record.Read(ctx, record.Ref{Type: contractType, ID: id}); err != nil {
			return err
		}
		old, err := store.GetContract.Run(ctx, id)
		if err != nil {
			return err
		}
		var parent *store.GetContractRow
		if old.ParentID.Valid {
			p, err := store.GetContract.Run(ctx, old.ParentID.Int64)
			if err != nil {
				return err
			}
			parent = &p
		}
		h, row, typeName, err := s.contractHeader(ctx, old.OrgUnitID, parent, &in.ContractFields)
		if err != nil {
			return err
		}
		// Edit checks the actor may write the contract, salary included, before the old terms are opened.
		if _, err := s.d.Record.Edit(ctx, record.Ref{Type: contractType, ID: id}, in.Version, h); err != nil {
			return err
		}
		if err := store.UpdateContract.Run(ctx, store.UpdateContractParams{
			ID: id, ContractTypeID: row.ContractTypeID, StartDate: row.StartDate, EndDate: row.EndDate, Terms: row.Terms, PartTime: row.PartTime,
		}); err != nil {
			return err
		}
		terms, err := openTerms(ctx, old.Terms)
		if err != nil {
			return err
		}
		before := ContractFields{ContractTypeID: old.ContractTypeID, StartDate: *platform.DatePtr(old.StartDate), EndDate: platform.DatePtr(old.EndDate), PartTime: boolPtr(old.PartTime), Terms: terms}
		return s.d.Audit.RecordChanges(ctx, "hrm.contract_updated", audit.Ref{Type: contractType, ID: id}, contractChanges(&before, old.ContractTypeName, &in.ContractFields, typeName))
	})
}

// deleteContract keeps an original with appendices.
func deleteContract(ctx context.Context, id int64) error {
	err := store.DeleteContract.Run(ctx, id)
	if platform.Violates(err, "contracts_parent_id_fkey") {
		return ErrContractHasAppendices
	}
	return err
}

// contractHeader checks the fields and builds the record header and the row. An appendix
// (parent set) takes its original's kind and has no end date; in is updated to match.
func (s *Service) contractHeader(ctx context.Context, unit int64, parent *store.GetContractRow, in *ContractFields) (h record.Header, row store.CreateContractParams, typeName string, err error) {
	start := platform.NullDate(&in.StartDate)
	if parent != nil {
		in.ContractTypeID, in.EndDate = parent.ContractTypeID, nil
		if !within(start, parent.StartDate, parent.EndDate) {
			return h, row, "", ErrAppendixDate
		}
	} else if in.EndDate != nil && *in.EndDate < in.StartDate {
		return h, row, "", ErrContractDates
	}
	if in.Terms.Salary < 0 {
		return h, row, "", ErrContractTerms
	}
	if in.Terms.Lines == nil {
		in.Terms.Lines = []ContractLine{}
	}
	for i, l := range in.Terms.Lines {
		switch {
		case strings.TrimSpace(l.Name) == "":
			return h, row, "", contractLineErr("contract_line_name_required", i+1)
		case l.Amount < 0:
			return h, row, "", contractLineErr("invalid_contract_line_amount", i+1)
		// A salary allowance is always taxable; only a support may be tax-free.
		case l.Kind != "allowance" && l.Kind != "support" || l.Kind == "allowance" && !l.Taxable:
			return h, row, "", ErrContractTerms
		case l.Kind == "support" && l.Insured == nil:
			return h, row, "", contractLineErr("contract_line_insured_required", i+1)
		case l.Kind == "allowance":
			in.Terms.Lines[i].Insured = nil // always
		}
	}
	t, err := store.GetContractType.Run(ctx, in.ContractTypeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return h, row, "", platform.ErrNotFound
	}
	if err != nil {
		return h, row, "", err
	}
	// An appendix keeps its original's kind even after the kind stops being offered.
	if !t.Active && parent == nil {
		return h, row, "", ErrContractTypeInactive
	}
	switch {
	case parent == nil && t.FixedTerm && in.EndDate == nil:
		return h, row, "", ErrContractEndRequired
	case parent == nil && !t.FixedTerm && in.EndDate != nil:
		return h, row, "", ErrContractEndForbidden
	}
	raw, err := json.Marshal(in.Terms)
	if err != nil {
		return h, row, "", err
	}
	row = store.CreateContractParams{ContractTypeID: t.ID, StartDate: start, EndDate: platform.NullDate(in.EndDate), Terms: platform.Encrypt(ctx, termsAAD, raw), PartTime: nullBool(in.PartTime)}
	h = record.Header{Date: in.StartDate, OrgUnitID: unit, Fields: map[string]string{"contract_kind": strconv.FormatInt(t.ID, 10)}}
	return h, row, t.Name, nil
}

// contractChanges names the kind rather than its id; the terms are stored encrypted.
func contractChanges(old *ContractFields, oldType string, n *ContractFields, newType string) []audit.Change {
	var o ContractFields
	var oldTerms *ContractTerms
	if old != nil {
		o, oldTerms = *old, &old.Terms
	}
	return []audit.Change{
		{Field: "contract_type", Old: oldType, New: newType},
		{Field: "start_date", Old: o.StartDate, New: n.StartDate},
		{Field: "end_date", Old: o.EndDate, New: n.EndDate},
		{Field: "part_time", Old: o.PartTime, New: n.PartTime},
		{Field: "terms", Old: oldTerms, New: &n.Terms, Sensitive: true},
	}
}

func boolPtr(v pgtype.Bool) *bool {
	if !v.Valid {
		return nil
	}
	return &v.Bool
}

func nullBool(v *bool) pgtype.Bool { return pgtype.Bool{Bool: deref(v), Valid: v != nil} }

func openTerms(ctx context.Context, sealed []byte) (ContractTerms, error) {
	var t ContractTerms
	raw, err := platform.Decrypt(ctx, termsAAD, sealed)
	if err != nil {
		return t, err
	}
	return t, json.Unmarshal(raw, &t)
}

// contractLineErr names the line (1-based) of the terms a value is wrong on.
func contractLineErr(code string, line int) error {
	return &platform.Error{Status: http.StatusUnprocessableEntity, Code: code, Params: map[string]any{"line": line}}
}
