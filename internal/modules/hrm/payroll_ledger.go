package hrm

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

var (
	// ErrPaidLater: a payroll paid later in the same window is closed, and was computed without this one.
	ErrPaidLater = &platform.Error{Status: http.StatusConflict, Code: "payroll_paid_later"}
	// ErrWindowPolicyChanged: the rules changed since an earlier payment of the window, in a way that
	// leaves the two without a sum.
	ErrWindowPolicyChanged = &platform.Error{Status: http.StatusConflict, Code: "policy_changes_within_window"}
	// ErrPaymentNotAdded: a closed payroll of the window kept nothing to add up.
	ErrPaymentNotAdded = &platform.Error{Status: http.StatusConflict, Code: "accumulation_incomplete"}
	// ErrOverWithheld: someone has to choose what becomes of tax withheld beyond what is due.
	ErrOverWithheld = &platform.Error{Status: http.StatusConflict, Code: "over_withheld_open"}
	// ErrAddedUp: a later payroll was computed on top of this one.
	ErrAddedUp = &platform.Error{Status: http.StatusConflict, Code: "payroll_added_up"}
)

// The statements that say who takes a person's deductions: a legal entity's ID, or a payer that is
// not here.
const (
	personalPlace   = "personal_deduction_place"
	dependentsPlace = "dependent_deduction_place"
	external        = "external"
)

var placeOf = map[string]string{vn.PersonalAllowances: personalPlace, vn.Dependants: dependentsPlace}

// deductionWindow is the one the deductions of a policy that adds payments up are taken in; false when it
// takes them payment by payment.
func deductionWindow(open []pay.Open) (pay.Open, bool) {
	i := slices.IndexFunc(open, func(o pay.Open) bool {
		return slices.ContainsFunc(o.Allowances, func(f string) bool { return placeOf[f] != "" })
	})
	if i < 0 {
		return pay.Open{}, false
	}
	return open[i], true
}

// payment is another payroll some of the same people are in.
type payment struct {
	store.PaymentsBetweenRow
	rules  pay.Resolved // none when they added nothing up
	sealed map[int64][]byte
	lines  map[int64]payrollLine // those opened, by profile
	// opening tells that these are not of a payroll but opening figures: ID, number and version are theirs.
	opening bool
}

// on is the day an element that goes by a date is recognised in it.
func (p *payment) on(by pay.Recognition) string {
	if by == pay.ByPayDate {
		return *platform.DatePtr(p.PayDate)
	}
	return *platform.DatePtr(p.PeriodEnd)
}

// owes tells whether an element had anything to count in it: a separate payroll leaves out what is
// owed once for the period.
func (p *payment) owes(element string) bool {
	return p.Kind != payrollSeparate || slices.ContainsFunc(p.rules.Elements, func(e pay.Element) bool { return e.ID == element })
}

func (p *payment) closed() bool { return p.Status == string(record.Posted) }

// line opens the line of a profile; false without one.
func (p *payment) line(ctx context.Context, profile int64) (payrollLine, bool, error) {
	if l, ok := p.lines[profile]; ok {
		return l, true, nil
	}
	data, ok := p.sealed[profile]
	if !ok {
		return payrollLine{}, false, nil
	}
	l, err := openLine(ctx, data)
	p.lines[profile] = l
	return l, true, err
}

// ledger is what the other payrolls of the people of one say about it: what was already paid to
// them, and who else is about to.
type ledger struct {
	policy   *pay.Policy
	entity   int64
	at       pay.Period
	open     []pay.Open
	person   map[int64]int64   // by profile
	profiles map[int64][]int64 // by person, as they were hired
	paidNow  map[int64]bool    // the profiles of this payroll
	payments []*payment        // the last paid first
	opened   []openingPay      // paid before the legal entities used mmerp
	places   map[int64]map[string]string
	stated   []int64 // whose statements of a place were opened
	// The jobs with other legal entities at the same time, by profile: they may take a deduction
	// before they pay anything.
	beside map[int64][]store.JobsElsewhereRow
	// past leaves out what was recognised after this payment: closed since, it did not stand on it.
	past bool
}

