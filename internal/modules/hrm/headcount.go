package hrm

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

var (
	// What the legal entity pays turns on how many people it insured in earlier months, and
	// nothing tells of some; params: months.
	ErrHeadcountMissing = &platform.Error{Status: http.StatusConflict, Code: "headcount_missing"}
	// A closed month would come to another rate by what is known now; params: months.
	ErrHeadcountChanged = &platform.Error{Status: http.StatusConflict, Code: "headcount_changed"}
	// A closed payroll counted the month's people: it is what counts.
	ErrHeadcountCounted = &platform.Error{Status: http.StatusConflict, Code: "headcount_counted"}
)

const headcountAAD = "hrm.payrolls.headcount"

// headcount is how many people a legal entity insured in a month, by the narrowest and the widest
// count, and what it was by them.
type headcount struct {
	Least int `json:"least"`
	Most  int `json:"most"`
	// Classes is the legal entity's class by classification; History tells that it turned on
	// earlier months.
	Classes map[string]string `json:"classes,omitempty"`
	History bool              `json:"history,omitempty"`
}

// closedMonth is a closed payroll that counted its people.
type closedMonth struct {
	headcount
	id     int64
	number string
	at     pay.Period
}

// entityMonths is what is known of a legal entity's months, by their first day.
type entityMonths struct {
	closed  map[string]closedMonth
	stated  map[string]store.LegalEntityMonthsRow // the last count stated
	settled map[int64]string                      // by closed payroll, the classes it was put right for
}

// monthsOf reads what is known of a legal entity's months.
func monthsOf(ctx context.Context, entity int64) (entityMonths, error) {
	out := entityMonths{closed: map[string]closedMonth{}, stated: map[string]store.LegalEntityMonthsRow{}, settled: map[int64]string{}}
	rows, err := store.LegalEntityPayrolls.Run(ctx, entity)
	if err != nil {
		return out, err
	}
	for _, r := range rows {
		raw, err := platform.Decrypt(ctx, headcountAAD, r.Headcount)
		if err != nil {
			return out, err
		}
		m := closedMonth{id: r.ID, number: r.Number, at: pay.Period{Start: *platform.DatePtr(r.PeriodStart), End: *platform.DatePtr(r.PeriodEnd), PayDate: *platform.DatePtr(r.PayDate)}}
		if err := json.Unmarshal(raw, &m.headcount); err != nil {
			return out, err
		}
		out.closed[m.at.Start] = m
	}
	said, err := store.LegalEntityMonths.Run(ctx, entity)
	for _, r := range said {
		if r.PayrollID.Valid {
			out.settled[r.PayrollID.Int64] = r.Classes.String
		} else {
			out.stated[*platform.DatePtr(r.Month)] = r
		}
	}
	return out, err
}

// count is a month's, from its closed payroll, else as stated.
func (m entityMonths) count(month string) (headcount, bool) {
	if c, ok := m.closed[month]; ok {
		return c.headcount, true
	}
	if s, ok := m.stated[month]; ok {
		return headcount{Least: int(s.Least.Int32), Most: int(s.Most.Int32)}, true
	}
	return headcount{}, false
}

// employer is what a policy may ask of a legal entity in a period.
type employer struct {
	choices map[string]string
	facts   map[string]decimal.Decimal
	formed  string // the first month since it was formed, empty when not known
	// Its class may turn on how many people it insured in the months since then.
	history bool
	missing []string // those of which nothing tells
}

