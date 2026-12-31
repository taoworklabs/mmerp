package hrm

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// payrollSource is a posted document a payroll was computed from, at its version.
type payrollSource struct {
	DocType string `json:"doc_type"`
	DocID   int64  `json:"doc_id"`
	Version int32  `json:"version"`
}

type basisEmployee struct {
	ID        int64   `json:"id"`
	Code      string  `json:"-"`
	Name      string  `json:"-"`
	OrgUnitID int64   `json:"org_unit_id"`
	Hire      string  `json:"hire"`
	Leave     *string `json:"leave"`
	// Digest of the dependents as stored: any change to them changes it, without decrypting.
	Dependents []byte `json:"dependents"`
	// Unused leave of an employee leaving during the period.
	LeaveBalance string `json:"leave_balance"`
	// The part of it not sure to be the law's, when the policy asks and there is any.
	LeaveBeyond string `json:"leave_beyond,omitempty"`
	// Allowance inputs of a termination posted in the period.
	Allowance *allowanceBasis `json:"allowance,omitempty"`
	// The statements the policy asks for, by ID: one is never edited.
	Stated []int64 `json:"stated,omitempty"`
	// The same, and their contract, as of the pay date, when the policy asks for them that way.
	StatedOnPayDate []int64      `json:"stated_on_pay_date,omitempty"`
	PayDay          *payDay      `json:"pay_day,omitempty"`
	Jobs            *severalJobs `json:"jobs,omitempty"`
	// Omitted when false, like StartHalf below.
	DeductedAtPrevious bool `json:"deducted_at_previous,omitempty"`
}

type basisLeave struct {
	EmployeeID int64           `json:"employee_id"`
	Start      string          `json:"start"`
	End        string          `json:"end"`
	Days       decimal.Decimal `json:"days"`
	Paid       bool            `json:"paid"`
	// Omitted when false, so the inputs hash of a payroll read before half flags is unchanged.
	StartHalf bool `json:"start_half,omitempty"`
}

type basisOvertime struct {
	EmployeeID int64 `json:"employee_id"`
	vn.OvertimeDay
}

// payrollBasis is every non-sensitive input of a payroll of one legal entity and period. Its
// hash tells whether the sources changed, and it is read without decrypting any salary.
type payrollBasis struct {
	LegalEntity int64  `json:"legal_entity"`
	Start       string `json:"start"`
	End         string `json:"end"`
	// Left out of a monthly payroll, which keeps the hash it had before there were others.
	Kind string `json:"kind,omitempty"`
	// Set by hash, and left out when it is the period's last day: a payroll computed before
	// there were pay dates keeps its hash.
	PayDate  string            `json:"pay_date,omitempty"`
	Rounding platform.Rounding `json:"rounding"`
	// The rules in force: a fingerprint of them, and the version of the engine reading them.
	Policy    string            `json:"policy"`
	Engine    int               `json:"engine"`
	Calendar  calendar          `json:"calendar"`
	Employees []basisEmployee   `json:"employees"`
	Sources   []payrollSource   `json:"sources"`
	Worked    map[string]string `json:"worked"` // "<employee>:<date>" → days
	Leaves    []basisLeave      `json:"leaves"`
	Overtime  []basisOvertime   `json:"overtime"`
	// What each contract is by law, when the policy asks: it is told of the contract type, not of
	// the contract.
	Kinds map[int64]string `json:"contract_kinds,omitempty"`
	// Set when the policy turns on what the legal entity is.
	Entity *entityBasis `json:"entity,omitempty"`
	// The leaving payments closed for the period, whose people a monthly payroll counts and does not pay.
	Settled []int64 `json:"settled,omitempty"`
	// Overtime hours of the year from before the legal entity used mmerp, by employee.
	OvertimeBefore map[int64]string `json:"overtime_before,omitempty"`
	// The first period those hours leave out: theirs are of every day before it.
	OvertimeFrom string `json:"overtime_from,omitempty"`

	overtimeOf *openingInForce // the opening figures that state them

	employer employer

	statements map[int64][]store.PayrollFactsRow
	onPayDate  map[int64][]store.PayrollFactsRow
	paid       string // the pay date
	rules      policyRules
	region     string
	policy     *pay.Policy
}

