package hrm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

const (
	openingType      = "hrm.payroll_opening"
	openingPaysAAD   = "hrm.payroll_opening_pays.data"
	openingPeopleAAD = "hrm.payroll_opening_people.data"
	// openingTail is how many months from the first period on may still have pay from before mmerp: the
	// last month worked before it may be paid that late.
	openingTail = 2
	// taxSlack is how far tax withheld elsewhere may be from what the schedule gives before it is shown.
	taxSlack = 1000
)

var (
	// ErrOpeningMissing: the legal entity's first payroll here, and nobody said what it paid before.
	ErrOpeningMissing = &platform.Error{Status: http.StatusConflict, Code: "payroll_opening_missing"}
	// ErrBeforeOpening: a payroll of a month before the first one here; params: month.
	ErrBeforeOpening = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "payroll_before_opening"}
	// ErrOpeningExists: the legal entity has opening figures in force; params: number.
	ErrOpeningExists = &platform.Error{Status: http.StatusConflict, Code: "payroll_opening_exists"}
	// ErrOpeningLate: a payroll before the first period stated is closed; params: month.
	ErrOpeningLate = &platform.Error{Status: http.StatusConflict, Code: "payroll_opening_late"}
	// ErrOpeningEmpty: neither pay, nor the statement that there was none.
	ErrOpeningEmpty = &platform.Error{Status: http.StatusConflict, Code: "payroll_opening_empty"}
	// ErrOpeningMonths: pay of months that are not those before the first period; params: months.
	ErrOpeningMonths = &platform.Error{Status: http.StatusConflict, Code: "payroll_opening_months"}
	// ErrReportOpeningPeople: the insurance list needs who was insured before the first period, and nobody
	// said; params: number.
	ErrReportOpeningPeople = &platform.Error{Status: http.StatusConflict, Code: "report_opening_people_missing"}
	// ErrOpeningUsed: closed payrolls were computed on top of it; params: payrolls.
	ErrOpeningUsed = &platform.Error{Status: http.StatusConflict, Code: "payroll_opening_used"}
)

// OpenedAmounts is what someone was paid in a month before mmerp, of one tax class.
type OpenedAmounts struct {
	Taxable    int64 `json:"taxable" doc:"Taxable income, the exempt part left out"`
	Exempt     int64 `json:"exempt"`
	Insurance  int64 `json:"insurance" doc:"Compulsory insurance the employee paid"`
	Personal   int64 `json:"personal_deduction"`
	Dependent  int64 `json:"dependent_deduction"`
	Dependents int   `json:"dependents" doc:"How many were deducted"`
	Tax        int64 `json:"tax" doc:"Withheld"`
}

// assessable is what the tax was on: under the schedule less insurance and deductions, else the whole.
func (a OpenedAmounts) assessable(class string) int64 {
	if class != vn.Progressive {
		return a.Taxable
	}
	return max(0, a.Taxable-a.Insurance-a.Personal-a.Dependent)
}

// openedPerson is what else is carried over of someone.
type openedPerson struct {
	Insured  int64  `json:"insured_salary"`
	Overtime string `json:"overtime_hours,omitempty"`
}

// openingInForce is the first period of a legal entity in mmerp and what it stands on.
type openingInForce struct {
	ID      int64
	Entity  int64
	Number  string
	Version int32
	First   time.Time
}