// employerIn is what a policy may ask of a legal entity in a period, but for the people of the
// period itself. months is what is known of the earlier ones, read when needed if nil; assume gives
// the count of one nothing tells of, in a simulation.
func employerIn(ctx context.Context, p *pay.Policy, entity int64, at pay.Period, months *entityMonths, assume func(month string) (headcount, bool)) (employer, error) {
	e := employer{choices: map[string]string{}, facts: map[string]decimal.Decimal{}}
	for _, q := range p.Questions() {
		a, o, err := answerOn(ctx, entity, q, at.Start)
		if err != nil {
			return e, err
		}
		if o == nil {
			continue // on trial, as the usual case
		}
		choices, numbers := q.Says(*a, at)
		maps.Copy(e.choices, choices)
		for id, n := range numbers {
			e.facts[id] = decimal.NewFromInt(int64(n))
		}
		if a.Kind == pay.Formed && a.Date != "" {
			e.formed = a.Date[:7] + "-01"
		}
	}
	if e.formed == "" {
		return e, nil
	}
	// A legal entity of one person asks about the months before if any does.
	probe, err := e.classed(p, headcount{Least: 1, Most: 1})
	if err != nil || !probe.History {
		return e, err
	}
	e.history = true
	if months == nil {
		read, err := monthsOf(ctx, entity)
		if err != nil {
			return e, err
		}
		months = &read
	}
	var peak headcount
	for m := e.formed; m < at.Start; m = nextMonth(m) {
		c, ok := months.count(m)
		if !ok && assume != nil {
			c, ok = assume(m)
		}
		if !ok {
			e.missing = append(e.missing, m)
		}
		peak.Least, peak.Most = max(peak.Least, c.Least), max(peak.Most, c.Most)
	}
	if e.missing == nil {
		e.facts["insured_peak"], e.facts["insured_peak_sure"] = decimal.NewFromInt(int64(peak.Most)), decimal.NewFromInt(int64(peak.Least))
	}
	return e, nil
}

func nextMonth(month string) string { return dayOf(month).AddDate(0, 1, 0).Format(time.DateOnly) }

// with is the employer with the people of the period counted.
func (e employer) with(c headcount) employer {
	e.facts = maps.Clone(e.facts)
	e.facts["insured_count"], e.facts["insured_sure"] = decimal.NewFromInt(int64(c.Most)), decimal.NewFromInt(int64(c.Least))
	return e
}

// classed is a count with what a policy makes of the employer by it. A class the law leaves open,
// or that rests on what nobody stated, is marked.
func (e employer) classed(p *pay.Policy, c headcount) (headcount, error) {
	e = e.with(c)
	c.Classes, c.History = map[string]string{}, false
	for _, x := range p.Resolved().Classifications {
		if x.Owner != pay.OfLegalEntity {
			continue
		}
		value, why, err := p.Classify(x.ID, pay.Case{Choices: e.choices, Facts: e.facts})
		if err != nil {
			return c, err
		}
		if len(why.Open(x.ID)) > 0 {
			value += openMark
		}
		c.Classes[x.ID] = value
		c.History = c.History || slices.ContainsFunc(why.Asked, func(a pay.Asked) bool { return strings.HasPrefix(a.What, "insured_peak") })
	}
	return c, nil
}

const openMark = "?"

func (c headcount) classes() string {
	var out []string
	for _, id := range slices.Sorted(maps.Keys(c.Classes)) {
		out = append(out, id+"="+c.Classes[id])
	}
	return strings.Join(out, " ")
}

// tell gives an input what the policy asks of the employer.
func (e employer) tell(p *pay.Policy, x *vn.PayInput) {
	said := vn.Stated{}
	if x.Stated != nil {
		said = *x.Stated
	}
	said.Facts, said.Choices = maps.Clone(said.Facts), maps.Clone(said.Choices)
	if said.Facts == nil {
		said.Facts = map[string]decimal.Decimal{}
	}
	if said.Choices == nil {
		said.Choices = map[string]string{}
	}
	for id, v := range e.facts {
		if p.Asks(id) {
			said.Facts[id] = v
		}
	}
	for id, v := range e.choices {
		if p.Asks(id) {
			said.Choices[id] = v
		}
	}
	x.Stated = &said
}

// asksEmployer tells that a policy turns on what the legal entity is.
func asksEmployer(p *pay.Policy) bool {
	return slices.ContainsFunc(p.Resolved().Classifications, func(c pay.Classification) bool { return c.Owner == pay.OfLegalEntity })
}