func (b payrollBasis) hash() ([]byte, error) {
	if b.paid != b.End {
		b.PayDate = b.paid
	}
	raw, err := json.Marshal(b)
	sum := sha256.Sum256(raw)
	return sum[:], err
}

// period is the dates the rules go by.
func (b payrollBasis) period() pay.Period {
	return pay.Period{Start: b.Start, End: b.End, PayDate: b.paid, Apart: b.separate()}
}

func (b payrollBasis) separate() bool { return b.Kind == payrollSeparate }
func (b payrollBasis) leaving() bool  { return b.Kind == payrollLeaving }

// date is the document's: the ledger has a monthly payroll in its period, a separate one on the
// day it is paid.
func (b payrollBasis) date() string {
	if b.separate() {
		return b.paid
	}
	return b.End
}

// periodOf is the dates the rules go by for a payroll of a kind.
func periodOf(kind string, start, end, paid pgtype.Date) pay.Period {
	return pay.Period{Start: *platform.DatePtr(start), End: *platform.DatePtr(end), PayDate: *platform.DatePtr(paid), Apart: kind == payrollSeparate}
}

// leaveBeyondTag is the pay for unused leave beyond what the law gives.
const leaveBeyondTag = "vn.leave_beyond"

func dayOf(s string) time.Time {
	t, _ := time.Parse(time.DateOnly, s)
	return t
}