// readLedger reads it; nil when the rules turn on nothing but the payment itself, and no earlier
// payment has a window left open.
func readLedger(ctx context.Context, p *pay.Policy, entity, payroll int64, at pay.Period, ids []int64) (*ledger, error) {
	l := &ledger{policy: p, entity: entity, at: at, open: p.Open(), person: map[int64]int64{}, profiles: map[int64][]int64{}, paidNow: map[int64]bool{}, places: map[int64]map[string]string{}}
	from, to := min(at.End, at.PayDate), max(at.End, at.PayDate)
	facts := earlierFacts(p)
	if len(l.open)+len(facts) == 0 {
		some, err := store.AddsUpFrom.Run(ctx, store.AddsUpFromParams{LegalEntityID: entity, PayrollID: payroll, FromDate: platform.NullDate(&from)})
		if err != nil || !some {
			return nil, err
		}
	}
	for _, o := range l.open {
		from, to = min(from, o.From), max(to, o.To)
	}
	for _, f := range facts {
		first, last, err := f.window(at)
		if err != nil {
			return nil, err
		}
		from, to = min(from, first), max(to, last)
	}

	for _, id := range ids {
		l.paidNow[id] = true
	}
	people, err := store.PeopleOf.Run(ctx, ids)
	if err != nil {
		return nil, err
	}
	var all []int64
	for _, r := range people {
		all = append(all, r.Person)
	}
	profiles, err := store.ProfilesOf.Run(ctx, slices.Compact(slices.Sorted(slices.Values(all))))
	if err != nil {
		return nil, err
	}
	all = all[:0]
	for _, r := range profiles {
		l.person[r.Profile], l.profiles[r.Person] = r.Person, append(l.profiles[r.Person], r.Profile)
		all = append(all, r.Profile)
	}
	if l.opened, err = openingPaysOf(ctx, all, from, to); err != nil {
		return nil, err
	}
	rows, err := store.PaymentsBetween.Run(ctx, store.PaymentsBetweenParams{PayrollID: payroll, LegalEntityID: entity, FromDate: platform.NullDate(&from), ToDate: platform.NullDate(&to), Ids: all})
	if err != nil {
		return nil, err
	}
	of, payrolls := map[int64]*payment{}, make([]int64, len(rows))
	for i, r := range rows {
		x := &payment{PaymentsBetweenRow: r, sealed: map[int64][]byte{}, lines: map[int64]payrollLine{}}
		if r.Policy != nil {
			var kept policySnapshot
			if err := json.Unmarshal(r.Policy, &kept); err != nil {
				return nil, err
			}
			x.rules = kept.Resolved
		}
		l.payments, of[r.ID], payrolls[i] = append(l.payments, x), x, r.ID
	}
	lines, err := store.PaymentLines.Run(ctx, store.PaymentLinesParams{PayrollIds: payrolls, Ids: all})
	if err != nil {
		return nil, err
	}
	for _, r := range lines {
		of[r.PayrollID].sealed[r.EmployeeID] = r.Data
	}
	o, ok := deductionWindow(l.open)
	if !ok {
		return l, nil
	}
	beside, err := store.JobsElsewhere.Run(ctx, store.JobsElsewhereParams{Ids: ids, LegalEntityID: entity, FromDate: platform.NullDate(&o.From), ToDate: platform.NullDate(&o.To)})
	if err != nil {
		return nil, err
	}
	l.beside = map[int64][]store.JobsElsewhereRow{}
	for _, j := range beside {
		l.beside[j.EmployeeID] = append(l.beside[j.EmployeeID], j)
	}
	return l, l.readPlaces(ctx, all, o.On)
}

