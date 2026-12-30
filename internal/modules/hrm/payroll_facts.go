package hrm

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// contractFacts are those read from a contract; a policy that asks none leaves a payroll as it was
// before there were any.
var contractFacts = []string{"relationship", "contract_term", "contract_months", "part_time", "days_outside", "days_off_longest", "shortest_months"}

func asksContract(p *pay.Policy) bool {
	return slices.ContainsFunc(contractFacts, func(f string) bool { return p.AsksBy(f, pay.ByPeriod) })
}

// statementsOn are the employees' statements in force on a day of what the policy asks for what goes
// by it, by employee. One that has run out says nothing any more.
func statementsOn(ctx context.Context, p *pay.Policy, by pay.Recognition, ids []int64, day string) (map[int64][]store.PayrollFactsRow, error) {
	out, err := factsOn(ctx, ids, day, personalIn(p.Resolved().Facts))
	for id, rows := range out {
		out[id] = slices.DeleteFunc(rows, func(r store.PayrollFactsRow) bool {
			f, _ := p.Fact(r.Key)
			return !p.AsksBy(r.Key, by) || !f.Holds(*platform.DatePtr(r.FromDate), day)
		})
	}
	return out, err
}

// state gives an input what the policy asks of the contract and of what the employee stated, and
// has it go by that contract's terms. It returns the last day of the month under a contract like
// that one, empty without any.
func state(ctx context.Context, p *pay.Policy, x *vn.PayInput, contracts []payContract, statements []store.PayrollFactsRow) (last string, err error) {
	said, err := opened(ctx, p, statements)
	if err != nil {
		return "", err
	}
	if asksContract(p) {
		last = goBy(x, contracts, &said)
	}
	if len(said.Facts)+len(said.Choices)+len(said.Lapsed) > 0 {
		x.Stated = &said
	}
	return last, nil
}