// readBasis gathers a payroll's non-sensitive inputs; its ID adds the employees of its adjustments
// and entries (0 for none). Every org unit of the employees needs a posted timesheet, but for a
// separate payroll: that one reads neither contract pay nor attendance.
func (s *Service) readBasis(ctx context.Context, p store.GetPayrollRow) (payrollBasis, error) {
	legalEntity, start, end := p.LegalEntityID, p.PeriodStart.Time, p.PeriodEnd.Time
	ps, pe := start.Format(time.DateOnly), end.Format(time.DateOnly)
	prevStart := start.AddDate(0, -1, 0)
	yearStart := time.Date(start.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	b := payrollBasis{LegalEntity: legalEntity, Start: ps, End: pe, paid: p.PayDate.Time.Format(time.DateOnly), Engine: pay.EngineVersion, Worked: map[string]string{}}
	if p.Kind != payrollMonthly {
		b.Kind = p.Kind
	}
	var err error
	if b.Rounding, err = s.d.Setting.RoundingOf(ctx, legalEntity); err != nil {
		return b, err
	}
	if b.region, err = s.d.Setting.GetFor(ctx, legalEntity, SettingWageRegion); err != nil {
		return b, err
	}
	if b.rules, err = s.readPolicy(ctx); err != nil {
		return b, err
	}
	if b.policy, err = b.rules.resolve(b.period(), b.region); err != nil {
		return b, err
	}
	// Deductions taken anew by each payment would withhold too little, knowingly.
	if _, ok := deductionWindow(b.policy.Open()); b.Kind != "" && !ok {
		e := ErrSeparateUnsupported
		if b.leaving() {
			e = ErrLeavingUnsupported
		}
		return b, &platform.Error{Status: e.Status, Code: e.Code, Params: map[string]any{"date": b.paid}}
	}
	if b.Policy, err = pay.Digest(b.policy.Resolved()); err != nil {
		return b, err
	}
	if asksEmployer(b.policy) {
		if b.employer, err = employerIn(ctx, b.policy, legalEntity, b.period(), nil, nil); err != nil {
			return b, err
		}
		b.Entity = &entityBasis{Choices: b.employer.choices, Facts: b.employer.facts}
	}
	if !b.separate() {
		if b.Calendar, err = workCalendar(ctx, legalEntity, prevStart.Format(time.DateOnly), pe); err != nil {
			return b, err
		}
	}
	pgStart, pgEnd, pgPrev, pgYear := platform.NullDate(&ps), platform.NullDate(&pe), pgDate(prevStart), pgDate(yearStart)

	emps, err := store.PayrollEmployees.Run(ctx, store.PayrollEmployeesParams{PeriodStart: pgStart, PeriodEnd: pgEnd, LegalEntityID: legalEntity, PayrollID: p.ID, Separate: b.separate(), Leaving: p.EmployeeID})
	if err != nil {
		return b, err
	}
	if err := b.settle(ctx, p, emps); err != nil {
		return b, err
	}
	ids := make([]int64, len(emps))
	for i, e := range emps {
		ids[i] = e.ID
		b.Employees = append(b.Employees, basisEmployee{ID: e.ID, Code: e.Code, Name: e.FullName, OrgUnitID: e.OrgUnitID,
			Hire: *platform.DatePtr(e.HireDate), Leave: platform.DatePtr(e.TerminationDate)})
	}
	if !b.separate() {
		if err := missingTimesheets(ctx, b, pgStart); err != nil {
			return b, err
		}
	}

	if asksContract(b.policy) {
		kinds, err := store.PayrollContractKinds.Run(ctx, store.PayrollContractKindsParams{LegalEntityID: legalEntity, Ids: ids, PeriodStart: pgStart, PeriodEnd: pgEnd})
		if err != nil {
			return b, err
		}
		b.Kinds = map[int64]string{}
		for _, k := range kinds {
			b.Kinds[k.ID] = k.Category.String
		}
	}
	if b.statements, err = statementsOn(ctx, b.policy, pay.ByPeriod, ids, ps); err != nil {
		return b, err
	}
	var jobs map[int64]*severalJobs
	if !b.separate() && b.policy.AsksBy(insuredElsewhere, pay.ByPeriod) {
		if jobs, err = readJobs(ctx, legalEntity, ids, ps, pe, ps); err != nil {
			return b, err
		}
	}
	paid, onPayDate, err := readPayDays(ctx, b.policy, legalEntity, ids, b.period(), b.paid, nil)
	if err != nil {
		return b, err
	}
	b.onPayDate = onPayDate

	deps, err := store.PayrollDependents.Run(ctx, ids)
	if err != nil {
		return b, err
	}
	digests := map[int64][]byte{}
	for _, d := range deps {
		sum := sha256.Sum256(append(digests[d.EmployeeID], d.Data...))
		digests[d.EmployeeID] = sum[:]
	}
	deducted, err := store.DeductedAtPrevious.Run(ctx, store.DeductedAtPreviousParams{Ids: ids, PeriodStart: pgStart, PeriodEnd: pgEnd})
	if err != nil {
		return b, err
	}
	// Rules that add payments up go by where the deductions are registered instead.
	_, registered := deductionWindow(b.policy.Open())
	balances, err := store.PayrollLeaveBalances.Run(ctx, store.PayrollLeaveBalancesParams{Ids: ids, Year: int32(start.Year())})
	if err != nil {
		return b, err
	}
	for i := range b.Employees {
		e := &b.Employees[i]
		e.Dependents, e.Jobs = digests[e.ID], jobs[e.ID]
		for _, f := range b.statements[e.ID] {
			e.Stated = append(e.Stated, f.ID)
		}
		if d, ok := paid[e.ID]; ok {
			e.PayDay = &d
			for _, f := range b.onPayDate[d.Profile] {
				e.StatedOnPayDate = append(e.StatedOnPayDate, f.ID)
			}
		}
		e.DeductedAtPrevious = !registered && slices.Contains(deducted, e.ID)
		// Who left before the period was paid for their leave then; they are here for something else.
		if e.Leave != nil && ps <= *e.Leave && *e.Leave <= pe && !b.separate() {
			for _, bal := range balances {
				if bal.EmployeeID == e.ID {
					e.LeaveBalance = bal.Days
				}
			}
			earned, err := s.earnedNotCredited(ctx, legalEntity, e.ID, e.Hire, *e.Leave)
			if err != nil {
				return b, err
			}
			if !earned.IsZero() {
				// In the balance's own text form, so the sum reads the same once the job credits it.
				e.LeaveBalance = decimal.RequireFromString(cmp.Or(e.LeaveBalance, "0")).Add(earned).StringFixed(1)
			}
			if days, ok := record.ParseNumber(e.LeaveBalance); ok && days.IsPositive() && b.policy.AsksAmount(leaveBeyondTag) {
				beyond, err := leaveBeyond(ctx, legalEntity, e.ID, e.Hire, *e.Leave, days)
				if err != nil {
					return b, err
				}
				if beyond.IsPositive() {
					e.LeaveBeyond = beyond.String()
				}
			}
		}
	}

	if b.separate() {
		return b, nil
	}
	if err := addAllowances(ctx, b.Employees, ids, pgStart, pgEnd); err != nil {
		return b, err
	}

	docs, err := store.PayrollSourceDocs.Run(ctx, store.PayrollSourceDocsParams{LegalEntityID: legalEntity, PeriodStart: pgStart, PeriodEnd: pgEnd, PrevStart: pgPrev, YearStart: pgYear,
		Leaving: p.EmployeeID, Unit: pgtype.Int8{Int64: unitOf(b.Employees), Valid: b.leaving()}})
	if err != nil {
		return b, err
	}
	for _, d := range docs {
		b.Sources = append(b.Sources, payrollSource{DocType: d.DocType, DocID: d.ID, Version: d.Version})
	}
	worked, err := store.PayrollWorkedDays.Run(ctx, store.PayrollWorkedDaysParams{PeriodStart: pgStart, Ids: ids})
	if err != nil {
		return b, err
	}
	for _, w := range worked {
		b.Worked[fmt.Sprintf("%d:%s", w.EmployeeID, *platform.DatePtr(w.Date))] = w.Days
	}
	leaves, err := store.PayrollLeaves.Run(ctx, store.PayrollLeavesParams{Ids: ids, PeriodStart: pgStart, PeriodEnd: pgEnd})
	if err != nil {
		return b, err
	}
	for _, l := range leaves {
		b.Leaves = append(b.Leaves, basisLeave{EmployeeID: l.EmployeeID, Start: *platform.DatePtr(l.StartDate), End: *platform.DatePtr(l.EndDate),
			Days: decimal.RequireFromString(l.Days), Paid: l.Paid, StartHalf: l.StartHalf})
	}
	ots, err := store.PayrollOvertime.Run(ctx, store.PayrollOvertimeParams{Ids: ids, YearStart: pgYear, PeriodEnd: pgEnd})
	for _, o := range ots {
		b.Overtime = append(b.Overtime, basisOvertime{EmployeeID: o.EmployeeID, OvertimeDay: vn.OvertimeDay{Date: *platform.DatePtr(o.Date), DayKind: o.DayKind,
			DayHours: decimal.RequireFromString(o.DayHours), NightHours: decimal.RequireFromString(o.NightHours)}})
	}
	if err != nil {
		return b, err
	}
	if b.OvertimeBefore, b.overtimeOf, err = overtimeBefore(ctx, legalEntity, start, ids); err != nil {
		return b, err
	}
	if b.overtimeOf != nil {
		b.OvertimeFrom = b.overtimeOf.First.Format(time.DateOnly)
	}
	return b, nil
}

// missingTimesheets refuses a payroll while an employee has no posted timesheet: their own, when they
// have one, or their unit's.
func missingTimesheets(ctx context.Context, b payrollBasis, start pgtype.Date) error {
	employees := b.Employees
	units, err := store.PostedTimesheetUnits.Run(ctx, start)
	if err != nil {
		return err
	}
	ids := make([]int64, len(employees))
	for i, e := range employees {
		ids[i] = e.ID
	}
	rows, err := store.OwnTimesheets.Run(ctx, store.OwnTimesheetsParams{PeriodStart: start, Ids: ids})
	if err != nil {
		return err
	}
	own := map[int64]bool{}
	for _, r := range rows {
		own[r.EmployeeID] = r.Posted
	}
	var missing []int64
	list := []map[string]any{}
	for _, e := range employees {
		switch posted, has := own[e.ID]; {
		case has && !posted:
			// Whose it is would tell who is leaving.
			missing = append(missing, e.OrgUnitID)
		case !has && !slices.Contains(units, e.OrgUnitID) && !slices.Contains(missing, e.OrgUnitID):
			missing = append(missing, e.OrgUnitID)
		}
	}
	if b.leaving() {
		// After a move, another unit's may still have days of theirs, which the monthly payroll would wait
		// for with its own people.
		for _, e := range employees {
			open, err := store.OpenTimesheetsWith.Run(ctx, store.OpenTimesheetsWithParams{EmployeeID: e.ID, PeriodStart: start})
			if err != nil {
				return err
			}
			missing = append(missing, open...)
		}
	}
	names, err := store.OrgUnitNames.Run(ctx, missing)
	if err != nil {
		return err
	}
	for _, r := range names {
		list = append(list, map[string]any{"id": r.ID, "name": r.Name})
	}
	if len(list) == 0 {
		return nil
	}
	return &platform.Error{Status: http.StatusConflict, Code: "payroll_timesheets_missing", Params: map[string]any{"org_units": list}}
}

func pgDate(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: true} }