// counted counts the people of inputs under a policy: last is the last day of each under the
// contract the month goes by, empty without one.
func counted(ctx context.Context, p *pay.Policy, in []vn.PayInput, ids []int64, last []string, end string) (headcount, error) {
	rows, err := store.PeopleOf.Run(ctx, ids)
	if err != nil {
		return headcount{}, err
	}
	person := map[int64]int64{}
	for _, r := range rows {
		person[r.Profile] = r.Person
	}
	who := make([]vn.Worker, len(ids))
	for i, id := range ids {
		who[i] = vn.Worker{Person: person[id], Employed: last[i] != "", Last: last[i] == end}
	}
	var c headcount
	c.Least, c.Most, err = vn.Headcount(p, in, who)
	return c, err
}

// entityBasis is what the rules were told of the legal entity, but for the people of the period
// itself, who come from the rest of the basis.
type entityBasis struct {
	Choices map[string]string          `json:"choices,omitempty"`
	Facts   map[string]decimal.Decimal `json:"facts,omitempty"`
}

// tellEmployer counts the people of a payroll's inputs and gives each input what the policy asks
// of the legal entity. It returns the count to keep, sealed; nil when the policy asks nothing.
func (s *Service) tellEmployer(ctx context.Context, b payrollBasis, in []vn.PayInput, last []string) ([]byte, error) {
	if b.Entity == nil {
		return nil, nil
	}
	ids := make([]int64, len(b.Employees))
	for i, e := range b.Employees {
		ids[i] = e.ID
	}
	c, err := s.monthCount(ctx, b, in, ids, last)
	if err != nil {
		return nil, err
	}
	if c, err = b.employer.classed(b.policy, c); err != nil {
		return nil, err
	}
	e := b.employer.with(c)
	for i := range in {
		e.tell(b.policy, &in[i])
	}
	raw, err := json.Marshal(c)
	return platform.Encrypt(ctx, headcountAAD, raw), err
}

// answerOn is the legal entity's answer to a question on a day, and the option it still gives; nil
// without one, and no option when it has to be given again.
func answerOn(ctx context.Context, entity int64, q pay.Question, day string) (*pay.Answer, *pay.Option, error) {
	raw, err := store.LegalEntityFactOn.Run(ctx, store.LegalEntityFactOnParams{LegalEntityID: entity, Key: vn.LegalKey(q.ID, ""), OnDate: platform.NullDate(&day)})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var a pay.Answer
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, nil, err
	}
	return &a, q.Standing(a), nil
}

// monthDrift is a closed month whose class would be another by what is known now.
type monthDrift struct {
	closedMonth
	policy *pay.Policy
	now    employer
	is     headcount
}

// drifts are the closed months of a legal entity, before a day if any, that come to another class
// now: an earlier month was closed again or stated otherwise after them. One put right outside for
// the class it has now is none.
func drifts(ctx context.Context, r policyRules, entity int64, region string, months entityMonths, before string) ([]monthDrift, error) {
	var out []monthDrift
	for _, start := range slices.Sorted(maps.Keys(months.closed)) {
		m := months.closed[start]
		if !m.History || m.Most == 0 || before != "" && start >= before {
			continue
		}
		p, err := r.resolve(m.at, region)
		if err != nil {
			return nil, err
		}
		if !asksEmployer(p) {
			continue
		}
		e, err := employerIn(ctx, p, entity, m.at, &months, nil)
		if err != nil {
			return nil, err
		}
		if e.missing != nil {
			continue // an earlier payroll was cancelled: its month is waited for first
		}
		is, err := e.classed(p, m.headcount)
		if err != nil {
			return nil, err
		}
		if maps.Equal(is.Classes, m.Classes) || months.settled[m.id] == is.classes() {
			continue
		}
		out = append(out, monthDrift{closedMonth: m, policy: p, now: e.with(m.headcount), is: is})
	}
	return out, nil
}

