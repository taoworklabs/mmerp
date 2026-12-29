package hrm

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/dataio"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/platform"
)

const (
	openingPaysIO   = "hrm.payroll_opening_pays"
	openingPeopleIO = "hrm.payroll_opening_people"
	// The first three columns are text, so Excel makes no date of a month nor a fraction of 10%.
	maxOpeningHours = 1000
)

var (
	openingClasses       = []string{vn.Progressive, vn.Flat, vn.NonResident}
	openingPaysColumns   = []string{"code", "name", "paid_month", "tax_class", "taxable", "exempt", "insurance", "personal_deduction", "dependent_deduction", "dependents", "tax"}
	openingPeopleColumns = []string{"code", "name", "insured_salary", "overtime_hours"}
)

func (s *Service) registerOpeningIO() {
	for _, x := range []struct {
		kind    string
		columns []string
		text    []int
		run     func(context.Context, json.RawMessage, [][]string) ([]dataio.RowError, error)
		rows    func(context.Context, store.GetOpeningRow, string) ([][]any, error)
	}{
		{openingPaysIO, openingPaysColumns, []int{0, 2, 3}, s.importOpeningPays, s.openingPayRows},
		{openingPeopleIO, openingPeopleColumns, []int{0}, s.importOpeningPeople, s.openingPeopleRows},
	} {
		s.d.DataIO.RegisterImport(dataio.Import{Kind: x.kind, Product: "hrm", TextColumns: x.text, Run: x.run,
			Header: func(ctx context.Context, params json.RawMessage) ([]string, error) {
				if _, _, err := s.openingFor(ctx, params, record.Edit); err != nil {
					return nil, err
				}
				return s.openingHeader(ctx, x.columns)
			}})
		s.d.DataIO.RegisterExport(dataio.Export{Kind: x.kind, Product: "hrm",
			Check: func(ctx context.Context, params json.RawMessage) error {
				_, _, err := s.openingFor(ctx, params, record.View)
				return err
			},
			Run: func(ctx context.Context, params json.RawMessage) (dataio.Sheet, error) {
				o, _, err := s.openingFor(ctx, params, record.View)
				if err != nil {
					return dataio.Sheet{}, err
				}
				header, err := s.openingHeader(ctx, x.columns)
				if err != nil {
					return dataio.Sheet{}, err
				}
				loc, err := s.locale(ctx)
				if err != nil {
					return dataio.Sheet{}, err
				}
				rows, err := x.rows(ctx, o, loc)
				if err == nil && len(rows) == 0 {
					rows, err = s.openingStaffRows(ctx, o, len(header))
				}
				return dataio.Sheet{Name: platform.Translate(loc, "hrm.import.sheet."+strings.TrimPrefix(x.kind, "hrm."), map[string]any{"number": o.Number}),
					Header: header, Rows: rows, TextColumns: x.text}, err
			}})
	}
}

// openingFor is the opening figures a file is of, for who may do action on them and see pay.
func (s *Service) openingFor(ctx context.Context, params json.RawMessage, action record.Action) (store.GetOpeningRow, int32, error) {
	var in OpeningParams
	if err := json.Unmarshal(params, &in); err != nil || in.OpeningID == 0 {
		return store.GetOpeningRow{}, 0, dataio.ErrInvalidParams
	}
	if ok, err := s.d.Record.Can(ctx, openingType, in.OpeningID, action); err != nil || !ok {
		return store.GetOpeningRow{}, 0, platform.OrErr(err, platform.ErrForbidden)
	}
	o, err := store.GetOpening.Run(ctx, in.OpeningID)
	if err != nil {
		return o, 0, err
	}
	return o, in.Version, s.require(ctx, PermSalaryView, o.LegalEntityID)
}

func (s *Service) openingHeader(ctx context.Context, columns []string) ([]string, error) {
	loc, err := s.locale(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(columns))
	for i, k := range columns {
		out[i] = platform.Translate(loc, "hrm.import.header."+k, nil)
	}
	return out, nil
}

func className(loc, class string) string {
	return platform.Translate(loc, "hrm.opening.class."+class, nil)
}

