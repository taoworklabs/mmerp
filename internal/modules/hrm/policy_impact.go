package hrm

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// fewest is how many people a count names at least to who may not see one person's pay.
const fewest = 3

// proposal is something waiting for a decision: the rules in force, those it would bring, and the
// days it takes effect on.
type proposal struct {
	before, after policyRules
	dates         []string
	// The actor chose the value. Trying a cap at one amount after another and seeing whom it
	// touches tells the highest pay, so without the right to see pay they get no count.
	own bool
}

// proposed reads the change waiting under an id, or the waiting bundle without one.
func (s *Service) proposed(ctx context.Context, change int64) (proposal, error) {
	var p proposal
	r, err := s.readPolicy(ctx)
	if err != nil {
		return p, err
	}
	p.before = r
	if change == 0 {
		if r.update == nil {
			return p, platform.ErrNotFound
		}
		changes, _, err := r.compare("")
		if err != nil {
			return p, err
		}
		for _, c := range changes {
			p.dates = append(p.dates, c.EffectiveFrom)
		}
		p.after, err = r.over(*r.update, r.updateDigest)
		return p, err
	}
	rows, err := store.PolicyChangeLog.Run(ctx, store.PolicyChangeLogParams{Statuses: []string{pending}})
	if err != nil {
		return p, err
	}
	i := slices.IndexFunc(rows, func(c store.PolicyChangeLogRow) bool { return c.ID == change })
	if i < 0 {
		return p, platform.ErrNotFound
	}
	p.dates = []string{*platform.DatePtr(rows[i].EffectiveFrom)}
	actor, _ := platform.ActorFrom(ctx)
	p.own = rows[i].CreatedBy.Valid && rows[i].CreatedBy.Int64 == actor
	p.after, err = r.with(rows[i].ObjectID, rows[i].Jurisdiction, rows[i].EffectiveFrom, rows[i].Content)
	return p, err
}

// impactMonth is one month's payroll under the rules in force and under those waiting.
type impactMonth struct {
	month  string  // YYYY-MM
	since  *string // the day the last of what applies in it takes effect
	people []impactPerson
	// What keeps the new rules from giving a payroll at all; no people then.
	problem *ImpactProblem
	read    map[sensitiveRead]bool // what it opened
}

type impactPerson struct {
	row        store.PayrollLinesRow
	old, new   pay.Amounts
	coverage   []CoverageChange
	problem    *ImpactProblem // the new rules cannot price them
	open       bool           // the new rules price them on trial only
	openTold   bool           // and for a reason that tells nothing they stated
	isAffected bool
	// Closed payrolls of the same window by rules that added nothing up: the new ones cannot go on
	// from them.
	unadded            []string
	oldClass, newClass string // by which income is taxed; empty where the rules tell none
}

// taxClassOf is the class a line's income is taxed by.
func taxClassOf(all []decision) string {
	for _, d := range all {
		if d.Element == vn.IncomeTax {
			return vn.TaxClassOf(d.Why)
		}
	}
	return ""
}

// taxClass is the change of class to tell, if any: rules that told none taxed everyone by the
// schedule. That someone is no resident is what they stated.
func (p impactPerson) taxClass(after pay.Bundle, locale string, sensitive bool) *string {
	if p.newClass == "" || p.newClass == cmp.Or(p.oldClass, vn.Progressive) || !sensitive && (p.oldClass == vn.NonResident || p.newClass == vn.NonResident) {
		return nil
	}
	for _, c := range after.Classifications {
		if i := slices.IndexFunc(c.Values, func(v pay.Choice) bool { return v.ID == p.newClass }); c.ID == vn.TaxClass && i >= 0 {
			return new(nameIn(c.Values[i].Names, locale))
		}
	}
	return nil
}

