package hrm

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/dataio"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

const (
	entriesIO     = "hrm.payroll_entries"
	maxEntries    = 5000 // as the API takes
	maxEntryNote  = 1000
	maxEntryMoney = 1_000_000_000_000
)

func (s *Service) registerEntriesIO() {
	s.d.DataIO.RegisterImport(dataio.Import{Kind: entriesIO, Product: "hrm", TextColumns: []int{0},
		Header: func(ctx context.Context, params json.RawMessage) ([]string, error) {
			if _, err := s.enteredPayroll(ctx, params, record.Edit); err != nil {
				return nil, err
			}
			return s.entryColumns(ctx)
		},
		Run: s.importEntries,
		Then: func(ctx context.Context, params json.RawMessage) (int64, error) {
			p, err := s.enteredPayroll(ctx, params, record.Edit)
			if err != nil {
				return 0, err
			}
			return s.computeEntered(ctx, p.ID)
		}})
	s.d.DataIO.RegisterExport(dataio.Export{Kind: entriesIO, Product: "hrm", Run: s.exportEntries,
		Check: func(ctx context.Context, params json.RawMessage) error {
			_, err := s.enteredPayroll(ctx, params, record.View)
			return err
		}})
}

// enteredPayroll is the payroll whose entries a file holds, for who may do action on it and see pay.
func (s *Service) enteredPayroll(ctx context.Context, params json.RawMessage, action record.Action) (store.GetPayrollRow, error) {
	var in PayrollParams
	if err := json.Unmarshal(params, &in); err != nil || in.PayrollID == 0 {
		return store.GetPayrollRow{}, dataio.ErrInvalidParams
	}
	if ok, err := s.d.Record.Can(ctx, payrollType, in.PayrollID, action); err != nil || !ok {
		return store.GetPayrollRow{}, platform.OrErr(err, platform.ErrForbidden)
	}
	p, err := store.GetPayroll.Run(ctx, in.PayrollID)
	if err != nil {
		return p, err
	}
	return p, s.require(ctx, PermSalaryView, p.LegalEntityID)
}

// entryColumns is Mã NV | Họ tên | Khoản chi trả | Số tiền | Ghi chú. The name is for who reads the
// file: the code says who is paid.
func (s *Service) entryColumns(ctx context.Context) ([]string, error) {
	loc, err := s.locale(ctx)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, k := range []string{"code", "name", "component", "amount", "note"} {
		out = append(out, platform.Translate(loc, "hrm.import.header."+k, nil))
	}
	return out, nil
}

// exportEntries writes what is entered in the import's layout, so the file can be changed and
// brought back.
func (s *Service) exportEntries(ctx context.Context, params json.RawMessage) (dataio.Sheet, error) {
	p, err := s.enteredPayroll(ctx, params, record.View)
	if err != nil {
		return dataio.Sheet{}, err
	}
	header, err := s.entryColumns(ctx)
	if err != nil {
		return dataio.Sheet{}, err
	}
	d, err := s.d.Record.Get(ctx, record.Ref{Type: payrollType, ID: p.ID})
	if err != nil {
		return dataio.Sheet{}, err
	}
	entries, err := s.entries(ctx, p.ID)
	if err != nil {
		return dataio.Sheet{}, err
	}
	rows := make([][]any, len(entries))
	for i, x := range entries {
		rows[i] = []any{x.EmployeeCode, x.EmployeeName, x.ComponentName, x.Amount, x.Note}
	}
	loc, err := s.locale(ctx)
	if err != nil {
		return dataio.Sheet{}, err
	}
	return dataio.Sheet{Name: platform.Translate(loc, "hrm.import.sheet.payroll_entries", map[string]any{"number": d.Number}), Header: header, Rows: rows, TextColumns: []int{0}}, nil
}

// wholeMoney is a whole amount as spreadsheets store it: 500000, 500000.0, 1.5E7, or what a formula
// leaves of one, 1499999.9999999998. 30.000 typed as text would read as thirty: no separator is taken.
var wholeMoney = regexp.MustCompile(`^(\d{1,13}(\.0|\.\d{5,}[1-9])?|\d(\.\d{1,17})?[eE]\+?\d{1,2})$`)