func (s *Service) openingPayRows(ctx context.Context, o store.GetOpeningRow, loc string) ([][]any, error) {
	rows, err := store.OpeningPays.Run(ctx, o.ID)
	out := make([][]any, len(rows))
	for i, r := range rows {
		a, err := openPay(ctx, r.Data)
		if err != nil {
			return nil, err
		}
		out[i] = []any{r.Code, r.FullName, r.Month.Time.Format("01/2006"), className(loc, r.Class), a.Taxable, a.Exempt, a.Insurance, a.Personal, a.Dependent, int64(a.Dependents), a.Tax}
	}
	return out, err
}

func (s *Service) openingPeopleRows(ctx context.Context, o store.GetOpeningRow, _ string) ([][]any, error) {
	rows, err := store.OpeningPeople.Run(ctx, o.ID)
	out := make([][]any, len(rows))
	for i, r := range rows {
		p, err := openPerson(ctx, r.Data)
		if err != nil {
			return nil, err
		}
		hours, _ := record.ParseNumber(p.Overtime)
		out[i] = []any{r.Code, r.FullName, p.Insured, hours}
	}
	return out, err
}

// openingStaffRows lists who was employed before the first period, to be filled in.
func (s *Service) openingStaffRows(ctx context.Context, o store.GetOpeningRow, width int) ([][]any, error) {
	first := o.FirstPeriod.Time
	staff, err := s.openingStaff(ctx, o.LegalEntityID, openingInForce{First: first}.from().AddDate(0, -1, 0), first.AddDate(0, 0, -1))
	out := make([][]any, len(staff))
	for i, e := range staff {
		out[i] = make([]any, width)
		out[i][0], out[i][1] = e.Code, e.FullName
	}
	return out, err
}

// openingRows reads the rows of a file that say something of an employee of the legal entity. A row
// with only a code and a name was not filled in.
func (s *Service) openingRows(ctx context.Context, entity int64, rows [][]string, each func(i int, employee int64, row []string, wrong func(code string, params map[string]any))) ([]dataio.RowError, int, error) {
	known, err := s.knownCodes(ctx, rows)
	if err != nil {
		return nil, 0, err
	}
	var errs []dataio.RowError
	entities, filled := map[int64]int64{}, 0
	for i, row := range rows {
		if row == nil || !slices.ContainsFunc(row[2:], func(c string) bool { return strings.TrimSpace(c) != "" }) {
			continue
		}
		filled++
		wrong := func(code string, params map[string]any) {
			errs = append(errs, dataio.RowError{Row: i, Code: code, Params: params})
		}
		code := strings.TrimSpace(row[0])
		if code == "" {
			wrong("code_required", nil)
			continue
		}
		e, ok := known[strings.ToLower(code)]
		if ok {
			le, asked := entities[e.OrgUnitID]
			if !asked {
				if le, err = s.d.IAM.LegalEntityOf(ctx, e.OrgUnitID); err != nil {
					return nil, 0, err
				}
				entities[e.OrgUnitID] = le
			}
			ok = le == entity
		}
		if !ok {
			wrong("employee_not_in_entity", map[string]any{"code": code})
			continue
		}
		each(i, e.ID, row, wrong)
	}
	return errs, filled, nil
}