// impact computes a legal entity's latest closed payroll again under both sets of rules, for its
// own month and each later one, as far as something proposed takes effect in it, as if nobody's
// work or contract had changed since: a simulation on the past, no forecast. Both sides are
// computed: what the payroll kept may come from rules older than those in force. Nothing is saved.
func (s *Service) impact(ctx context.Context, x proposal, entity int64) (store.LatestPostedPayrollRow, []impactMonth, error) {
	p, err := store.LatestPostedPayroll.Run(ctx, entity)
	if err != nil {
		return p, nil, err
	}
	rows, err := store.PayrollLines.Run(ctx, p.ID)
	if err != nil {
		return p, nil, err
	}
	in := make([]vn.PayInput, len(rows))
	for i, row := range rows {
		l, err := openLine(ctx, row.Data)
		if err != nil {
			return p, nil, err
		}
		in[i] = l.Input
	}
	mode, err := s.d.Setting.RoundingOf(ctx, entity)
	if err != nil {
		return p, nil, err
	}
	region, err := s.d.Setting.GetFor(ctx, entity, SettingWageRegion)
	if err != nil {
		return p, nil, err
	}
	var out []impactMonth
	for _, later := range monthsLater(p, x.dates) {
		at := shifted(p, later)
		if later > 0 {
			paid, err := calendarDate(ctx, entity, dayOf(at.Start))
			if err != nil {
				return p, nil, err
			}
			at.PayDate = cmp.Or(deref(paid), at.PayDate)
		}
		m := impactMonth{month: at.Start[:7], read: map[sensitiveRead]bool{}}
		for _, d := range x.dates {
			if d <= max(at.End, at.PayDate) && (m.since == nil || d > *m.since) {
				m.since = &d
			}
		}
		before, err := x.before.resolve(at, region)
		if err != nil {
			m.problem, err = problemOf(err)
			if err != nil {
				return p, nil, err
			}
			out = append(out, m)
			continue
		}
		then, err := x.after.resolve(at, region)
		if err != nil {
			m.problem, err = problemOf(err)
			if err != nil {
				return p, nil, err
			}
			out = append(out, m)
			continue
		}
		period := shifted(p, 0)
		was, _, err := s.restated(ctx, before, entity, p.ID, period, at, rows, in, m.read)
		if err != nil {
			return p, nil, err
		}
		is, entries, err := s.restated(ctx, then, entity, p.ID, period, at, rows, in, m.read)
		if err != nil {
			return p, nil, err
		}
		if m.people, err = compared(before, then, mode, rows, was, is, entries); err != nil {
			return p, nil, err
		}
		out = append(out, m)
	}
	return p, out, nil
}