// driftCost is what a closed payroll would cost the employer more, or less, by its class of now; nil
// when the rules in force cannot price what it kept. Both sides go by them, so that only the class
// sets them apart.
func (s *Service) driftCost(ctx context.Context, d monthDrift, entity int64) (*int64, error) {
	rows, err := store.PayrollLines.Run(ctx, d.id)
	if err != nil {
		return nil, err
	}
	of, err := store.GetPayroll.Run(ctx, d.id)
	if err != nil {
		return nil, err
	}
	for _, id := range of.Settled {
		more, err := store.PayrollLines.Run(ctx, id)
		if err != nil {
			return nil, err
		}
		rows = append(rows, more...)
	}
	mode, err := s.d.Setting.RoundingOf(ctx, entity)
	if err != nil {
		return nil, err
	}
	was, now := make([]vn.PayInput, len(rows)), make([]vn.PayInput, len(rows))
	for i, r := range rows {
		l, err := openLine(ctx, r.Data)
		if err != nil {
			return nil, err
		}
		was[i] = l.Input
	}
	if asksPayDay(d.policy) || len(d.policy.Open()) > 0 {
		if was, err = s.paidDayAgain(ctx, d, entity, rows, was); err != nil {
			return nil, err
		}
	}
	for i := range was {
		now[i] = was[i]
		d.now.tell(d.policy, &now[i])
	}
	before, err := vn.Calc(d.policy, mode, was)
	if err != nil {
		_, err = problemOf(err)
		return nil, err
	}
	after, err := vn.Calc(d.policy, mode, now)
	if err != nil {
		_, err = problemOf(err)
		return nil, err
	}
	var out int64
	for i := range after {
		out += after[i].Cost - before[i].Cost
	}
	return &out, nil
}

// paidDayAgain gives a closed payroll's inputs what the rules in force ask of the pay date, which
// those it was computed by may not have. What it kept of the period stays.
func (s *Service) paidDayAgain(ctx context.Context, d monthDrift, entity int64, rows []store.PayrollLinesRow, in []vn.PayInput) ([]vn.PayInput, error) {
	read := map[sensitiveRead]bool{}
	again, _, err := s.restated(ctx, d.policy, entity, d.id, d.at, d.at, rows, in, read)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(in)
	for i, x := range again {
		out[i].StatedOnPayDate, out[i].Before, out[i].Registered, out[i].Dependents, out[i].UnusedLeave = x.StatedOnPayDate, x.Before, x.Registered, x.Dependents, x.UnusedLeave
	}
	return out, s.auditReads(ctx, read)
}

// auditReads records what sensitive data was opened, in a fixed order.
func (s *Service) auditReads(ctx context.Context, read map[sensitiveRead]bool) error {
	if len(read) == 0 {
		return nil
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		for _, r := range slices.SortedFunc(maps.Keys(read), func(a, b sensitiveRead) int {
			return cmp.Or(cmp.Compare(a.action, b.action), cmp.Compare(a.of.ID, b.of.ID))
		}) {
			if err := s.d.Audit.RecordFor(ctx, r.action, r.of, nil); err != nil {
				return err
			}
		}
		return nil
	})
}

// requireMonths refuses a payroll while a closed month before it has come to another class.
func (s *Service) requireMonths(ctx context.Context, p store.GetPayrollRow) error {
	all, err := s.driftsBefore(ctx, p)
	if err != nil || len(all) == 0 {
		return err
	}
	months := make([]string, len(all))
	for i, d := range all {
		months[i] = d.at.Start
	}
	return ofMonths(ErrHeadcountChanged, months)
}

// ofMonths names the months, given by their first day, an error is about.
func ofMonths(e *platform.Error, starts []string) error {
	return &platform.Error{Status: e.Status, Code: e.Code, Params: map[string]any{"months": monthNames(starts)}}
}

func monthNames(starts []string) []string {
	out := make([]string, len(starts))
	for i, m := range starts {
		out[i] = m[:7]
	}
	return out
}

// driftsBefore are the closed months before a payroll that come to another class now; none for a
// separate one, which counts nobody, nor for a leaving payment, whose person is owed the same.
func (s *Service) driftsBefore(ctx context.Context, p store.GetPayrollRow) ([]monthDrift, error) {
	if p.Kind != payrollMonthly {
		return nil, nil
	}
	months, err := monthsOf(ctx, p.LegalEntityID)
	if err != nil || len(months.closed) == 0 {
		return nil, err
	}
	r, region, err := s.rulesOf(ctx, p.LegalEntityID)
	if err != nil {
		return nil, err
	}
	return drifts(ctx, r, p.LegalEntityID, region, months, *platform.DatePtr(p.PeriodStart))
}

