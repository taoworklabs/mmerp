package hrm

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// PaySteps is how one employee's pay came about, from the days worked to what is paid out. It is worked
// out again from what the payroll kept, and told only when that comes to the amounts kept, to the đồng.
type PaySteps struct {
	EmployeeID   int64  `json:"employee_id"`
	EmployeeCode string `json:"employee_code"`
	EmployeeName string `json:"employee_name"`
	// False: only the results are known, the rest is empty.
	Rounding     string         `json:"rounding" enum:"line,total" doc:"In total, what rounding everyone together leaves is shared out: an amount may be 1 đồng off its sum"`
	Known        bool           `json:"known" doc:"False when the steps no longer come to the amounts kept, such as of a payroll from before its rules were kept with it: only the totals and columns are given"`
	StandardDays int            `json:"standard_days"`
	PaidDays     string         `json:"paid_days"`
	UnpaidDays   string         `json:"unpaid_days"`
	Segments     []StepSegment  `json:"segments" nullable:"false"`
	HoursPerDay  string         `json:"hours_per_day"`
	Overtime     []StepOvertime `json:"overtime" nullable:"false"`
	// What was earned beside the days and the overtime.
	Others []StepEarning `json:"others" nullable:"false"`
	Funds  []StepFund    `json:"funds" nullable:"false"`
	Tax    *StepTax      `json:"tax" doc:"Null under a policy without income tax"`
	// The amounts as kept.
	Amounts pay.Amounts `json:"amounts"`
	Columns []PayColumn `json:"columns" nullable:"false"`
	Changes *PayChanges `json:"changes" doc:"Against the monthly payroll of the month before; null without one, or of a payroll that is not monthly"`
}

// StepSegment is a run of days under one set of terms: Monthly × PaidDays / StandardDays.
type StepSegment struct {
	From     string             `json:"from" format:"date"`
	To       string             `json:"to" format:"date"`
	Salary   int64              `json:"salary"`
	Lines    []pay.ContractLine `json:"lines" nullable:"false"`
	Monthly  int64              `json:"monthly"`
	PaidDays string             `json:"paid_days"`
	Amount   int64              `json:"amount"`
}

// StepOvertime is Monthly / StandardDays / HoursPerDay × Hours × Rate.
type StepOvertime struct {
	Date        string `json:"date" format:"date"`
	DayKind     string `json:"day_kind" enum:"weekday,weekly_off,holiday"`
	Night       bool   `json:"night"`
	Monthly     int64  `json:"monthly" doc:"The salary and allowances it goes by"`
	Hours       string `json:"hours"`
	ExemptHours string `json:"exempt_hours"`
	Rate        string `json:"rate"`
	Amount      int64  `json:"amount"`
}

// StepEarning is an earning of another kind.
type StepEarning struct {
	Code   string  `json:"code"`
	Name   *string `json:"name" doc:"Of a pay component"`
	Amount int64   `json:"amount"`
	Exempt bool    `json:"exempt"`
	// Of unused leave: Salary × Days / StandardDays of the month before.
	Salary       int64  `json:"salary,omitempty"`
	StandardDays int    `json:"standard_days,omitempty"`
	Days         string `json:"days,omitempty"`
	// Of an allowance on leaving: Years of the average pay, by its kind.
	Kind    string `json:"kind,omitempty" enum:"severance,job_loss"`
	Years   string `json:"years,omitempty"`
	Average string `json:"average,omitempty"`
	// Of back pay or a clawback: a reason for each.
	Reasons []PayrollAdjustmentInput `json:"reasons,omitempty"`
}

// StepFund is a contribution: PaidOn times the rate of each side.
type StepFund struct {
	Element  string        `json:"element"`
	Name     string        `json:"name"`
	Coverage *LineCoverage `json:"coverage" doc:"Null when it is simply paid"`
	Salary   int64         `json:"salary" doc:"What it is due on, before the cap"`
	Cap      *int64        `json:"cap" doc:"The most it is paid on, when the salary is above"`
	PaidOn   int64         `json:"paid_on"`
	// A side that pays none of it has no rate.
	EmployeeRate *string    `json:"employee_rate"`
	Employee     int64      `json:"employee"`
	EmployerRate *string    `json:"employer_rate"`
	Employer     int64      `json:"employer"`
	Basis        []StepRule `json:"basis" nullable:"false"`
}