// dependentsIn counts the dependents each employee deducts in a month. Whoever is in it had theirs
// opened, a read of sensitive data like any other, for the caller to audit.
func dependentsIn(ctx context.Context, ids []int64, month string) (map[int64]int, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	deps, err := store.PayrollDependents.Run(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := map[int64]int{}
	for _, d := range deps {
		out[d.EmployeeID] += 0
		dep, err := openDependent(ctx, d.Data)
		if err != nil {
			return nil, err
		}
		if dep.DeductionFrom != nil && *dep.DeductionFrom <= month && (dep.DeductionTo == nil || month <= *dep.DeductionTo) {
			out[d.EmployeeID]++
		}
	}
	return out, nil
}

// payInputs decrypts what the basis cannot hold (contract terms, dependents, adjustments, entries)
// and builds each employee's input, in the basis's employee order, with the last day each was under
// the kind of contract the month goes by. Each contract whose terms are read is audited.
func (s *Service) payInputs(ctx context.Context, b payrollBasis, payrollID int64) ([]vn.PayInput, []string, error) {
	start, end := dayOf(b.Start), dayOf(b.End)
	prevStart, prevEnd := start.AddDate(0, -1, 0), start.AddDate(0, 0, -1)
	ids := make([]int64, len(b.Employees))
	for i, e := range b.Employees {
		ids[i] = e.ID
	}

	contracts, err := contractsOf(ctx, b.LegalEntity, ids, prevStart, b.End)
	if err != nil {
		return nil, nil, err
	}
	for _, id := range ids {
		if b.separate() {
			break // their pay is not read
		}
		for i, c := range contracts[id] {
			if err := s.d.Audit.RecordFor(ctx, "hrm.contract_terms_viewed", audit.Ref{Type: contractType, ID: c.ID}, nil); err != nil {
				return nil, nil, err
			}
			if contracts[id][i].Terms, err = openTerms(ctx, c.sealed); err != nil {
				return nil, nil, err
			}
		}
	}

	// Dependents are deducted from the income of the month it is paid in.
	dependents, err := dependentsIn(ctx, ids, b.paid[:7])
	if err != nil {
		return nil, nil, err
	}
	for _, id := range slices.Sorted(maps.Keys(dependents)) {
		if err := s.d.Audit.RecordFor(ctx, "hrm.dependents_viewed", audit.Ref{Type: employeeType, ID: id}, nil); err != nil {
			return nil, nil, err
		}
	}
	adjustments, err := s.adjustments(ctx, payrollID)
	if err != nil {
		return nil, nil, err
	}

	entries, err := s.entries(ctx, payrollID)
	if err != nil {
		return nil, nil, err
	}

	insured, opened, err := insuredByOthers(ctx, b.jobsOf(), b.LegalEntity, b.End)
	if err != nil {
		return nil, nil, err
	}
	for _, id := range opened {
		if err := s.d.Audit.RecordFor(ctx, "hrm.payroll_lines_viewed", audit.Ref{Type: payrollType, ID: id}, nil); err != nil {
			return nil, nil, err
		}
	}

	cal, std := b.Calendar, 0
	if !b.separate() {
		std = cal.standardDays(start, end)
	}
	out, last := make([]vn.PayInput, len(b.Employees)), make([]string, len(b.Employees))
	for i, e := range b.Employees {
		x := vn.PayInput{StandardDays: std, Dependents: dependents[e.ID], Overtime: []vn.OvertimeDay{}, DeductedAtPrevious: e.DeductedAtPrevious}
		if x.DeductedAtPrevious {
			x.Dependents = 0
		}
		for _, a := range adjustments {
			if a.EmployeeID == e.ID {
				x.Adjustment += a.Amount
			}
		}
		for _, a := range entries {
			if a.EmployeeID == e.ID {
				x.Entries = append(x.Entries, vn.Entry{Component: a.ComponentID, Name: a.ComponentName, Exempt: !a.Taxable, Amount: a.Amount})
			}
		}
		cs := contracts[e.ID]
		to := end
		if e.Leave != nil && dayOf(*e.Leave).Before(to) {
			to = dayOf(*e.Leave)
		}
		if !b.separate() {
			attend(&x, b, e, cs, to)
		}
		by := deref(e.PayDay).Profile
		for _, id := range statedBy(slices.Concat(b.statements[e.ID], b.onPayDate[by]), e.Jobs) {
			if err := s.d.Audit.RecordFor(ctx, "hrm.employee_facts_viewed", audit.Ref{Type: employeeType, ID: id}, nil); err != nil {
				return nil, nil, err
			}
		}
		if last[i], err = state(ctx, b.policy, &x, cs, b.statements[e.ID]); err != nil {
			return nil, nil, err
		}
		if err := e.Jobs.tell(ctx, &x, b.LegalEntity, b.Start, insured[e.ID]); err != nil {
			return nil, nil, err
		}
		if err := stateOnPayDate(ctx, b.policy, &x, e.PayDay, b.onPayDate[by]); err != nil {
			return nil, nil, err
		}
		hours, stated := record.ParseNumber(b.OvertimeBefore[e.ID])
		if stated {
			x.OvertimeHoursBefore = hours
		}
		for _, o := range b.Overtime {
			// What was stated has the requests of those days in it.
			if o.EmployeeID != e.ID || stated && o.Date < b.OvertimeFrom {
				continue
			}
			if o.Date < b.Start {
				x.OvertimeHoursBefore = x.OvertimeHoursBefore.Add(o.DayHours).Add(o.NightHours)
			} else {
				x.Overtime = append(x.Overtime, o.OvertimeDay)
			}
		}
		if days, ok := record.ParseNumber(e.LeaveBalance); ok && days.IsPositive() {
			c := termsAt(cs, prevEnd.Format(time.DateOnly))
			if c == nil {
				c = termsAt(cs, to.Format(time.DateOnly))
			}
			if c != nil {
				x.UnusedLeave = &vn.UnusedLeave{Salary: c.Terms.Salary, StandardDays: cal.standardDays(prevStart, prevEnd), Days: days}
				if beyond, ok := record.ParseNumber(e.LeaveBeyond); ok {
					x.UnusedLeave.Beyond = beyond
				}
			}
		}
		if e.Allowance != nil && e.Allowance.kind() != vn.AllowanceNone {
			if x.Severance, err = s.severanceOf(ctx, b.LegalEntity, e); err != nil {
				return nil, nil, err
			}
		}
		out[i] = x
	}
	return out, last, nil
}

// attend gives an input the days paid under each contract, to the last day employed in the period, and
// the terms that set the insured salary.
func attend(x *vn.PayInput, b payrollBasis, e basisEmployee, cs []payContract, to time.Time) {
	cal, std, from := b.Calendar, x.StandardDays, dayOf(b.Start)
	leaveDays := leaveByDay(b, e.ID)
	anyLeave := leaveOn(b.Calendar, b.Leaves, e.ID, false)
	if h := dayOf(e.Hire); h.After(from) {
		from = h
	}
	paidTotal := decimal.Zero
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		c := termsAt(cs, d.Format(time.DateOnly))
		if c == nil {
			continue
		}
		day := d.Format(time.DateOnly)
		paid := decimal.Zero
		switch {
		case cal.weeklyOff(d):
		case cal.holiday(d):
			paid = one
		default:
			w, _ := record.ParseNumber(b.Worked[fmt.Sprintf("%d:%s", e.ID, day)])
			paid = decimal.Min(one, w.Add(leaveDays[day]))
			if w.IsPositive() && anyLeave[day].IsPositive() {
				x.WorkOnLeaveDays++
			}
		}
		if n := len(x.Segments); n > 0 && x.Segments[n-1].Contract == c.ID {
			x.Segments[n-1].To, x.Segments[n-1].PaidDays = day, x.Segments[n-1].PaidDays.Add(paid)
		} else {
			x.Segments = append(x.Segments, vn.PaySegment{From: day, To: day, Terms: c.Terms, PaidDays: paid, Contract: c.ID})
		}
		paidTotal = paidTotal.Add(paid)
	}
	// A month with more working days than the standard (capped at 26) pays at most the
	// standard: the excess comes off the last segments.
	for excess := paidTotal.Sub(decimal.NewFromInt(int64(std))); excess.IsPositive(); {
		s := &x.Segments[len(x.Segments)-1]
		for i := len(x.Segments) - 1; i >= 0 && !s.PaidDays.IsPositive(); i-- {
			s = &x.Segments[i]
		}
		take := decimal.Min(excess, s.PaidDays)
		s.PaidDays, excess, paidTotal = s.PaidDays.Sub(take), excess.Sub(take), paidTotal.Sub(take)
	}
	x.UnpaidDays = decimal.NewFromInt(int64(std)).Sub(paidTotal)
	if c := termsAt(cs, to.Format(time.DateOnly)); c != nil {
		x.InsuredTerms = c.Terms
	} else if n := len(x.Segments); n > 0 {
		x.InsuredTerms = x.Segments[n-1].Terms
	}
}