// statedBy are the profiles whose statements are opened.
func statedBy(rows []store.PayrollFactsRow, jobs *severalJobs) []int64 {
	var out []int64
	if jobs != nil {
		rows = slices.Concat(rows, jobs.facts)
	}
	for _, r := range rows {
		out = append(out, r.EmployeeID)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// opened reads what employees stated as the policy asks it.
func opened(ctx context.Context, p *pay.Policy, statements []store.PayrollFactsRow) (vn.Stated, error) {
	said := vn.Stated{Facts: map[string]decimal.Decimal{}, Choices: map[string]string{}}
	for _, r := range statements {
		v, err := openFact(ctx, r.Data)
		if err != nil {
			return said, err
		}
		f, ok := p.Fact(r.Key)
		switch {
		case !ok:
		case !f.Standing(v.Statement):
			said.Lapsed = append(said.Lapsed, r.Key)
		case f.Kind == pay.ChoiceFact:
			said.Choices[r.Key] = v.Value
		default:
			if said.Facts[r.Key], err = decimal.NewFromString(v.Value); err != nil {
				return said, err
			}
		}
	}
	return said, nil
}

// goBy picks the contract a period goes by, the longest labour contract worked under in it, or the
// last contract of another kind without one, and says what it is. The insured pay is what the last
// labour contract says, not one signed after it: who ends a labour contract on the 25th to work for
// services is insured for the month. It returns the last day under a contract of that kind.
func goBy(x *vn.PayInput, contracts []payContract, said *vn.Stated) (end string) {
	set := func(id string, n decimal.Decimal) { said.Facts[id] = n }
	var by, last *payContract // last is whose pay is insured
	under, at, told := make([]*payContract, len(x.Segments)), -1, true
	for i, s := range slices.Backward(x.Segments) {
		c := originalAt(contracts, s.To)
		if under[i] = c; c == nil {
			continue
		}
		told = told && c.Category != nil
		switch {
		case last == nil || !labour(last) && labour(c):
			by, last, at = c, c, i
		case labour(c) && termOf(c) > termOf(by):
			by = c
		}
	}
	if by == nil {
		// No contract, no pay to insure: absent all month, which needs nothing stated.
		said.Choices["relationship"], said.Choices["contract_term"] = "employment", "indefinite"
		set("part_time", decimal.Zero)
		set("days_outside", x.UnpaidDays)
		set("days_off_longest", x.UnpaidDays)
		set("shortest_months", decimal.NewFromInt(endless))
		return ""
	}
	x.InsuredTerms = x.Segments[at].Terms
	kind, longest, shortest := decimal.Zero, decimal.Zero, termOf(by)
	for i, c := range under {
		if c == nil || labour(c) != labour(by) || !labour(c) && *c.Category != *by.Category {
			continue
		}
		kind, end = kind.Add(x.Segments[i].PaidDays), x.Segments[i].To
		if termOf(c) >= termOf(by) {
			longest = longest.Add(x.Segments[i].PaidDays)
		}
		shortest = min(shortest, termOf(c))
	}
	standard := decimal.NewFromInt(int64(x.StandardDays))
	set("days_outside", standard.Sub(kind))
	set("days_off_longest", standard.Sub(longest))
	set("shortest_months", decimal.NewFromInt(int64(shortest)))
	// One contract of a kind nobody stated leaves open which of them count.
	if told {
		said.Choices["relationship"] = *by.Category
	}
	if said.Choices["contract_term"] = "indefinite"; by.End != nil {
		said.Choices["contract_term"] = "fixed"
		set("contract_months", decimal.NewFromInt(int64(termOf(by))))
	}
	if part := partTimeAt(contracts, last, x.Segments[at].To); part != nil {
		set("part_time", decimal.NewFromInt(int64(boolIndex(*part))))
	}
	return end
}

// endless is the term, in months, of a contract without an end.
const endless = 1200

// termOf is a contract's term in full months.
func termOf(c *payContract) int {
	if c.End == nil {
		return endless
	}
	return monthsWorked(c.Start, *c.End)
}

// partTimeAt is what a contract says of the hours on a day: as its last appendix to say so left
// them, else its own.
func partTimeAt(contracts []payContract, original *payContract, day string) *bool {
	out := original.PartTime
	for _, c := range contracts { // by start
		if !c.Original && c.Parent == original.ID && c.Start <= day && c.PartTime != nil {
			out = c.PartTime
		}
	}
	return out
}

// labour tells a labour contract; one whose kind nobody stated counts as one, on trial.
func labour(c *payContract) bool { return c.Category == nil || *c.Category == "employment" }

// sensitiveRead is sensitive data of a record that was read, by the action it is audited as.
type sensitiveRead struct {
	action string
	of     audit.Ref
}

func readOf(action string, employee int64) sensitiveRead {
	return sensitiveRead{action, audit.Ref{Type: employeeType, ID: employee}}
}

// restated is the inputs of a payroll as a policy asks them in a month: contracts and people as they
// were in the payroll's own and on its pay date, statements and the legal entity's answers as they
// stand in that month and on its pay date.
// What it opens goes in read, for the caller to audit. In its own month it stands after the payments it did; in a
// later one, after the payroll itself where a window reaches that far. The entries say what the other
// payrolls leave to each line, empty ones when the policy goes payment by payment. A last day still
// to come is left out: not everyone who reads this may know of it.
func (s *Service) restated(ctx context.Context, p *pay.Policy, entity, payroll int64, period, at pay.Period, rows []store.PayrollLinesRow, in []vn.PayInput, read map[sensitiveRead]bool) ([]vn.PayInput, []entry, error) {
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return nil, nil, err
	}
	ids := make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.EmployeeID
	}
	contracts, err := contractsOf(ctx, entity, ids, dayOf(period.Start), period.End)
	if err != nil {
		return nil, nil, err
	}
	statements, err := statementsOn(ctx, p, pay.ByPeriod, ids, at.Start)
	if err != nil {
		return nil, nil, err
	}
	var jobs map[int64]*severalJobs
	if p.AsksBy(insuredElsewhere, pay.ByPeriod) && !period.Apart {
		if jobs, err = readJobs(ctx, entity, ids, period.Start, period.End, at.Start); err != nil {
			return nil, nil, err
		}
	}
	insured, opened, err := insuredByOthers(ctx, jobs, entity, period.End)
	if err != nil {
		return nil, nil, err
	}
	for _, id := range opened {
		read[sensitiveRead{"hrm.payroll_lines_viewed", audit.Ref{Type: payrollType, ID: id}}] = true
	}
	paid, onPayDate, err := readPayDays(ctx, p, entity, ids, period, at.PayDate, stillToCome(*platform.DatePtr(today)))
	if err != nil {
		return nil, nil, err
	}
	except := payroll
	if at != period {
		except = 0
	}
	others, err := readLedger(ctx, p, entity, except, at, ids)
	if err != nil {
		return nil, nil, err
	}
	if others != nil {
		others.past = true
		for _, id := range others.stated {
			read[readOf("hrm.employee_facts_viewed", id)] = true
		}
	}
	out, last, entries := slices.Clone(in), make([]string, len(in)), make([]entry, len(in))
	// Rules that go payment by payment kept none for who was deducted on an earlier profile.
	var untold []int64
	for i, x := range in {
		if others != nil && x.DeductedAtPrevious {
			untold = append(untold, ids[i])
		}
	}
	dependents, err := dependentsIn(ctx, untold, at.PayDate[:7])
	if err != nil {
		return nil, nil, err
	}
	for id := range dependents {
		read[readOf("hrm.dependents_viewed", id)] = true
	}
	for i := range out {
		for _, id := range statedBy(statements[ids[i]], jobs[ids[i]]) {
			read[readOf("hrm.employee_facts_viewed", id)] = true
		}
		out[i].Stated = nil
		if last[i], err = state(ctx, p, &out[i], contracts[ids[i]], statements[ids[i]]); err != nil {
			return nil, nil, err
		}
		if err := jobs[ids[i]].tell(ctx, &out[i], entity, at.Start, insured[ids[i]]); err != nil {
			return nil, nil, err
		}
		var on *payDay
		if d, ok := paid[ids[i]]; ok {
			on = &d
			for _, id := range statedBy(onPayDate[d.Profile], nil) {
				read[readOf("hrm.employee_facts_viewed", id)] = true
			}
		}
		if err := stateOnPayDate(ctx, p, &out[i], on, onPayDate[deref(on).Profile]); err != nil {
			return nil, nil, err
		}
		before := out[i].Before
		out[i].Before, out[i].Registered = nil, nil
		if others == nil {
			continue
		}
		e, err := others.entry(ctx, ids[i])
		if err != nil {
			return nil, nil, err
		}
		entries[i] = e
		e.tell(p, &out[i], deref(before).Chosen)
		if out[i].Registered != nil && out[i].DeductedAtPrevious {
			out[i].Dependents = dependents[ids[i]]
		}
	}
	if others != nil {
		for _, x := range others.payments {
			if len(x.lines) > 0 {
				read[sensitiveRead{"hrm.payroll_lines_viewed", audit.Ref{Type: payrollType, ID: x.ID}}] = true
			}
		}
		for _, x := range others.opened {
			read[sensitiveRead{"hrm.payroll_lines_viewed", audit.Ref{Type: openingType, ID: x.of.ID}}] = true
		}
	}
	if err := restateLeave(ctx, p, entity, ids, out); err != nil {
		return nil, nil, err
	}
	if !asksEmployer(p) {
		return out, entries, nil
	}
	c, err := counted(ctx, p, out, ids, last, period.End)
	if err != nil {
		return nil, nil, err
	}
	// As many people in each month from the payroll's own to the one computed.
	e, err := employerIn(ctx, p, entity, at, nil, func(month string) (headcount, bool) { return c, month >= period.Start })
	if err != nil {
		return nil, nil, err
	}
	e = e.with(c)
	for i := range out {
		e.tell(p, &out[i])
	}
	return out, entries, nil
}

