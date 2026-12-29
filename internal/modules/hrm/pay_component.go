package hrm

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

const entriesAAD = "hrm.payroll_entries.data"

var (
	ErrPayComponentTaken = &platform.Error{Status: http.StatusConflict, Code: "pay_component_taken"}
	// Payrolls were computed with it: what it is for tax stays.
	ErrPayComponentUsed = &platform.Error{Status: http.StatusConflict, Code: "pay_component_used"}
	ErrPayrollEntry     = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_payroll_entry"}
)

type PayComponentInput struct {
	Name    string  `json:"name" minLength:"1" maxLength:"100"`
	Taxable bool    `json:"taxable" doc:"Part of the taxable income; fixed once a payroll has it"`
	Basis   *string `json:"basis" maxLength:"500" doc:"On what ground it is exempt: required then, dropped from a taxable one"`
	Active  bool    `json:"active"`
}

// PayComponent is something paid beside what the contract and the attendance come to.
type PayComponent struct {
	ID      int64   `json:"id"`
	Name    string  `json:"name"`
	Taxable bool    `json:"taxable"`
	Basis   *string `json:"basis"`
	Active  bool    `json:"active"`
	Used    bool    `json:"used" doc:"On a payroll: whether it is taxable cannot change"`
}

// PayrollEntryInput is what an employee gets of a component. Taking money back is an adjustment.
type PayrollEntryInput struct {
	EmployeeID  int64  `json:"employee_id"`
	ComponentID int64  `json:"component_id"`
	Amount      int64  `json:"amount" minimum:"1" maximum:"1000000000000" doc:"Đồng"`
	Note        string `json:"note" maxLength:"1000" doc:"For who works on the payroll; not on the payslip"`
}

type PayrollEntry struct {
	EmployeeCode  string `json:"employee_code"`
	EmployeeName  string `json:"employee_name"`
	ComponentName string `json:"component_name"`
	Taxable       bool   `json:"taxable"`
	PayrollEntryInput
}

// PayrollEntries replaces every entry of a draft: one per employee and component.
type PayrollEntries struct {
	Version int32               `json:"version"`
	Items   []PayrollEntryInput `json:"items" nullable:"false" maxItems:"5000"`
}

// entryData is what of an entry is encrypted.
type entryData struct {
	Amount int64  `json:"amount"`
	Note   string `json:"note"`
}

// PayComponents lists every component, inactive ones included.
func (s *Service) PayComponents(ctx context.Context) ([]PayComponent, error) {
	rows, err := store.PayComponents.Run(ctx)
	out := make([]PayComponent, len(rows))
	for i, r := range rows {
		out[i] = PayComponent{ID: r.ID, Name: r.Name, Taxable: r.Taxable, Basis: platform.TextPtr(r.Basis), Active: r.Active, Used: r.Used}
	}
	return out, err
}

// SavePayComponent creates a component (id 0) or replaces one. Components are tenant-wide.
func (s *Service) SavePayComponent(ctx context.Context, id int64, in PayComponentInput) (int64, error) {
	if err := s.d.IAM.RequireTenantWide(ctx, "hrm", PermPayComponentManage); err != nil {
		return 0, err
	}
	blank := func(field string) error {
		return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_request", Params: map[string]any{"fields": []string{field}}}
	}
	// Payslips print it.
	if in.Name = strings.TrimSpace(in.Name); in.Name == "" {
		return 0, blank("name")
	}
	var basis pgtype.Text
	if !in.Taxable {
		basis.String = strings.TrimSpace(deref(in.Basis))
		basis.Valid = true
		if basis.String == "" {
			return 0, blank("basis")
		}
	}
	err := platform.InTx(ctx, func(ctx context.Context) error {
		if id == 0 {
			var err error
			if id, err = store.CreatePayComponent.Run(ctx, store.CreatePayComponentParams{Name: in.Name, Taxable: in.Taxable, Basis: basis, Active: in.Active}); err != nil {
				return err
			}
		} else {
			// Locked before looking: it waits for an entry being saved, whose foreign key holds it.
			old, err := store.LockPayComponent.Run(ctx, id)
			if errors.Is(err, pgx.ErrNoRows) {
				return platform.ErrNotFound
			}
			if err != nil {
				return err
			}
			if old.Taxable != in.Taxable {
				if used, err := store.PayComponentUsed.Run(ctx, id); err != nil || used {
					return platform.OrErr(err, ErrPayComponentUsed)
				}
			}
			if err := store.UpdatePayComponent.Run(ctx, store.UpdatePayComponentParams{ID: id, Name: in.Name, Taxable: in.Taxable, Basis: basis, Active: in.Active}); err != nil {
				return err
			}
		}
		return s.d.Audit.Record(ctx, "hrm.pay_component_saved", map[string]any{"id": id, "name": in.Name, "taxable": in.Taxable, "basis": platform.TextPtr(basis), "active": in.Active})
	})
	return id, err
}

// entries decrypts what was entered on a payroll.
func (s *Service) entries(ctx context.Context, id int64) ([]PayrollEntry, error) {
	rows, err := store.PayrollEntries.Run(ctx, id)
	out := make([]PayrollEntry, len(rows))
	for i, r := range rows {
		raw, err := platform.Decrypt(ctx, entriesAAD, r.Data)
		if err != nil {
			return nil, err
		}
		var d entryData
		if err := json.Unmarshal(raw, &d); err != nil {
			return nil, err
		}
		out[i] = PayrollEntry{EmployeeCode: r.Code, EmployeeName: r.FullName, ComponentName: r.ComponentName, Taxable: r.Taxable,
			PayrollEntryInput: PayrollEntryInput{EmployeeID: r.EmployeeID, ComponentID: r.ComponentID, Amount: d.Amount, Note: d.Note}}
	}
	return out, err
}