// StepRule is a value a step goes by.
type StepRule struct {
	ID    string  `json:"id"`
	Of    string  `json:"of" enum:"base,employee,employer,price" doc:"What it sets: the base with its cap and deductions, the rate of one side, or the price of both"`
	From  string  `json:"from" format:"date"`
	Basis *string `json:"basis" doc:"The legal document; null for a value of the organisation's own"`
	Own   bool    `json:"own"`
}

// StepTax is the income tax: of the payments of the window together where the rules add them up.
type StepTax struct {
	Element  string        `json:"element"`
	Name     string        `json:"name"`
	Coverage *LineCoverage `json:"coverage"`
	// True when how it is taxed rests on what the employee stated, which the actor may not see.
	Withheld bool         `json:"reason_withheld"`
	Reason   *string      `json:"reason" doc:"Why it is taxed another way than by the schedule"`
	Exempt   []StepExempt `json:"exempt" nullable:"false"`
	Income   int64        `json:"income" doc:"Of this payment: the gross less what is exempt"`
	// Of this payment, as far as the rule takes it off.
	Insurance int64 `json:"insurance"`
	// The earlier payments of the window; null without any.
	Earlier    *StepEarlier    `json:"earlier"`
	Deductions []StepDeduction `json:"deductions" nullable:"false"`
	// Those another payer takes, as far as the actor may know.
	Elsewhere []string    `json:"elsewhere" nullable:"false" enum:"personal_allowances,dependents"`
	Base      int64       `json:"base" doc:"What is taxed: the incomes less insurance and deductions, never below 0"`
	Slices    []StepSlice `json:"slices" nullable:"false"`
	Rate      *string     `json:"rate" doc:"Of a flat tax"`
	Due       int64       `json:"due"`
	Carried   int64       `json:"carried" doc:"Withheld beyond what is due, left to later payments of the window"`
	SetAside  int64       `json:"set_aside" doc:"Withheld beyond what is due, left to the settlement of the year"`
	Amount    int64       `json:"amount" doc:"Withheld from this payment: due, carried and set aside, less what the earlier ones withheld"`
	Basis     []StepRule  `json:"basis" nullable:"false"`
}

type StepExempt struct {
	Code   string  `json:"code" doc:"An item, or benefits"`
	Name   *string `json:"name"`
	Amount int64   `json:"amount"`
}

type StepEarlier struct {
	Income    int64 `json:"income"`
	Insurance int64 `json:"insurance"`
	Withheld  int64 `json:"withheld"`
}

type StepDeduction struct {
	Per    string `json:"per" enum:"personal_allowances,dependents"`
	Each   int64  `json:"each"`
	Amount int64  `json:"amount"`
}

type StepSlice struct {
	Rate   string `json:"rate"`
	On     int64  `json:"on"`
	Amount int64  `json:"amount"`
}

// policy opens again the rules a payroll was computed by; an error says why it cannot be computed again as it was.
// asked is what the rules read of the lines to compute.
func (k policySnapshot) policy(at pay.Period, asked []pay.Trace) (*pay.Policy, error) {
	if k.EngineVersion != pay.EngineVersion || k.Resolved.Elements == nil {
		return nil, fmt.Errorf("computed by engine %d", k.EngineVersion)
	}
	p, err := k.Resolved.Reopen(vn.Extension, at, asked)
	if err != nil {
		return nil, err
	}
	digest, err := pay.Digest(p.Resolved())
	if err == nil && digest != k.ResolvedDigest {
		err = errors.New("the rules kept are not those of their digest")
	}
	return p, err
}

// computedPayroll is what a payroll kept, to work one of its lines out again.
type computedPayroll struct {
	id     int64
	period pay.Period
	kept   []byte
}

// worked is one line with how it came about; steps is nil when it does not come to what was kept.
type worked struct {
	line   payrollLine
	row    store.PayrollLinesRow
	policy *pay.Policy
	kept   policySnapshot
	why    []pay.Result
	steps  *vn.Working
}