func cellMoney(cell string) (int64, bool) {
	cell = strings.TrimSpace(cell)
	if !wholeMoney.MatchString(cell) {
		return 0, false
	}
	d, err := decimal.NewFromString(cell)
	if err != nil || d.GreaterThan(decimal.NewFromInt(maxEntryMoney)) {
		return 0, false
	}
	whole := d.Round(0)
	return whole.IntPart(), whole.IsPositive() && d.Sub(whole).Abs().LessThan(decimal.New(1, -4))
}

// importEntries replaces every entry of a draft with the file's, at the version the actor saw: it
// would undo what someone else entered since. Messages
// leave out the amounts: the job that carries them is not encrypted.
func (s *Service) importEntries(ctx context.Context, params json.RawMessage, rows [][]string) ([]dataio.RowError, error) {
	p, err := s.enteredPayroll(ctx, params, record.Edit)
	if err != nil {
		return nil, err
	}
	var in EntriesParams
	if err := json.Unmarshal(params, &in); err != nil {
		return nil, dataio.ErrInvalidParams
	}
	if n := len(slices.DeleteFunc(slices.Clone(rows), func(r []string) bool { return r == nil })); n > maxEntries {
		return nil, &platform.Error{Status: http.StatusUnprocessableEntity, Code: dataio.ErrTooManyRows.Code, Params: map[string]any{"max": maxEntries}}
	}
	header, err := s.entryColumns(ctx)
	if err != nil {
		return nil, err
	}
	known, err := s.knownCodes(ctx, rows)
	if err != nil {
		return nil, err
	}
	all, err := s.PayComponents(ctx)
	if err != nil {
		return nil, err
	}
	components := map[string]PayComponent{}
	for _, c := range all {
		components[strings.ToLower(c.Name)] = c
	}
	before, err := s.entries(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	kept := map[int64]bool{} // one retired since stays on the payroll that has it
	for _, x := range before {
		kept[x.ComponentID] = true
	}
	type key struct{ employee, component int64 }
	seen, entities := map[key]bool{}, map[int64]int64{}
	var errs []dataio.RowError
	items := []PayrollEntryInput{}
	for i, row := range rows {
		if row == nil {
			continue
		}
		wrong := func(code string, params map[string]any) {
			errs = append(errs, dataio.RowError{Row: i, Code: code, Params: params})
		}
		code, name, note := strings.TrimSpace(row[0]), strings.TrimSpace(row[2]), strings.TrimSpace(row[4])
		if code == "" {
			wrong("code_required", nil)
			continue
		}
		e, ok := known[strings.ToLower(code)]
		if ok {
			le, asked := entities[e.OrgUnitID]
			if !asked {
				if le, err = s.d.IAM.LegalEntityOf(ctx, e.OrgUnitID); err != nil {
					return nil, err
				}
				entities[e.OrgUnitID] = le
			}
			ok = le == p.LegalEntityID && (!p.EmployeeID.Valid || e.ID == p.EmployeeID.Int64)
		}
		c, listed := components[strings.ToLower(name)]
		amount, whole := cellMoney(row[3])
		switch k := (key{e.ID, c.ID}); {
		case !ok:
			// Unknown and elsewhere read the same, so the file cannot probe other legal entities.
			wrong("employee_not_in_entity", map[string]any{"code": code})
		case name == "" || !listed && !strings.ContainsFunc(name, unicode.IsLetter): // perhaps an amount, a column off
			wrong("component_required", nil)
		case !listed:
			wrong("unknown_component", map[string]any{"value": name})
		case !c.Active && !kept[c.ID]:
			wrong("component_inactive", map[string]any{"value": c.Name})
		case !whole:
			wrong("invalid_amount", map[string]any{"code": code})
		case utf8.RuneCountInString(note) > maxEntryNote:
			wrong("too_long", map[string]any{"column": header[4], "max": maxEntryNote})
		case seen[k]:
			wrong("entry_twice", map[string]any{"code": code, "value": c.Name})
		default:
			seen[k] = true
			items = append(items, PayrollEntryInput{EmployeeID: e.ID, ComponentID: c.ID, Amount: amount, Note: note})
		}
	}
	switch {
	case len(errs) > 0:
		return errs, nil
	case len(items) == 0:
		return nil, dataio.ErrEmptyFile // the template sent back would clear the payroll
	}
	return nil, s.replaceEntries(ctx, p.ID, PayrollEntries{Version: in.Version, Items: items})
}