// restateLeave says of unused leave what a policy asks of it and older rules did not.
func restateLeave(ctx context.Context, p *pay.Policy, entity int64, ids []int64, in []vn.PayInput) error {
	if !p.AsksAmount(leaveBeyondTag) || !slices.ContainsFunc(in, func(x vn.PayInput) bool { return x.UnusedLeave != nil }) {
		return nil
	}
	rows, err := store.PayrollProfiles.Run(ctx, ids)
	if err != nil {
		return err
	}
	for i, x := range in {
		j := slices.IndexFunc(rows, func(r store.PayrollProfilesRow) bool { return r.ID == ids[i] && r.TerminationDate.Valid })
		if x.UnusedLeave == nil || j < 0 {
			continue
		}
		leave := *x.UnusedLeave
		if leave.Beyond, err = leaveBeyond(ctx, entity, ids[i], *platform.DatePtr(rows[j].HireDate), *platform.DatePtr(rows[j].TerminationDate), leave.Days); err != nil {
			return err
		}
		in[i].UnusedLeave = &leave
	}
	return nil
}

// contractsOf are the posted contracts and appendices that may be in force from a day to another,
// by employee, their terms still sealed.
func contractsOf(ctx context.Context, entity int64, ids []int64, from time.Time, to string) (map[int64][]payContract, error) {
	rows, err := store.PayrollContracts.Run(ctx, store.PayrollContractsParams{LegalEntityID: entity, Ids: ids, PeriodEnd: platform.NullDate(&to), PrevStart: pgDate(from)})
	out := map[int64][]payContract{}
	for _, r := range rows {
		out[r.EmployeeID] = append(out[r.EmployeeID], payContract{ID: r.ID, Original: !r.ParentID.Valid, Parent: r.ParentID.Int64, Start: *platform.DatePtr(r.StartDate),
			End: platform.DatePtr(r.EndDate), Category: platform.TextPtr(r.Category), PartTime: boolPtr(r.PartTime), sealed: r.Terms})
	}
	return out, err
}