// readPlaces reads what each person said, by a day, of where their deductions are taken: the latest
// statement on any of their profiles.
func (l *ledger) readPlaces(ctx context.Context, profiles []int64, day string) error {
	rows, err := store.PayrollFacts.Run(ctx, store.PayrollFactsParams{Ids: profiles, OnDate: platform.NullDate(&day)})
	if err != nil {
		return err
	}
	last := map[int64]map[string]store.PayrollFactsRow{}
	for _, r := range rows {
		if r.Key != personalPlace && r.Key != dependentsPlace {
			continue
		}
		who := l.person[r.EmployeeID]
		if last[who] == nil {
			last[who] = map[string]store.PayrollFactsRow{}
		}
		if had, ok := last[who][r.Key]; !ok || cmp.Or(r.FromDate.Time.Compare(had.FromDate.Time), cmp.Compare(r.ID, had.ID)) > 0 {
			last[who][r.Key] = r
		}
	}
	for who, keys := range last {
		l.places[who] = map[string]string{}
		for key, r := range keys {
			v, err := openFact(ctx, r.Data)
			if err != nil {
				return err
			}
			l.places[who][key] = v.Value
			l.stated = append(l.stated, r.EmployeeID)
		}
	}
	return nil
}

// earlierFact is a fact a policy asks of what was paid before, on one of the dates of a period.
type earlierFact struct {
	pay.Fact
	by pay.Recognition
}

func (f earlierFact) key() string { return f.ID + "@" + string(f.by) }

func (f earlierFact) window(at pay.Period) (from, to string, err error) {
	day := at.End
	if f.by == pay.ByPayDate {
		day = at.PayDate
	}
	return f.Earlier.Window.Span(day)
}

func earlierFacts(p *pay.Policy) []earlierFact {
	var out []earlierFact
	for _, f := range p.Resolved().Facts {
		for _, by := range []pay.Recognition{pay.ByPeriod, pay.ByPayDate} {
			if f.Earlier != nil && p.AsksBy(f.ID, by) {
				out = append(out, earlierFact{f, by})
			}
		}
	}
	return out
}

// entry is what the other payrolls leave to one line.
type entry struct {
	before *pay.Before
	from   []*payment // of each of before.Prior
	// The closed payrolls of an open window that kept nothing to add up, by window.
	unadded    map[string][]string
	registered *vn.Registered
	earlier    map[string]string // by earlierFact.key: "1", "0", or empty when nothing tells
}

func windowKey(element, pool string) string { return element + "/" + pool }

// entry gathers it for one employee of the payroll.
func (l *ledger) entry(ctx context.Context, employee int64) (entry, error) {
	who := l.person[employee]
	out := entry{before: &pay.Before{Account: pay.Account{Subject: strconv.FormatInt(who, 10), Payer: strconv.FormatInt(l.entity, 10)}}, unadded: map[string][]string{}}
	type kept struct {
		pay.Prior
		from *payment
	}
	var all []kept
	for _, p := range l.payments {
		if !p.closed() || p.LegalEntityID != l.entity {
			continue
		}
		there := false
		for _, profile := range l.profiles[who] {
			line, ok, err := p.line(ctx, profile)
			if err != nil {
				return out, err
			}
			there = there || ok
			for _, r := range line.Running {
				// The profiles say whose it is: they may have been joined to a person since.
				r.Kept.Account = out.before.Account
				if l.policy.Forgets(r.Kept) || slices.ContainsFunc(l.open, func(o pay.Open) bool { return o.Counts(r.Kept) && (!l.past || r.Kept.On <= o.On) }) {
					all = append(all, kept{r.Kept, p})
				}
			}
		}
		for _, o := range l.open {
			if day := p.on(o.By); there && o.From <= day && day <= o.To && p.owes(o.Element) && !p.rules.Adds(o.Element, o.Pool) {
				key := windowKey(o.Element, o.Pool)
				out.unadded[key] = append(out.unadded[key], p.Number)
			}
		}
	}
	theirs := slices.DeleteFunc(slices.Clone(l.opened), func(x openingPay) bool {
		return x.Entity != l.entity || l.person[x.Employee] != who || x.Class != vn.Progressive
	})
	for _, x := range joinedPays(theirs) {
		for _, o := range l.open {
			if o.Element != vn.IncomeTax || x.day() < o.From || x.day() > o.To {
				continue
			}
			k, err := l.policy.Opening(o, out.before.Account, x.opened())
			if err != nil {
				return out, err
			}
			all = append(all, kept{k, x.of})
		}
	}
	slices.SortFunc(all, func(a, b kept) int {
		return cmp.Or(cmp.Compare(a.On, b.On), cmp.Compare(a.Seq, b.Seq), cmp.Compare(a.Element, b.Element))
	})
	for _, k := range all {
		out.before.Prior, out.from = append(out.before.Prior, k.Prior), append(out.from, k.from)
		out.before.Seq = max(out.before.Seq, k.Seq)
	}
	// Two profiles paid at once are two payments, the one hired first before the other.
	for _, profile := range l.profiles[who] {
		if l.paidNow[profile] {
			out.before.Seq++
		}
		if profile == employee {
			break
		}
	}
	var err error
	if out.registered, err = l.register(ctx, employee); err != nil {
		return out, err
	}
	out.earlier, err = l.paidBefore(ctx, who)
	return out, err
}

