package hrm

import (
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

// fewest is how many people a sum of pay covers at least for who may not see one person's.
const fewest = 3

// impactMonth is one month's payroll under the rules in force and under those waiting.
type impactMonth struct {
	month  string // YYYY-MM
	people []impactPerson
	// What keeps the new rules from giving a payroll at all; no people then.
	problem *ImpactProblem
}

type impactPerson struct {
	row        store.PayrollLinesRow
	old, new   pay.Amounts
	coverage   []CoverageChange
	problem    *ImpactProblem // the new rules cannot price them
	isAffected bool
}

// impact computes a legal entity's latest closed payroll again under both sets of rules, for its
// own month and for each later one something the update brings takes effect in, as if nobody's work
// or contract had changed since. Both sides are computed: what the payroll kept may come from
// rules older than those in force. Nothing is saved.
func (s *Service) impact(ctx context.Context, r policyRules, entity int64) (store.LatestPostedPayrollRow, []impactMonth, error) {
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
	after, err := r.over(*r.update, r.updateDigest)
	if err != nil {
		return p, nil, err
	}
	changes, _, err := r.compare("")
	if err != nil {
		return p, nil, err
	}
	var out []impactMonth
	for _, later := range monthsLater(p.PeriodStart.Time, changes) {
		at := shifted(p, later)
		m := impactMonth{month: at.Start[:7]}
		before, err := r.resolve(at, region)
		if err != nil {
			m.problem, err = problemOf(err)
			if err != nil {
				return p, nil, err
			}
			out = append(out, m)
			continue
		}
		then, err := after.resolve(at, region)
		if err != nil {
			m.problem, err = problemOf(err)
			if err != nil {
				return p, nil, err
			}
			out = append(out, m)
			continue
		}
		if m.people, err = compared(before, then, mode, rows, in); err != nil {
			return p, nil, err
		}
		out = append(out, m)
	}
	return p, out, nil
}

// monthsLater are how many months after start the changes that come after it take effect, 0 first
// for those already in effect.
func monthsLater(start time.Time, changes []PolicyDiff) []int {
	out := []int{0}
	for _, c := range changes {
		from := dayOf(c.EffectiveFrom)
		if n := (from.Year()-start.Year())*12 + int(from.Month()) - int(start.Month()); n > 0 {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// shifted is the period of a payroll a number of months later, paid as long after it.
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

// named gives a problem the name the new bundle has for its fact, if any.
func (r policyRules) named(p *ImpactProblem, locale string) *ImpactProblem {
	if p == nil {
		return nil
	}
	out := *p
	for _, f := range r.update.Facts {
		if vn.LegalKey(f.ID, "") == p.Key && f.Names != nil {
			out.Name = new(nameIn(f.Names, locale))
		}
	}
	return &out
}

// compared computes everyone under both policies. Whom the new one cannot price is told apart and
// left out of both, since rounding in total shares amounts among all.
func compared(before, after *pay.Policy, mode platform.Rounding, rows []store.PayrollLinesRow, in []vn.PayInput) ([]impactPerson, error) {
	out := make([]impactPerson, len(rows))
	at := make([]int, len(rows))
	for i := range rows {
		out[i].row, at[i] = rows[i], i
	}
	is, isWhy, err := vn.CalcWhy(after, mode, in)
	if err != nil {
		at = at[:0]
		var priced []vn.PayInput
		for i := range rows {
			if _, err := vn.Calc(after, mode, in[i:i+1]); err != nil {
				if out[i].problem, err = problemOf(err); err != nil {
					return nil, err
				}
				continue
			}
			priced, at = append(priced, in[i]), append(at, i)
		}
		in = priced
		if is, isWhy, err = vn.CalcWhy(after, mode, in); err != nil {
			return nil, err
		}
	}
	was, wasWhy, err := vn.CalcWhy(before, mode, in)
	if err != nil {
		return nil, err
	}
	for j, i := range at {
		p := &out[i]
		p.old, p.new = was[j].Amounts, is[j].Amounts
		p.coverage = coverageChanges(wasWhy[j], isWhy[j])
		p.isAffected = len(p.coverage) > 0 || len(changedItems(p.old, p.new)) > 0
	}
	return out, nil
}

// coverageChanges are the elements that apply to someone otherwise than before. One only a side
// has counts when it applies.
func coverageChanges(old, new []pay.Result) []CoverageChange {
	of := func(all []pay.Result, id string) pay.Coverage {
		i := slices.IndexFunc(all, func(r pay.Result) bool { return r.Element == id })
		if i < 0 {
			return pay.NotCovered
		}
		return all[i].Coverage
	}
	var out []CoverageChange
	for _, r := range slices.Concat(old, new) {
		c := CoverageChange{Element: r.Element, Old: string(of(old, r.Element)), New: string(of(new, r.Element))}
		if c.Old != c.New && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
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

// PolicyImpact says, for each legal entity where the actor may read the policy, how the bundle
// waiting for approval would change its latest payroll.
func (s *Service) PolicyImpact(ctx context.Context) (PolicyImpact, error) {
	out := PolicyImpact{LegalEntities: []EntityImpact{}}
	if err := s.requirePolicyView(ctx); err != nil {
		return out, err
	}
	r, err := s.readPolicy(ctx)
	if err != nil || r.update == nil {
		return out, err
	}
	out.Digest = r.updateDigest
	loc, err := s.locale(ctx)
	if err != nil {
		return out, err
	}
	entities, err := store.PolicyEntities.Run(ctx)
	if err != nil {
		return out, err
	}
	for _, le := range entities {
		if ok, err := s.seesPolicyAt(ctx, le.ID); err != nil || !ok {
			if err != nil {
				return out, err
			}
			continue
		}
		e, _, err := s.entityImpact(ctx, r, le.ID)
		if err != nil {
			return out, err
		}
		e.Name = le.Name
		for i, m := range e.Months {
			e.Months[i].Problem = r.named(m.Problem, loc)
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

// sum adds up a change over people and counts whom it is made of: someone whose own is 0 hides
// nobody in it.
type sum struct {
	total int64
	of    int
}

func (s *sum) add(n int64) {
	if s.total += n; n != 0 {
		s.of++
	}
}

func (s sum) shown(all bool) *int64 {
	if all || s.of == 0 || s.of >= fewest {
		return &s.total
	}
	return nil
}

// entityImpact sums up a legal entity's months. For who may not see single pay a sum takes three
// people at least, and only the last month, with everything in effect, has any: rates are public,
// so the sums of two months together can tell one person's pay.
func (s *Service) entityImpact(ctx context.Context, r policyRules, entity int64) (EntityImpact, []impactMonth, error) {
	e := EntityImpact{ID: entity, Months: []ImpactMonth{}}
	var err error
	if e.Detail, err = s.allowed(ctx, PermSalaryView, entity); err != nil {
		return e, nil, err
	}
	p, months, err := s.impact(ctx, r, entity)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, nil, nil
	}
	if err != nil {
		return e, nil, err
	}
	e.PayrollID, e.PayrollNumber, e.PayrollMonth = &p.ID, &p.Number, new(p.PeriodStart.Time.Format("2006-01"))
	for i, m := range months {
		v := ImpactMonth{Month: m.month, Employees: len(m.people), Problem: m.problem}
		var net, cost sum
		for _, x := range m.people {
			if x.problem != nil {
				v.Unpriced++
				continue
			}
			if x.isAffected {
				v.Affected++
			}
			net.add(x.new.Net - x.old.Net)
			cost.add(x.new.Cost - x.old.Cost)
		}
		if e.Detail || i == len(months)-1 {
			v.NetChange, v.CostChange = net.shown(e.Detail), cost.shown(e.Detail)
		}
		e.Months = append(e.Months, v)
	}
	return e, months, nil
}

// PolicyImpactPeople lists who the waiting bundle changes in one month of a legal entity's
// preview, and how. It tells each one's pay, so it needs hrm.salary.view there and is audited
// like reading the payroll.
func (s *Service) PolicyImpactPeople(ctx context.Context, entity int64, month string) (ImpactPeople, error) {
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
		r, err := s.readPolicy(ctx)
		if err != nil {
			return err
		}
		if r.update == nil {
			return platform.ErrNotFound
		}
		p, months, err := s.impact(ctx, r, entity)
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
		loc, err := s.locale(ctx)
		if err != nil {
			return err
		}
		names := map[string]map[string]string{}
		for _, e := range slices.Concat(r.bundle.Elements, r.update.Elements) {
			names[e.ID] = e.Names
		}
		var amounts []pay.Amounts
		for _, x := range months[i].people {
			if x.problem == nil && !x.isAffected {
				continue
			}
			v := ImpactPerson{EmployeeID: x.row.EmployeeID, Code: x.row.Code, FullName: x.row.FullName, OldNet: x.old.Net, NewNet: x.new.Net, OldCost: x.old.Cost, NewCost: x.new.Cost,
				Items: []ItemChange{}, Coverage: x.coverage, Problem: r.named(x.problem, loc)}
			for _, c := range changedItems(x.old, x.new) {
				v.Items = append(v.Items, ItemChange{Code: c.Code, Class: c.Class, Old: x.old.Of(c.Code, c.Class), New: x.new.Of(c.Code, c.Class)})
			}
			if v.Coverage == nil {
				v.Coverage = []CoverageChange{}
			}
			for j, c := range v.Coverage {
				v.Coverage[j].Name = nameIn(names[c.Element], loc)
			}
			out.People = append(out.People, v)
			amounts = append(amounts, x.old, x.new)
		}
		out.Digest, out.Columns = r.updateDigest, payColumns(names, loc, amounts...)
		return nil
	})
	return out, err
}

// PolicyImpact is what a waiting bundle would change, for whoever decides on it.
type PolicyImpact struct {
	Digest        string         `json:"digest" doc:"Of the waiting bundle; empty without one"`
	LegalEntities []EntityImpact `json:"legal_entities" nullable:"false"`
}

type EntityImpact struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// The payroll it is computed on again; null when none is closed.
	PayrollID     *int64        `json:"payroll_id"`
	PayrollNumber *string       `json:"payroll_number"`
	PayrollMonth  *string       `json:"payroll_month" doc:"YYYY-MM"`
	Months        []ImpactMonth `json:"months" nullable:"false" doc:"The payroll's own, then each later one something takes effect in"`
	Detail        bool          `json:"detail" doc:"The actor may see who and by how much"`
}

type ImpactMonth struct {
	Month     string `json:"month" doc:"YYYY-MM"`
	Employees int    `json:"employees"`
	Affected  int    `json:"affected" doc:"Whose amounts change, or who a contribution or tax applies to otherwise"`
	Unpriced  int    `json:"unpriced" doc:"Whom the new rules cannot price; not counted as affected"`
	// Without hrm.salary.view only the last month's, and only when three people or more make it up.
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
	Digest  string         `json:"digest"`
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
}