// payContract is a posted contract or appendix with its terms; an appendix runs to its original's end.
type payContract struct {
	ID       int64
	Original bool
	Parent   int64
	Start    string
	End      *string
	Terms    ContractTerms
	// Of its type; null: not stated.
	Category *string
	PartTime *bool
	sealed   []byte
}

// originalAt is the original contract in force at day.
func originalAt(cs []payContract, day string) *payContract {
	var out *payContract
	for i, c := range cs {
		if c.Original && c.Start <= day && (c.End == nil || day <= *c.End) {
			out = &cs[i]
		}
	}
	return out
}

// termsAt is the contract whose terms are in force at day: the latest posted appendix of the
// original covering it, or the original itself.
func termsAt(cs []payContract, day string) *payContract {
	orig := originalAt(cs, day)
	if orig == nil {
		return nil
	}
	out := orig
	for i, c := range cs {
		if !c.Original && c.Parent == orig.ID && c.Start <= day && c.Start >= out.Start {
			out = &cs[i]
		}
	}
	return out
}

// leaveAllocation places days on the working days of [start, end] in date order, a day at
// most per day: how much absence a leave request puts on each date. The entry cap keeps the
// day count within the working days available, so nothing is left over.
func leaveAllocation(c calendar, start, end string, days decimal.Decimal) map[string]decimal.Decimal {
	return halfAllocation(c, start, end, days, false)
}

