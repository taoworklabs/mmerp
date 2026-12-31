package hrm

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/dataio"
	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

const monthLayout = "01/2006"

func (s *Service) registerReports() {
	for kind, run := range map[string]func(context.Context, json.RawMessage) (dataio.Sheet, error){
		"hrm.report.d02lt":      s.exportD02LT,
		"hrm.report.pit_05kk":   s.exportPIT05KK,
		"hrm.report.pit_05qtt":  s.exportPIT05QTT,
		"hrm.report.pit_05_1bk": s.exportPIT05_1BK,
		"hrm.report.pit_05_2bk": s.exportPIT05_2BK,
		"hrm.report.pit_05_3bk": s.exportPIT05_3BK,
	} {
		s.d.DataIO.RegisterExport(dataio.Export{Kind: kind, Product: "hrm", Run: run, Check: s.checkReportFile})
	}
}

// reportMonth is one posted payroll of the legal entity: each employee's decrypted line.
type reportMonth struct {
	ID    int64
	Start time.Time
	// Number names it; like Paid, only for the reports by pay date.
	Number string
	// Paid is its pay date; only the reports by pay date have it.
	Paid time.Time
	// Class is that of every line, of months from before mmerp: no payroll is behind them.
	Class string
	// Separate is a payroll beside the month's own.
	Separate bool
	Lines    map[int64]payrollLine
}

type reportBasis struct {
	Entity iam.OrgUnit
	Months []reportMonth
}

// reportEntity is the legal entity of a report whose pay the actor may see.
func (s *Service) reportEntity(ctx context.Context, id int64) (iam.OrgUnit, error) {
	units, err := s.d.IAM.OrgUnits(ctx, "", "")
	if err != nil {
		return iam.OrgUnit{}, err
	}
	i := slices.IndexFunc(units, func(u iam.OrgUnit) bool { return u.ID == id && u.Kind == "company" })
	if i < 0 {
		return iam.OrgUnit{}, dataio.ErrInvalidParams
	}
	return units[i], s.require(ctx, PermSalaryView, id)
}

// reportBasis reads the posted payrolls of months pay periods from first. Every one must
// exist: a report built on part of the data would look right and be wrong.
func (s *Service) reportBasis(ctx context.Context, entityID int64, first time.Time, months int) (reportBasis, error) {
	var b reportBasis
	var err error
	if b.Entity, err = s.reportEntity(ctx, entityID); err != nil {
		return b, err
	}
	var missing []time.Time
	opening, err := openingOf(ctx, entityID)
	if err != nil {
		return b, err
	}
	for m := range months {
		start := first.AddDate(0, m, 0)
		if opening != nil && start.Equal(opening.First.AddDate(0, -1, 0)) {
			before, err := s.insuredOpening(ctx, *opening)
			if err != nil {
				return b, err
			}
			b.Months = append(b.Months, before)
			continue
		}
		id, err := store.PostedPayroll.Run(ctx, store.PostedPayrollParams{LegalEntityID: entityID, PeriodStart: pgtype.Date{Time: start, Valid: true}})
		if errors.Is(err, pgx.ErrNoRows) || err == nil && !id.Valid {
			missing = append(missing, start)
			continue
		}
		if err != nil {
			return b, err
		}
		rm := reportMonth{ID: id.Int64, Start: start}
		if rm.Lines, err = reportLines(ctx, id.Int64); err != nil {
			return b, err
		}
		// Those paid as they left are of the month as if its payroll had paid them.
		settled, err := store.SettledIn.Run(ctx, store.SettledInParams{LegalEntityID: entityID, PeriodStart: pgtype.Date{Time: start, Valid: true}})
		if err != nil {
			return b, err
		}
		for _, x := range settled {
			more, err := reportLines(ctx, x.PayrollID)
			if err != nil {
				return b, err
			}
			maps.Copy(rm.Lines, more)
		}
		b.Months = append(b.Months, rm)
	}
	return b, payrollsMissing(missing)
}

