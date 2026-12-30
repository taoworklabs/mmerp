package hrm

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// ErrPayrollTurnsOnLeaving: a closed payroll still to be paid was taxed as if the employee were, or
// were not, employed on its pay date; params: payrolls, their numbers.
var ErrPayrollTurnsOnLeaving = &platform.Error{Status: http.StatusConflict, Code: "payroll_turns_on_leaving"}

// What may change between closing a payroll and its pay date, as far as its amounts turned on it.
const (
	changedStanding  = "changed_standing"  // employed on the pay date or not
	changedContract  = "changed_contract"  // the kind or the term of the contract
	changedStatement = "changed_statement" // what the employee stated
)

// saidFact is a statement in force on a day.
type saidFact struct {
	id      int64
	profile int64 // it is written on
	from    string
	pay.Statement
}

// personalIn tells the facts of the person, not of one job of theirs.
func personalIn(facts []pay.Fact) func(key string) bool {
	return func(key string) bool {
		return slices.ContainsFunc(facts, func(f pay.Fact) bool { return f.ID == key && f.Owner == pay.OfPerson })
	}
}

// writtenOn are the profiles statements were opened of.
func writtenOn(said map[int64]map[string]saidFact) []int64 {
	var out []int64
	for _, facts := range said {
		for _, f := range facts {
			out = append(out, f.profile)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// saidOn reads what profiles stated of some facts by a day, those of the person on any job they have
// beside.
func saidOn(ctx context.Context, days map[int64]payDay, day string, asked func(key string) bool, personal func(key string) bool) (map[int64]map[string]saidFact, error) {
	var of []int64
	for _, d := range days {
		of = append(of, d.Profile)
	}
	rows, err := factsOn(ctx, of, day, personal)
	if err != nil {
		return nil, err
	}
	out := map[int64]map[string]saidFact{}
	for id, theirs := range rows {
		for _, r := range theirs {
			if !asked(r.Key) {
				continue
			}
			v, err := openFact(ctx, r.Data)
			if err != nil {
				return nil, err
			}
			if out[id] == nil {
				out[id] = map[string]saidFact{}
			}
			out[id][r.Key] = saidFact{id: r.ID, profile: r.EmployeeID, from: *platform.DatePtr(r.FromDate), Statement: v.Statement}
		}
	}
	return out, nil
}

// keptRules are the rules a payroll was computed by.
func keptRules(snapshot []byte) (policySnapshot, error) {
	var kept policySnapshot
	if snapshot == nil {
		return kept, nil
	}
	return kept, json.Unmarshal(snapshot, &kept)
}

// turnsOn tells whether what goes by the pay date asked a fact to come to a line's amounts.
func (l payrollLine) turnsOn(rules pay.Resolved, fact string) bool {
	return slices.ContainsFunc(l.Why, func(d decision) bool {
		return d.Why.Asks(fact) && slices.ContainsFunc(rules.Elements, func(e pay.Element) bool { return e.ID == d.Element && e.Recognition == pay.ByPayDate })
	})
}

// changedSince is what a closed line was computed on that is otherwise now, sorted: the contract on
// the pay date, d, and what was stated by it, said. Nothing its amounts did not turn on.
func (l payrollLine) changedSince(rules pay.Resolved, d payDay, said map[string]saidFact, day string) []string {
	was := l.Input.StatedOnPayDate
	if was == nil {
		return nil
	}
	now := vn.Stated{Facts: map[string]decimal.Decimal{}, Choices: map[string]string{}}
	d.tell(&now)
	value := func(s *vn.Stated, fact string) string {
		if n, ok := s.Facts[fact]; ok {
			return n.String()
		}
		return s.Choices[fact]
	}
	differs := func(fact string) bool { return l.turnsOn(rules, fact) && value(was, fact) != value(&now, fact) }
	var out []string
	if slices.ContainsFunc([]string{"relationship", "contract_term", "contract_months", "part_time", "shortest_months", "longest_months", "mixed_relationships"}, differs) {
		out = append(out, changedContract)
	}
	if differs("contract_standing") {
		out = append(out, changedStanding)
	}
	if slices.ContainsFunc(rules.Facts, func(f pay.Fact) bool {
		if !stateable(f.ID) || !l.turnsOn(rules, f.ID) || l.provenPaid(f) {
			return false
		}
		s := said[f.ID]
		if s.id != 0 && !f.Holds(s.from, day) {
			s = saidFact{}
		}
		silent := cmp.Or(f.Unstated, f.Trial)
		return s.id != was.Statements[f.ID] && cmp.Or(s.Value, silent) != cmp.Or(value(was, f.ID), silent)
	}) {
		out = append(out, changedStatement)
	}
	return out
}

// provenPaid tells that a payroll here answered a fact about what was paid before, whatever is stated.
func (l payrollLine) provenPaid(f pay.Fact) bool {
	return f.Earlier != nil && l.Earlier[earlierFact{f, pay.ByPayDate}.key()] == "1"
}

// saidNow is what the rules are told of the pay date: the contract, d, and what was stated by it.
func (l payrollLine) saidNow(policy *pay.Policy, d payDay, said map[string]saidFact, day string) (*vn.Stated, error) {
	now := vn.Stated{Facts: map[string]decimal.Decimal{}, Choices: map[string]string{}}
	for key, s := range said {
		f, asked := policy.Fact(key)
		var err error
		switch {
		case !asked || !f.Holds(s.from, day):
		case !f.Standing(s.Statement):
			now.Lapsed = append(now.Lapsed, key)
		case f.Kind == pay.ChoiceFact:
			now.Choices[key] = s.Value
		default:
			if now.Facts[key], err = decimal.NewFromString(s.Value); err != nil {
				return nil, err
			}
		}
	}
	// What was paid here outweighs what was stated; that nothing was is only for who stated nothing.
	for _, f := range policy.Resolved().Facts {
		if f.Earlier == nil {
			continue
		}
		_, told := now.Facts[f.ID]
		switch told = told || slices.Contains(now.Lapsed, f.ID); {
		case l.provenPaid(f):
			now.Facts[f.ID] = decimal.NewFromInt(1)
		case !told && l.Earlier[earlierFact{f, pay.ByPayDate}.key()] == "0":
			now.Facts[f.ID] = decimal.Zero
		}
	}
	d.tell(&now)
	return &now, nil
}

// stillToCome leaves out a last day that has not passed: not everyone may know of it.
func stillToCome(today string) func(int64, *string) *string {
	return func(_ int64, leave *string) *string {
		if leave != nil && *leave >= today {
			return nil
		}
		return leave
	}
}

// closedChange is a line of a closed payroll that changedSince.
type closedChange struct {
	what []string
	day  payDay
	said map[string]saidFact
	// A last day still to come makes it otherwise than day says, which is not to be told.
	hidden bool
}

// closedChanges finds them among the lines of a closed payroll. A last day still to come is told by
// none: a line is in it only when it differs both with that day and without. read is whose
// statements it opened.
func closedChanges(ctx context.Context, entity int64, rules pay.Resolved, period pay.Period, today string, lines map[int64]payrollLine) (out map[int64]closedChange, read []int64, err error) {
	var ids []int64
	for id, l := range lines {
		if l.Input.StatedOnPayDate != nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, nil, nil
	}
	slices.Sort(ids)
	days, err := payDaysOf(ctx, entity, ids, period, stillToCome(today))
	if err != nil {
		return nil, nil, err
	}
	said, err := saidOn(ctx, days, period.PayDate, func(key string) bool {
		return stateable(key) && slices.ContainsFunc(rules.Facts, func(f pay.Fact) bool { return f.ID == key })
	}, personalIn(rules.Facts))
	if err != nil {
		return nil, nil, err
	}
	read = writtenOn(said)
	out = map[int64]closedChange{}
	for _, id := range ids {
		d := days[id]
		if what := lines[id].changedSince(rules, d, said[d.Profile], period.PayDate); len(what) > 0 {
			out[id] = closedChange{what: what, day: d, said: said[d.Profile]}
		}
	}
	if len(out) == 0 {
		return nil, read, nil
	}
	known, err := payDaysOf(ctx, entity, ids, period, nil)
	if err != nil {
		return nil, nil, err
	}
	for id, c := range out {
		d := known[id]
		both := lines[id].changedSince(rules, d, said[d.Profile], period.PayDate)
		c.what = slices.DeleteFunc(c.what, func(w string) bool { return !slices.Contains(both, w) })
		c.hidden = d.Standing != c.day.Standing
		if out[id] = c; len(c.what) == 0 {
			delete(out, id)
		}
	}
	return out, read, nil
}

// PaidOnOtherFacts is someone on a closed payroll whose tax turned on something that has changed
// since it closed. The payroll stays as it is.
type PaidOnOtherFacts struct {
	EmployeeID   int64    `json:"employee_id"`
	EmployeeCode string   `json:"employee_code"`
	EmployeeName string   `json:"employee_name"`
	Changed      []string `json:"changed" nullable:"false" enum:"changed_standing,changed_contract,changed_statement" doc:"changed_standing: employed on the pay date or not; changed_contract: the kind or term of the contract; changed_statement: what they stated"`
	Withheld     int64    `json:"withheld" doc:"Income tax the payroll withheld"`
	Now          *int64   `json:"now" doc:"What its own rules would withhold on what is known now; null when they are no longer in force, leave it open, or not all that is known may be told"`
}

// paidOnOtherFacts finds them on a closed payroll, for who sees its pay. What someone stated is told
// only to who may read statements.
func (s *Service) paidOnOtherFacts(ctx context.Context, p store.GetPayrollRow, rows []store.PayrollLinesRow, read []payrollLine, sensitive bool) ([]PaidOnOtherFacts, error) {
	kept, err := keptRules(p.Policy)
	if err != nil {
		return nil, err
	}
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return nil, err
	}
	period := periodOf(p.Kind, p.PeriodStart, p.PeriodEnd, p.PayDate)
	lines := map[int64]payrollLine{}
	for i, r := range rows {
		lines[r.EmployeeID] = read[i]
	}
	changes, opened, err := closedChanges(ctx, p.LegalEntityID, kept.Resolved, period, *platform.DatePtr(today), lines)
	if err != nil {
		return nil, err
	}
	if err := s.auditFacts(ctx, opened); err != nil {
		return nil, err
	}
	out := []PaidOnOtherFacts{}
	if len(changes) == 0 {
		return out, nil
	}
	order := make([]int64, len(rows))
	for i, r := range rows {
		order[i] = r.EmployeeID
	}
	taxes, err := s.taxedNow(ctx, p.LegalEntityID, kept, period, order, lines, changes)
	if err != nil {
		return nil, err
	}
	for i, r := range rows {
		c, ok := changes[r.EmployeeID]
		if !ok {
			continue
		}
		now := taxes[r.EmployeeID]
		if !sensitive && slices.Contains(c.what, changedStatement) {
			// Nor does the tax tell of it.
			if c.what = slices.DeleteFunc(c.what, func(w string) bool { return w == changedStatement }); len(c.what) == 0 {
				continue
			}
			now = nil
		}
		out = append(out, PaidOnOtherFacts{EmployeeID: r.EmployeeID, EmployeeCode: r.Code, EmployeeName: r.FullName, Changed: c.what,
			Withheld: read[i].Result.Of(vn.IncomeTax, pay.TaxItem), Now: now})
	}
	return out, nil
}

// taxedNow computes a closed payroll, its lines in order, again on what has changed, by its own rules
// while they are still those in force: the tax of whom it changed for, without those it would only be
// a trial for. A change that comes to the same rules is none, and is taken out of changes.
func (s *Service) taxedNow(ctx context.Context, entity int64, kept policySnapshot, period pay.Period, order []int64, lines map[int64]payrollLine, changes map[int64]closedChange) (map[int64]*int64, error) {
	rules, err := s.readPolicy(ctx)
	if err != nil {
		return nil, err
	}
	region, err := s.d.Setting.GetFor(ctx, entity, SettingWageRegion)
	if err != nil {
		return nil, err
	}
	policy, err := rules.resolve(period, region)
	if err != nil {
		if _, err := problemOf(err); err != nil {
			return nil, err
		}
		return nil, nil
	}
	if digest, err := pay.Digest(policy.Resolved()); err != nil || digest != kept.ResolvedDigest || kept.EngineVersion != pay.EngineVersion {
		return nil, err
	}
	in := make([]vn.PayInput, len(order))
	for i, id := range order {
		l := lines[id]
		in[i] = l.Input
		c, ok := changes[id]
		if !ok {
			continue
		}
		if in[i].StatedOnPayDate, err = l.saidNow(policy, c.day, c.said, period.PayDate); err != nil {
			return nil, err
		}
	}
	res, why, err := vn.CalcWhy(policy, platform.Rounding(kept.Rounding), in)
	if err != nil {
		if _, err := problemOf(err); err != nil {
			return nil, err
		}
		return nil, nil
	}
	out := map[int64]*int64{}
	for i, id := range order {
		if c, ok := changes[id]; !ok || c.hidden {
			continue
		}
		now := decisions(why[i])
		if verdict(now) == verdict(lines[id].Why) {
			delete(changes, id)
		} else if !slices.ContainsFunc(now, func(d decision) bool { return len(d.Why.Open(d.Element)) > 0 }) {
			out[id] = new(res[i].Of(vn.IncomeTax, pay.TaxItem))
		}
	}
	return out, nil
}

// verdict is what decided a line's contributions and tax, whatever it was read from.
func verdict(all []decision) string {
	var b strings.Builder
	for _, d := range all {
		fmt.Fprintln(&b, d.Element, d.Coverage, d.By, d.Why.Rule, d.Why.Unsettled)
		for _, a := range d.Why.Asked {
			if a.Why != nil {
				fmt.Fprintln(&b, a.What, a.Value, a.Why.Unsettled)
			}
		}
	}
	return b.String()
}

// leavingPayroll is a closed payroll whose tax turns on whether someone is employed on its pay date.
type leavingPayroll struct {
	ID              int64
	Number, PayDate string
	Paid            bool // its pay date has passed
}

// turnsOnLeaving finds the closed payrolls paying an employee that a last day, now in place of was,
// makes out to have been computed on something else: by their own rules, or by those in force for one
// closed before rules asked it. The change itself has to be what moves them.
func (s *Service) turnsOnLeaving(ctx context.Context, entity, employee int64, was, now *string) ([]leavingPayroll, error) {
	from := ""
	for _, d := range []*string{was, now} {
		if d != nil && (from == "" || *d < from) {
			from = *d
		}
	}
	if from == "" || deref(was) == deref(now) {
		return nil, nil
	}
	rows, err := store.ClosedPayrollsPaying.Run(ctx, store.ClosedPayrollsPayingParams{LegalEntityID: entity, EmployeeID: employee, FromDate: platform.NullDate(&from)})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return nil, err
	}
	region, err := s.d.Setting.GetFor(ctx, entity, SettingWageRegion)
	if err != nil {
		return nil, err
	}
	rules, err := s.readPolicy(ctx)
	if err != nil {
		return nil, err
	}
	var out []leavingPayroll
	for _, r := range rows {
		period := periodOf(r.Kind, r.PeriodStart, r.PeriodEnd, r.PayDate)
		standing := func(leave *string) (map[int64]payDay, error) {
			return payDaysOf(ctx, entity, []int64{r.PaidID}, period, func(id int64, d *string) *string {
				if id == employee {
					return leave
				}
				return d
			})
		}
		before, err := standing(was)
		if err != nil {
			return nil, err
		}
		after, err := standing(now)
		if err != nil {
			return nil, err
		}
		if before[r.PaidID].Standing == after[r.PaidID].Standing {
			continue
		}
		if slices.ContainsFunc(out, func(p leavingPayroll) bool { return p.ID == r.ID }) {
			continue // paid on two profiles
		}
		kept, err := keptRules(r.Policy)
		if err != nil {
			return nil, err
		}
		l, err := openLine(ctx, r.Data)
		if err != nil {
			return nil, err
		}
		said, err := saidOn(ctx, after, period.PayDate, stateable, personalIn(kept.Resolved.Facts))
		if err != nil {
			return nil, err
		}
		if err := s.auditFacts(ctx, writtenOn(said)); err != nil {
			return nil, err
		}
		d := after[r.PaidID]
		if on := l.Input.StatedOnPayDate; on != nil && l.turnsOn(kept.Resolved, "contract_standing") {
			if on.Choices["contract_standing"] == d.Standing {
				continue
			}
			// Whose pay is taxed alike either way has nothing to compute again.
			change := map[int64]closedChange{r.PaidID: {day: d, said: said[d.Profile]}}
			if _, err := s.taxedNow(ctx, entity, kept, period, []int64{r.PaidID}, map[int64]payrollLine{r.PaidID: l}, change); err != nil {
				return nil, err
			}
			if len(change) == 0 {
				continue
			}
		} else if alike, err := taxedAlike(rules, region, kept, period, l, before[r.PaidID], d, said[d.Profile]); err != nil {
			return nil, err
		} else if alike {
			continue
		}
		out = append(out, leavingPayroll{ID: r.ID, Number: r.Number, PayDate: period.PayDate, Paid: period.PayDate < *platform.DatePtr(today)})
	}
	return out, nil
}

// taxedAlike tells whether the rules in force, those of a line not asking, tax it the same under one
// contract standing and another.
func taxedAlike(rules policyRules, region string, kept policySnapshot, period pay.Period, l payrollLine, before, after payDay, said map[string]saidFact) (bool, error) {
	policy, err := rules.resolve(period, region)
	if err != nil {
		// Rules that cannot price the period are no reason to compute it again.
		_, err := problemOf(err)
		return true, err
	}
	if !policy.AsksBy("contract_standing", pay.ByPayDate) {
		return true, nil
	}
	in := []vn.PayInput{l.Input, l.Input}
	for i, d := range []payDay{before, after} {
		if in[i].StatedOnPayDate, err = l.saidNow(policy, d, said, period.PayDate); err != nil {
			return false, err
		}
	}
	var was string
	for i := range in {
		_, why, err := vn.CalcWhy(policy, platform.Rounding(kept.Rounding), in[i:i+1])
		if err != nil {
			// What they ask and nobody knows is for a new computation to say.
			_, err := problemOf(err)
			return false, err
		}
		if now := verdict(decisions(why[0])); i == 0 {
			was = now
		} else if now != was {
			return false, nil
		}
	}
	return true, nil
}

// checkUnpaidPayrolls refuses a last day that a closed payroll still to be paid was not computed on:
// closed, it would pay the wrong tax knowingly. One already paid is no longer in the way.
func (s *Service) checkUnpaidPayrolls(ctx context.Context, entity, employee int64, was, now *string) error {
	all, err := s.turnsOnLeaving(ctx, entity, employee, was, now)
	if err != nil {
		return err
	}
	var numbers []string
	for _, p := range all {
		if !p.Paid {
			numbers = append(numbers, fmt.Sprintf("%s (%s)", p.Number, dayOf(p.PayDate).Format("02/01/2006")))
		}
	}
	if numbers == nil {
		return nil
	}
	return &platform.Error{Status: ErrPayrollTurnsOnLeaving.Status, Code: ErrPayrollTurnsOnLeaving.Code, Params: map[string]any{"payrolls": strings.Join(numbers, ", ")}}
}

// periodOf is the period of a report's month.
func (m reportMonth) periodOf() pay.Period {
	return pay.Period{Start: m.Start.Format(time.DateOnly), End: m.Start.AddDate(0, 1, -1).Format(time.DateOnly), PayDate: m.Paid.Format(time.DateOnly), Apart: m.Separate}
}