// rulesOf are the rules in force, and the wage region of a legal entity to read them for.
func (s *Service) rulesOf(ctx context.Context, entity int64) (policyRules, string, error) {
	r, err := s.readPolicy(ctx)
	if err != nil {
		return r, "", err
	}
	region, err := s.d.Setting.GetFor(ctx, entity, SettingWageRegion)
	return r, region, err
}

// missingMonths are those before a payroll nothing tells how many people were insured in, and its
// legal entity's class turns on.
func (s *Service) missingMonths(ctx context.Context, p store.GetPayrollRow) ([]string, error) {
	r, region, err := s.rulesOf(ctx, p.LegalEntityID)
	if err != nil {
		return nil, err
	}
	at := periodOf(p.Kind, p.PeriodStart, p.PeriodEnd, p.PayDate)
	policy, err := r.resolve(at, region)
	if err != nil {
		return nil, err
	}
	e, err := employerIn(ctx, policy, p.LegalEntityID, at, nil, nil)
	return e.missing, err
}

// watchedMonths are a legal entity's months whose people its class turns on, or did when their
// payroll closed, with those that have come to another class.
func (s *Service) watchedMonths(ctx context.Context, r policyRules, entity int64) ([]LegalEntityMonth, []monthDrift, error) {
	out := []LegalEntityMonth{}
	if r.bundle.AskedFrom("insured_peak") == "" {
		return out, nil, nil
	}
	region, err := s.d.Setting.GetFor(ctx, entity, SettingWageRegion)
	if err != nil {
		return out, nil, err
	}
	months, err := monthsOf(ctx, entity)
	if err != nil {
		return out, nil, err
	}
	moved, err := drifts(ctx, r, entity, region, months, "")
	if err != nil {
		return out, nil, err
	}
	next, err := s.nextPayrollMonth(ctx, entity)
	if err != nil {
		return out, nil, err
	}
	seen := map[string]bool{}
	for m, c := range months.closed {
		if c.History {
			seen[m] = true
		}
	}
	for _, q := range r.bundle.Questions {
		a, o, err := answerOn(ctx, entity, q, next)
		if err != nil {
			return out, nil, err
		}
		if o == nil || a.Kind != pay.Formed || a.Date == "" {
			continue
		}
		for m := a.Date[:7] + "-01"; m < next; m = nextMonth(m) {
			// The first payroll after a month is the one to ask about it.
			at := monthPeriodOf(max(nextMonth(m), q.From[:7]+"-01"))
			p, err := r.resolve(at, region)
			if err != nil {
				return out, nil, err
			}
			e, err := employerIn(ctx, p, entity, at, &months, nil)
			if err != nil {
				return out, nil, err
			}
			if !e.history {
				break
			}
			seen[m] = true
		}
	}
	sensitive, err := s.allowed(ctx, PermSensitive, entity)
	if err != nil {
		return out, nil, err
	}
	for _, m := range slices.Sorted(maps.Keys(seen)) {
		row := LegalEntityMonth{Month: m[:7], Source: "missing"}
		if c, ok := months.closed[m]; ok {
			row.Source, row.PayrollID, row.PayrollNumber = "payroll", &c.id, &c.number
			row.Changed = slices.ContainsFunc(moved, func(d monthDrift) bool { return d.id == c.id })
			if sensitive {
				row.Least, row.Most = &c.Least, &c.Most
			}
		} else if x, ok := months.stated[m]; ok {
			row.Source, row.Least, row.Most = "stated", new(int(x.Least.Int32)), new(int(x.Most.Int32))
			row.Basis, row.ConfirmedBy, row.ConfirmedAt = &x.Basis, &x.ConfirmedBy, platform.Instant(x.ConfirmedAt)
		}
		out = append(out, row)
	}
	return out, moved, nil
}

// monthPeriodOf is a whole month paid on its last day, by its first.
func monthPeriodOf(start string) pay.Period {
	end := dayOf(start).AddDate(0, 1, -1).Format(time.DateOnly)
	return pay.Period{Start: start, End: end, PayDate: end}
}