// register finds who takes a person's deductions in the window: whoever took them already, else
// where they were said to be registered, else the only one who pays them. Two payers and nothing
// said is a trial, for the one that employed them first.
func (l *ledger) register(ctx context.Context, employee int64) (*vn.Registered, error) {
	o, ok := deductionWindow(l.open)
	if !ok {
		return nil, nil
	}
	who := l.person[employee]
	place := func(fact string) (vn.Place, error) {
		first, others, used := true, false, vn.Place{}
		order := l.profiles[who]
		for _, p := range l.payments {
			if day := p.on(o.By); day < o.From || day > o.To {
				continue
			}
			for i, profile := range order {
				line, ok, err := p.line(ctx, profile)
				if err != nil {
					return used, err
				}
				took, may := line.takes(fact)
				switch {
				case !ok:
				case p.closed() && took:
					// Its own first: a second payment goes on as the one before.
					if here := p.LegalEntityID == l.entity; used.By == "" || here {
						used = vn.Place{Here: here, By: vn.Used}
					}
				case !p.closed() && may:
					others, first = true, first && slices.Index(order, employee) < i
				}
			}
		}
		for _, x := range l.opened {
			took := x.Personal
			if fact == vn.Dependants {
				took = x.Dependent
			}
			if here := x.Entity == l.entity; l.person[x.Employee] == who && took > 0 && x.day() >= o.From && x.day() <= o.To && (used.By == "" || here) {
				used = vn.Place{Here: here, By: vn.Used}
			}
		}
		if used.By != "" {
			return used, nil
		}
		for _, j := range l.beside[employee] {
			if l.yetToPay(j, o) {
				others, first = true, first && slices.Index(order, employee) < slices.Index(order, j.Profile)
			}
		}
		switch said := l.places[who][placeOf[fact]]; {
		case said == strconv.FormatInt(l.entity, 10):
			return vn.Place{Here: true, By: vn.Told}, nil
		case said == external:
			return vn.Place{By: vn.Told}, nil
		case said != "":
			takes, err := l.mayTake(ctx, employee, said, fact, o)
			if err != nil {
				return used, err
			}
			if takes {
				return vn.Place{By: vn.Told}, nil
			}
		}
		switch {
		case !others:
			return vn.Place{Here: true, By: vn.OnlyPayer}, nil
		}
		return vn.Place{Here: first, By: vn.Suggested}, nil
	}
	out := &vn.Registered{}
	var err error
	if out.Personal, err = place(vn.PersonalAllowances); err != nil {
		return nil, err
	}
	out.Dependents, err = place(vn.Dependants)
	return out, err
}