// workOut computes one line of a payroll again. Rounded line by line, only the lines of the same person
// matter to it; rounded in total, all do.
func workOut(ctx context.Context, p computedPayroll, employee int64) (worked, error) {
	var out worked
	rows, err := store.PayrollLines.Run(ctx, p.id)
	if err != nil {
		return out, err
	}
	at := slices.IndexFunc(rows, func(r store.PayrollLinesRow) bool { return r.EmployeeID == employee })
	if at < 0 {
		return out, platform.ErrNotFound
	}
	out.row = rows[at]
	if p.kept != nil {
		if err := json.Unmarshal(p.kept, &out.kept); err != nil {
			return out, err
		}
	}
	if platform.Rounding(out.kept.Rounding) != platform.RoundTotal {
		all, err := store.PersonProfiles.Run(ctx, employee)
		if err != nil {
			return out, err
		}
		rows = slices.DeleteFunc(rows, func(r store.PayrollLinesRow) bool {
			return !slices.ContainsFunc(all, func(o store.PersonProfilesRow) bool { return o.ID == r.EmployeeID })
		})
	}
	in, i, asked := make([]vn.PayInput, len(rows)), 0, []pay.Trace{}
	for j, r := range rows {
		l, err := openLine(ctx, r.Data)
		if err != nil {
			return out, err
		}
		for _, d := range l.Why {
			asked = append(asked, d.Why)
		}
		if in[j] = l.Input; r.EmployeeID == employee {
			out.line, i = l, j
		}
	}
	unknown := func(why error) (worked, error) {
		slog.WarnContext(ctx, "payroll line not explained", "payroll", p.id, "employee", employee, "why", why)
		return out, nil
	}
	if out.policy, err = out.kept.policy(p.period, asked); err != nil {
		return unknown(err)
	}
	res, why, steps, err := vn.CalcSteps(out.policy, platform.Rounding(out.kept.Rounding), in)
	if err != nil {
		// Whatever keeps it from being computed again, what was kept stands.
		if _, err := problemOf(err); err != nil {
			return out, err
		}
		return unknown(err)
	}
	if same, err := sameAmounts(res[i].Amounts, out.line.Result.Amounts); err != nil || !same || verdict(decisions(why[i])) != verdict(out.line.Why) {
		if err != nil {
			return out, err
		}
		return unknown(errors.New("it comes to other amounts than those kept"))
	}
	out.why, out.steps = why[i], &steps[i]
	return out, nil
}

func sameAmounts(a, b pay.Amounts) (bool, error) {
	x, err := json.Marshal(a)
	if err != nil {
		return false, err
	}
	y, err := json.Marshal(b)
	return string(x) == string(y), err
}

func whole(d decimal.Decimal) int64 { return platform.Round(d) }

// told puts a line's steps in words' reach: names in the locale, and reasons as far as sensitive allows.
func (w worked) told(why reasons, sensitive bool, adjustments []PayrollAdjustment) (PaySteps, error) {
	l, x := w.line, w.line.Input
	out := PaySteps{Rounding: cmp.Or(w.kept.Rounding, string(platform.RoundLine)), EmployeeID: w.row.EmployeeID, EmployeeCode: w.row.Code, EmployeeName: w.row.FullName, StandardDays: x.StandardDays, PaidDays: l.Result.PaidDays.String(),
		UnpaidDays: x.UnpaidDays.String(), Segments: []StepSegment{}, Overtime: []StepOvertime{}, Others: []StepEarning{}, Funds: []StepFund{}, Amounts: l.Result.Amounts}
	if w.steps == nil {
		return out, nil
	}
	out.Known, out.HoursPerDay = true, w.steps.HoursPerDay.String()
	for i, s := range x.Segments {
		if s.PaidDays.IsZero() && len(x.Segments) > 1 {
			continue
		}
		lines := s.Terms.Lines
		if lines == nil {
			lines = []pay.ContractLine{}
		}
		out.Segments = append(out.Segments, StepSegment{From: s.From, To: s.To, Salary: s.Terms.Salary, Lines: lines, Monthly: w.steps.Segments[i].Monthly,
			PaidDays: s.PaidDays.String(), Amount: w.steps.Segments[i].Amount})
	}
	for _, o := range w.steps.Overtime {
		out.Overtime = append(out.Overtime, StepOvertime{Date: o.Date, DayKind: o.DayKind, Night: o.Night, Monthly: whole(o.Monthly), Hours: o.Hours.String(),
			ExemptHours: o.ExemptHours.String(), Rate: o.Rate.String(), Amount: whole(o.Amount)})
	}
	out.Others = w.others(adjustments)
	covers := why.coverage(l, sensitive)
	covered := func(element string) *LineCoverage {
		if i := slices.IndexFunc(covers, func(c LineCoverage) bool { return c.Element == element }); i >= 0 {
			return &covers[i]
		}
		return nil
	}
	var paid int64
	for _, r := range w.why {
		e, _ := why.rule(r.Element, r.Rule)
		p, err := w.policy.Priced(r)
		if err != nil {
			return out, err
		}
		name := nameIn(e.Names, why.locale)
		if r.Class == pay.Contribution {
			paid += r.Employee
			out.Funds = append(out.Funds, w.fund(r, p, name, covered(r.Element)))
			continue
		}
		if r.Element != vn.IncomeTax {
			continue
		}
		t := w.tax(r, p, name, covered(r.Element), paid)
		if len(p.Each) > 0 {
			t.Elsewhere = deductedElsewhere(x, sensitive)
		}
		d := l.of(r.Element)
		switch reason := platform.Optional(why.why(*d)); {
		case why.personal(*d) && !sensitive:
			// The rate alone would tell what they stated.
			t.Withheld, t.Rate, t.Slices, t.Basis, t.Coverage = true, nil, []StepSlice{}, []StepRule{}, nil
		case t.Rate != nil:
			t.Reason = reason
		}
		out.Tax = &t
	}
	return out, nil
}