// nextPayrollMonth is the latest month a legal entity has a monthly payroll of, or this one.
func (s *Service) nextPayrollMonth(ctx context.Context, entity int64) (string, error) {
	last, err := store.LastPayrollMonth.Run(ctx, entity)
	if err != nil {
		return "", err
	}
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return "", err
	}
	month := (*platform.DatePtr(today))[:7] + "-01"
	if last.Valid {
		month = max(month, *platform.DatePtr(last))
	}
	return month, nil
}

// StateLegalEntityMonth records what someone says of a month a legal entity's class turns on: how
// many people it insured, where no closed payroll tells, or, without a count, that a closed payroll
// that has come to another class was put right outside.
func (s *Service) StateLegalEntityMonth(ctx context.Context, in LegalEntityMonthInput) error {
	if err := s.d.IAM.RequireTenantWide(ctx, "hrm", PermPolicyEdit); err != nil {
		return err
	}
	invalid := func(field string) error {
		return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_request", Params: map[string]any{"fields": []string{field}}}
	}
	if in.Basis = strings.TrimSpace(in.Basis); in.Basis == "" {
		return invalid("basis")
	}
	if in.Least == nil && in.Most != nil {
		return invalid("least")
	}
	if in.Least != nil && (in.Most == nil || *in.Most < *in.Least) {
		return invalid("most")
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		if err := s.checkLegalEntity(ctx, in.LegalEntityID); err != nil {
			return err
		}
		// None of its payrolls closes meanwhile.
		if err := store.EnsurePayrollLock.Run(ctx, in.LegalEntityID); err != nil {
			return err
		}
		if err := store.LockPayrollLock.Run(ctx, in.LegalEntityID); err != nil {
			return err
		}
		r, err := s.readPolicy(ctx)
		if err != nil {
			return err
		}
		rows, moved, err := s.watchedMonths(ctx, r, in.LegalEntityID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(rows, func(m LegalEntityMonth) bool { return m.Month == in.Month })
		if i < 0 || in.Most == nil && !rows[i].Changed {
			return invalid("month")
		}
		start := pgDate(dayOf(in.Month + "-01"))
		actor, _ := platform.ActorFrom(ctx)
		if in.Most == nil {
			d := moved[slices.IndexFunc(moved, func(d monthDrift) bool { return d.id == *rows[i].PayrollID })]
			if err := store.SettleHeadcount.Run(ctx, store.SettleHeadcountParams{LegalEntityID: in.LegalEntityID, Month: start, PayrollID: d.id, Classes: d.is.classes(),
				Basis: in.Basis, ConfirmedBy: actor}); err != nil {
				return err
			}
			return s.d.Audit.Record(ctx, "hrm.legal_entity_month_settled", map[string]any{"legal_entity": in.LegalEntityID, "month": in.Month, "payroll": d.id})
		}
		if rows[i].Source == "payroll" {
			return ErrHeadcountCounted
		}
		if err := store.StateHeadcount.Run(ctx, store.StateHeadcountParams{LegalEntityID: in.LegalEntityID, Month: start, Least: int32(*in.Least), Most: int32(*in.Most),
			Basis: in.Basis, ConfirmedBy: actor}); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, "hrm.legal_entity_headcount_stated", map[string]any{"legal_entity": in.LegalEntityID, "month": in.Month, "least": *in.Least, "most": *in.Most})
	})
}

// ofHistory tells that what is open is how many people were insured in earlier months.
func ofHistory(key string) bool { return key == "insured_peak" || key == "insured_peak_sure" }