// mayTake tells that another legal entity pays someone in a window and is not past taking a
// deduction there. One that closed without it, or that they left since, takes nothing any more:
// deferring to it would lose the deduction.
func (l *ledger) mayTake(ctx context.Context, employee int64, entity, fact string, o pay.Open) (bool, error) {
	if slices.ContainsFunc(l.beside[employee], func(j store.JobsElsewhereRow) bool {
		return strconv.FormatInt(j.LegalEntityID, 10) == entity && l.yetToPay(j, o)
	}) {
		return true, nil
	}
	who := l.person[employee]
	for _, p := range l.payments {
		if day := p.on(o.By); strconv.FormatInt(p.LegalEntityID, 10) != entity || day < o.From || day > o.To {
			continue
		}
		for _, profile := range l.profiles[who] {
			line, ok, err := p.line(ctx, profile)
			if err != nil {
				return false, err
			}
			if _, may := line.takes(fact); ok && (!p.closed() || !may) {
				return true, nil
			}
		}
	}
	return false, nil
}

// yetToPay tells that no payroll of a window has closed with a job in it.
func (l *ledger) yetToPay(j store.JobsElsewhereRow, o pay.Open) bool {
	return !slices.ContainsFunc(l.payments, func(p *payment) bool {
		day := p.on(o.By)
		return p.closed() && o.From <= day && day <= o.To && p.sealed[j.Profile] != nil
	})
}

// takes tells whether a line took a deduction, and whether it is one that may.
func (l payrollLine) takes(fact string) (took, may bool) {
	for _, r := range l.Running {
		if n, ok := r.Kept.Taken[fact]; ok {
			took, may = took || n > 0, true
		}
	}
	if len(l.Running) == 0 {
		took = l.Result.Of(map[string]string{vn.PersonalAllowances: vn.PersonalDeduction, vn.Dependants: vn.DependentDeduction}[fact], pay.TaxBaseItem) > 0
		may = took
	}
	return took, may && (fact != vn.Dependants || l.Input.Dependents > 0)
}

// paidBefore answers the facts about what a person was already paid, by any legal entity here. A
// payment from rules that added nothing up is no proof either way.
func (l *ledger) paidBefore(ctx context.Context, who int64) (map[string]string, error) {
	out := map[string]string{}
	for _, f := range earlierFacts(l.policy) {
		from, to, err := f.window(l.at)
		if err != nil {
			return nil, err
		}
		value := "0"
		if f.Earlier.Element == vn.IncomeTax && slices.ContainsFunc(l.opened, func(x openingPay) bool {
			return l.person[x.Employee] == who && x.Class == f.Earlier.Pool && from <= x.day() && x.day() <= to
		}) {
			value = "1"
		}
		for _, p := range l.payments {
			if !p.closed() || value == "1" {
				continue
			}
			for _, profile := range l.profiles[who] {
				if p.sealed[profile] == nil {
					continue
				}
				if !p.owes(f.Earlier.Element) {
					continue
				}
				if !p.rules.Adds(f.Earlier.Element, f.Earlier.Pool) {
					if day := p.on(l.policy.Recognition(f.Earlier.Element)); from <= day && day <= to {
						value = ""
					}
					continue
				}
				line, _, err := p.line(ctx, profile)
				if err != nil {
					return nil, err
				}
				if slices.ContainsFunc(line.Running, func(r pay.Running) bool {
					return r.Kept.Element == f.Earlier.Element && r.Kept.Pool == f.Earlier.Pool && from <= r.Kept.On && r.Kept.On <= to
				}) {
					value = "1"
					break
				}
			}
		}
		out[f.key()] = value
	}
	return out, nil
}

// tell gives an input what the entry says. What was paid outweighs what was stated of it; nothing
// paid here says nothing of what was paid elsewhere.
func (e entry) tell(p *pay.Policy, x *vn.PayInput, chosen map[string]pay.Chosen) {
	x.Before, x.Registered = e.before, e.registered
	for _, o := range p.Open() {
		if way, ok := chosen[o.Element]; ok && o.OverWithheld == pay.ManualReview {
			if x.Before.Chosen == nil {
				x.Before.Chosen = map[string]pay.Chosen{}
			}
			x.Before.Chosen[o.Element] = way
		}
	}
	for _, f := range earlierFacts(p) {
		value := e.earlier[f.key()]
		if value == "" {
			continue
		}
		said := &x.Stated
		if f.by == pay.ByPayDate {
			said = &x.StatedOnPayDate
		}
		if *said == nil {
			*said = &vn.Stated{Facts: map[string]decimal.Decimal{}, Choices: map[string]string{}}
		}
		if _, ok := (*said).Facts[f.ID]; value == "0" && (ok || slices.Contains((*said).Lapsed, f.ID)) {
			continue
		}
		(*said).Facts[f.ID] = decimal.RequireFromString(value)
	}
}

