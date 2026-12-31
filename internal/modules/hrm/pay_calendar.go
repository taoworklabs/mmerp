package hrm

import (
	"cmp"
	"context"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// What becomes of a pay day the legal entity does not work on.
const (
	payEarlier = "earlier"
	payLater   = "later"
	payKept    = "keep"
)

const isoMonth = "2006-01"

// PayDayRule says when a legal entity pays its monthly payrolls, from a period on.
type PayDayRule struct {
	FromMonth string `json:"from_month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" doc:"The first period it holds for, YYYY-MM"`
	PayDayRuleInput
}

type PayDayRuleInput struct {
	MonthsAfter int    `json:"months_after" minimum:"0" maximum:"2" doc:"How many months after the period"`
	Day         *int   `json:"day" minimum:"1" maximum:"31" doc:"Null for the month's last day, which one past it is taken as too"`
	WhenOff     string `json:"when_off" enum:"earlier,later,keep" doc:"Which way it moves from a day not worked; never out of its month, since income tax goes by that"`
}

// PayDayInput is the day one period is paid on instead of what the rule gives.
type PayDayInput struct {
	PayDate string `json:"pay_date" format:"date"`
	Reason  string `json:"reason" minLength:"1" maxLength:"500"`
}

// PayPeriod is a period and when it is paid.
type PayPeriod struct {
	Month   string  `json:"month" doc:"YYYY-MM"`
	PayDate *string `json:"pay_date" format:"date" doc:"By the calendar; null before its first rule"`
	// Of a day the rule moved: which it was, and why.
	MovedFrom *string `json:"moved_from" format:"date"`
	MovedBy   *string `json:"moved_by" enum:"weekly_off,holiday"`
	Reason    *string `json:"reason" doc:"Of a day set for this period; null when the rule gives it"`
	// Its monthly payroll, the one that closed it or the last made.
	Payroll *PeriodPayroll `json:"payroll"`
	// Both go by the payroll's own pay date where there is one.
	SharesMonthWith []string `json:"shares_month_with" nullable:"false" doc:"Other periods paid in the same month, YYYY-MM: their income is taxed together, with the deductions of one month"`
	UnpaidBefore    []string `json:"unpaid_before" nullable:"false" doc:"Months since the previous period's pay day in which no monthly payroll is paid, YYYY-MM: unless something else is, their deductions go unused"`
}

type PeriodPayroll struct {
	ID      int64  `json:"id"`
	Number  string `json:"number"`
	Status  string `json:"status" enum:"draft,pending_approval,posted"`
	PayDate string `json:"pay_date" format:"date"`
}

// PayCalendar is when a legal entity pays the periods of a year.
type PayCalendar struct {
	Rules   []PayDayRule `json:"rules" nullable:"false"`
	Periods []PayPeriod  `json:"periods" nullable:"false"`
	// Without a rule: what its last closed payroll went by. It counts once saved.
	Suggested *PayDayRule `json:"suggested"`
	// Years its days fall in that have no holiday entered: a day may turn out to be one.
	NoHolidays     []int    `json:"no_holidays" nullable:"false"`
	AllowedActions []string `json:"allowed_actions" nullable:"false"` // manage
}

// PayDateSuggestion is the pay date to start a monthly payroll with.
type PayDateSuggestion struct {
	PayDate string `json:"pay_date" format:"date"`
	From    string `json:"from" enum:"calendar,last_payroll,month_end"`
}

// payDays works out when periods are paid.
type payDays struct {
	rules []PayDayRule
	own   map[string]PayDayInput // by month
	days  calendar
}

// readPayCalendar reads the pay calendar of a legal entity for the periods from one month to another.
func readPayCalendar(ctx context.Context, entity int64, from, to time.Time) (payDays, error) {
	all, err := readPayCalendars(ctx, []int64{entity}, from, to)
	return all[entity], err
}

// readPayCalendars reads those of several; one that says nothing is not in it.
func readPayCalendars(ctx context.Context, entities []int64, from, to time.Time) (map[int64]payDays, error) {
	rules, err := store.PayDayRules.Run(ctx, entities)
	if err != nil {
		return nil, err
	}
	out := map[int64]payDays{}
	for _, r := range rules {
		p := out[r.LegalEntityID]
		p.rules = append(p.rules, PayDayRule{FromMonth: r.FromPeriod.Time.Format(isoMonth),
			PayDayRuleInput: PayDayRuleInput{MonthsAfter: int(r.MonthsAfter), Day: intPtr(r.Day), WhenOff: r.WhenOff}})
		out[r.LegalEntityID] = p
	}
	own, err := store.PayDays.Run(ctx, entities)
	if err != nil {
		return nil, err
	}
	for _, d := range own {
		p := out[d.LegalEntityID]
		if p.own == nil {
			p.own = map[string]PayDayInput{}
		}
		p.own[d.PeriodStart.Time.Format(isoMonth)] = PayDayInput{PayDate: *platform.DatePtr(d.PayDate), Reason: d.Reason}
		out[d.LegalEntityID] = p
	}
	for id, p := range out {
		// The latest rule pays two months after.
		if p.days, err = workCalendar(ctx, id, from.Format(time.DateOnly), to.AddDate(0, 3, -1).Format(time.DateOnly)); err != nil {
			return nil, err
		}
		out[id] = p
	}
	return out, nil
}

func intPtr(v pgtype.Int2) *int {
	if !v.Valid {
		return nil
	}
	return new(int(v.Int16))
}

// of is when the period that starts on a day is paid; PayDate is nil when the calendar does not say.
func (p payDays) of(period time.Time) PayPeriod {
	month := period.Format(isoMonth)
	out := PayPeriod{Month: month, SharesMonthWith: []string{}, UnpaidBefore: []string{}}
	if d, ok := p.own[month]; ok {
		out.PayDate, out.Reason = &d.PayDate, &d.Reason
		return out
	}
	r := p.rule(month)
	if r == nil {
		return out
	}
	first := period.AddDate(0, r.MonthsAfter, 0)
	last := first.AddDate(0, 1, -1)
	day := last
	if r.Day != nil && *r.Day < last.Day() {
		day = first.AddDate(0, 0, *r.Day-1)
	}
	paid := p.days.payOn(day, first, last, r.WhenOff)
	out.PayDate = new(paid.Format(time.DateOnly))
	if !paid.Equal(day) {
		out.MovedFrom, out.MovedBy = new(day.Format(time.DateOnly)), new(p.days.dayKind(day))
	}
	return out
}

// rule is the version a period goes by; nil before the first.
func (p payDays) rule(month string) (out *PayDayRule) {
	for i, r := range p.rules {
		if r.FromMonth <= month {
			out = &p.rules[i]
		}
	}
	return out
}

// payOn is the working day of [first, last] to pay on for one that may not be: the next one in the
// direction asked, or in the other when there is none left.
func (c calendar) payOn(day, first, last time.Time, whenOff string) time.Time {
	step := map[string]int{payEarlier: -1, payLater: 1}[whenOff]
	if step == 0 {
		return day
	}
	for _, by := range []int{step, -step} {
		for d := day; !d.Before(first) && !d.After(last); d = d.AddDate(0, 0, by) {
			if c.dayKind(d) == "weekday" {
				return d
			}
		}
	}
	return day
}

// PayCalendar returns the periods of a year with when they are paid.
func (s *Service) PayCalendar(ctx context.Context, entity int64, year int) (PayCalendar, error) {
	out := PayCalendar{Rules: []PayDayRule{}, Periods: []PayPeriod{}, NoHolidays: []int{}, AllowedActions: []string{}}
	if err := s.checkLegalEntity(ctx, entity); err != nil {
		return out, err
	}
	if err := s.require(ctx, PermPayrollView, entity); err != nil {
		return out, err
	}
	// Those around the year may be paid in it, and the other way round.
	from, to := time.Date(year-1, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(year+1, 12, 1, 0, 0, 0, 0, time.UTC)
	days, err := readPayCalendar(ctx, entity, from, to)
	if err != nil {
		return out, err
	}
	payrolls, err := store.MonthlyPayrolls.Run(ctx, entity)
	if err != nil {
		return out, err
	}
	var all []PayPeriod
	for m := from; !m.After(to); m = m.AddDate(0, 1, 0) {
		p := days.of(m)
		if i := slices.IndexFunc(payrolls, func(r store.MonthlyPayrollsRow) bool { return r.PeriodStart.Time.Equal(m) }); i >= 0 {
			r := payrolls[i]
			p.Payroll = &PeriodPayroll{ID: r.ID, Number: r.Number, Status: r.Status, PayDate: *platform.DatePtr(r.PayDate)}
		}
		all = append(all, p)
	}
	aroundEach(all)
	for _, p := range all {
		if p.Month[:4] == from.AddDate(1, 0, 0).Format("2006") {
			out.Periods = append(out.Periods, p)
		}
	}
	if days.rules != nil {
		out.Rules = days.rules
		out.NoHolidays = noHolidays(days, out.Periods)
	} else {
		out.Suggested = suggestedRule(payrolls)
	}
	ok, err := s.canManageCalendar(ctx, entity)
	if ok {
		out.AllowedActions = append(out.AllowedActions, "manage")
	}
	return out, err
}

// paid is the day a period is, or will be, paid on; empty when nothing says.
func (p PayPeriod) paid() string {
	if p.Payroll != nil {
		return p.Payroll.PayDate
	}
	return deref(p.PayDate)
}

// aroundEach tells of each period which others are paid in its month, and the months left without pay
// since the one before it.
func aroundEach(all []PayPeriod) {
	for i := range all {
		at := all[i].paid()
		if at == "" {
			continue
		}
		for j, o := range all {
			if j != i && o.paid() != "" && o.paid()[:7] == at[:7] {
				all[i].SharesMonthWith = append(all[i].SharesMonthWith, o.Month)
			}
		}
		if i == 0 || all[i-1].paid() == "" {
			continue
		}
		for m := dayOf(all[i-1].paid()[:7]+"-01").AddDate(0, 1, 0); m.Format(isoMonth) < at[:7]; m = m.AddDate(0, 1, 0) {
			month := m.Format(isoMonth)
			if !slices.ContainsFunc(all, func(o PayPeriod) bool { return strings.HasPrefix(o.paid(), month) }) {
				all[i].UnpaidBefore = append(all[i].UnpaidBefore, month)
			}
		}
	}
}

// noHolidays lists the years the rules give days in without a holiday entered.
func noHolidays(days payDays, periods []PayPeriod) []int {
	out := []int{}
	for _, p := range periods {
		// A day taken as it is does not ask.
		if r := days.rule(p.Month); p.PayDate == nil || p.Reason != nil || r.WhenOff == payKept {
			continue
		}
		year := dayOf(*p.PayDate).Year()
		entered := false
		for d := range days.days.Holidays {
			entered = entered || dayOf(d).Year() == year
		}
		if !entered && !slices.Contains(out, year) {
			out = append(out, year)
		}
	}
	return out
}

// suggestedRule reads one off the last closed payroll, from the period after it on.
func suggestedRule(payrolls []store.MonthlyPayrollsRow) *PayDayRule {
	for _, p := range slices.Backward(payrolls) {
		if p.Status != "posted" {
			continue
		}
		after, last := monthsBetween(p.PeriodStart.Time, p.PayDate.Time), p.PayDate.Time.AddDate(0, 0, 1).Day() == 1
		if after < 0 || after > 2 {
			return nil
		}
		out := PayDayRule{FromMonth: p.PeriodStart.Time.AddDate(0, 1, 0).Format(isoMonth), PayDayRuleInput: PayDayRuleInput{MonthsAfter: after, WhenOff: payEarlier}}
		if !last {
			out.Day = new(p.PayDate.Time.Day())
		}
		return &out
	}
	return nil
}

func monthsBetween(from, to time.Time) int {
	return 12*(to.Year()-from.Year()) + int(to.Month()) - int(from.Month())
}

// SuggestPayDate is when a monthly payroll would pay: as the calendar says, else as the last one before
// it did, else on the month's last day.
func (s *Service) SuggestPayDate(ctx context.Context, entity int64, month string) (PayDateSuggestion, error) {
	var out PayDateSuggestion
	start, end, err := platform.MonthPeriod(month)
	if err != nil {
		return out, err
	}
	if err := s.checkLegalEntity(ctx, entity); err != nil {
		return out, err
	}
	if err := s.require(ctx, PermPayrollView, entity); err != nil {
		return out, err
	}
	at, err := calendarDate(ctx, entity, start.Time)
	if err != nil {
		return out, err
	}
	if at != nil {
		return PayDateSuggestion{PayDate: *at, From: "calendar"}, nil
	}
	payrolls, err := store.MonthlyPayrolls.Run(ctx, entity)
	if err != nil {
		return out, err
	}
	if d, ok := habit(start.Time, payrolls); ok {
		return PayDateSuggestion{PayDate: d.Format(time.DateOnly), From: "last_payroll"}, nil
	}
	return PayDateSuggestion{PayDate: *platform.DatePtr(end), From: "month_end"}, nil
}

// calendarDate is when a period is paid by the calendar; nil when it does not say.
func calendarDate(ctx context.Context, entity int64, period time.Time) (*string, error) {
	days, err := readPayCalendar(ctx, entity, period, period)
	return days.of(period).PayDate, err
}

// habit is the day of the last payroll before a period, as many months after it.
func habit(period time.Time, payrolls []store.MonthlyPayrollsRow) (time.Time, bool) {
	var last *store.MonthlyPayrollsRow
	for i, p := range payrolls {
		if p.PeriodStart.Time.Before(period) && (last == nil || p.PeriodStart.Time.After(last.PeriodStart.Time)) {
			last = &payrolls[i]
		}
	}
	if last == nil {
		return time.Time{}, false
	}
	first := period.AddDate(0, monthsBetween(last.PeriodStart.Time, last.PayDate.Time), 0)
	end := first.AddDate(0, 1, -1)
	// One paid on a month's last day goes on so, whatever the months' lengths.
	if paid := last.PayDate.Time; paid.AddDate(0, 0, 1).Day() != 1 && paid.Day() < end.Day() {
		return first.AddDate(0, 0, paid.Day()-1), true
	}
	return end, true
}

// SavePayDayRule sets when a legal entity pays from a period on. No payroll changes: each keeps its
// pay date, and a draft shows where it differs.
func (s *Service) SavePayDayRule(ctx context.Context, entity int64, month string, in PayDayRuleInput) error {
	day := pgtype.Int2{}
	if in.Day != nil {
		day = pgtype.Int2{Int16: int16(*in.Day), Valid: true}
	}
	return s.writePayCalendar(ctx, entity, month, "hrm.pay_day_rule_changed", func(ctx context.Context, from pgtype.Date) error {
		return store.SavePayDayRule.Run(ctx, store.SavePayDayRuleParams{LegalEntityID: entity, FromPeriod: from, MonthsAfter: int16(in.MonthsAfter), Day: day, WhenOff: in.WhenOff})
	}, map[string]any{"months_after": in.MonthsAfter, "day": in.Day, "when_off": in.WhenOff})
}

// DeletePayDayRule removes a version; the one before it applies again.
func (s *Service) DeletePayDayRule(ctx context.Context, entity int64, month string) error {
	return s.writePayCalendar(ctx, entity, month, "hrm.pay_day_rule_changed", func(ctx context.Context, from pgtype.Date) error {
		return found(store.DeletePayDayRule.Run(ctx, store.DeletePayDayRuleParams{LegalEntityID: entity, FromPeriod: from}))
	}, map[string]any{"deleted": true})
}

// SavePayDay sets the day one period is paid on, within what a payroll of it may have.
func (s *Service) SavePayDay(ctx context.Context, entity int64, month string, in PayDayInput) error {
	date, reason := platform.NullDate(&in.PayDate), strings.TrimSpace(in.Reason)
	if reason == "" {
		return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_request", Params: map[string]any{"fields": []string{"reason"}}}
	}
	return s.writePayCalendar(ctx, entity, month, "hrm.pay_day_changed", func(ctx context.Context, period pgtype.Date) error {
		if !date.Valid || !payable(date.Time, period.Time, period.Time.AddDate(0, 1, -1)) {
			return ErrPayDate
		}
		return store.SavePayDay.Run(ctx, store.SavePayDayParams{LegalEntityID: entity, PeriodStart: period, PayDate: date, Reason: reason})
	}, map[string]any{"pay_date": in.PayDate, "reason": reason})
}

// DeletePayDay gives a period back to the rule.
func (s *Service) DeletePayDay(ctx context.Context, entity int64, month string) error {
	return s.writePayCalendar(ctx, entity, month, "hrm.pay_day_changed", func(ctx context.Context, period pgtype.Date) error {
		return found(store.DeletePayDay.Run(ctx, store.DeletePayDayParams{LegalEntityID: entity, PeriodStart: period}))
	}, map[string]any{"deleted": true})
}

func found(n int64, err error) error {
	if err == nil && n == 0 {
		return platform.ErrNotFound
	}
	return err
}

func (s *Service) writePayCalendar(ctx context.Context, entity int64, month, action string, write func(context.Context, pgtype.Date) error, data map[string]any) error {
	period, _, err := platform.MonthPeriod(month)
	if err != nil {
		return err
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		if err := s.requireCalendar(ctx, entity); err != nil {
			return err
		}
		if err := write(ctx, period); err != nil {
			return err
		}
		data["legal_entity_id"], data["month"] = entity, month
		return s.d.Audit.Record(ctx, action, data)
	})
}

// payable is the days a payroll of days up to last may be paid on: over a year after is a slip of the
// keyboard.
func payable(d, first, last time.Time) bool {
	return !d.Before(first) && !d.After(last.AddDate(1, 0, 0))
}

// ComingPayDay is the next day a legal entity pays on, its payroll not closed yet.
type ComingPayDay struct {
	LegalEntityID   int64  `json:"legal_entity_id"`
	LegalEntityName string `json:"legal_entity_name"`
	Month           string `json:"month" doc:"The period, YYYY-MM"`
	PayDate         string `json:"pay_date" format:"date" doc:"Of the payroll made for it, else the calendar's"`
	State           string `json:"state" enum:"coming,near,late" doc:"near: from 3 working days before"`
}

// comingPayDays finds, for each legal entity in scope with a pay calendar, the first period with people
// to pay here and no closed payroll, the soonest first.
func comingPayDays(ctx context.Context, today time.Time, has func(int64) bool) ([]ComingPayDay, error) {
	this := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	// Further back a period left open is history, not something to pay; the next may pay on its first days.
	from, next := this.AddDate(0, -3, 0), this.AddDate(0, 1, 0)
	open, ids := map[time.Time][]int64{}, []int64{}
	for m := from; !m.After(next); m = m.AddDate(0, 1, 0) {
		rows, err := store.OpenPayrollEntities.Run(ctx, store.OpenPayrollEntitiesParams{PeriodStart: pgDate(m), PeriodEnd: pgDate(m.AddDate(0, 1, -1))})
		if err != nil {
			return nil, err
		}
		open[m] = slices.DeleteFunc(rows, func(id int64) bool { return !has(id) })
		ids = append(ids, open[m]...)
	}
	slices.Sort(ids)
	calendars, err := readPayCalendars(ctx, slices.Compact(ids), from, next)
	if err != nil {
		return nil, err
	}
	ids = slices.Sorted(maps.Keys(calendars))
	made, err := store.OpenPayDates.Run(ctx, store.OpenPayDatesParams{Ids: ids, FromPeriod: pgDate(from)})
	if err != nil {
		return nil, err
	}
	names, err := store.OrgUnitNames.Run(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := []ComingPayDay{}
	for _, n := range names {
		days := calendars[n.ID]
		opening, err := openingOf(ctx, n.ID)
		if err != nil {
			return nil, err
		}
		for m := from; !m.After(next); m = m.AddDate(0, 1, 0) {
			at := days.of(m).PayDate
			// What was paid before mmerp is paid.
			if at == nil || !slices.Contains(open[m], n.ID) || opening != nil && m.Before(opening.First) {
				continue
			}
			d := dayOf(*at)
			for _, p := range made {
				if p.LegalEntityID == n.ID && p.PeriodStart.Time.Equal(m) {
					d = p.PayDate.Time
				}
			}
			state := "coming"
			switch {
			case d.Before(today):
				state = "late"
			case days.days.workingDays(today.AddDate(0, 0, 1), d) <= 3:
				state = "near"
			}
			if m.Equal(next) && state == "coming" {
				continue
			}
			out = append(out, ComingPayDay{LegalEntityID: n.ID, LegalEntityName: n.Name, Month: m.Format(isoMonth), PayDate: d.Format(time.DateOnly), State: state})
			break
		}
	}
	slices.SortStableFunc(out, func(a, b ComingPayDay) int { return cmp.Compare(a.PayDate, b.PayDate) })
	return out, nil
}