// halfAllocation is leaveAllocation where the first working date takes at most half a day
// when startHalf; a half on the last date needs nothing, it is what is left for it.
func halfAllocation(c calendar, start, end string, days decimal.Decimal, startHalf bool) map[string]decimal.Decimal {
	out := map[string]decimal.Decimal{}
	left := days
	for d := dayOf(start); !d.After(dayOf(end)) && left.IsPositive(); d = d.AddDate(0, 0, 1) {
		if c.weeklyOff(d) || c.holiday(d) {
			continue
		}
		take := decimal.Min(one, left)
		if startHalf && len(out) == 0 {
			take = decimal.Min(decimal.New(5, -1), left)
		}
		out[d.Format(time.DateOnly)] = take
		left = left.Sub(take)
	}
	return out
}

// leaveByDay adds up the allocations of an employee's paid leave and returns the paid leave
// days of each date. Unpaid types are left out: the payroll has no use for them.
func leaveByDay(b payrollBasis, employee int64) map[string]decimal.Decimal {
	return leaveOn(b.Calendar, b.Leaves, employee, true)
}

// leaveOn adds up the allocations of an employee's leave, of paid types only when paidOnly.
func leaveOn(c calendar, leaves []basisLeave, employee int64, paidOnly bool) map[string]decimal.Decimal {
	out := map[string]decimal.Decimal{}
	for _, l := range leaves {
		if l.EmployeeID != employee || paidOnly && !l.Paid {
			continue
		}
		for d, v := range halfAllocation(c, l.Start, l.End, l.Days, l.StartHalf) {
			out[d] = out[d].Add(v)
		}
	}
	return out
}

// withOvertimeBefore adds the opening figures to what a payroll stands on, where someone on it worked
// overtime this period and the hours of the year they had before were stated.
func (b payrollBasis) withOvertimeBefore(sources []payrollSource) []payrollSource {
	if b.overtimeOf == nil || !slices.ContainsFunc(b.Overtime, func(o basisOvertime) bool { return o.Date >= b.Start && b.OvertimeBefore[o.EmployeeID] != "" }) ||
		slices.ContainsFunc(sources, func(x payrollSource) bool { return x.DocID == b.overtimeOf.ID }) {
		return sources
	}
	return append(sources, payrollSource{DocType: openingType, DocID: b.overtimeOf.ID, Version: b.overtimeOf.Version})
}