// runnings are the windows a line's elements stand in.
func runnings(results []pay.Result) []pay.Running {
	var out []pay.Running
	for _, r := range results {
		if r.Running != nil {
			out = append(out, *r.Running)
		}
	}
	return out
}

// adds tells whether an earlier payment is part of what a line's amounts were computed on.
func (l payrollLine) adds(k pay.Prior) bool {
	return slices.ContainsFunc(l.Running, func(r pay.Running) bool { return r.Kept.Element == k.Element && r.Kept.Pool == k.Pool })
}

// keep has a line keep what it was computed on.
func (l *payrollLine) keep(e entry) {
	l.Earlier = e.earlier
	for _, r := range l.Running {
		key := windowKey(r.Kept.Element, r.Kept.Pool)
		if n := e.unadded[key]; n != nil {
			if l.Unadded == nil {
				l.Unadded = map[string][]string{}
			}
			l.Unadded[key] = n
		}
	}
}

// moved tells whether what the other payrolls say now would give a line other amounts, or leave
// open whether they count. What its amounts do not turn on may change.
func (e entry) moved(p *pay.Policy, l payrollLine) (bool, error) {
	had, has := []pay.Prior{}, []pay.Prior{}
	if l.Input.Before != nil {
		for _, k := range l.Input.Before.Prior {
			if l.adds(k) {
				had = append(had, k)
			}
		}
	}
	for _, k := range e.before.Prior {
		if p.Forgets(k) {
			return true, nil
		}
		if l.adds(k) {
			has = append(has, k)
		}
	}
	now := payrollLine{Running: l.Running}
	now.keep(e)
	for _, x := range [][2]any{{had, has}, {l.Unadded, now.Unadded}} {
		a, err := json.Marshal(x[0])
		if err != nil {
			return false, err
		}
		b, err := json.Marshal(x[1])
		if err != nil || !bytes.Equal(a, b) {
			return true, err
		}
	}
	if was, is := l.Input.Registered, e.registered; was != nil && is != nil {
		other := func(a, b vn.Place) bool { return a.Here != b.Here || (a.By == vn.Suggested) != (b.By == vn.Suggested) }
		if _, may := l.takes(vn.PersonalAllowances); may && other(was.Personal, is.Personal) {
			return true, nil
		}
		if _, may := l.takes(vn.Dependants); may && other(was.Dependents, is.Dependents) {
			return true, nil
		}
	}
	for _, f := range earlierFacts(p) {
		if l.Earlier[f.key()] != e.earlier[f.key()] && slices.ContainsFunc(l.Why, func(d decision) bool { return d.Why.Asks(f.ID) }) {
			return true, nil
		}
	}
	return false, nil
}

// unplaced are the deductions a line takes, or leaves, and the insurance, without anyone having said
// where they are registered.
func (l payrollLine) unplaced() []string {
	var out []string
	if slices.ContainsFunc(l.Why, l.assumes) {
		out = append(out, insurancePlace)
	}
	r := l.Input.Registered
	if r == nil {
		return out
	}
	for fact, p := range map[string]vn.Place{vn.PersonalAllowances: r.Personal, vn.Dependants: r.Dependents} {
		if _, may := l.takes(fact); may && p.By == vn.Suggested {
			out = append(out, placeOf[fact])
		}
	}
	return out
}