// deductedElsewhere lists the deductions another payer takes: which one is what they stated, but that an earlier
// profile takes them is not.
func deductedElsewhere(x vn.PayInput, sensitive bool) []string {
	out := []string{}
	if x.Registered != nil && !sensitive {
		return out
	}
	own, others := x.Deducts()
	if !own {
		out = append(out, vn.PersonalAllowances)
	}
	if !others && (x.Dependents > 0 || x.DeductedAtPrevious && x.Registered == nil) {
		out = append(out, vn.Dependants)
	}
	return out
}

// others are the earnings beside the days and the overtime.
func (w worked) others(adjustments []PayrollAdjustment) []StepEarning {
	out, x := []StepEarning{}, w.line.Input
	of := func(code string) int64 { return w.line.Result.Of(code, pay.EarningItem) }
	if l := x.UnusedLeave; l != nil && of(vn.UnusedLeavePay) != 0 {
		out = append(out, StepEarning{Code: vn.UnusedLeavePay, Amount: of(vn.UnusedLeavePay), Exempt: true, Salary: l.Salary, StandardDays: l.StandardDays, Days: l.Days.String()})
	}
	if s := x.Severance; s != nil && of(vn.SeverancePay) != 0 {
		out = append(out, StepEarning{Code: vn.SeverancePay, Amount: of(vn.SeverancePay), Exempt: true, Kind: string(s.Kind), Years: s.Years.String(), Average: s.Average.Round(4).String()})
	}
	if n := of(vn.Adjustment); n != 0 || len(adjustments) > 0 {
		e := StepEarning{Code: vn.Adjustment, Amount: n}
		for _, a := range adjustments {
			if a.EmployeeID == w.row.EmployeeID {
				e.Reasons = append(e.Reasons, a.PayrollAdjustmentInput)
			}
		}
		if n != 0 || e.Reasons != nil {
			out = append(out, e)
		}
	}
	for _, e := range x.Entries {
		out = append(out, StepEarning{Code: vn.EntryCode(e.Component), Name: new(e.Name), Amount: e.Amount, Exempt: e.Exempt})
	}
	return out
}

func (w worked) fund(r pay.Result, p pay.Priced, name string, c *LineCoverage) StepFund {
	out := StepFund{Element: r.Element, Name: name, Coverage: c, Employee: r.Employee, Employer: r.Employer, Basis: w.basis(p.Read)}
	if r.Coverage != pay.Covered {
		return out
	}
	out.Salary, out.PaidOn = whole(r.Amount), whole(r.Base)
	if p.Cap != nil && r.Amount.GreaterThan(*p.Cap) {
		out.Cap = new(whole(*p.Cap))
	}
	if out.Cap == nil {
		// A cap nobody reached explains nothing.
		out.Basis = slices.DeleteFunc(out.Basis, func(r StepRule) bool { return r.Of == pay.OfBase })
	}
	out.EmployeeRate, out.EmployerRate = text(p.Employee), text(p.Employer)
	return out
}