// decision is why an element came to what it is for one employee.
type decision struct {
	Element  string       `json:"element"`
	Coverage pay.Coverage `json:"coverage"`
	By       string       `json:"by,omitempty"`
	Why      pay.Trace    `json:"why"`
}

func decisions(all []pay.Result) []decision {
	out := make([]decision, len(all))
	for i, r := range all {
		out[i] = decision{Element: r.Element, Coverage: r.Coverage, By: r.By, Why: r.Why}
	}
	return out
}

// of is what was decided on an element; nil on a line from before it was kept.
func (l payrollLine) of(element string) *decision {
	i := slices.IndexFunc(l.Why, func(d decision) bool { return d.Element == element })
	if i < 0 {
		return nil
	}
	return &l.Why[i]
}

// open lists what has to be settled before the line's amounts count.
func (l payrollLine) open() []string {
	var out []string
	for _, d := range l.Why {
		out = append(out, d.Why.Open(d.Element)...)
	}
	out = append(out, l.unplaced()...)
	slices.Sort(out)
	return slices.Compact(out)
}

// reasons names, from the rules a payroll kept, why an element came to what it is.
type reasons struct {
	resolved pay.Resolved
	locale   string
}

func (s *Service) reasonsOf(ctx context.Context, snapshot []byte) (reasons, error) {
	var kept policySnapshot
	if snapshot != nil {
		if err := json.Unmarshal(snapshot, &kept); err != nil {
			return reasons{}, err
		}
	}
	loc, err := s.locale(ctx)
	return reasons{resolved: kept.Resolved, locale: loc}, err
}

func (r reasons) rule(element, id string) (pay.Element, *pay.Rule) {
	for _, e := range r.resolved.Elements {
		if e.ID != element {
			continue
		}
		if i := slices.IndexFunc(e.Who, func(w pay.Rule) bool { return w.ID == id }); i >= 0 {
			return e, &e.Who[i]
		}
		return e, nil
	}
	return pay.Element{}, nil
}

func (r reasons) why(d decision) string { return nameIn(r.whyIn(d), r.locale) }

// whyIn is a decision's reason by language: the rule's own, else the name of the class it asked.
func (r reasons) whyIn(d decision) map[string]string {
	_, rule := r.rule(d.Element, d.Why.Rule)
	if rule == nil {
		return nil
	}
	if rule.Names != nil {
		return rule.Names
	}
	for _, w := range rule.When {
		for _, c := range r.resolved.Classifications {
			if c.ID != w.Class {
				continue
			}
			i := slices.IndexFunc(d.Why.Asked, func(a pay.Asked) bool { return a.What == c.ID })
			j := -1
			if i >= 0 {
				j = slices.IndexFunc(c.Values, func(v pay.Choice) bool { return v.ID == d.Why.Asked[i].Value })
			}
			if j >= 0 {
				return c.Values[j].Names
			}
		}
	}
	return nil
}

// personal tells that a decision rests on what the employee stated.
func (r reasons) personal(d decision) bool {
	_, rule := r.rule(d.Element, d.Why.Rule)
	return rule != nil && r.restsOnStated(rule.When)
}

// restsOnStated tells that conditions ask what an employee states, or for a class that such a
// statement gives.
func (r reasons) restsOnStated(when []pay.Condition) bool {
	return slices.ContainsFunc(when, func(w pay.Condition) bool {
		return stateable(w.Fact) || slices.ContainsFunc(r.resolved.Classifications, func(c pay.Classification) bool {
			return c.ID == w.Class && slices.ContainsFunc(c.Rules, func(rule pay.ClassRule) bool {
				return slices.Contains(w.In, rule.Is) && slices.ContainsFunc(rule.When, func(w pay.Condition) bool { return stateable(w.Fact) })
			})
		})
	})
}

// withheld stands for what became of a contribution where telling it would tell what the employee
// stated: "paid elsewhere" does so as well as the reason.
const withheld = "withheld"