// ledgerMoved reports whether the other payrolls of its people say something else than when a
// payroll was computed, as far as its amounts turn on it.
func ledgerMoved(ctx context.Context, b payrollBasis, payroll int64) (bool, error) {
	ids := make([]int64, len(b.Employees))
	for i, e := range b.Employees {
		ids[i] = e.ID
	}
	l, err := readLedger(ctx, b.policy, b.LegalEntity, payroll, b.period(), ids)
	if err != nil || l == nil {
		return false, err
	}
	rows, err := store.PayrollLines.Run(ctx, payroll)
	if err != nil {
		return false, err
	}
	for _, r := range rows {
		line, err := openLine(ctx, r.Data)
		if err != nil {
			return false, err
		}
		e, err := l.entry(ctx, r.EmployeeID)
		if err != nil {
			return false, err
		}
		if moved, err := e.moved(b.policy, line); err != nil || moved {
			return moved, err
		}
	}
	return false, nil
}

// addsUpTo is the last day of the windows the rules add payments up in.
func (l *ledger) addsUpTo() pgtype.Date {
	if l == nil || len(l.open) == 0 {
		return pgtype.Date{}
	}
	last := ""
	for _, o := range l.open {
		last = max(last, o.To)
	}
	return platform.NullDate(&last)
}

// used are the payrolls the lines were computed on top of.
func used(entries []entry, lines []payrollLine) []payrollSource {
	seen := map[int64]payrollSource{}
	for i, e := range entries {
		for j, p := range e.from {
			if lines[i].adds(e.before.Prior[j]) {
				of := payrollType
				if p.opening {
					of = openingType
				}
				seen[p.ID] = payrollSource{DocType: of, DocID: p.ID, Version: p.Version}
			}
		}
	}
	var out []payrollSource
	for _, id := range slices.Sorted(maps.Keys(seen)) {
		out = append(out, seen[id])
	}
	return out
}

// auditLedger records whose pay and statements were opened to get there.
func (s *Service) auditLedger(ctx context.Context, l *ledger) error {
	for _, p := range l.payments {
		if len(p.lines) == 0 {
			continue
		}
		if err := s.d.Audit.RecordFor(ctx, "hrm.payroll_lines_viewed", audit.Ref{Type: payrollType, ID: p.ID}, nil); err != nil {
			return err
		}
	}
	openings := map[int64]bool{}
	for _, x := range l.opened {
		openings[x.of.ID] = true
	}
	for _, id := range slices.Sorted(maps.Keys(openings)) {
		if err := s.d.Audit.RecordFor(ctx, "hrm.payroll_lines_viewed", audit.Ref{Type: openingType, ID: id}, nil); err != nil {
			return err
		}
	}
	for _, id := range slices.Compact(slices.Sorted(slices.Values(l.stated))) {
		if err := s.d.Audit.RecordFor(ctx, "hrm.employee_facts_viewed", audit.Ref{Type: employeeType, ID: id}, nil); err != nil {
			return err
		}
	}
	return nil
}

// explain names the payrolls that keep one from being computed.
func explain(err error, entries []entry) error {
	c, ok := errors.AsType[*pay.CaseError](err)
	if !ok || entries == nil {
		return err
	}
	u, ok := errors.AsType[*pay.Unsupported](err)
	if !ok {
		return err
	}
	says := map[string]*platform.Error{pay.AccumulationOrder: ErrPaidLater, pay.PolicyChangesWithinWindow: ErrWindowPolicyChanged}[u.Code]
	if says == nil {
		return err
	}
	at := entries[c.Case : c.Case+1]
	if u.Code == pay.AccumulationOrder {
		at = entries // the first person refused is not always the one paid last
	}
	numbers, last := []string{}, ""
	for _, e := range at {
		for i, k := range e.before.Prior {
			// From is the first payment in the way: those after it are too.
			if k.Element == c.Element && (u.Code != pay.AccumulationOrder || k.On >= u.From) {
				numbers, last = append(numbers, e.from[i].Number), max(last, k.On)
			}
		}
	}
	out := ofPayrolls(says, numbers)
	out.Params["date"] = last // the first day this one may be paid on, after those in the way
	return out
}

func ofPayrolls(e *platform.Error, numbers []string) *platform.Error {
	return &platform.Error{Status: e.Status, Code: e.Code, Params: map[string]any{"payrolls": strings.Join(slices.Compact(slices.Sorted(slices.Values(numbers))), ", ")}}
}
