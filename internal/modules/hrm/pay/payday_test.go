package pay_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// payDayTaxed is Xland where who is taxed at 20% turns on the contract of the pay date, what kind of
// taxpayer someone is on the residence they have then, and an allowance on what they work.
func payDayTaxed(t *testing.T) *pay.Policy {
	t.Helper()
	raw := string(file(t, "xland_work.json"))
	for _, r := range [][2]string{
		{`{"id": "visitor", "when": [{"class": "xx.taxpayer", "in": ["visitor"]}]`,
			`{"id": "left", "when": [{"fact": "contract_standing", "in": ["ended", "lapsed"]}], "coverage": "covered", "method": "rate_share", "args": {"employee": "$xx.visitor_tax"}},
        {"id": "mixed", "when": [{"fact": "mixed_relationships", "op": "=", "value": "1"}], "coverage": "covered", "method": "rate_share", "args": {"employee": "$xx.visitor_tax"}, "unsettled": {"en": "two kinds"}},
        {"id": "short", "when": [{"fact": "contract_term", "in": ["fixed"]}, {"fact": "contract_months", "op": "<", "value": "$xx.short_months"}], "coverage": "covered", "method": "rate_share", "args": {"employee": "$xx.visitor_tax"}},
        {"id": "visitor", "when": [{"class": "xx.taxpayer", "in": ["visitor"]}]`},
		{`"owner": "person",
      "from": "2026-01-01",`, `"owner": "person",
      "recognition": "pay_date",
      "from": "2026-01-01",`},
	} {
		if strings.Count(raw, r[0]) != 1 {
			t.Fatalf("the fixture has not one %s", r[0])
		}
		raw = strings.Replace(raw, r[0], r[1], 1)
	}
	b, err := pay.Parse([]byte(raw), pay.Extension{})
	if err != nil {
		t.Fatal(err)
	}
	p, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-03-01", End: "2026-03-31", PayDate: "2026-04-05"}, "xx")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// onPayDate is a worker with what is stated of them on the pay date.
func onPayDate(period func(*pay.Case), change func(*pay.Said)) pay.Case {
	c := worker(period)
	c.OnPayDate = &pay.Said{Facts: map[string]decimal.Decimal{"mixed_relationships": dec("0")},
		Choices: map[string]string{"contract_standing": "in_force", "contract_term": "indefinite"}}
	if change != nil {
		change(c.OnPayDate)
	}
	return c
}

// What goes by the period and what goes by the pay date each see the contract of their own date.
func TestFactsOnPayDate(t *testing.T) {
	p := payDayTaxed(t)
	choice := func(id, v string) func(*pay.Said) { return func(s *pay.Said) { s.Choices[id] = v } }
	for _, c := range []struct {
		name         string
		in           pay.Case
		pension, tax string
	}{
		{"nothing changes", onPayDate(nil, nil), "covered", "resident"},
		{"left before pay day", onPayDate(nil, choice("contract_standing", "ended")), "covered", "left"},
		{"their last day", onPayDate(nil, choice("contract_standing", "last_day")), "covered", "resident"},
		{"the contract ran out", onPayDate(nil, choice("contract_standing", "lapsed")), "covered", "left"},
		{"a short contract then a long one", onPayDate(short("2"), nil), "worker", "resident"},
		{"a long contract then a short one", onPayDate(nil, func(s *pay.Said) { s.Choices["contract_term"], s.Facts["contract_months"] = "fixed", dec("2") }), "covered", "short"},
		{"two kinds of work", onPayDate(nil, func(s *pay.Said) { s.Facts["mixed_relationships"] = dec("1") }), "covered", "mixed"},
		// The classification goes by the pay date whatever the period says.
		{"a visitor by then", onPayDate(nil, choice("xx.residence", "visitor")), "covered", "visitor"},
		{"a visitor before", onPayDate(func(c *pay.Case) { c.Choices["xx.residence"] = "visitor" }, nil), "covered", "resident"},
	} {
		got := results(t, p, c.in)
		if got["xx.pension"].Rule != c.pension || got["xx.income_tax"].Rule != c.tax {
			t.Errorf("%s: pension %s, tax %s", c.name, got["xx.pension"].Rule, got["xx.income_tax"].Rule)
		}
	}

	// Silent on the pay date is unknown, though the period tells.
	var unknown *pay.Unsupported
	missing := onPayDate(func(c *pay.Case) { c.Choices["contract_standing"] = "in_force" }, func(s *pay.Said) { delete(s.Choices, "contract_standing") })
	if _, err := p.Compute(platform.RoundLine, []pay.Case{missing}); !errors.As(err, &unknown) || unknown.Code != pay.FactMissing || unknown.Object != "contract_standing" {
		t.Errorf("what the period says stood in for the pay date: %v", err)
	}
	// Stated under a question since asked otherwise: silence is a trial on that date only.
	lapsed := results(t, p, onPayDate(nil, func(s *pay.Said) { s.Lapsed = []string{"xx.residence"} }))
	if open := lapsed["xx.income_tax"].Why.Open("xx.income_tax"); !slices.Equal(open, []string{"xx.residence"}) || len(lapsed["xx.pension"].Why.Open("xx.pension")) > 0 {
		t.Errorf("lapsed on the pay date: open %v", open)
	}
	// Judged and classified alone, the same.
	left := onPayDate(func(c *pay.Case) { c.Choices["xx.residence"] = "visitor" }, choice("contract_standing", "ended"))
	if _, why, err := p.Judge("xx.income_tax", left); err != nil || why.Rule != "left" {
		t.Errorf("judged by %s: %v", why.Rule, err)
	}
	if kind, _, err := p.Classify("xx.taxpayer", left); err != nil || kind != "resident" {
		t.Errorf("classified %s: %v", kind, err)
	}
}

// An allowance counts by the date of the element it is taken from.
func TestAllowanceOnPayDate(t *testing.T) {
	raw := strings.Replace(string(file(t, "xland_work.json")), `"base": {"include": ["xx.wages"], "deduct": ["contributions"]}`,
		`"base": {"include": ["xx.wages"], "deduct": ["contributions"], "allowances": [{"per": "dependents", "amount": "$xx.floor"}]}`, 1)
	b, err := pay.Parse([]byte(raw), pay.Extension{})
	if err != nil {
		t.Fatal(err)
	}
	p, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-03-01", End: "2026-03-31", PayDate: "2026-04-05"}, "xx")
	if err != nil {
		t.Fatal(err)
	}
	c := onPayDate(func(c *pay.Case) { c.Facts["dependents"] = dec("0") }, func(s *pay.Said) { s.Facts["dependents"] = dec("1") })
	// 5% of 100,000 − 12,000 − 50,000.
	if got := results(t, p, c)["xx.income_tax"].Employee; got != 1900 {
		t.Errorf("tax %d", got)
	}
}

func TestAsksBy(t *testing.T) {
	p := payDayTaxed(t)
	for _, c := range []struct {
		fact            string
		period, payDate bool
	}{
		{"contract_standing", false, true},
		{"xx.residence", false, true}, // asked by a classification of the pay date
		{"insured_elsewhere", true, false},
		{"contract_term", true, true},
		{"age", false, false},
	} {
		if a, b := p.AsksBy(c.fact, pay.ByPeriod), p.AsksBy(c.fact, pay.ByPayDate); a != c.period || b != c.payDate || p.Asks(c.fact) != (a || b) {
			t.Errorf("%s: asked by period %v, by pay date %v", c.fact, a, b)
		}
	}
}

// A statement made for a year ends with it, whatever month it starts in.
func TestStatementsThatEnd(t *testing.T) {
	year, forever := pay.Fact{Lasts: &pay.Window{Every: pay.EveryYear}}, pay.Fact{}
	fiscal := pay.Fact{Lasts: &pay.Window{Every: pay.EveryYear, Start: "04-01"}}
	for _, c := range []struct {
		name      string
		f         pay.Fact
		from, day string
		want      bool
		until     string
	}{
		{"its first day", year, "2026-03-01", "2026-03-01", true, "2026-12-31"},
		{"its last", year, "2026-03-01", "2026-12-31", true, "2026-12-31"},
		{"the next year", year, "2026-12-01", "2027-01-05", false, "2026-12-31"},
		{"before it", year, "2026-03-01", "2026-02-28", false, "2026-12-31"},
		{"a year from April", fiscal, "2027-01-01", "2027-03-31", true, "2027-03-31"},
		{"past it", fiscal, "2027-01-01", "2027-04-01", false, "2027-03-31"},
		{"nothing ends it", forever, "2026-03-01", "2036-01-01", true, ""},
	} {
		if got, until := c.f.Holds(c.from, c.day), c.f.Until(c.from); got != c.want || until != c.until {
			t.Errorf("%s: holds %v, until %q", c.name, got, until)
		}
	}
}

func TestParseRefusesFactsOnTheWrongDate(t *testing.T) {
	good := string(file(t, "xland_work.json"))
	for _, c := range []struct{ name, old, new, want string }{
		{"the period asks where the pay date stands", `{"fact": "insured_elsewhere", "op": "=", "value": "1"}`, `{"fact": "contract_standing", "in": ["ended"]}`, "contract_standing only by pay_date"},
		{"a classification of the period does", `{"fact": "relationship", "in": ["service"]}`, `{"fact": "mixed_relationships", "op": "=", "value": "1"}`, "mixed_relationships only by pay_date"},
		{"the pay date asks of days of the period", `{"class": "xx.taxpayer", "in": ["visitor"]}`, `{"fact": "days_outside", "op": ">=", "value": "1"}`, "days_outside only by period"},
		{"the pay date asks of a legal entity", `"owner": "legal_entity",
      "from": "2026-01-01"`, `"owner": "legal_entity",
      "recognition": "pay_date",
      "from": "2026-01-01"`, "xx.founded only by period"},
		{"an allowance does", `"base": {"include": ["xx.wages"], "deduct": ["contributions"]}`, `"base": {"include": ["xx.wages"], "deduct": ["contributions"], "allowances": [{"per": "insured_count", "amount": "$xx.floor"}]}`, "insured_count only by period"},
		{"lasts no window", `"unstated": "citizen"`, `"unstated": "citizen", "lasts": {"every": "week"}`, `unknown window "week"`},
		{"a shared fact that ends", `{"id": "part_time", "unstated": "0"}`, `{"id": "part_time", "unstated": "0", "lasts": {"every": "year"}}`, "not a bundle's to say"},
	} {
		if !strings.Contains(good, c.old) {
			t.Errorf("%s: the fixture has no %s", c.name, c.old)
			continue
		}
		if _, err := pay.Parse([]byte(strings.Replace(good, c.old, c.new, 1)), pay.Extension{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want one about %q", c.name, err, c.want)
		}
	}
}