func text(d *decimal.Decimal) *string {
	if d == nil {
		return nil
	}
	return new(d.String())
}

func (w worked) tax(r pay.Result, p pay.Priced, name string, c *LineCoverage, contributions int64) StepTax {
	out := StepTax{Element: r.Element, Name: name, Coverage: c, Exempt: w.exempt(), Income: whole(r.Amount), Insurance: r.Deducted, Deductions: []StepDeduction{}, Elsewhere: []string{},
		Base: whole(r.Base), Slices: []StepSlice{}, Due: r.Employee, Amount: r.Employee, Basis: w.basis(p.Read)}
	if len(p.Slices) == 0 {
		out.Rate = text(p.Employee)
	}
	for i, a := range p.Each {
		if r.Allowances[i] != 0 {
			out.Deductions = append(out.Deductions, StepDeduction{Per: a.Per, Each: whole(a.Amount), Amount: r.Allowances[i]})
		}
	}
	for _, s := range p.Slices {
		out.Slices = append(out.Slices, StepSlice{Rate: s.Rate.String(), On: whole(s.On), Amount: whole(s.Amount)})
	}
	if n := r.Running; n != nil {
		out.Due, out.Carried, out.SetAside = n.Employee.Due, n.Employee.Carried, n.Kept.Employee.SetAside
		held := out.Due + out.Carried + out.SetAside - r.Employee
		if r.Deducted > 0 {
			out.Insurance = contributions
		}
		if e := (StepEarlier{Income: whole(n.Amount.Sub(r.Amount)), Insurance: r.Deducted - out.Insurance, Withheld: held}); e != (StepEarlier{}) {
			out.Earlier = &e
		}
	}
	return out
}

// exempt is what of the gross is not income to tax, by what it is of.
func (w worked) exempt() []StepExempt {
	out, x := []StepExempt{}, w.line.Input
	add := func(code string, name *string, n int64) {
		if n != 0 {
			out = append(out, StepExempt{Code: code, Name: name, Amount: n})
		}
	}
	add(vn.Overtime, nil, w.steps.ExemptOvertime)
	add("benefits", nil, w.steps.TaxFree)
	left := w.line.Result.Of(vn.Exempt, pay.TaxBaseItem) - w.steps.ExemptOvertime - w.steps.TaxFree
	severance := w.line.Result.Of(vn.SeverancePay, pay.EarningItem)
	for _, e := range x.Entries {
		if e.Exempt {
			left -= e.Amount
		}
	}
	// What is left is of the leave: all of it, or less the days beyond the law's.
	add(vn.UnusedLeavePay, nil, left-severance)
	add(vn.SeverancePay, nil, severance)
	for _, e := range x.Entries {
		if e.Exempt {
			add(vn.EntryCode(e.Component), new(e.Name), e.Amount)
		}
	}
	return out
}

func (w worked) basis(read []pay.PricedBy) []StepRule {
	out := []StepRule{}
	for _, p := range read {
		own := slices.ContainsFunc(w.kept.Overrides, func(o policyOverride) bool {
			return o.ID == p.ID && o.Jurisdiction == p.Jurisdiction && o.From == p.From
		})
		r := StepRule{ID: p.ID, Of: p.Of, From: p.From, Own: own}
		if !own {
			r.Basis = platform.Optional(p.Basis)
		}
		out = append(out, r)
	}
	return out
}