// entityStanding tells what a payroll made of its legal entity, and until it is posted, which
// earlier months it waits for.
func (s *Service) entityStanding(ctx context.Context, p store.GetPayrollRow, status record.Status, why reasons, lines []payrollLine, salary, sensitive bool) (*EntityStanding, error) {
	if p.Headcount == nil {
		return nil, nil
	}
	raw, err := platform.Decrypt(ctx, headcountAAD, p.Headcount)
	if err != nil {
		return nil, err
	}
	var c headcount
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, err
	}
	out := &EntityStanding{Classes: []EntityClass{}, MissingMonths: []string{}, ChangedMonths: []ChangedMonth{}}
	if salary && sensitive {
		out.Least, out.Most = &c.Least, &c.Most
	}
	for _, x := range why.resolved.Classifications {
		value := strings.TrimSuffix(c.Classes[x.ID], openMark)
		if x.Owner != pay.OfLegalEntity || value == x.Otherwise || c.Most == 0 {
			continue
		}
		if i := slices.IndexFunc(x.Values, func(v pay.Choice) bool { return v.ID == value }); i >= 0 {
			out.Classes = append(out.Classes, EntityClass{Name: nameIn(x.Names, why.locale), Value: nameIn(x.Values[i].Names, why.locale)})
		}
	}
	if status != record.Draft && status != record.PendingApproval {
		return out, nil
	}
	if slices.ContainsFunc(lines, func(l payrollLine) bool { return slices.ContainsFunc(l.open(), ofHistory) }) {
		missing, err := s.missingMonths(ctx, p)
		if err != nil {
			return nil, err
		}
		out.MissingMonths = monthNames(missing)
	}
	all, err := s.driftsBefore(ctx, p)
	if err != nil {
		return nil, err
	}
	for _, d := range all {
		m := ChangedMonth{Month: d.at.Start[:7], PayrollID: d.id, Number: d.number}
		if salary {
			if m.Cost, err = s.driftCost(ctx, d, p.LegalEntityID); err != nil {
				return nil, err
			}
		}
		out.ChangedMonths = append(out.ChangedMonths, m)
	}
	return out, nil
}

// LegalEntityMonth is what is known of how many people a legal entity insured in a month its rate
// turns on.
type LegalEntityMonth struct {
	Month  string `json:"month"`
	Source string `json:"source" enum:"payroll,stated,missing" doc:"missing: nothing tells, and later payrolls are not sent until someone states it"`
	// Of a closed payroll, null without hrm.employee.sensitive: among few people a count tells of one.
	Least         *int    `json:"least" doc:"Insured here for sure, by any way of counting"`
	Most          *int    `json:"most" doc:"Everyone who may count"`
	PayrollID     *int64  `json:"payroll_id"`
	PayrollNumber *string `json:"payroll_number"`
	Changed       bool    `json:"changed" doc:"The closed payroll would come to another rate now: cancel it and compute again, or state that it was put right"`
	Basis         *string `json:"basis"`
	ConfirmedBy   *string `json:"confirmed_by"`
	ConfirmedAt   *string `json:"confirmed_at" format:"date-time"`
}

// LegalEntityMonthInput states a count, or without one that a closed payroll was put right.
type LegalEntityMonthInput struct {
	LegalEntityID int64  `json:"legal_entity_id"`
	Month         string `json:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$"`
	Least         *int   `json:"least,omitempty" nullable:"true" minimum:"0" maximum:"1000000" doc:"With most, or neither"`
	Most          *int   `json:"most,omitempty" nullable:"true" minimum:"0" maximum:"1000000"`
	Basis         string `json:"basis" maxLength:"500" doc:"The document it rests on"`
}

// EntityStanding is what a payroll made of its legal entity.
type EntityStanding struct {
	Classes []EntityClass `json:"classes" nullable:"false" doc:"What it is other than ordinary"`
	// Null without hrm.salary.view and hrm.employee.sensitive.
	Least *int `json:"least" doc:"People insured here for sure, by any way of counting"`
	Most  *int `json:"most" doc:"Everyone who may count"`
	// Until it is posted.
	MissingMonths []string       `json:"missing_months" nullable:"false" doc:"YYYY-MM: nothing tells how many people were insured, which the amounts turn on"`
	ChangedMonths []ChangedMonth `json:"changed_months" nullable:"false" doc:"Closed months that come to another rate by what is known now: the payroll is not sent before each is redone or stated as put right"`
}

type EntityClass struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type ChangedMonth struct {
	Month     string `json:"month" doc:"YYYY-MM"`
	PayrollID int64  `json:"payroll_id"`
	Number    string `json:"number"`
	Cost      *int64 `json:"cost" doc:"What it would cost the employer more, or less; null without hrm.salary.view"`
}