// ofEntity tells that what is open is about the legal entity, so the same for everyone.
func (r reasons) ofEntity(key string) bool {
	object, _, law := strings.Cut(key, "/")
	if !law {
		return r.resolved.Owner(key) == pay.OfLegalEntity
	}
	return slices.ContainsFunc(r.resolved.Classifications, func(c pay.Classification) bool {
		return c.ID == object && c.Owner == pay.OfLegalEntity
	})
}

// opens tells that a decision is a trial, for a reason the reader may know. What is open about the
// legal entity is said once, not of each employee.
func (r reasons) opens(d decision, sensitive bool) bool {
	return slices.ContainsFunc(d.Why.Open(d.Element), func(key string) bool {
		if r.ofEntity(key) {
			return false
		}
		_, personal := r.openItem(key)
		return sensitive || !personal
	})
}

// opensForAll tells that a decision is a trial for what is open about the legal entity, other than a
// question it has yet to answer.
func (r reasons) opensForAll(d decision) bool {
	return slices.ContainsFunc(d.Why.Open(d.Element), func(key string) bool { return r.ofEntity(key) && !r.resolved.Question(key) })
}

// coverage is what a line says of the elements that are not simply paid. Who may not see what
// employees state is told no more of one that rests on it than that nothing is paid.
func (r reasons) coverage(l payrollLine, sensitive bool) []LineCoverage {
	out := []LineCoverage{}
	for _, d := range l.Why {
		open := r.opens(d, sensitive) || sensitive && l.assumes(d)
		if d.Coverage == pay.Covered && !open {
			continue
		}
		e, rule := r.rule(d.Element, d.Why.Rule)
		c := LineCoverage{Element: d.Element, Name: nameIn(e.Names, r.locale), Coverage: string(d.Coverage), Open: open}
		if !r.personal(d) || sensitive {
			c.Reason = platform.Optional(r.why(d))
			if rule != nil && rule.By != nil {
				c.By = new(nameIn(rule.By.Names, r.locale))
			}
		} else if d.Coverage != pay.Covered {
			c.Coverage, c.Open = withheld, false
		}
		out = append(out, c)
	}
	return out
}

// payslipCoverage is a contribution a payslip has to explain, in every language: it prints in the
// one of its first print.
type payslipCoverage struct {
	Element  string            `json:"element"`
	Coverage string            `json:"coverage"`
	Reason   map[string]string `json:"reason,omitempty"`
}

// forPayslip leaves out what rests on the employee's own statements: whoever prints a payslip may
// not see them.
func (r reasons) forPayslip(l payrollLine) []payslipCoverage {
	var out []payslipCoverage
	for _, d := range l.Why {
		if e, _ := r.rule(d.Element, d.Why.Rule); d.Coverage == pay.Covered || e.Class != pay.Contribution {
			continue
		}
		c := payslipCoverage{Element: d.Element, Coverage: withheld}
		if !r.personal(d) {
			c.Coverage, c.Reason = string(d.Coverage), r.whyIn(d)
		}
		out = append(out, c)
	}
	return out
}

// openItems gathers what keeps a payroll from being sent, over its lines: facts nobody stated, which
// someone can, and rules the law leaves open, which no one here can. People are named to who may see
// their pay; what is about the legal entity names none. What rests on their own statements names
// nobody to who may not see those, nor the case, nor a count of one or two.
func (r reasons) openItems(lines []store.PayrollLinesRow, read []payrollLine, salary, sensitive bool) []OpenItem {
	type found struct {
		item     OpenItem
		personal bool
		people   []OpenPerson
	}
	all := map[string]*found{}
	for i, l := range read {
		seen := map[string]bool{}
		for _, key := range l.open() {
			if r.resolved.Question(key) {
				continue // told on its own
			}
			item, personal := r.openItem(key)
			item.LegalEntity = r.ofEntity(key)
			personal = personal && !item.LegalEntity
			if personal && !sensitive {
				// Two cases of one element become one item.
				item = OpenItem{Kind: item.Kind, Key: item.Key, Name: item.Name}
				if element, _, law := strings.Cut(key, "/"); law {
					item.Key = element + "/"
				}
			}
			if seen[item.Key] {
				continue
			}
			seen[item.Key] = true
			f := all[item.Key]
			if f == nil {
				f = &found{item: item, personal: personal}
				all[item.Key] = f
			}
			f.people = append(f.people, OpenPerson{ID: lines[i].EmployeeID, Code: lines[i].Code, FullName: lines[i].FullName})
		}
	}
	out := []OpenItem{}
	for _, f := range all {
		if f.item.LegalEntity {
			out = append(out, f.item)
			continue
		}
		hidden := f.personal && !sensitive
		if n := len(f.people); !hidden || n >= fewest {
			f.item.Employees = &n
		}
		if salary && !hidden {
			f.item.People = f.people
		}
		out = append(out, f.item)
	}
	slices.SortFunc(out, func(a, b OpenItem) int { return strings.Compare(a.Kind+a.Key, b.Kind+b.Key) })
	return out
}