// paidBasis reads the posted payrolls paid in months months from first, in the order they were
// paid: what the tax returns of those months report. It refuses while a period that would be
// paid in them has none.
func (s *Service) paidBasis(ctx context.Context, entityID int64, first time.Time, months int) (reportBasis, error) {
	var b reportBasis
	var err error
	if b.Entity, err = s.reportEntity(ctx, entityID); err != nil {
		return b, err
	}
	all, err := store.PayDates.Run(ctx, entityID)
	if err != nil {
		return b, err
	}
	opening, err := openingOf(ctx, entityID)
	if err != nil {
		return b, err
	}
	days, err := readPayCalendar(ctx, entityID, first.AddDate(0, -maxPayDelay, 0), first.AddDate(0, months, 0))
	if err != nil {
		return b, err
	}
	paid, missing := paidIn(all, days, first, months)
	missing = slices.DeleteFunc(missing, func(m time.Time) bool { return opening.covers(m, first) })
	if len(missing) > 0 {
		return b, payrollsMissing(missing)
	}
	b.Months, err = s.withOpening(ctx, opening, paid, first, months)
	return b, err
}

// withOpening reads the payrolls paid in months months from first, after what the legal entity paid in
// them before it used mmerp.
func (s *Service) withOpening(ctx context.Context, opening *openingInForce, paid []store.PayDatesRow, first time.Time, months int) ([]reportMonth, error) {
	before, err := s.openingMonths(ctx, opening, first, months)
	if err != nil {
		return nil, err
	}
	after, err := paidMonths(ctx, paid)
	if err != nil {
		return nil, err
	}
	out := append(before, after...)
	slices.SortStableFunc(out, func(a, b reportMonth) int { return a.Paid.Compare(b.Paid) })
	return out, nil
}