// stepsOf explains a line of a payroll, with what changed since the month before; read is what the audit
// calls reading it.
func (s *Service) stepsOf(ctx context.Context, p store.GetPayrollRow, employee int64, sensitive bool, read string) (PaySteps, error) {
	tell := func(p store.GetPayrollRow) (PaySteps, error) {
		w, err := workOut(ctx, computedPayroll{id: p.ID, period: periodOf(p.Kind, p.PeriodStart, p.PeriodEnd, p.PayDate), kept: p.Policy}, employee)
		if err != nil {
			return PaySteps{}, err
		}
		why, err := s.reasonsOf(ctx, p.Policy)
		if err != nil {
			return PaySteps{}, err
		}
		adjustments, err := s.adjustments(ctx, p.ID)
		if err != nil {
			return PaySteps{}, err
		}
		out, err := w.told(why, sensitive, adjustments)
		if err != nil {
			return out, err
		}
		names, err := elementNames(p.Policy)
		if err != nil {
			return out, err
		}
		out.Columns = payColumns(withEntryNames(names, w.line), why.locale, out.Amounts)
		return out, nil
	}
	out, err := tell(p)
	if err != nil || p.Kind != payrollMonthly {
		return out, err
	}
	id, err := store.PostedPayroll.Run(ctx, store.PostedPayrollParams{LegalEntityID: p.LegalEntityID, PeriodStart: pgDate(p.PeriodStart.Time.AddDate(0, -1, 0))})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && !id.Valid {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	before, err := store.GetPayroll.Run(ctx, id.Int64)
	if err != nil {
		return out, err
	}
	was, err := tell(before)
	if errors.Is(err, platform.ErrNotFound) {
		return out, nil // they were not on it
	}
	if err != nil {
		return out, err
	}
	out.Changes = changesOf(out, was, before)
	return out, s.d.Audit.RecordFor(ctx, read, audit.Ref{Type: payrollType, ID: before.ID}, map[string]any{"employee_id": employee})
}

// PayrollSteps explains the pay of one employee of a payroll; each read is audited like that of the
// payroll's lines.
func (s *Service) PayrollSteps(ctx context.Context, id, employee int64) (PaySteps, error) {
	var out PaySteps
	err := platform.InTx(ctx, func(ctx context.Context) error {
		ref := record.Ref{Type: payrollType, ID: id}
		if _, err := s.d.Record.Read(ctx, ref); err != nil {
			return err
		}
		p, err := store.GetPayroll.Run(ctx, id)
		if err != nil {
			return err
		}
		if err := s.require(ctx, PermSalaryView, p.LegalEntityID); err != nil {
			return err
		}
		if !p.ComputedAt.Valid {
			return ErrPayrollNotComputed
		}
		sensitive, err := s.allowed(ctx, PermSensitive, p.LegalEntityID)
		if err != nil {
			return err
		}
		const read = "hrm.payroll_lines_viewed"
		if err := s.d.Audit.RecordFor(ctx, read, audit.Ref(ref), map[string]any{"employee_id": employee}); err != nil {
			return err
		}
		out, err = s.stepsOf(ctx, p, employee, sensitive, read)
		return err
	})
	return out, err
}

// MyPayslipSteps explains the actor's own pay on a posted payroll, without what the employer pays on top.
func (s *Service) MyPayslipSteps(ctx context.Context, payrollID, employee int64) (PaySteps, error) {
	var out PaySteps
	err := platform.InTx(ctx, func(ctx context.Context) error {
		r, err := myLine(ctx, payrollID, employee)
		if err != nil {
			return err
		}
		const read = "hrm.own_payslip_viewed"
		if err := s.d.Audit.RecordFor(ctx, read, audit.Ref{Type: payrollType, ID: payrollID}, map[string]any{"employee_id": r.EmployeeID}); err != nil {
			return err
		}
		p, err := store.GetPayroll.Run(ctx, payrollID)
		if err != nil {
			return err
		}
		out, err = s.stepsOf(ctx, p, r.EmployeeID, true, read) // their own statements
		out.withoutEmployer()
		return err
	})
	return out, err
}

func (p *PaySteps) withoutEmployer() {
	onTop := func(c pay.ItemClass) bool { return c == pay.EmployerItem }
	p.Amounts.Cost = 0
	p.Amounts.Items = slices.DeleteFunc(slices.Clone(p.Amounts.Items), func(i pay.PayItem) bool { return onTop(i.Class) })
	p.Columns = slices.DeleteFunc(p.Columns, func(c PayColumn) bool { return onTop(c.Class) })
	p.Funds = slices.DeleteFunc(p.Funds, func(f StepFund) bool {
		return !slices.ContainsFunc(p.Columns, func(c PayColumn) bool { return c.Code == f.Element && c.Class == pay.ContributionItem })
	})
	for i := range p.Funds {
		p.Funds[i].EmployerRate, p.Funds[i].Employer = nil, 0
		p.Funds[i].Basis = slices.DeleteFunc(p.Funds[i].Basis, func(r StepRule) bool { return r.Of == pay.OfEmployer })
	}
}