// from is the first month its pays may be of: the year it starts in.
func (o openingInForce) from() time.Time {
	return time.Date(o.First.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
}

// covers tells that a period without a payroll here is not missing from a report that starts on a day:
// it is from before mmerp, and what was paid from that day on was stated.
func (o *openingInForce) covers(period, start time.Time) bool {
	return o != nil && period.Before(o.First) && !start.Before(o.from())
}

// openingOf reads the opening figures in force of a legal entity; nil without any.
func openingOf(ctx context.Context, entity int64) (*openingInForce, error) {
	rows, err := store.OpeningOf.Run(ctx, entity)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	r := rows[0]
	return &openingInForce{ID: r.ID, Entity: entity, Number: r.Number, Version: r.Version, First: r.FirstPeriod.Time}, nil
}

// checkOpened refuses a payroll its legal entity's opening figures do not allow to close: none stated,
// or its period among those paid before.
func checkOpened(ctx context.Context, p store.GetPayrollRow) error {
	if err := requireOpening(ctx, p); err != nil {
		return err
	}
	return afterOpening(ctx, p)
}

// requireOpening refuses the first payroll a legal entity closes here while nobody said what it paid
// before in the year: paid in the same month, its tax would come out too low and nothing would tell.
// One with closed payrolls started before this was asked.
func requireOpening(ctx context.Context, p store.GetPayrollRow) error {
	span, err := store.ClosedPayrollSpan.Run(ctx, store.ClosedPayrollSpanParams{LegalEntityID: p.LegalEntityID, PayrollID: p.ID})
	if err != nil || span.Any {
		return err
	}
	o, err := openingOf(ctx, p.LegalEntityID)
	if err == nil && o == nil {
		err = ErrOpeningMissing
	}
	return err
}

// afterOpening refuses a payroll of a period before the first one stated.
func afterOpening(ctx context.Context, p store.GetPayrollRow) error {
	o, err := openingOf(ctx, p.LegalEntityID)
	if err != nil || o == nil || !p.PeriodStart.Time.Before(o.First) {
		return err
	}
	return ofMonth(ErrBeforeOpening, o.First)
}

func ofMonth(e *platform.Error, m time.Time) error {
	return &platform.Error{Status: e.Status, Code: e.Code, Params: map[string]any{"month": m.Format("2006-01")}}
}

// openingPay is one such pay as later payrolls stand on it.
type openingPay struct {
	OpenedAmounts
	Entity, Employee int64
	Month            time.Time
	Class            string
	of               *payment // its document
}

// day is when it counts as recognised: only the month is known, so before every payment made here.
func (x openingPay) day() string { return x.Month.Format(time.DateOnly) }

// opened is what the policy adds up of it.
func (x openingPay) opened() pay.Opened {
	return pay.Opened{On: x.day(), Amount: decimal.NewFromInt(x.Taxable), Deducted: x.Insurance, Withheld: x.Tax,
		Taken: map[string]int64{vn.PersonalAllowances: x.Personal, vn.Dependants: x.Dependent}}
}

// joinedPays sums the pay of one month to the profiles of one person, as one payment: which came first was
// not stated.
func joinedPays(pays []openingPay) []openingPay {
	var out []openingPay
	for _, x := range pays {
		i := slices.IndexFunc(out, func(o openingPay) bool { return o.Month.Equal(x.Month) && o.Class == x.Class && o.of == x.of })
		if i < 0 {
			out = append(out, x)
			continue
		}
		a := &out[i]
		a.Taxable, a.Exempt, a.Insurance, a.Tax = a.Taxable+x.Taxable, a.Exempt+x.Exempt, a.Insurance+x.Insurance, a.Tax+x.Tax
		a.Personal, a.Dependent, a.Dependents = a.Personal+x.Personal, a.Dependent+x.Dependent, max(a.Dependents, x.Dependents)
	}
	return out
}

// openingPaysOf reads what any legal entity here paid employees before it used mmerp, in the months
// from one day to another.
func openingPaysOf(ctx context.Context, ids []int64, from, to string) ([]openingPay, error) {
	first := from[:7] + "-01"
	rows, err := store.OpeningPaysOf.Run(ctx, store.OpeningPaysOfParams{Ids: ids, FromDate: platform.NullDate(&first), ToDate: platform.NullDate(&to)})
	if err != nil {
		return nil, err
	}
	docs, out := map[int64]*payment{}, make([]openingPay, len(rows))
	for i, r := range rows {
		if docs[r.OpeningID] == nil {
			docs[r.OpeningID] = &payment{opening: true, PaymentsBetweenRow: store.PaymentsBetweenRow{ID: r.OpeningID, Number: r.Number, Version: r.Version, LegalEntityID: r.LegalEntityID}}
		}
		out[i] = openingPay{Entity: r.LegalEntityID, Employee: r.EmployeeID, Month: r.Month.Time, Class: r.Class, of: docs[r.OpeningID]}
		if out[i].OpenedAmounts, err = openPay(ctx, r.Data); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func openPay(ctx context.Context, data []byte) (OpenedAmounts, error) {
	var out OpenedAmounts
	raw, err := platform.Decrypt(ctx, openingPaysAAD, data)
	if err != nil {
		return out, err
	}
	return out, json.Unmarshal(raw, &out)
}

func openPerson(ctx context.Context, data []byte) (openedPerson, error) {
	var out openedPerson
	raw, err := platform.Decrypt(ctx, openingPeopleAAD, data)
	if err != nil {
		return out, err
	}
	return out, json.Unmarshal(raw, &out)
}

// overtimeBefore are the hours of the year employees worked overtime before mmerp, for a payroll of
// that year, and the opening figures that state them; none without any.
func overtimeBefore(ctx context.Context, entity int64, period time.Time, ids []int64) (map[int64]string, *openingInForce, error) {
	o, err := openingOf(ctx, entity)
	if err != nil || o == nil || o.First.Year() != period.Year() {
		return nil, nil, err
	}
	rows, err := store.OpeningPeopleOf.Run(ctx, store.OpeningPeopleOfParams{OpeningID: o.ID, Ids: ids})
	if err != nil {
		return nil, nil, err
	}
	var out map[int64]string
	for _, r := range rows {
		p, err := openPerson(ctx, r.Data)
		if err != nil {
			return nil, nil, err
		}
		if p.Overtime == "" {
			continue
		}
		if out == nil {
			out = map[int64]string{}
		}
		out[r.EmployeeID] = p.Overtime
	}
	if out == nil {
		return nil, nil, nil
	}
	return out, o, nil
}

// openingMonths reads what a legal entity paid in months months from first before it used mmerp, as the
// tax returns read payrolls: one for each month and class.
func (s *Service) openingMonths(ctx context.Context, o *openingInForce, first time.Time, months int) ([]reportMonth, error) {
	if o == nil {
		return nil, nil
	}
	rows, err := store.OpeningPays.Run(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	var out []reportMonth
	for _, r := range rows {
		m := r.Month.Time
		if m.Before(first) || !m.Before(first.AddDate(0, months, 0)) {
			continue
		}
		a, err := openPay(ctx, r.Data)
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(out, func(x reportMonth) bool { return x.Paid.Equal(m) && x.Class == r.Class })
		if i < 0 {
			i = len(out)
			// Apart from every payroll, whose ID is above zero.
			out = append(out, reportMonth{ID: -int64(i) - 1, Number: o.Number, Start: m, Paid: m, Class: r.Class, Lines: map[int64]payrollLine{}})
		}
		out[i].Lines[r.EmployeeID] = a.line(r.Class)
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, s.auditOpening(ctx, o.ID)
}

// auditOpening records that someone's pay was read from opening figures. A report may run where nothing
// can be written: its own audit then names the legal entity.
func (s *Service) auditOpening(ctx context.Context, id int64) error {
	return platform.InTx(ctx, func(ctx context.Context) error {
		return s.d.Audit.RecordFor(ctx, "hrm.payroll_lines_viewed", audit.Ref{Type: openingType, ID: id}, nil)
	})
}

// line is the pay as a payroll line of the same figures, for what reads only those.
func (a OpenedAmounts) line(class string) payrollLine {
	item := func(code string, class pay.ItemClass, n int64) pay.PayItem {
		return pay.PayItem{Code: code, Class: class, Amount: n}
	}
	return payrollLine{
		Input: vn.PayInput{Dependents: a.Dependents, DeductedAtPrevious: a.Dependents == 0},
		Result: vn.PayResult{Amounts: pay.NewAmounts([]pay.PayItem{
			item(vn.Earned, pay.EarningItem, a.Taxable+a.Exempt), item(vn.Exempt, pay.TaxBaseItem, a.Exempt), item(vn.SocialInsurance, pay.ContributionItem, a.Insurance),
			item(vn.PersonalDeduction, pay.TaxBaseItem, a.Personal), item(vn.DependentDeduction, pay.TaxBaseItem, a.Dependent),
			item(vn.Taxable, pay.TaxBaseItem, a.assessable(class)), item(vn.IncomeTax, pay.TaxItem, a.Tax),
		})},
	}
}

// insuredOpening is the month before the first period here, as the insurance list compares it: who was
// insured, and on what. It is refused where people worked that month and nothing was said of any: each
// would look newly insured.
func (s *Service) insuredOpening(ctx context.Context, o openingInForce) (reportMonth, error) {
	out := reportMonth{Number: o.Number, Start: o.First.AddDate(0, -1, 0), Lines: map[int64]payrollLine{}}
	rows, err := store.OpeningPeople.Run(ctx, o.ID)
	if err != nil {
		return out, err
	}
	if len(rows) == 0 {
		staff, err := s.openingStaff(ctx, o.Entity, out.Start, o.First.AddDate(0, 0, -1))
		if err == nil && len(staff) > 0 {
			err = &platform.Error{Status: ErrReportOpeningPeople.Status, Code: ErrReportOpeningPeople.Code, Params: map[string]any{"number": o.Number}}
		}
		return out, err
	}
	for _, r := range rows {
		p, err := openPerson(ctx, r.Data)
		if err != nil {
			return out, err
		}
		// Stated as not insured, they were still there: whoever joins the fund now comes back to it.
		terms := pay.ContractTerms{Salary: p.Insured}
		out.Lines[r.EmployeeID] = payrollLine{
			Input:  vn.PayInput{InsuredTerms: terms, Segments: []vn.PaySegment{{Terms: terms}}},
			Result: vn.PayResult{Amounts: pay.NewAmounts([]pay.PayItem{{Code: vn.InsuredSalary, Class: pay.ContributionBaseItem, Amount: p.Insured}})},
		}
	}
	return out, s.auditOpening(ctx, o.ID)
}

// openingStaff is who a legal entity employed at some time in a stretch of days. Whoever leaves on a day
// still to come counts as staying: not everyone who reads this may know.
func (s *Service) openingStaff(ctx context.Context, entity int64, from, to time.Time) ([]store.OpeningStaffRow, error) {
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return nil, err
	}
	return store.OpeningStaff.Run(ctx, store.OpeningStaffParams{LegalEntityID: entity, FromDate: pgDate(from), ToDate: pgDate(to), Today: today})
}

func openingRef(id int64) record.Ref { return record.Ref{Type: openingType, ID: id} }

// CreateOpening adds a draft of a legal entity's opening figures, with nothing on it yet. Its document
// date is today, not the first period: it books nothing, and locked books must not keep it out.
func (s *Service) CreateOpening(ctx context.Context, in NewOpening) (int64, error) {
	first, _, err := platform.MonthPeriod(in.FirstMonth)
	if err != nil {
		return 0, err
	}
	if err := s.checkLegalEntity(ctx, in.LegalEntityID); err != nil {
		return 0, err
	}
	if err := s.require(ctx, PermSalaryView, in.LegalEntityID); err != nil {
		return 0, err
	}
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return 0, err
	}
	var id int64
	err = platform.InTx(ctx, func(ctx context.Context) error {
		d, err := s.d.Record.Create(ctx, openingType, record.Header{Date: *platform.DatePtr(today), OrgUnitID: in.LegalEntityID, RequestID: in.RequestID})
		id = d.ID
		if err != nil || d.Reused {
			return err
		}
		if err := store.CreateOpening.Run(ctx, store.CreateOpeningParams{ID: id, FirstPeriod: first, NothingPaid: in.NothingPaid}); err != nil {
			return err
		}
		return s.d.Audit.RecordFor(ctx, "hrm.payroll_opening_saved", audit.Ref(openingRef(id)), map[string]any{"first_month": in.FirstMonth, "nothing_paid": in.NothingPaid})
	})
	return id, err
}

// UpdateOpening moves the first period of a draft, or states that nobody was paid before it, which
// drops the pay on it.
func (s *Service) UpdateOpening(ctx context.Context, id int64, in OpeningUpdate) error {
	first, _, err := platform.MonthPeriod(in.FirstMonth)
	if err != nil {
		return err
	}
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return err
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.d.Record.Read(ctx, openingRef(id)); err != nil {
			return err
		}
		o, err := store.GetOpening.Run(ctx, id)
		if err != nil {
			return err
		}
		if err := s.require(ctx, PermSalaryView, o.LegalEntityID); err != nil {
			return err
		}
		if _, err := s.d.Record.Edit(ctx, openingRef(id), in.Version, record.Header{Date: *platform.DatePtr(today), OrgUnitID: o.LegalEntityID}); err != nil {
			return err
		}
		if err := store.UpdateOpening.Run(ctx, store.UpdateOpeningParams{ID: id, FirstPeriod: first, NothingPaid: in.NothingPaid}); err != nil {
			return err
		}
		if in.NothingPaid {
			if err := store.DeleteOpeningPays.Run(ctx, id); err != nil {
				return err
			}
		}
		return s.d.Audit.RecordFor(ctx, "hrm.payroll_opening_saved", audit.Ref(openingRef(id)), map[string]any{"first_month": in.FirstMonth, "nothing_paid": in.NothingPaid})
	})
}

func deleteOpening(ctx context.Context, id int64) error { return store.DeleteOpening.Run(ctx, id) }

// openingBeforeSubmit refuses figures that say nothing, or speak of other months than those before the
// first period.
func (s *Service) openingBeforeSubmit(ctx context.Context, d record.Doc) error {
	o, err := store.GetOpening.Run(ctx, d.ID)
	if err != nil {
		return err
	}
	if err := s.require(ctx, PermSalaryView, o.LegalEntityID); err != nil {
		return err
	}
	return checkOpening(ctx, o)
}

func checkOpening(ctx context.Context, o store.GetOpeningRow) error {
	pays, err := store.OpeningPays.Run(ctx, o.ID)
	if err != nil {
		return err
	}
	if !o.NothingPaid && len(pays) == 0 {
		return ErrOpeningEmpty
	}
	var wrong []string
	for _, p := range pays {
		if !openingMonth(o.FirstPeriod.Time, p.Month.Time) {
			wrong = append(wrong, *platform.DatePtr(p.Month))
		}
	}
	if len(wrong) > 0 {
		return ofMonths(ErrOpeningMonths, slices.Compact(wrong))
	}
	return nil
}

// openingMonth tells whether pay from before mmerp may be of a month.
func openingMonth(first, month time.Time) bool {
	return !month.Before(openingInForce{First: first}.from()) && month.Before(first.AddDate(0, openingTail, 0))
}

// openingTransition puts opening figures in force, one for a legal entity, or takes them back while no
// closed payroll was computed on top of them.
func (s *Service) openingTransition(ctx context.Context, d record.Doc, from record.Status) error {
	posted, ok := payrollEffect(d, from)
	if !ok {
		return nil
	}
	o, err := store.GetOpening.Run(ctx, d.ID)
	if err != nil {
		return err
	}
	// No payroll closes meanwhile, and no other figures come in force.
	if err := store.EnsurePayrollLock.Run(ctx, o.LegalEntityID); err != nil {
		return err
	}
	if err := store.LockPayrollLock.Run(ctx, o.LegalEntityID); err != nil {
		return err
	}
	if !posted {
		by, err := store.OpeningUsedBy.Run(ctx, d.ID)
		if err != nil || len(by) == 0 {
			return err
		}
		return ofPayrolls(ErrOpeningUsed, by)
	}
	// Whoever puts them in force has seen them.
	if err := s.require(ctx, PermSalaryView, o.LegalEntityID); err != nil {
		return err
	}
	if err := checkOpening(ctx, o); err != nil {
		return err
	}
	// Nor does another legal entity close a payroll of the same people, whose deductions these may take.
	pays, err := store.OpeningPays.Run(ctx, d.ID)
	if err != nil {
		return err
	}
	people := make([]int64, len(pays))
	for i, p := range pays {
		people[i] = p.EmployeeID
	}
	if err := store.LockPersonProfiles.Run(ctx, people); err != nil {
		return err
	}
	rows, err := store.OpeningOf.Run(ctx, o.LegalEntityID)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if r.ID != d.ID {
			return &platform.Error{Status: ErrOpeningExists.Status, Code: ErrOpeningExists.Code, Params: map[string]any{"number": r.Number}}
		}
	}
	span, err := store.ClosedPayrollSpan.Run(ctx, store.ClosedPayrollSpanParams{LegalEntityID: o.LegalEntityID})
	if err != nil {
		return err
	}
	if span.FirstPeriod.Valid && span.FirstPeriod.Time.Before(o.FirstPeriod.Time) {
		return ofMonth(ErrOpeningLate, span.FirstPeriod.Time)
	}
	return nil
}