func paidMonths(ctx context.Context, paid []store.PayDatesRow) ([]reportMonth, error) {
	out := make([]reportMonth, len(paid))
	for i, p := range paid {
		lines, err := reportLines(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		out[i] = reportMonth{ID: p.ID, Number: p.Number, Start: p.PeriodStart.Time, Paid: p.PayDate.Time, Separate: p.Kind == payrollSeparate, Lines: lines}
	}
	return out, nil
}

// yearPaid reads the posted payrolls paid in a year, whether or not all of it is there.
func (s *Service) yearPaid(ctx context.Context, entityID int64, year int) ([]reportMonth, error) {
	all, err := store.PayDates.Run(ctx, entityID)
	if err != nil {
		return nil, err
	}
	opening, err := openingOf(ctx, entityID)
	if err != nil {
		return nil, err
	}
	first := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	paid, _ := paidIn(all, payDays{}, first, 12)
	return s.withOpening(ctx, opening, paid, first, 12)
}

// maxPayDelay is how many months after its period a payroll may pay at most, as payDate allows.
const maxPayDelay = 12

// paidIn picks the posted payrolls paid in months months from first, and the periods without
// one of their own that belong there: with a draft, by its pay date; without, by the pay calendar, or as
// long after the period as the nearest payroll that closed one pays, the next one before the last. all is sorted
// by period.
func paidIn(all []store.PayDatesRow, days payDays, first time.Time, months int) (paid []store.PayDatesRow, missing []time.Time) {
	end := first.AddDate(0, months, 0)
	in := func(d time.Time) bool { return !d.Before(first) && d.Before(end) }
	var locking []store.PayDatesRow
	drafts := map[time.Time][]time.Time{}
	for _, p := range all {
		if !p.Posted {
			// One paying beside a period is no payroll of it.
			if p.Kind != payrollMonthly {
				continue
			}
			drafts[p.PeriodStart.Time] = append(drafts[p.PeriodStart.Time], p.PayDate.Time)
			continue
		}
		if p.Locks {
			locking = append(locking, p)
		}
		if in(p.PayDate.Time) {
			paid = append(paid, p)
		}
	}
	slices.SortStableFunc(paid, func(a, b store.PayDatesRow) int { return a.PayDate.Time.Compare(b.PayDate.Time) })
	for m := first.AddDate(0, -maxPayDelay, 0); m.Before(end); m = m.AddDate(0, 1, 0) {
		i, found := slices.BinarySearchFunc(locking, m, func(p store.PayDatesRow, m time.Time) int { return p.PeriodStart.Time.Compare(m) })
		if found {
			continue
		}
		expected := drafts[m]
		if at := days.of(m).PayDate; expected == nil && at != nil {
			expected = []time.Time{dayOf(*at)}
		}
		if expected == nil {
			delay := 0
			if len(locking) > 0 {
				near := locking[min(i, len(locking)-1)]
				delay = monthsBetween(near.PeriodStart.Time, near.PayDate.Time)
			}
			expected = []time.Time{m.AddDate(0, delay, 0)}
		}
		if slices.ContainsFunc(expected, in) {
			missing = append(missing, m)
		}
	}
	return paid, missing
}

func payrollsMissing(periods []time.Time) error {
	if len(periods) == 0 {
		return nil
	}
	months := make([]string, len(periods))
	for i, p := range periods {
		months[i] = p.Format(monthLayout)
	}
	return &platform.Error{Status: ErrReportPayrollMissing.Status, Code: ErrReportPayrollMissing.Code,
		Params: map[string]any{"months": strings.Join(months, ", ")}}
}

// reportLines decrypts a payroll's lines by employee.
func reportLines(ctx context.Context, payrollID int64) (map[int64]payrollLine, error) {
	rows, err := store.PayrollLines.Run(ctx, payrollID)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]payrollLine, len(rows))
	for _, r := range rows {
		if out[r.EmployeeID], err = openLine(ctx, r.Data); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// employeeIDs lists everyone with a line in any of the months.
func (b reportBasis) employeeIDs() []int64 {
	var ids []int64
	for _, m := range b.Months {
		for id := range m.Lines {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// reportEmployees reads the employees' plain fields, ordered by code.
func reportEmployees(ctx context.Context, ids []int64) ([]store.ReportEmployeesRow, error) {
	rows, err := store.ReportEmployees.Run(ctx, ids)
	slices.SortFunc(rows, func(a, b store.ReportEmployeesRow) int {
		return cmp.Compare(strings.ToLower(a.Code), strings.ToLower(b.Code))
	})
	return rows, err
}

// reportPerson is a listed employee with the identifiers the forms need, decrypted.
type reportPerson struct {
	store.ReportEmployeesRow
	SocialInsuranceNo, TaxCode, NationalID string
}

// reportPeople decrypts the identifiers among fields a report shows of the employees it lists;
// the national ID only for who has no tax code, which it stands in for. The actor must read
// sensitive values at each one's current unit; every value shown is audited, never the values.
func (s *Service) reportPeople(ctx context.Context, rows []store.ReportEmployeesRow, fields ...string) ([]reportPerson, error) {
	if err := s.requireReportSensitive(ctx, rows); err != nil {
		return nil, err
	}
	out := make([]reportPerson, len(rows))
	for i, r := range rows {
		p := reportPerson{ReportEmployeesRow: r}
		cols := map[string]struct {
			sealed []byte
			dst    *string
		}{"social_insurance_no": {r.SocialInsuranceNo, &p.SocialInsuranceNo}, "tax_code": {r.TaxCode, &p.TaxCode}, "national_id": {r.NationalID, &p.NationalID}}
		var shown []string
		for _, f := range fields {
			if f == "national_id" && p.TaxCode != "" {
				continue
			}
			v, err := open(ctx, f, cols[f].sealed)
			if err != nil {
				return nil, err
			}
			if v != nil && *v != "" {
				*cols[f].dst = *v
				shown = append(shown, f)
			}
		}
		if len(shown) > 0 {
			err := platform.InTx(ctx, func(ctx context.Context) error {
				return s.d.Audit.RecordFor(ctx, "hrm.employee_sensitive_exported", audit.Ref{Type: employeeType, ID: r.ID}, map[string]any{"fields": shown})
			})
			if err != nil {
				return nil, err
			}
		}
		out[i] = p
	}
	return out, nil
}

// requireReportSensitive refuses unless the actor reads sensitive values at every employee's
// current unit: even a report of totals is only for those who may see what it adds up.
func (s *Service) requireReportSensitive(ctx context.Context, rows []store.ReportEmployeesRow) error {
	sens, err := s.d.IAM.Scope(ctx, "hrm", PermSensitive)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if !sens.Has(r.OrgUnitID) {
			return platform.ErrForbidden
		}
	}
	return nil
}

// reportFile is what a report file holds, pinned when it is made.
type reportFile struct {
	LegalEntityID int64   `json:"legal_entity_id"`
	EmployeeIDs   []int64 `json:"employee_ids"`
}

// checkReportFile lets a download through only while the actor still sees the legal entity's
// pay and the sensitive values of every employee in the file.
func (s *Service) checkReportFile(ctx context.Context, pin json.RawMessage) error {
	var p reportFile
	if err := json.Unmarshal(pin, &p); err != nil || p.EmployeeIDs == nil || p.LegalEntityID == 0 {
		return platform.ErrForbidden
	}
	if err := s.require(ctx, PermSalaryView, p.LegalEntityID); err != nil {
		return err
	}
	sens, err := s.d.IAM.Scope(ctx, "hrm", PermSensitive)
	if err != nil {
		return err
	}
	units, err := store.EmployeeUnits.Run(ctx, p.EmployeeIDs)
	if err != nil {
		return err
	}
	if len(units) != len(p.EmployeeIDs) {
		return platform.ErrForbidden
	}
	for _, u := range units {
		if !sens.Has(u.OrgUnitID) {
			return platform.ErrForbidden
		}
	}
	return nil
}

// reportSheet pins the legal entity and the employees a sheet is built from.
func reportSheet(name string, header []string, rows [][]any, text []int, entity int64, ids []int64) (dataio.Sheet, error) {
	ids = slices.Compact(slices.Sorted(slices.Values(ids)))
	if ids == nil {
		ids = []int64{}
	}
	pin, err := json.Marshal(reportFile{LegalEntityID: entity, EmployeeIDs: ids})
	return dataio.Sheet{Name: name, Header: header, Rows: rows, TextColumns: text, Pin: pin}, err
}

// entityHeader is the name, tax code and address the forms' headers show.
func entityHeader(u iam.OrgUnit) (name, taxCode, address string) {
	name = u.Name
	if u.LegalName != nil && *u.LegalName != "" {
		name = *u.LegalName
	}
	if u.TaxCode != nil {
		taxCode = *u.TaxCode
	}
	if u.Address != nil {
		address = *u.Address
	}
	return name, taxCode, address
}

func parseReportParams(params json.RawMessage) (ReportParams, error) {
	var p ReportParams
	if err := json.Unmarshal(params, &p); err != nil || p.LegalEntityID == 0 {
		return p, dataio.ErrInvalidParams
	}
	return p, nil
}

// reportMonthOf parses a YYYY-MM month to its first day.
func reportMonthOf(s string) (time.Time, error) {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return t, dataio.ErrInvalidParams
	}
	return t, nil
}

// dottedThousands writes n the Vietnamese way: 22.000.000.
func dottedThousands(n int64) string {
	s := strings.TrimPrefix(strconv.FormatInt(n, 10), "-")
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	if n < 0 {
		return "-" + s
	}
	return s
}

func personIDs(people []reportPerson) []int64 {
	ids := make([]int64, len(people))
	for i, p := range people {
		ids[i] = p.ID
	}
	return ids
}