// importOpeningPays replaces the pay of a draft with the file's. Messages leave out the amounts: the
// job that carries them is not encrypted.
func (s *Service) importOpeningPays(ctx context.Context, params json.RawMessage, rows [][]string) ([]dataio.RowError, error) {
	o, version, err := s.openingFor(ctx, params, record.Edit)
	if err != nil {
		return nil, err
	}
	header, err := s.openingHeader(ctx, openingPaysColumns)
	if err != nil {
		return nil, err
	}
	type key struct {
		employee int64
		month    time.Time
		class    string
	}
	seen, pays := map[key]bool{}, []openingPay{}
	errs, filled, err := s.openingRows(ctx, o.LegalEntityID, rows, func(_ int, employee int64, row []string, wrong func(string, map[string]any)) {
		code := strings.TrimSpace(row[0])
		month, ok := cellMonth(row[2])
		if !ok {
			wrong("invalid_month", map[string]any{"code": code})
			return
		}
		if !openingMonth(o.FirstPeriod.Time, month) {
			wrong("month_outside_opening", map[string]any{"code": code, "month": month.Format("01/2006"),
				"from": openingInForce{First: o.FirstPeriod.Time}.from().Format("01/2006"), "to": o.FirstPeriod.Time.AddDate(0, openingTail-1, 0).Format("01/2006")})
			return
		}
		class := cellClass(row[3])
		if class == "" {
			wrong("invalid_tax_class", map[string]any{"code": code})
			return
		}
		x := openingPay{Employee: employee, Month: month, Class: class}
		for c, into := range map[int]*int64{4: &x.Taxable, 5: &x.Exempt, 6: &x.Insurance, 7: &x.Personal, 8: &x.Dependent, 10: &x.Tax} {
			if *into, ok = cellAmount(row[c]); !ok {
				wrong("invalid_opening_amount", map[string]any{"code": code, "column": header[c]})
				return
			}
		}
		n, ok := cellAmount(row[9])
		if !ok || n > 50 {
			wrong("invalid_opening_amount", map[string]any{"code": code, "column": header[9]})
			return
		}
		x.Dependents = int(n)
		k := key{employee, month, class}
		switch {
		case class != vn.Progressive && x.Personal+x.Dependent+n > 0:
			wrong("deduction_not_progressive", map[string]any{"code": code})
		case (x.Dependent > 0) != (n > 0):
			wrong("dependents_mismatch", map[string]any{"code": code})
		case x.Taxable+x.Exempt == 0:
			wrong("opening_pay_empty", map[string]any{"code": code})
		case seen[k]:
			wrong("opening_pay_twice", map[string]any{"code": code, "month": month.Format("01/2006")})
		default:
			seen[k] = true
			pays = append(pays, x)
		}
	})
	if err != nil || len(errs) > 0 {
		return errs, err
	}
	if filled == 0 {
		return nil, dataio.ErrEmptyFile
	}
	return nil, s.savePays(ctx, o.ID, version, pays)
}

func (s *Service) importOpeningPeople(ctx context.Context, params json.RawMessage, rows [][]string) ([]dataio.RowError, error) {
	o, version, err := s.openingFor(ctx, params, record.Edit)
	if err != nil {
		return nil, err
	}
	header, err := s.openingHeader(ctx, openingPeopleColumns)
	if err != nil {
		return nil, err
	}
	people := map[int64]openedPerson{}
	errs, filled, err := s.openingRows(ctx, o.LegalEntityID, rows, func(_ int, employee int64, row []string, wrong func(string, map[string]any)) {
		code := strings.TrimSpace(row[0])
		if _, twice := people[employee]; twice {
			wrong("duplicate_employee", map[string]any{"code": code})
			return
		}
		var p openedPerson
		var ok bool
		if p.Insured, ok = cellAmount(row[2]); !ok {
			wrong("invalid_opening_amount", map[string]any{"code": code, "column": header[2]})
			return
		}
		hours, ok := cellNumber(row[3])
		if !ok || hours.IsNegative() || hours.GreaterThan(decimal.NewFromInt(maxOpeningHours)) || !hours.Mul(decimal.NewFromInt(2)).IsInteger() {
			wrong("invalid_opening_hours", map[string]any{"code": code})
			return
		}
		if hours.IsPositive() {
			p.Overtime = hours.String()
		}
		people[employee] = p
	})
	if err != nil || len(errs) > 0 {
		return errs, err
	}
	if filled == 0 {
		return nil, dataio.ErrEmptyFile
	}
	return nil, s.savePeople(ctx, o.ID, version, people)
}

// cellAmount is an amount that may be nothing.
func cellAmount(cell string) (int64, bool) {
	if c := strings.TrimSpace(cell); c == "" || c == "0" || c == "0.0" {
		return 0, true
	}
	return cellMoney(cell)
}

// cellMonth reads 09/2026, or the day Excel makes of it.
func cellMonth(cell string) (time.Time, bool) {
	cell = strings.TrimSpace(cell)
	for _, layout := range []string{"01/2006", "1/2006", "2006-01"} {
		if m, err := time.Parse(layout, cell); err == nil {
			return m, true
		}
	}
	n, err := strconv.Atoi(cell)
	if err != nil || n < 40_000 || n > 80_000 {
		return time.Time{}, false
	}
	d := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n)
	return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC), true
}

// cellClass reads a tax class by its name in either language; Excel stores a typed 10% as 0.1.
func cellClass(cell string) string {
	cell = strings.ToLower(strings.TrimSpace(cell))
	if cell == "0.1" {
		return vn.Flat
	}
	for _, class := range openingClasses {
		for _, loc := range []string{"vi", "en"} {
			if cell == strings.ToLower(className(loc, class)) {
				return class
			}
		}
	}
	return ""
}