// openItem describes what is open, and tells whether it rests on what an employee states.
func (r reasons) openItem(key string) (OpenItem, bool) {
	element, id, law := strings.Cut(key, "/")
	if !law {
		item := OpenItem{Kind: "fact", Key: key}
		for _, f := range r.resolved.Facts {
			if f.ID == key && f.Names != nil {
				item.Name = new(nameIn(f.Names, r.locale))
			}
		}
		return item, stateable(key)
	}
	if i := slices.IndexFunc(r.resolved.Classifications, func(c pay.Classification) bool { return c.ID == element }); i >= 0 {
		c := r.resolved.Classifications[i]
		item := OpenItem{Kind: "law", Key: key, Name: new(nameIn(c.Names, r.locale))}
		j := slices.IndexFunc(c.Rules, func(w pay.ClassRule) bool { return w.ID == id })
		if j < 0 {
			return item, false
		}
		item.Note = platform.Optional(nameIn(c.Rules[j].Unsettled, r.locale))
		return item, r.restsOnStated(c.Rules[j].When)
	}
	e, rule := r.rule(element, id)
	d := decision{Element: element, Why: pay.Trace{Rule: id}}
	item := OpenItem{Kind: "law", Key: key, Name: new(nameIn(e.Names, r.locale)), Case: platform.Optional(r.why(d))}
	if rule != nil {
		item.Note = platform.Optional(nameIn(rule.Unsettled, r.locale))
	}
	return item, r.personal(d)
}

// warnings are a line's as the actor may read them: that another payer takes a deduction tells what
// an employee stated, as does pay owed in lieu of an insurance when nothing else is why.
func (r reasons) warnings(l payrollLine, all []string, sensitive bool) []string {
	if sensitive {
		return all
	}
	all = slices.DeleteFunc(slices.Clone(all), func(w string) bool { return w == vn.DeductedElsewhere })
	if slices.ContainsFunc(l.Why, func(d decision) bool {
		return (d.Coverage == pay.NotCovered || d.Coverage == pay.CoveredElsewhere) && !r.personal(d)
	}) {
		return all
	}
	return slices.DeleteFunc(all, func(w string) bool { return w == vn.InLieu })
}

// LineCoverage is an element an employee does not simply pay or have paid for them.
type LineCoverage struct {
	Element  string  `json:"element"`
	Name     string  `json:"name"`
	Coverage string  `json:"coverage" enum:"covered,covered_elsewhere,not_covered,suspended,withheld" doc:"withheld: nothing is paid, for something the employee stated, which the actor may not see"`
	By       *string `json:"by" doc:"Who pays it instead, when covered elsewhere"`
	Reason   *string `json:"reason"`
	Open     bool    `json:"open" doc:"Computed on trial: see open_items"`
}

// OpenItem is something the amounts only assume.
type OpenItem struct {
	Kind string `json:"kind" enum:"fact,law" doc:"fact: nobody stated it, or it is asked otherwise now; law: the law leaves the rule open"`
	// The fact, or the element and its rule.
	Key         string  `json:"key"`
	Name        *string `json:"name" doc:"Null for a fact every country shares, which the app names"`
	Case        *string `json:"case" doc:"Whom the rule is about; null without the permission to know"`
	Note        *string `json:"note" doc:"What the law leaves open"`
	LegalEntity bool    `json:"legal_entity" doc:"About the legal entity, so everyone: no employees nor people are given"`
	// Null for one or two whom only their own statements tell, without hrm.employee.sensitive.
	Employees *int `json:"employees"`
	// Null without hrm.salary.view, or hrm.employee.sensitive where it rests on what they stated.
	People []OpenPerson `json:"people"`
}

type OpenPerson struct {
	ID       int64  `json:"id"`
	Code     string `json:"code"`
	FullName string `json:"full_name"`
}