// monthsLater are how many months after a payroll each date takes effect; 0 for one already in
// effect in its period or on its pay date.
func monthsLater(p store.LatestPostedPayrollRow, dates []string) []int {
	var out []int
	for _, d := range dates {
		from, start := dayOf(d), p.PeriodStart.Time
		n := 0
		if at := shifted(p, 0); d > at.End && d > at.PayDate {
			n = monthsBetween(start, from)
		}
		out = append(out, n)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// shifted is the period of a payroll a number of months later, paid as long after it: what it is
// taken as where the pay calendar does not say.
func shifted(p store.LatestPostedPayrollRow, months int) pay.Period {
	first := time.Date(p.PeriodStart.Time.Year(), p.PeriodStart.Time.Month()+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1)
	paid := last.Add(p.PayDate.Time.Sub(p.PeriodEnd.Time))
	return pay.Period{Start: first.Format(time.DateOnly), End: last.Format(time.DateOnly), PayDate: paid.Format(time.DateOnly)}
}

// problemOf reads an error as something the rules leave open; any other stays an error.
func problemOf(err error) (*ImpactProblem, error) {
	if u, ok := errors.AsType[*pay.Unsupported](err); ok {
		return &ImpactProblem{Code: u.Code, Key: vn.LegalKey(u.Object, u.Jurisdiction)}, nil
	}
	if e, ok := errors.AsType[*platform.Error](err); ok {
		if key, ok := e.Params["key"].(string); ok {
			return &ImpactProblem{Code: e.Code, Key: key}, nil
		}
	}
	return nil, err
}

// named gives a problem the name the bundle has for its fact, if any.
func (r policyRules) named(p *ImpactProblem, locale string) *ImpactProblem {
	if p == nil {
		return nil
	}
	out := *p
	for _, f := range r.bundle.Facts {
		if vn.LegalKey(f.ID, "") == p.Key && f.Names != nil {
			out.Name = new(nameIn(f.Names, locale))
		}
	}
	return &out
}

// compared computes everyone under both policies. Whom the new one cannot price is told apart and
// left out of both, since rounding in total shares amounts among all. entries are what the other
// payrolls leave to each row under the new one.
func compared(before, after *pay.Policy, mode platform.Rounding, rows []store.PayrollLinesRow, old, in []vn.PayInput, entries []entry) ([]impactPerson, error) {
	out := make([]impactPerson, len(rows))
	at := make([]int, len(rows))
	for i := range rows {
		out[i].row, at[i] = rows[i], i
	}
	is, isWhy, err := vn.CalcWhy(after, mode, in)
	if err != nil {
		at = at[:0]
		var priced, had []vn.PayInput
		for i := range rows {
			if _, err := vn.Calc(after, mode, in[i:i+1]); err != nil {
				if out[i].problem, err = problemOf(err); err != nil {
					return nil, err
				}
				continue
			}
			priced, had, at = append(priced, in[i]), append(had, old[i]), append(at, i)
		}
		in, old = priced, had
		if is, isWhy, err = vn.CalcWhy(after, mode, in); err != nil {
			return nil, err
		}
	}
	was, wasWhy, err := vn.CalcWhy(before, mode, old)
	if err != nil {
		return nil, err
	}
	had, has := reasons{resolved: before.Resolved()}, reasons{resolved: after.Resolved()}
	for j, i := range at {
		p := &out[i]
		p.old, p.new = was[j].Amounts, is[j].Amounts
		p.coverage = coverageChanges(wasWhy[j], isWhy[j])
		then, now := decisions(wasWhy[j]), decisions(isWhy[j])
		for k, c := range p.coverage {
			of := func(d decision) bool { return d.Element == c.Element }
			p.coverage[k].personal = slices.ContainsFunc(then, func(d decision) bool { return of(d) && had.personal(d) }) ||
				slices.ContainsFunc(now, func(d decision) bool { return of(d) && has.personal(d) })
		}
		entity := slices.ContainsFunc(now, has.opensForAll)
		p.oldClass, p.newClass = taxClassOf(then), taxClassOf(now)
		line := payrollLine{Input: in[j], Result: is[j], Running: runnings(isWhy[j])}
		line.keep(entries[i])
		for _, numbers := range line.Unadded {
			p.unadded = append(p.unadded, numbers...)
		}
		p.open = entity || len(p.unadded) > 0 || slices.ContainsFunc(now, func(d decision) bool { return has.opens(d, true) }) ||
			len(line.unplaced()) > 0
		p.openTold = entity || len(p.unadded) > 0 || slices.ContainsFunc(now, func(d decision) bool { return has.opens(d, false) })
		p.isAffected = p.affected()
	}
	return out, nil
}

func (p impactPerson) affected() bool {
	return moved(p.old, p.new) || slices.ContainsFunc(p.coverage, func(c CoverageChange) bool { return !c.split })
}

// coverageChanges are the elements that apply to someone otherwise than before. One only a side
// has counts when it applies.
func coverageChanges(old, new []pay.Result) []CoverageChange {
	at := func(all []pay.Result, id string) int {
		return slices.IndexFunc(all, func(r pay.Result) bool { return r.Element == id })
	}
	of := func(all []pay.Result, id string) pay.Coverage {
		if i := at(all, id); i >= 0 {
			return all[i].Coverage
		}
		return pay.NotCovered
	}
	var out []CoverageChange
	for _, r := range slices.Concat(old, new) {
		c := CoverageChange{Element: r.Element, Old: string(of(old, r.Element)), New: string(of(new, r.Element)),
			split: at(old, r.Element) < 0 || at(new, r.Element) < 0}
		if c.Old != c.New && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}

// moved tells that someone gets, pays or costs another amount. What the employer pays moving from
// one fund to another at the same total is not that: a fund split in two would list everyone.
func moved(old, new pay.Amounts) bool {
	return old.Net != new.Net || old.Cost != new.Cost ||
		slices.ContainsFunc(changedItems(old, new), func(i pay.PayItem) bool { return i.Class != pay.EmployerItem })
}

// changedItems are the items whose amount differs.
func changedItems(old, new pay.Amounts) []pay.PayItem {
	var out []pay.PayItem
	for _, i := range slices.Concat(old.Items, new.Items) {
		if old.Of(i.Code, i.Class) != new.Of(i.Code, i.Class) && !slices.ContainsFunc(out, func(o pay.PayItem) bool { return o.Code == i.Code && o.Class == i.Class }) {
			out = append(out, i)
		}
	}
	return out
}

// PolicyImpact says, for each legal entity where the actor may read the policy, what a waiting
// change (0: the waiting bundle) would have made of its latest payroll.
func (s *Service) PolicyImpact(ctx context.Context, change int64) (PolicyImpact, error) {
	out := PolicyImpact{LegalEntities: []EntityImpact{}}
	if err := s.requirePolicyView(ctx); err != nil {
		return out, err
	}
	x, err := s.proposed(ctx, change)
	if err != nil {
		return out, err
	}
	loc, err := s.locale(ctx)
	if err != nil {
		return out, err
	}
	entities, err := store.PolicyEntities.Run(ctx)
	if err != nil {
		return out, err
	}
	for _, le := range entities {
		ok, err := s.seesPolicyAt(ctx, le.ID)
		if err != nil {
			return out, err
		}
		if !ok {
			continue
		}
		e, err := s.entityImpact(ctx, x, le.ID)
		if err != nil {
			return out, err
		}
		e.Name = le.Name
		for i, m := range e.Months {
			e.Months[i].Problem = x.after.named(m.Problem, loc)
		}
		out.LegalEntities = append(out.LegalEntities, e)
	}
	return out, nil
}

func (s *Service) seesPolicyAt(ctx context.Context, entity int64) (bool, error) {
	if ok, err := s.allowed(ctx, PermPolicyEdit, entity); err != nil || ok {
		return ok, err
	}
	return s.allowed(ctx, PermPolicyApprove, entity)
}

// entityImpact counts and sums up a legal entity's months. Amounts are for who may see single pay
// only, whatever they are made of: rates are public and what is proposed varies, so sums that are
// each over many people, of two proposals, two months, or before and after a payroll closed, set
// against each other can tell one person's. A count of one or two is not told to the rest either,
// and none to who chose the value.
func (s *Service) entityImpact(ctx context.Context, x proposal, entity int64) (EntityImpact, error) {
	e := EntityImpact{ID: entity, Months: []ImpactMonth{}}
	var err error
	if e.Detail, err = s.allowed(ctx, PermSalaryView, entity); err != nil {
		return e, err
	}
	sensitive, err := s.allowed(ctx, PermSensitive, entity)
	if err != nil {
		return e, err
	}
	p, months, err := s.impact(ctx, x, entity)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, nil
	}
	if err != nil {
		return e, err
	}
	e.PayrollNumber, e.PayrollMonth = &p.Number, new(p.PeriodStart.Time.Format("2006-01"))
	for _, m := range months {
		v := ImpactMonth{Month: m.month, EffectiveFrom: m.since, Employees: len(m.people), Problem: m.problem}
		affected, unpriced, open, openTold := 0, 0, 0, 0
		var net, cost int64
		for _, one := range m.people {
			if one.problem != nil {
				unpriced++
			}
			if one.open {
				open++
			}
			if one.openTold {
				openTold++
			}
			if one.isAffected {
				affected++
			}
			net, cost = net+one.new.Net-one.old.Net, cost+one.new.Cost-one.old.Cost
		}
		told := func(n int) *int {
			if e.Detail || n == 0 || n >= fewest {
				return &n
			}
			return nil
		}
		v.Unpriced = told(unpriced)
		if e.Detail || !x.own {
			v.Affected, v.Open = told(affected), told(open)
			// One or two on trial for what they stated: that there are any is all there is to say.
			if !sensitive && open > openTold && open < fewest {
				v.Open = nil
			}
		}
		if e.Detail {
			v.NetChange, v.CostChange = &net, &cost
		}
		e.Months = append(e.Months, v)
	}
	return e, nil
}

// PolicyImpactPeople lists whom a waiting change (0: the waiting bundle) changes in one month of
// a legal entity's preview, and how. It tells each one's pay, so it needs hrm.salary.view there and
// is audited like reading the payroll.
func (s *Service) PolicyImpactPeople(ctx context.Context, change, entity int64, month string) (ImpactPeople, error) {
	out := ImpactPeople{Columns: []PayColumn{}, People: []ImpactPerson{}}
	err := platform.InTx(ctx, func(ctx context.Context) error {
		if err := s.checkLegalEntity(ctx, entity); err != nil {
			return err
		}
		if ok, err := s.seesPolicyAt(ctx, entity); err != nil || !ok {
			return platform.OrErr(err, platform.ErrForbidden)
		}
		if err := s.require(ctx, PermSalaryView, entity); err != nil {
			return err
		}
		x, err := s.proposed(ctx, change)
		if err != nil {
			return err
		}
		p, months, err := s.impact(ctx, x, entity)
		if errors.Is(err, pgx.ErrNoRows) {
			return platform.ErrNotFound
		}
		if err != nil {
			return err
		}
		i := slices.IndexFunc(months, func(m impactMonth) bool { return m.month == month })
		if i < 0 {
			return platform.ErrNotFound
		}
		if err := s.d.Audit.RecordFor(ctx, "hrm.payroll_lines_viewed", audit.Ref{Type: payrollType, ID: p.ID}, nil); err != nil {
			return err
		}
		delete(months[i].read, sensitiveRead{"hrm.payroll_lines_viewed", audit.Ref{Type: payrollType, ID: p.ID}}) // recorded above
		if err := s.auditReads(ctx, months[i].read); err != nil {
			return err
		}
		sensitive, err := s.allowed(ctx, PermSensitive, entity)
		if err != nil {
			return err
		}
		loc, err := s.locale(ctx)
		if err != nil {
			return err
		}
		names := map[string]map[string]string{}
		for _, e := range slices.Concat(x.before.bundle.Elements, x.after.bundle.Elements) {
			names[e.ID] = e.Names
		}
		var amounts []pay.Amounts
		for _, one := range months[i].people {
			if !sensitive {
				// Their amounts are told, why they move is not where they stated it.
				one.open = one.openTold
				one.coverage = slices.DeleteFunc(one.coverage, func(c CoverageChange) bool { return c.personal })
				one.isAffected = one.affected()
			}
			if one.problem == nil && !one.isAffected && !one.open {
				continue
			}
			v := ImpactPerson{EmployeeID: one.row.EmployeeID, Code: one.row.Code, FullName: one.row.FullName, OldNet: one.old.Net, NewNet: one.new.Net, OldCost: one.old.Cost, NewCost: one.new.Cost,
				Items: []ItemChange{}, Coverage: one.coverage, Problem: x.after.named(one.problem, loc), Open: one.open, TaxClass: one.taxClass(x.after.bundle, loc, sensitive), Unadded: append([]string{}, one.unadded...)}
			for _, c := range changedItems(one.old, one.new) {
				v.Items = append(v.Items, ItemChange{Code: c.Code, Class: c.Class, Old: one.old.Of(c.Code, c.Class), New: one.new.Of(c.Code, c.Class)})
			}
			if v.Coverage == nil {
				v.Coverage = []CoverageChange{}
			}
			for j, c := range v.Coverage {
				v.Coverage[j].Name = nameIn(names[c.Element], loc)
			}
			out.People = append(out.People, v)
			amounts = append(amounts, one.old, one.new)
		}
		out.Columns = payColumns(names, loc, amounts...)
		return nil
	})
	return out, err
}

// PolicyImpact is what something proposed would have made of the latest payrolls, for whoever
// decides on it: a simulation on closed payrolls, no forecast.
type PolicyImpact struct {
	LegalEntities []EntityImpact `json:"legal_entities" nullable:"false"`
}

type EntityImpact struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// The closed payroll whose inputs are computed again; null when none is closed.
	PayrollNumber *string       `json:"payroll_number"`
	PayrollMonth  *string       `json:"payroll_month" doc:"YYYY-MM"`
	Months        []ImpactMonth `json:"months" nullable:"false" doc:"The payroll's own, when something is in effect in it, then each later one something takes effect in"`
	Detail        bool          `json:"detail" doc:"The actor may see amounts, who and by how much"`
}

type ImpactMonth struct {
	Month         string  `json:"month" doc:"YYYY-MM: whose rules are applied"`
	EffectiveFrom *string `json:"effective_from" format:"date" doc:"The day the last of what applies in the month takes effect"`
	Employees     int     `json:"employees"`
	// Without hrm.salary.view null for one or two people; affected and open also to who proposed the value.
	Affected *int `json:"affected" doc:"Whose amounts change, or who a contribution or tax applies to otherwise"`
	Unpriced *int `json:"unpriced" doc:"Whom the new rules cannot price; not counted as affected"`
	Open     *int `json:"open" doc:"Whom the new rules price on trial only: a payroll with them cannot be sent"`
	// Null without hrm.salary.view.
	NetChange  *int64         `json:"net_change"`
	CostChange *int64         `json:"cost_change"`
	Problem    *ImpactProblem `json:"problem" doc:"What keeps the rules from giving a payroll of the month at all"`
}

// ImpactProblem is what the rules cannot price.
type ImpactProblem struct {
	Code string `json:"code"`
	Key  string `json:"key" doc:"The value or fact it is about"`
	// Of a fact the bundle declares; the app names the rest by the key.
	Name *string `json:"name"`
}

type ImpactPeople struct {
	Columns []PayColumn    `json:"columns" nullable:"false" doc:"Names of the items"`
	People  []ImpactPerson `json:"people" nullable:"false"`
}

type ImpactPerson struct {
	EmployeeID int64            `json:"employee_id"`
	Code       string           `json:"code"`
	FullName   string           `json:"full_name"`
	OldNet     int64            `json:"old_net"`
	NewNet     int64            `json:"new_net"`
	OldCost    int64            `json:"old_cost"`
	NewCost    int64            `json:"new_cost"`
	Items      []ItemChange     `json:"items" nullable:"false"`
	Coverage   []CoverageChange `json:"coverage" nullable:"false"`
	Problem    *ImpactProblem   `json:"problem" doc:"Set when the new rules cannot price them; no amounts then"`
	Open       bool             `json:"open" doc:"The new amounts are a trial: something is not stated, or the law leaves it open"`
	TaxClass   *string          `json:"tax_class" doc:"The class their income is newly taxed by; null when it stays, or may not be told"`
	Unadded    []string         `json:"unadded" nullable:"false" doc:"Closed payrolls of the same window by rules that added nothing up: until they are computed again, a payroll with this person is not sent"`
}

type ItemChange struct {
	Code  string        `json:"code"`
	Class pay.ItemClass `json:"class" enum:"earning,contribution_base,contribution,tax_base,tax,employer"`
	Old   int64         `json:"old"`
	New   int64         `json:"new"`
}

type CoverageChange struct {
	Element string `json:"element"`
	Name    string `json:"name"`
	Old     string `json:"old" enum:"covered,covered_elsewhere,not_covered,suspended"`
	New     string `json:"new" enum:"covered,covered_elsewhere,not_covered,suspended"`

	split    bool // only one side has the element: what it costs says whether it matters
	personal bool // it rests on what the employee stated
}