// Openings lists the opening figures of the legal entities in the actor's scope.
func (s *Service) Openings(ctx context.Context, f OpeningFilter) (OpeningList, error) {
	out := OpeningList{Items: []OpeningListItem{}}
	acts, err := s.d.Record.TypeActions(ctx, openingType)
	if err != nil {
		return out, err
	}
	out.AllowedActions = acts
	sc, err := s.d.IAM.DataScope(ctx, "hrm", PermPayrollView)
	if err != nil {
		return out, err
	}
	page, err := openingList.Run(ctx, openingQuery(sc, f))
	if err != nil {
		return out, err
	}
	out.Total = page.Total
	for _, r := range page.Items {
		out.Items = append(out.Items, OpeningListItem{ID: r.ID, Number: r.Number, Status: r.Status, LegalEntityID: r.LegalEntityID, LegalEntityName: r.LegalEntityName,
			FirstMonth: r.FirstPeriod.Time.Format("2006-01"), NothingPaid: r.NothingPaid})
	}
	return out, nil
}

// Opening returns a legal entity's opening figures. What each was paid comes only with
// hrm.salary.view, audited; without it, so do the sums: of few people they tell of one.
func (s *Service) Opening(ctx context.Context, id int64) (Opening, error) {
	var out Opening
	err := platform.InTx(ctx, func(ctx context.Context) error {
		d, err := s.d.Record.Read(ctx, openingRef(id))
		if err != nil {
			return err
		}
		o, err := store.GetOpening.Run(ctx, id)
		if err != nil {
			return err
		}
		actions, err := s.d.Record.Actions(ctx, d)
		if err != nil {
			return err
		}
		salary, err := s.allowed(ctx, PermSalaryView, o.LegalEntityID)
		if err != nil {
			return err
		}
		if !salary {
			actions = slices.DeleteFunc(actions, func(a string) bool { return a == "edit" || a == "submit" })
		}
		out = Opening{ID: id, Number: d.Number, Status: string(d.Status), Version: d.Version, LegalEntityID: o.LegalEntityID, LegalEntityName: o.LegalEntityName,
			FirstMonth: o.FirstPeriod.Time.Format("2006-01"), NothingPaid: o.NothingPaid, AllowedActions: actions}
		if !salary {
			return nil
		}
		if slices.Contains(actions, "edit") {
			out.AllowedActions = append(out.AllowedActions, "import")
		}
		out.Pays, out.People, out.Warnings = []OpeningPay{}, []OpeningPerson{}, []OpeningWarning{}
		pays, err := store.OpeningPays.Run(ctx, id)
		if err != nil {
			return err
		}
		rules, err := s.readPolicy(ctx)
		if err != nil {
			return err
		}
		paid := map[int64]bool{}
		for _, r := range pays {
			a, err := openPay(ctx, r.Data)
			if err != nil {
				return err
			}
			paid[r.EmployeeID] = true
			x := OpeningPay{Employee: PersonRef{ID: r.EmployeeID, Code: r.Code, FullName: r.FullName}, Month: r.Month.Time.Format("2006-01"), Class: r.Class, OpenedAmounts: a}
			if due, ok := rules.taxDue(r.Class, x.Month, a); ok && (due-a.Tax > taxSlack || a.Tax-due > taxSlack) {
				x.TaxDue = &due
			}
			out.Pays = append(out.Pays, x)
		}
		people, err := store.OpeningPeople.Run(ctx, id)
		if err != nil {
			return err
		}
		for _, r := range people {
			p, err := openPerson(ctx, r.Data)
			if err != nil {
				return err
			}
			out.People = append(out.People, OpeningPerson{Employee: PersonRef{ID: r.EmployeeID, Code: r.Code, FullName: r.FullName}, InsuredSalary: p.Insured, OvertimeHours: p.Overtime})
		}
		if len(pays) > 0 {
			from := openingInForce{First: o.FirstPeriod.Time}.from()
			staff, err := s.openingStaff(ctx, o.LegalEntityID, from, o.FirstPeriod.Time.AddDate(0, 0, -1))
			if err != nil {
				return err
			}
			for _, e := range staff {
				if !paid[e.ID] && from.Before(o.FirstPeriod.Time) {
					out.Warnings = append(out.Warnings, OpeningWarning{Code: "not_paid", Employee: PersonRef{ID: e.ID, Code: e.Code, FullName: e.FullName}})
				}
			}
		}
		return s.d.Audit.RecordFor(ctx, "hrm.payroll_lines_viewed", audit.Ref(openingRef(id)), nil)
	})
	return out, err
}