// SavePayrollEntries replaces what was entered on a draft at the version the actor saw and queues a
// new computation; until it is done the payroll counts as not computed.
func (s *Service) SavePayrollEntries(ctx context.Context, id int64, in PayrollEntries) (int64, error) {
	var job int64
	err := platform.InTx(ctx, func(ctx context.Context) error {
		if err := s.replaceEntries(ctx, id, in); err != nil {
			return err
		}
		var err error
		job, err = s.computeEntered(ctx, id)
		return err
	})
	return job, err
}

// computeEntered queues the computation of a payroll whose entries were just replaced.
func (s *Service) computeEntered(ctx context.Context, id int64) (int64, error) {
	p, err := store.GetPayroll.Run(ctx, id)
	if err != nil {
		return 0, err
	}
	d, err := s.d.Record.Get(ctx, record.Ref{Type: payrollType, ID: id})
	if err != nil {
		return 0, err
	}
	return s.queueCompute(ctx, p, d.Version)
}

func (s *Service) replaceEntries(ctx context.Context, id int64, in PayrollEntries) error {
	return platform.InTx(ctx, func(ctx context.Context) error {
		ref := record.Ref{Type: payrollType, ID: id}
		if _, err := s.d.Record.Read(ctx, ref); err != nil {
			return err
		}
		p, err := store.GetPayroll.Run(ctx, id)
		if err != nil {
			return err
		}
		if _, err := s.d.Record.Touch(ctx, ref, in.Version); err != nil {
			return err
		}
		if err := s.require(ctx, PermSalaryView, p.LegalEntityID); err != nil {
			return err
		}
		before, err := s.entries(ctx, id)
		if err != nil {
			return err
		}
		if err := s.checkEntries(ctx, p, before, in.Items); err != nil {
			return err
		}
		if err := store.DeletePayrollEntries.Run(ctx, id); err != nil {
			return err
		}
		for _, x := range in.Items {
			raw, err := json.Marshal(entryData{Amount: x.Amount, Note: x.Note})
			if err != nil {
				return err
			}
			if err := store.InsertPayrollEntry.Run(ctx, store.InsertPayrollEntryParams{PayrollID: id, EmployeeID: x.EmployeeID, ComponentID: x.ComponentID,
				Data: platform.Encrypt(ctx, entriesAAD, raw)}); err != nil {
				return err
			}
		}
		if err := store.ClearPayrollComputed.Run(ctx, id); err != nil {
			return err
		}
		old := make([]PayrollEntryInput, len(before))
		for i, x := range before {
			old[i] = x.PayrollEntryInput
		}
		return s.d.Audit.RecordChanges(ctx, "hrm.payroll_entries_changed", audit.Ref(ref), []audit.Change{
			{Field: "entries", Old: old, New: in.Items, Sensitive: true},
		})
	})
}

// checkEntries refuses what may not be entered: someone of another legal entity, a component gone
// or retired since, the same one twice for a person.
func (s *Service) checkEntries(ctx context.Context, p store.GetPayrollRow, before []PayrollEntry, items []PayrollEntryInput) error {
	type key struct{ employee, component int64 }
	seen, people, kept := map[key]bool{}, map[int64]string{}, map[int64]bool{}
	for _, x := range before {
		kept[x.ComponentID] = true
	}
	var ids []int64
	for _, x := range items {
		ids = append(ids, x.ComponentID)
	}
	rows, err := store.PayComponentsByID.Run(ctx, ids)
	if err != nil {
		return err
	}
	for _, x := range items {
		i := slices.IndexFunc(rows, func(c store.HrmPayComponent) bool { return c.ID == x.ComponentID })
		if i < 0 || x.Amount <= 0 || p.EmployeeID.Valid && x.EmployeeID != p.EmployeeID.Int64 {
			return ErrPayrollEntry
		}
		c := rows[i]
		if !c.Active && !kept[c.ID] {
			return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "pay_component_inactive", Params: map[string]any{"name": c.Name}}
		}
		if _, ok := people[x.EmployeeID]; !ok {
			// Only an employee of the payroll's legal entity: their pay is read into it.
			e, err := store.GetEmployee.Run(ctx, x.EmployeeID)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrPayrollEntry
			}
			if err != nil {
				return err
			}
			if le, err := s.d.IAM.LegalEntityOf(ctx, e.OrgUnitID); err != nil || le != p.LegalEntityID {
				return platform.OrErr(err, ErrPayrollEntry)
			}
			people[x.EmployeeID] = e.Code + " · " + e.FullName
		}
		k := key{x.EmployeeID, x.ComponentID}
		if seen[k] {
			return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "payroll_entry_twice", Params: map[string]any{"who": people[x.EmployeeID], "name": c.Name}}
		}
		seen[k] = true
	}
	return nil
}

// withEntryNames adds to the names of a payroll's items those of what was entered on lines, as they
// were when it was computed.
func withEntryNames(names map[string]map[string]string, lines ...payrollLine) map[string]map[string]string {
	out := maps.Clone(names)
	for _, l := range lines {
		for _, x := range l.Input.Entries {
			out[vn.EntryCode(x.Component)] = map[string]string{"und": x.Name} // no language of its own
		}
	}
	return out
}

// withoutPay leaves of a department's items what its totals show to who may not see salaries: in a
// small one, an item of the income is one person's.
func withoutPay(a pay.Amounts) pay.Amounts {
	a.Items = slices.DeleteFunc(slices.Clone(a.Items), func(i pay.PayItem) bool {
		return i.Class == pay.EarningItem || i.Class == pay.TaxBaseItem || i.Class == pay.ContributionBaseItem
	})
	return a
}
