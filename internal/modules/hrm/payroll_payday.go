package hrm

import (
	"context"
	"slices"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// payDay is what someone's contract with the legal entity is on the day a payroll is paid: the one
// in force, or the last one without any. None of it is sensitive.
type payDay struct {
	// Profile is whose contract and statements they are: another one than that paid when the person
	// was hired again.
	Profile  int64  `json:"profile"`
	Standing string `json:"standing"`
	Contract int64  `json:"contract,omitempty"` // 0: never under one here
	// By law; empty while nobody stated it of a contract that counts.
	Category string `json:"category,omitempty"`
	Months   int    `json:"months"` // of its term; endless without an end
	PartTime *bool  `json:"part_time,omitempty"`
	// Of the shortest contract of that kind, those the work of the period was under included.
	Shortest int `json:"shortest"`
	// Of the longest one not for services, whatever its kind; 0 without any.
	Longest int `json:"longest"`
	// The period had work under a contract of another kind; null while that is not known.
	Mixed *bool `json:"mixed,omitempty"`
}

// asksPayDay tells that a policy turns on what a contract is on the pay date, or on what employees
// stated by then.
func asksPayDay(p *pay.Policy) bool {
	ask := func(f string) bool { return p.AsksBy(f, pay.ByPayDate) }
	return slices.ContainsFunc([]string{"contract_standing", "mixed_relationships", "relationship", "contract_term", "contract_months", "part_time", "shortest_months", "longest_months"}, ask) ||
		slices.ContainsFunc(stated, ask) || slices.ContainsFunc(p.Resolved().Facts, func(f pay.Fact) bool { return stateable(f.ID) && ask(f.ID) })
}

// readPayDays finds, for each profile of a payroll, what its pay date turns on, and what was stated
// by the profile it goes by in force on a day. leave is as payDaysOf takes it. Nothing when the policy asks nothing of the pay date.
func readPayDays(ctx context.Context, p *pay.Policy, entity int64, ids []int64, period pay.Period, day string, leave func(int64, *string) *string) (map[int64]payDay, map[int64][]store.PayrollFactsRow, error) {
	if !asksPayDay(p) {
		return nil, nil, nil
	}
	days, err := payDaysOf(ctx, entity, ids, period, leave)
	if err != nil {
		return nil, nil, err
	}
	of := make([]int64, 0, len(ids))
	for _, d := range days {
		of = append(of, d.Profile)
	}
	statements, err := statementsOn(ctx, p, pay.ByPayDate, of, day)
	return days, statements, err
}

// payDaysOf finds it for each profile of a payroll. Who left and was hired again by the legal entity
// is no longer someone paid after leaving, though the pay is of the profile they left. leave
// says what to take for a profile's last day; nil takes the one entered.
func payDaysOf(ctx context.Context, entity int64, ids []int64, period pay.Period, leave func(profile int64, date *string) *string) (map[int64]payDay, error) {
	rows, err := store.PayrollProfiles.Run(ctx, ids)
	if err != nil {
		return nil, err
	}
	all := make([]int64, len(rows))
	for i, r := range rows {
		all[i] = r.ID
	}
	// The last contract may have ended long before the period.
	contracts, err := contractsOf(ctx, entity, all, dayOf("1900-01-01"), max(period.End, period.PayDate))
	if err != nil {
		return nil, err
	}
	out := map[int64]payDay{}
	for _, id := range ids {
		var who []profile
		for _, r := range rows {
			if r.EmployeeID == id {
				last := platform.DatePtr(r.TerminationDate)
				if leave != nil {
					last = leave(r.ID, last)
				}
				who = append(who, profile{id: r.ID, hire: *platform.DatePtr(r.HireDate), leave: last, contracts: contracts[r.ID]})
			}
		}
		out[id] = payDayOf(who, period)
	}
	return out, nil
}

// profile is one employment of a person, with their contracts with the legal entity by start.
type profile struct {
	id        int64
	hire      string
	leave     *string // the last day employed
	contracts []payContract
}

// payDayOf reads the day of payment from the latest of the profiles hired here by then: the first is
// the one paid, the others follow it.
func payDayOf(who []profile, period pay.Period) payDay {
	paid, now := who[0], who[0]
	for _, p := range who[1:] {
		if p.hire <= period.PayDate && lastBy(p.contracts, period.PayDate) != nil {
			now = p
		}
	}
	// Pay may come before the first contract starts: it is then for that one.
	day := period.PayDate
	if i := slices.IndexFunc(now.contracts, func(c payContract) bool { return c.Original }); i >= 0 {
		day = max(day, now.contracts[i].Start)
	}
	by := originalAt(now.contracts, day)
	out := payDay{Profile: now.id, Standing: "in_force", Months: endless, Shortest: endless, Longest: endless}
	switch {
	case now.leave != nil && *now.leave < day:
		out.Standing = "ended"
	case by == nil:
		out.Standing = "lapsed" // on the last day employed too: the contract was over before it
	case now.leave != nil && *now.leave == day:
		out.Standing = "last_day"
	}
	if by == nil {
		by = lastBy(now.contracts, day)
	}
	if by == nil {
		out.Category, out.PartTime, out.Mixed = "employment", new(false), new(false)
		return out
	}
	out.Contract, out.Months, out.Shortest = by.ID, termOf(by), termOf(by)
	out.Longest = 0
	reach := func(c *payContract) {
		if c.Category == nil || *c.Category != "service" {
			out.Longest = max(out.Longest, termOf(c))
		}
	}
	reach(by)
	out.PartTime = partTimeAt(now.contracts, by, day)
	from, to := max(period.Start, paid.hire), period.End
	if paid.leave != nil {
		to = min(to, *paid.leave)
	}
	told, mixed := by.Category != nil, false
	for _, c := range paid.contracts {
		if from > to || !c.Original || c.Start > to || c.End != nil && *c.End < from {
			continue
		}
		told = told && c.Category != nil
		reach(&c)
		if labour(&c) != labour(by) || !labour(by) && *c.Category != *by.Category {
			mixed = true
			continue
		}
		out.Shortest = min(out.Shortest, termOf(&c))
	}
	if told {
		out.Category, out.Mixed = *by.Category, &mixed
	}
	return out
}

// lastBy is the original contract that started last by a day.
func lastBy(contracts []payContract, day string) *payContract {
	var out *payContract
	for i, c := range contracts {
		if c.Original && c.Start <= day {
			out = &contracts[i]
		}
	}
	return out
}

// tell says it to the rules.
func (d payDay) tell(said *vn.Stated) {
	set := func(id string, n int) { said.Facts[id] = decimal.NewFromInt(int64(n)) }
	said.Choices["contract_standing"], said.Choices["contract_term"] = d.Standing, "indefinite"
	if d.Months != endless {
		said.Choices["contract_term"] = "fixed"
		set("contract_months", d.Months)
	}
	set("shortest_months", d.Shortest)
	set("longest_months", d.Longest)
	if d.Category != "" {
		said.Choices["relationship"] = d.Category
	}
	if d.PartTime != nil {
		set("part_time", boolIndex(*d.PartTime))
	}
	if d.Mixed != nil {
		set("mixed_relationships", boolIndex(*d.Mixed))
	}
}

// stateOnPayDate gives an input what holds on the day of payment; on is nil when the policy asks
// nothing of it.
func stateOnPayDate(ctx context.Context, p *pay.Policy, x *vn.PayInput, on *payDay, statements []store.PayrollFactsRow) error {
	x.StatedOnPayDate = nil
	if on == nil {
		return nil
	}
	said, err := opened(ctx, p, statements)
	if err != nil {
		return err
	}
	for _, r := range statements {
		if said.Statements == nil {
			said.Statements = map[string]int64{}
		}
		said.Statements[r.Key] = r.ID
	}
	on.tell(&said)
	x.StatedOnPayDate = &said
	return nil
}
