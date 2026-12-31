package hrm

import (
	"strings"
	"testing"
	"time"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
)

// When a rule pays each period: past the days off, and never in another month than it says.
func TestPayDayOfPeriod(t *testing.T) {
	t.Parallel()
	rule := func(from string, after, day int, whenOff string) PayDayRule {
		r := PayDayRule{FromMonth: from, PayDayRuleInput: PayDayRuleInput{MonthsAfter: after, WhenOff: whenOff}}
		if day > 0 {
			r.Day = &day
		}
		return r
	}
	for name, c := range map[string]struct {
		rules    []PayDayRule
		own      map[string]PayDayInput
		holidays string
		month    string
		want     string // the day, what it moved from and why
	}{
		"a working day":                     {rules: []PayDayRule{rule("2026-01", 1, 5, "earlier")}, month: "2027-02", want: "2027-03-05"},
		"a Saturday, earlier":               {rules: []PayDayRule{rule("2026-01", 1, 5, "earlier")}, month: "2027-05", want: "2027-06-04 2027-06-05 weekly_off"},
		"a Saturday, later":                 {rules: []PayDayRule{rule("2026-01", 1, 5, "later")}, month: "2027-05", want: "2027-06-07 2027-06-05 weekly_off"},
		"a Saturday, kept":                  {rules: []PayDayRule{rule("2026-01", 1, 5, "keep")}, month: "2027-05", want: "2027-06-05"},
		"a Sunday that starts the month":    {rules: []PayDayRule{rule("2026-01", 1, 1, "earlier")}, month: "2027-07", want: "2027-08-02 2027-08-01 weekly_off"},
		"a Sunday that ends the month":      {rules: []PayDayRule{rule("2026-01", 0, 0, "later")}, month: "2027-01", want: "2027-01-29 2027-01-31 weekly_off"},
		"the 31st of February":              {rules: []PayDayRule{rule("2026-01", 1, 31, "earlier")}, month: "2027-01", want: "2027-02-26 2027-02-28 weekly_off"},
		"the last of a leap February":       {rules: []PayDayRule{rule("2026-01", 0, 0, "earlier")}, month: "2028-02", want: "2028-02-29"},
		"holidays before it":                {rules: []PayDayRule{rule("2026-01", 1, 5, "earlier")}, holidays: "2027-02-04 2027-02-05", month: "2027-01", want: "2027-02-03 2027-02-05 holiday"},
		"a month with no working day":       {rules: []PayDayRule{rule("2026-01", 1, 1, "earlier")}, holidays: monthOff("2027-02"), month: "2027-01", want: "2027-02-01"},
		"December's in the next year":       {rules: []PayDayRule{rule("2026-01", 2, 10, "earlier")}, month: "2026-12", want: "2027-02-10"},
		"before the first rule":             {rules: []PayDayRule{rule("2026-03", 1, 5, "earlier")}, month: "2026-02", want: ""},
		"the version of its period":         {rules: []PayDayRule{rule("2026-03", 1, 5, "keep"), rule("2026-06", 0, 0, "keep")}, month: "2026-05", want: "2026-06-05"},
		"the version that starts with it":   {rules: []PayDayRule{rule("2026-03", 1, 5, "keep"), rule("2026-06", 0, 0, "keep")}, month: "2026-06", want: "2026-06-30"},
		"a day of its own, off or not":      {rules: []PayDayRule{rule("2026-01", 1, 5, "earlier")}, own: map[string]PayDayInput{"2027-05": {PayDate: "2027-05-30", Reason: "x"}}, month: "2027-05", want: "2027-05-30"},
		"a day of its own without any rule": {own: map[string]PayDayInput{"2027-05": {PayDate: "2027-05-28", Reason: "x"}}, month: "2027-05", want: "2027-05-28"},
	} {
		days := payDays{rules: c.rules, own: c.own, days: calendar{Holidays: map[string]string{}}}
		for _, d := range strings.Fields(c.holidays) {
			days.days.Holidays[d] = "Lễ"
		}
		p := days.of(dayOf(c.month + "-01"))
		if got := strings.TrimSpace(deref(p.PayDate) + " " + deref(p.MovedFrom) + " " + deref(p.MovedBy)); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func monthOff(month string) string {
	var out []string
	for d := dayOf(month + "-01"); d.Format(isoMonth) == month; d = d.AddDate(0, 0, 1) {
		out = append(out, d.Format(time.DateOnly))
	}
	return strings.Join(out, " ")
}

// Without a calendar a payroll starts with the day and the delay of the last one before it.
func TestPayDateHabit(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ month, last, want string }{
		{"2026-02", "", ""},
		{"2026-04", "2026-02 2026-02-28, 2026-03 2026-04-05", "2026-05-05"},
		{"2026-12", "2026-11 2026-12-10", "2027-01-10"},
		{"2026-04", "2026-03 2026-03-28", "2026-04-28"},
		{"2026-03", "2026-02 2026-02-28", "2026-03-31"},
		{"2026-02", "2026-01 2026-01-31", "2026-02-28"},
		{"2026-01", "2025-12 2026-01-30", "2026-02-28"},
		{"2026-04", "2026-02 2026-02-28, 2026-05 2026-06-07", "2026-04-30"},
	} {
		var rows []store.MonthlyPayrollsRow
		for _, s := range strings.Split(c.last, ", ") {
			if f := strings.Fields(s); len(f) == 2 {
				rows = append(rows, store.MonthlyPayrollsRow{PeriodStart: pgDate(dayOf(f[0] + "-01")), PayDate: pgDate(dayOf(f[1]))})
			}
		}
		got := ""
		if d, ok := habit(dayOf(c.month+"-01"), rows); ok {
			got = d.Format(time.DateOnly)
		}
		if got != c.want {
			t.Errorf("%s after %q: %s, want %s", c.month, c.last, got, c.want)
		}
	}
}