// taxDue is what the schedule, or 10%, gives on what was paid in a month; ok is false where nothing
// tells: another class, or a month without a schedule in the policy.
func (r policyRules) taxDue(class, month string, a OpenedAmounts) (int64, bool) {
	switch class {
	case vn.Flat:
		// Nothing may be withheld: below the threshold, or on a commitment.
		if a.Tax == 0 {
			return 0, true
		}
		return platform.Round(decimal.NewFromInt(a.Taxable).Shift(-1)), true
	case vn.Progressive:
		v := r.valueAt("pit_brackets", month+"-28")
		if v == nil {
			return 0, false
		}
		return platform.Round(pay.Progressive(v.Brackets, decimal.NewFromInt(a.assessable(class)))), true
	}
	return 0, false
}

// savePays replaces the pay of a draft, at the version its reader saw.
func (s *Service) savePays(ctx context.Context, id int64, version int32, pays []openingPay) error {
	return s.saveOpened(ctx, id, version, "pays", len(pays), func(ctx context.Context, o store.GetOpeningRow) error {
		if err := store.DeleteOpeningPays.Run(ctx, id); err != nil {
			return err
		}
		if o.NothingPaid && len(pays) > 0 {
			if err := store.UpdateOpening.Run(ctx, store.UpdateOpeningParams{ID: id, FirstPeriod: o.FirstPeriod}); err != nil {
				return err
			}
		}
		for _, x := range pays {
			raw, err := json.Marshal(x.OpenedAmounts)
			if err != nil {
				return err
			}
			if err := store.InsertOpeningPay.Run(ctx, store.InsertOpeningPayParams{OpeningID: id, EmployeeID: x.Employee, Month: pgtype.Date{Time: x.Month, Valid: true}, Class: x.Class,
				Data: platform.Encrypt(ctx, openingPaysAAD, raw)}); err != nil {
				return err
			}
		}
		return nil
	})
}

