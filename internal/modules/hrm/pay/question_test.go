package pay_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

// Xland's training authority assigns some employers a rate of their own, and frees new ones for a
// year: neither is in the bundle's rate.
const training = `"questions": [{"id": "xx.training_case", "param": "xx.training_rate", "from": "2026-04-01", "options": [
	{"id": "standard", "usual": true},
	{"id": "assigned", "date": "until", "unserved_from": "2026-07-01"},
	{"id": "new", "date": "formed", "from": "2026-04-01", "to": "2027-12-31", "months": 12, "unserved_from": "2026-04-01"}
]}],
`

func TestQuestion(t *testing.T) {
	good := strings.Replace(string(file(t, "xland.json")), `"elements": [`, training+`"elements": [`, 1)
	b, err := pay.Parse([]byte(good), pay.Extension{})
	if err != nil {
		t.Fatal(err)
	}
	q := b.Questions[0]
	month := func(first, last string) pay.Period { return pay.Period{Start: first, End: last, PayDate: last} }
	for _, c := range []struct {
		name, option, date string
		at                 pay.Period
		want               bool
	}{
		{"the usual one", "standard", "", month("2030-01-01", "2030-01-31"), true},
		{"assigned, still the same rate", "assigned", "2026-08-15", month("2026-06-01", "2026-06-30"), true},
		{"assigned, another rate since", "assigned", "2026-08-15", month("2026-07-01", "2026-07-31"), false},
		{"the month it ends in", "assigned", "2026-08-15", month("2026-08-01", "2026-08-31"), false},
		{"ended", "assigned", "2026-08-15", month("2026-09-01", "2026-09-30"), true},
		{"first month", "new", "2026-05-20", month("2026-05-01", "2026-05-31"), false},
		{"twelfth month", "new", "2026-05-20", month("2027-04-01", "2027-04-30"), false},
		{"thirteenth month", "new", "2026-05-20", month("2027-05-01", "2027-05-31"), true},
		{"formed on the last of January", "new", "2027-01-31", month("2027-12-01", "2027-12-31"), false},
		{"and a year on", "new", "2027-01-31", month("2028-01-01", "2028-01-31"), true},
	} {
		if got := q.Option(c.option).Serves(c.date, c.at); got != c.want {
			t.Errorf("%s: served %v", c.name, got)
		}
	}
	for _, c := range []struct {
		option, date string
		want         bool
	}{{"standard", "", true}, {"standard", "2026-05-01", false}, {"assigned", "2026-08-15", true}, {"assigned", "", false}, {"assigned", "2026-02-30", false},
		{"new", "2026-03-31", false}, {"new", "2026-04-01", true}, {"new", "2027-12-31", true}, {"new", "2028-01-01", false}} {
		if got := q.Option(c.option).Allows(c.date); got != c.want {
			t.Errorf("%s with %q: allowed %v", c.option, c.date, got)
		}
	}
	usual := pay.Option{ID: "early", Date: pay.Formed, To: "2026-03-31", Usual: true}
	for _, c := range []struct {
		name string
		o    pay.Option
		day  string
		want bool
	}{
		{"there on the last day", usual, "2026-03-31", true},
		{"there later only", usual, "2026-04-01", false},
		{"not the usual one", pay.Option{Date: pay.Formed, To: "2026-03-31"}, "2026-01-01", false},
		// Being there on a day does not show it was not formed before another.
		{"with a first day", pay.Option{Date: pay.Formed, From: "2026-01-01", To: "2026-03-31", Usual: true}, "2026-02-01", false},
		{"a date of another kind", pay.Option{Date: pay.Until, Usual: true}, "2026-02-01", false},
	} {
		if got := c.o.Proven(c.day); got != c.want {
			t.Errorf("%s: proven %v", c.name, got)
		}
	}
	// To the rules it is a fact of the legal entity, with whether the case still holds in the period.
	for _, c := range []struct {
		name string
		a    pay.Answer
		at   pay.Period
		want string
	}{
		{"no date", pay.Answer{Option: "standard"}, month("2026-05-01", "2026-05-31"), "standard throughout map[]"},
		{"to the last day", pay.Answer{Option: "assigned", Kind: pay.Until, Date: "2026-05-31"}, month("2026-05-01", "2026-05-31"), "assigned throughout map[]"},
		{"ends within", pay.Answer{Option: "assigned", Kind: pay.Until, Date: "2026-05-30"}, month("2026-05-01", "2026-05-31"), "assigned partly map[]"},
		{"ends on the first", pay.Answer{Option: "assigned", Kind: pay.Until, Date: "2026-05-01"}, month("2026-05-01", "2026-05-31"), "assigned partly map[]"},
		{"ended the day before", pay.Answer{Option: "assigned", Kind: pay.Until, Date: "2026-04-30"}, month("2026-05-01", "2026-05-31"), "assigned over map[]"},
		{"the month it was formed", pay.Answer{Option: "new", Kind: pay.Formed, Date: "2026-05-31"}, month("2026-05-01", "2026-05-31"), "new throughout map[months_since_formed:0]"},
		{"a year on", pay.Answer{Option: "new", Kind: pay.Formed, Date: "2026-05-31"}, month("2027-05-01", "2027-05-31"), "new throughout map[months_since_formed:12]"},
		{"not formed yet", pay.Answer{Option: "new", Kind: pay.Formed, Date: "2026-06-01"}, month("2026-05-01", "2026-05-31"), "new throughout map[]"},
		{"known without its day", pay.Answer{Option: "new", Kind: pay.Formed, ThereBy: "2026-05-01"}, month("2026-06-01", "2026-06-30"), "new throughout map[]"},
	} {
		choices, numbers := q.Says(c.a, c.at)
		if got := fmt.Sprint(choices["xx.training_case"], " ", choices["case_holds"], " ", numbers); got != c.want {
			t.Errorf("%s: says %s, want %s", c.name, got, c.want)
		}
	}
	if q.Option("other") != nil {
		t.Error("an option it does not have")
	}
	for _, c := range []struct{ name, old, new, want string }{
		{"unknown param", `"param": "xx.training_rate"`, `"param": "xx.nothing"`, "xx.nothing"},
		{"foreign ID", `"id": "xx.training_case"`, `"id": "yy.training_case"`, "yy.training_case"},
		{"the ID of a param", `"id": "xx.training_case"`, `"id": "xx.training_rate"`, "both a param and a question"},
		{"unknown date", `"date": "until"`, `"date": "signed"`, "signed"},
		{"same option twice", `"id": "assigned"`, `"id": "standard"`, "ID of its own"},
		{"not a date", `"unserved_from": "2026-07-01"`, `"unserved_from": "2026-07-32"`, "2026-07-32"},
		{"months without a day", `"date": "formed", `, ``, "only a day of forming"},
		{"bounds that fall", `"to": "2027-12-31"`, `"to": "2025-12-31"`, "fall"},
		{"usual and not served", `"usual": true`, `"usual": true, "unserved_from": "2026-07-01"`, "usual answer"},
		{"revision below zero", `"id": "assigned"`, `"id": "assigned", "revision": -1`, "revision -1"},
		{"unknown field", `"months": 12`, `"months": 12, "days": 3`, "days"},
	} {
		if !strings.Contains(good, c.old) {
			t.Errorf("%s: the fixture has no %s", c.name, c.old)
		} else if _, err := pay.Parse([]byte(strings.Replace(good, c.old, c.new, 1)), pay.Extension{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want one about %q", c.name, err, c.want)
		}
	}
}