// savePeople replaces what else is carried over of each person.
func (s *Service) savePeople(ctx context.Context, id int64, version int32, people map[int64]openedPerson) error {
	return s.saveOpened(ctx, id, version, "people", len(people), func(ctx context.Context, _ store.GetOpeningRow) error {
		if err := store.DeleteOpeningPeople.Run(ctx, id); err != nil {
			return err
		}
		for employee, p := range people {
			raw, err := json.Marshal(p)
			if err != nil {
				return err
			}
			if err := store.InsertOpeningPerson.Run(ctx, store.InsertOpeningPersonParams{OpeningID: id, EmployeeID: employee, Data: platform.Encrypt(ctx, openingPeopleAAD, raw)}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) saveOpened(ctx context.Context, id int64, version int32, what string, n int, write func(context.Context, store.GetOpeningRow) error) error {
	return platform.InTx(ctx, func(ctx context.Context) error {
		o, err := store.GetOpening.Run(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return platform.ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := s.d.Record.Touch(ctx, openingRef(id), version); err != nil {
			return err
		}
		if err := write(ctx, o); err != nil {
			return err
		}
		return s.d.Audit.RecordFor(ctx, "hrm.payroll_opening_filled", audit.Ref(openingRef(id)), map[string]any{"what": what, "rows": n})
	})
}
