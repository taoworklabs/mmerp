package pay_test

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

const (
	pension   = "xx.pension"
	incomeTax = "xx.income_tax"
)

// payment is one pay of one person: an amount taxable and paid, of which some is insurable.
type payment struct {
	on                string
	seq               int
	amount, insurable string
	place             string // empty: the country
	choices           map[string]string
	chosen            map[string]pay.Chosen
}

var anna = pay.Account{Subject: "anna", Payer: "acme"}

func (y payment) asCase(prior []pay.Prior) pay.Case {
	insurable := y.insurable
	if insurable == "" {
		insurable = "0"
	}
	place := y.place
	if place == "" {
		place = "xx"
	}
	return pay.Case{Jurisdiction: place, Choices: y.choices, Facts: map[string]decimal.Decimal{"personal_allowances": dec("1")},
		Amounts: map[string]decimal.Decimal{"xx.paid": dec(y.amount), "xx.taxable": dec(y.amount), "xx.insurable": dec(insurable)},
		Before:  &pay.Before{Account: anna, Seq: y.seq, Prior: prior, Chosen: y.chosen}}
}

// of is the case of one of several people.
func (y payment) of(person int, prior []pay.Prior) pay.Case {
	c := y.asCase(prior)
	c.Before.Account.Subject = strconv.Itoa(person)
	return c
}

func on(t *testing.T, b pay.Bundle, day, place string) *pay.Policy {
	t.Helper()
	if place == "" {
		place = "xx"
	}
	p, err := b.Resolve(pay.Extension{}, pay.Period{Start: day, End: day, PayDate: day}, place)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// next computes one payment after others and adds what it leaves to them.
func next(t *testing.T, b pay.Bundle, y payment, prior *[]pay.Prior) (map[string]pay.Result, error) {
	t.Helper()
	res, err := on(t, b, y.on, y.place).Compute(platform.RoundLine, []pay.Case{y.asCase(*prior)})
	if err != nil {
		return nil, err
	}
	out := map[string]pay.Result{}
	for _, r := range res[0] {
		out[r.Element] = r
		if r.Running != nil {
			*prior = append(*prior, r.Running.Kept)
		}
	}
	return out, nil
}

// ledger computes payments one after another.
func ledger(t *testing.T, b pay.Bundle, payments ...payment) []map[string]pay.Result {
	t.Helper()
	var prior []pay.Prior
	out := make([]map[string]pay.Result, len(payments))
	for i, y := range payments {
		var err error
		if out[i], err = next(t, b, y, &prior); err != nil {
			t.Fatalf("payment %d: %v", i+1, err)
		}
	}
	return out
}

// taxland is Xland's tax law, changed as a test needs.
func taxland(t *testing.T, change func(b *pay.Bundle)) pay.Bundle {
	t.Helper()
	b := bundle(t, "xland_tax.json", pay.Extension{})
	if change != nil {
		change(&b)
		if err := b.Check(pay.Extension{}); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

func progressiveIs(over pay.OverWithheld, change pay.PolicyChange) func(*pay.Bundle) {
	return func(b *pay.Bundle) {
		a := b.Elements[1].Who[1].Accumulate
		a.OverWithheld, a.PolicyChange = over, change
	}
}

func TestWindowSpan(t *testing.T) {
	for _, c := range []struct {
		every           pay.WindowUnit
		start, day      string
		wantFrom, wants string
	}{
		{pay.EveryMonth, "", "2026-12-31", "2026-12-01", "2026-12-31"},
		{pay.EveryMonth, "", "2028-02-29", "2028-02-01", "2028-02-29"},
		{pay.EveryMonth, "04-06", "2026-01-05", "2025-12-06", "2026-01-05"},
		{pay.EveryMonth, "04-06", "2026-03-31", "2026-03-06", "2026-04-05"},
		{pay.EveryQuarter, "", "2026-03-31", "2026-01-01", "2026-03-31"},
		{pay.EveryQuarter, "", "2026-04-01", "2026-04-01", "2026-06-30"},
		{pay.EveryQuarter, "04-06", "2026-01-05", "2025-10-06", "2026-01-05"},
		{pay.EveryQuarter, "04-06", "2026-01-06", "2026-01-06", "2026-04-05"},
		{pay.EveryYear, "", "2026-01-01", "2026-01-01", "2026-12-31"},
		{pay.EveryYear, "04-06", "2026-04-05", "2025-04-06", "2026-04-05"},
		{pay.EveryYear, "04-06", "2026-04-06", "2026-04-06", "2027-04-05"},
		{pay.EveryYear, "04-06", "2027-12-31", "2027-04-06", "2028-04-05"},
		{pay.EveryYear, "03-01", "2028-02-29", "2027-03-01", "2028-02-29"},
	} {
		from, to, err := pay.Window{Every: c.every, Start: c.start}.Span(c.day)
		if err != nil || from != c.wantFrom || to != c.wants {
			t.Errorf("%s from %q on %s: %s to %s (%v), want %s to %s", c.every, c.start, c.day, from, to, err, c.wantFrom, c.wants)
		}
	}
	for _, w := range []pay.Window{{}, {Every: "week"}, {Every: pay.EveryYear, Start: "04-31"}, {Every: pay.EveryYear, Start: "01-29"}, {Every: pay.EveryYear, Start: "6 April"}} {
		if _, _, err := w.Span("2026-01-01"); err == nil {
			t.Errorf("%+v was accepted", w)
		}
	}
}

// Xland caps its pension over a year beginning 6 April, taxes the income of a month as a whole and
// a temporary contract at one rate on all that is paid. No Go is written for it: that is the test.
func TestXlandAccumulatesWithoutCode(t *testing.T) {
	temporary := map[string]string{"xx.contract": "temporary"}
	got := ledger(t, taxland(t, nil),
		payment{on: "2027-03-31", amount: "700000", insurable: "700000"},
		payment{on: "2027-04-05", amount: "500000", insurable: "500000"},
		payment{on: "2027-04-06", amount: "500000", insurable: "500000"},
		payment{on: "2027-04-20", amount: "200000", insurable: "180000", choices: temporary},
		payment{on: "2027-04-30", amount: "100000", insurable: "100000"},
	)
	for i, want := range []struct{ pension, employer, tax int64 }{
		// 700,000 − 70,000 − 50,000 = 580,000: 20,000 + 114,000.
		{70_000, 140_000, 134_000},
		// The year's 1,200,000 stops at 1,000,000. Tax: 500,000 − 30,000 − 50,000 = 420,000.
		{30_000, 60_000, 86_000},
		// Another pension year, the same tax month: 1,000,000 − 80,000 − 50,000 = 870,000 owes 221,000.
		{50_000, 100_000, 135_000},
		// 15% of all that is paid, nothing taken off.
		{18_000, 36_000, 30_000},
		// The temporary pay and its pension stay out: 1,100,000 − 90,000 − 50,000 = 960,000 owes 248,000.
		{10_000, 20_000, 27_000},
	} {
		p, x := got[i][pension], got[i][incomeTax]
		if p.Employee != want.pension || p.Employer != want.employer || x.Employee != want.tax || x.Employer != 0 {
			t.Errorf("payment %d: pension %d and %d, tax %d; want %+v", i+1, p.Employee, p.Employer, x.Employee, want)
		}
	}
	flat, last := got[3][incomeTax], got[4][incomeTax]
	if flat.Running != nil || flat.Rule != "temporary" || !flat.Base.Equal(dec("200000")) || len(flat.Allowances) != 0 {
		t.Errorf("temporary: %+v", flat)
	}
	if r := last.Running; r.Kept.From != "2027-04-01" || r.Kept.To != "2027-04-30" || !r.Amount.Equal(dec("1100000")) || r.Employee != (pay.Standing{Due: 248_000}) || !last.Amount.Equal(dec("100000")) || !last.Base.Equal(dec("960000")) {
		t.Errorf("standing %+v of %+v", r, last)
	}
}

// 400,000, then 300,000 taken back, then 200,000: the month owes 65,000, 5,000 and 35,000.
func TestWithheldBeyondTheAmountDue(t *testing.T) {
	type step struct {
		employee int64
		paid     pay.Paid
		carried  int64
		review   bool
	}
	first := step{employee: 65_000, paid: pay.Paid{Withheld: 65_000}}
	for _, c := range []struct {
		name   string
		law    pay.OverWithheld
		chosen pay.OverWithheld // on the second payment
		want   [3]step
	}{
		{"handed back", pay.Refund, "", [3]step{first, {-60_000, pay.Paid{Returned: 60_000}, 0, false}, {30_000, pay.Paid{Withheld: 30_000}, 0, false}}},
		{"used up later", pay.CarryForward, "", [3]step{first, {0, pay.Paid{}, 60_000, false}, {0, pay.Paid{}, 30_000, false}}},
		{"left to the year", pay.SettleAnnually, "", [3]step{first, {0, pay.Paid{SetAside: 60_000}, 0, false}, {30_000, pay.Paid{Withheld: 30_000}, 0, false}}},
		{"left to a person", pay.ManualReview, "", [3]step{first, {0, pay.Paid{}, 60_000, true}, {0, pay.Paid{}, 30_000, true}}},
		{"who hands it back", pay.ManualReview, pay.Refund, [3]step{first, {-60_000, pay.Paid{Returned: 60_000}, 0, false}, {30_000, pay.Paid{Withheld: 30_000}, 0, false}}},
		{"who leaves it to the year", pay.ManualReview, pay.SettleAnnually, [3]step{first, {0, pay.Paid{SetAside: 60_000}, 0, false}, {30_000, pay.Paid{Withheld: 30_000}, 0, false}}},
		{"who keeps it for later", pay.ManualReview, pay.CarryForward, [3]step{first, {0, pay.Paid{}, 60_000, false}, {0, pay.Paid{}, 30_000, true}}},
	} {
		second := payment{on: "2027-05-15", amount: "-300000"}
		if c.chosen != "" {
			second.chosen = map[string]pay.Chosen{incomeTax: {Way: c.chosen, Amount: 60_000, From: "2027-05-01"}}
		}
		got := ledger(t, taxland(t, progressiveIs(c.law, pay.Refuse)), payment{on: "2027-05-10", amount: "400000"}, second, payment{on: "2027-05-31", amount: "200000"})
		for i, want := range c.want {
			r := got[i][incomeTax]
			if have := (step{r.Employee, r.Running.Kept.Employee, r.Running.Employee.Carried, r.Running.Review}); have != want {
				t.Errorf("%s, payment %d: %+v, want %+v", c.name, i+1, have, want)
			}
		}
	}
	// A choice is about one amount of one window.
	for name, chosen := range map[string]pay.Chosen{
		"another amount": {Way: pay.Refund, Amount: 59_999, From: "2027-05-01"},
		"another window": {Way: pay.Refund, Amount: 60_000, From: "2027-04-01"},
	} {
		got := ledger(t, taxland(t, progressiveIs(pay.ManualReview, pay.Refuse)), payment{on: "2027-05-10", amount: "400000"},
			payment{on: "2027-05-15", amount: "-300000", chosen: map[string]pay.Chosen{incomeTax: chosen}})
		if r := got[1][incomeTax]; r.Employee != 0 || r.Running.Employee.Carried != 60_000 || !r.Running.Review {
			t.Errorf("%s: %+v", name, r)
		}
	}
	decided := taxland(t, progressiveIs(pay.Refund, pay.Refuse))
	for name, b := range map[string]pay.Bundle{"the law decided": decided, "no decision": taxland(t, nil)} {
		way := pay.CarryForward
		if name == "no decision" {
			way = pay.ManualReview
		}
		if _, err := next(t, b, payment{on: "2027-05-10", amount: "1", chosen: map[string]pay.Chosen{incomeTax: {Way: way, From: "2027-05-01"}}}, new([]pay.Prior)); err == nil {
			t.Errorf("%s: a choice was accepted", name)
		}
	}
}

// Both sides of a contribution are handed back alike.
func TestEmployerIsHandedBack(t *testing.T) {
	got := ledger(t, taxland(t, nil), payment{on: "2027-05-10", amount: "0", insurable: "300000"}, payment{on: "2027-06-10", amount: "0", insurable: "-100000"})
	if r := got[1][pension]; r.Employee != -10_000 || r.Employer != -20_000 || r.Running.Employer.Due != 40_000 {
		t.Errorf("%+v", r)
	}
}

func TestNothingTaxable(t *testing.T) {
	for _, c := range []struct {
		name          string
		first, second string
		want          [2]int64
	}{
		{"under the allowance, then over it", "40000", "40000", [2]int64{0, 3_000}},
		{"nothing at all", "0", "0", [2]int64{0, 0}},
		{"owed to the employer first", "-100000", "200000", [2]int64{0, 5_000}},
	} {
		got := ledger(t, taxland(t, nil), payment{on: "2027-05-10", amount: c.first}, payment{on: "2027-05-20", amount: c.second})
		if a, b := got[0][incomeTax], got[1][incomeTax]; a.Employee != c.want[0] || b.Employee != c.want[1] || a.Running.Review || b.Running.Review {
			t.Errorf("%s: %d then %d, want %v", c.name, a.Employee, b.Employee, c.want)
		}
	}
}

func TestOrderOfPayments(t *testing.T) {
	b := taxland(t, nil)
	var prior []pay.Prior
	for _, y := range []payment{{on: "2027-05-10", seq: 1, amount: "250000"}, {on: "2027-05-10", seq: 2, amount: "100000"}} {
		if _, err := next(t, b, y, &prior); err != nil {
			t.Fatal(err)
		}
	}
	// 350,000 − 50,000 = 300,000 owes 50,000, however the day is cut.
	if held := prior[1].Employee.Withheld + prior[3].Employee.Withheld; prior[1].Element != incomeTax || held != 50_000 {
		t.Errorf("two payments of a day withheld %d", held)
	}
	for _, c := range []struct {
		name string
		y    payment
		ok   bool
	}{
		{"the day before", payment{on: "2027-05-09", seq: 9, amount: "1"}, false},
		{"between the two", payment{on: "2027-05-10", seq: 1, amount: "1"}, false},
		{"the same number", payment{on: "2027-05-10", seq: 2, amount: "1"}, false},
		{"after both", payment{on: "2027-05-10", seq: 3, amount: "1"}, true},
	} {
		_, err := next(t, b, c.y, new(slices.Clone(prior)))
		var u *pay.Unsupported
		if c.ok != (err == nil) || !c.ok && (!errors.As(err, &u) || u.Code != pay.AccumulationOrder) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	// What is recognised later but in another window is no obstacle.
	taxOnly := []pay.Prior{prior[1], prior[3]}
	got, err := next(t, b, payment{on: "2027-04-30", amount: "250000"}, &taxOnly)
	if err != nil || got[incomeTax].Employee != 20_000 {
		t.Errorf("the month before: %d (%v)", got[incomeTax].Employee, err)
	}
}

// The first and the last day of a window belong to it, the days around them do not.
func TestWindowBoundaries(t *testing.T) {
	for _, c := range []struct {
		first, second string
		want          int64
	}{
		{"2027-05-01", "2027-05-31", 75_000},
		{"2027-04-30", "2027-05-01", 20_000},
		{"2027-05-31", "2027-06-01", 20_000},
	} {
		got := ledger(t, taxland(t, nil), payment{on: c.first, amount: "250000"}, payment{on: c.second, amount: "250000"})
		if r := got[1][incomeTax]; r.Employee != c.want {
			t.Errorf("%s then %s: %d, want %d", c.first, c.second, r.Employee, c.want)
		}
	}
}

// Each element is put in its window by the date it goes by: the days worked, or the day they are paid.
func TestWindowOfTheDateRecognised(t *testing.T) {
	b := taxland(t, func(b *pay.Bundle) { b.Elements[0].Recognition = pay.ByPeriod })
	p, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2027-03-01", End: "2027-03-31", PayDate: "2027-04-10"}, "xx")
	if err != nil {
		t.Fatal(err)
	}
	got := one(t, p, payment{amount: "250000", insurable: "100000"}.asCase(nil))
	if r := got[pension].Running; r.Kept.On != "2027-03-31" || r.Kept.To != "2027-04-05" {
		t.Errorf("by the period: %+v", r)
	}
	if r := got[incomeTax].Running; r.Kept.On != "2027-04-10" || r.Kept.From != "2027-04-01" {
		t.Errorf("by the pay date: %+v", r)
	}
}

func TestWhoseTheAccumulationIs(t *testing.T) {
	b := taxland(t, nil)
	var prior []pay.Prior
	if _, err := next(t, b, payment{on: "2027-05-10", amount: "250000"}, &prior); err != nil {
		t.Fatal(err)
	}
	p := on(t, b, "2027-05-20", "")
	compute := func(change func(c *pay.Case)) error {
		c := payment{on: "2027-05-20", seq: 1, amount: "250000"}.asCase(slices.Clone(prior))
		change(&c)
		_, err := p.Compute(platform.RoundLine, []pay.Case{c})
		return err
	}
	if err := compute(func(*pay.Case) {}); err != nil {
		t.Fatal(err)
	}
	var u *pay.Unsupported
	if err := compute(func(c *pay.Case) { c.Before = nil }); !errors.As(err, &u) || u.Code != pay.AccumulationMissing || u.Object != pension {
		t.Errorf("nothing said of earlier payments: %v", err)
	}
	for name, change := range map[string]func(c *pay.Case){
		"no subject":      func(c *pay.Case) { c.Before.Account.Subject = "" },
		"no payer":        func(c *pay.Case) { c.Before.Account.Payer = "" },
		"another payer":   func(c *pay.Case) { c.Before.Account.Payer = "other" },
		"another subject": func(c *pay.Case) { c.Before.Prior[1].Account.Subject = "other" },
		"counted twice":   func(c *pay.Case) { c.Before.Prior = append(c.Before.Prior, prior[1]) },
	} {
		if err := compute(change); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	// Two of one account under one number would each be computed as if alone.
	side := payment{on: "2027-05-20", seq: 1, amount: "250000"}.asCase(prior)
	other := side
	other.Before = &pay.Before{Account: anna, Seq: 1, Prior: prior}
	if _, err := p.Compute(platform.RoundLine, []pay.Case{side, other}); !errors.As(err, &u) || u.Code != pay.AccumulationOrder {
		t.Errorf("two payments at the same time: %v", err)
	}
}

// Income of two pools of one tax adds up apart.
func TestPoolsAreApart(t *testing.T) {
	b := taxland(t, func(b *pay.Bundle) {
		e := &b.Elements[1]
		bonus := e.Who[1]
		a := *bonus.Accumulate
		a.Pool = "bonus"
		bonus.ID, bonus.Accumulate, bonus.When = "bonus", &a, e.Who[0].When
		e.Who = []pay.Rule{bonus, e.Who[1]}
	})
	temporary := map[string]string{"xx.contract": "temporary"}
	got := ledger(t, b, payment{on: "2027-05-10", amount: "250000"}, payment{on: "2027-05-11", amount: "250000", choices: temporary},
		payment{on: "2027-05-12", amount: "250000"}, payment{on: "2027-05-13", amount: "250000", choices: temporary})
	for i, want := range []int64{20_000, 20_000, 75_000, 75_000} {
		if r := got[i][incomeTax]; r.Employee != want {
			t.Errorf("payment %d: %d, want %d", i+1, r.Employee, want)
		}
	}
}

// Arguments picked by a classification are a price of their own.
func TestAccumulationWithArgumentsByClass(t *testing.T) {
	classed := func(change pay.PolicyChange) pay.Bundle {
		return taxland(t, func(b *pay.Bundle) {
			b.Classifications = []pay.Classification{{ID: "xx.kind", Names: map[string]string{"en": "Kind"}, Owner: pay.OfEmployment, From: "2026-01-01",
				Values: []pay.Choice{{ID: "short", Names: map[string]string{"en": "Short"}}, {ID: "long", Names: map[string]string{"en": "Long"}}},
				Rules:  []pay.ClassRule{{ID: "short", When: []pay.Condition{{Fact: "xx.contract", In: []string{"temporary"}}}, Is: "short"}}, Otherwise: "long"}}
			r := &b.Elements[0].Who[0]
			r.Accumulate.PolicyChange = change
			r.Per = &pay.Per{Class: "xx.kind", Args: map[string]json.RawMessage{"short": json.RawMessage(`{"employee": "0.2"}`)}}
		})
	}
	first := payment{on: "2027-05-10", amount: "0", insurable: "100000"}
	second := payment{on: "2027-05-11", amount: "0", insurable: "100000", choices: map[string]string{"xx.contract": "temporary"}}
	if r := ledger(t, classed(pay.Restate), first, second)[1][pension]; r.Employee != 30_000 || r.Employer != -20_000 {
		t.Errorf("restated: %d and %d", r.Employee, r.Employer)
	}
	var prior []pay.Prior
	b := classed(pay.Refuse)
	if _, err := next(t, b, first, &prior); err != nil {
		t.Fatal(err)
	}
	var u *pay.Unsupported
	if _, err := next(t, b, second, &prior); !errors.As(err, &u) || u.Code != pay.PolicyChangesWithinWindow {
		t.Errorf("refused: %v", err)
	}
}

func one(t *testing.T, p *pay.Policy, c pay.Case) map[string]pay.Result {
	t.Helper()
	res, err := p.Compute(platform.RoundLine, []pay.Case{c})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]pay.Result{}
	for _, r := range res[0] {
		out[r.Element] = r
	}
	return out
}

// A contribution each region declares for itself is two; one the country declares is one, and moving
// to a region with another rate within the window is another law.
func TestAccumulationByPlace(t *testing.T) {
	regional := func(places ...string) pay.Bundle {
		return taxland(t, func(b *pay.Bundle) {
			for _, place := range places {
				b.Params = append(b.Params, pay.Param{ID: "xx.pension_rate", Kind: pay.Rate, Jurisdiction: place, From: "2026-01-01", Value: "0.2"})
			}
		})
	}
	declared := taxland(t, func(b *pay.Bundle) {
		north, south := b.Elements[0], b.Elements[0]
		north.Jurisdiction, south.Jurisdiction = "xx.north", "xx.south"
		b.Elements = append(b.Elements, north, south)
	})
	leaves := taxland(t, func(b *pay.Bundle) {
		north := b.Elements[0]
		north.Jurisdiction, north.From = "xx.north", "2027-06-01"
		b.Elements = append(b.Elements, north)
		b.Params = append(b.Params, pay.Param{ID: "xx.pension_rate", Kind: pay.Rate, Jurisdiction: "xx.north", From: "2026-01-01", Value: "0.2"})
	})
	moved := func(from, to string) []payment {
		return []payment{{on: "2027-05-10", amount: "0", insurable: "900000", place: from}, {on: "2027-06-10", amount: "0", insurable: "900000", place: to}}
	}
	got := ledger(t, declared, moved("xx.north", "xx.south")...)
	if r := got[1][pension]; r.Employee != 90_000 || r.Running.Kept.Scope != "xx.south" {
		t.Errorf("side by side: %+v", r)
	}
	got = ledger(t, regional("xx.north"), moved("xx.north", "xx.north")...)
	if r := got[1][pension]; r.Employee != 20_000 {
		t.Errorf("in one place up to the cap: %d", r.Employee)
	}
	for name, c := range map[string]struct {
		b    pay.Bundle
		both []payment
	}{
		"to a region with a rate":     {regional("xx.north"), moved("xx", "xx.north")},
		"between regions with a rate": {regional("xx.north", "xx.south"), moved("xx.north", "xx.south")},
		"to a region that declares":   {declared, moved("xx", "xx.north")},
		"a region begins to declare":  {leaves, moved("xx.north", "xx.north")},
	} {
		var prior []pay.Prior
		if _, err := next(t, c.b, c.both[0], &prior); err != nil {
			t.Fatal(name, err)
		}
		_, err := next(t, c.b, c.both[1], &prior)
		var u *pay.Unsupported
		if !errors.As(err, &u) || u.Code != pay.PolicyChangesWithinWindow {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestLawChangesWithinWindow(t *testing.T) {
	param := func(v pay.Param) func(*pay.Bundle) {
		return func(b *pay.Bundle) { b.Params = append(b.Params, v) }
	}
	table := func(rate string) pay.Param {
		upper := dec("200000")
		return pay.Param{ID: "xx.tax_table", Kind: pay.Brackets, From: "2027-05-15", Brackets: []pay.Bracket{{Upper: &upper, Rate: dec(rate)}, {Rate: dec("0.3")}}}
	}
	// A version of an element from the middle of the window on.
	version := func(i int, change func(e *pay.Element)) func(*pay.Bundle) {
		return func(b *pay.Bundle) {
			e := b.Elements[i]
			e.From, e.Who = "2027-05-15", slices.Clone(e.Who)
			change(&e)
			b.Elements = append(b.Elements, e)
		}
	}
	both := func(changes ...func(*pay.Bundle)) func(*pay.Bundle) {
		return func(b *pay.Bundle) {
			for _, c := range changes {
				c(b)
			}
		}
	}
	for _, c := range []struct {
		name         string
		change       func(*pay.Bundle)
		pension, tax int64
		refused      string
	}{
		// 600,000 insured by 20% owes 120,000, of which 30,000 is withheld; the tax follows.
		{"a rate restated over the year", param(pay.Param{ID: "xx.pension_rate", Kind: pay.Rate, From: "2027-05-15", Value: "0.2"}), 90_000, 63_000, ""},
		{"a rate issued again as it was", param(pay.Param{ID: "xx.pension_rate", Kind: pay.Rate, From: "2027-05-15", Value: "0.10"}), 30_000, 81_000, ""},
		{"an allowance issued again as it was", param(pay.Param{ID: "xx.allowance", Kind: pay.Amount, From: "2027-05-15", Value: "50000.0"}), 30_000, 81_000, ""},
		{"a rate this element does not read", param(pay.Param{ID: "xx.temporary_rate", Kind: pay.Rate, From: "2027-05-15", Value: "0.5"}), 30_000, 81_000, ""},
		{"a table the law does not restate", param(table("0.2")), 0, 0, incomeTax},
		// 600,000 − 60,000 − 50,000 = 490,000 owes 40,000 + 87,000, less 26,000 withheld.
		{"a table it does", both(progressiveIs(pay.Refund, pay.Restate), param(table("0.2"))), 30_000, 101_000, ""},
		{"an allowance", param(pay.Param{ID: "xx.allowance", Kind: pay.Amount, From: "2027-05-15", Value: "60000"}), 0, 0, incomeTax},
		{"the cap of a base", param(pay.Param{ID: "xx.pension_cap", Kind: pay.Amount, From: "2027-05-15", Value: "400000"}), 10_000, 87_000, ""},
		{"what the base is made of, even restated", version(0, func(e *pay.Element) { e.Base.Include = []string{"xx.paid"} }), 0, 0, pension},
		{"another window", version(0, func(e *pay.Element) {
			a := *e.Who[0].Accumulate
			a.Window.Start = ""
			e.Who[0].Accumulate = &a
		}), 0, 0, pension},
		// "All contributions" takes a new one in: what it takes off is what was withheld.
		// 600,000 − 60,000 − 30,000 − 50,000 = 460,000 owes 98,000.
		{"a contribution that begins", func(b *pay.Bundle) {
			levy := b.Elements[0]
			rule := levy.Who[0]
			rule.Accumulate, levy.Who = nil, []pay.Rule{rule}
			levy.ID, levy.From = "xx.levy", "2027-05-15"
			b.Elements = append(b.Elements, levy)
		}, 30_000, 72_000, ""},
		{"a new version of the same rule", version(0, func(e *pay.Element) { e.Names = map[string]string{"en": "Pensions"} }), 30_000, 81_000, ""},
	} {
		b := taxland(t, c.change)
		var prior []pay.Prior
		if _, err := next(t, b, payment{on: "2027-05-10", amount: "300000", insurable: "300000"}, &prior); err != nil {
			t.Fatal(c.name, err)
		}
		got, err := next(t, b, payment{on: "2027-05-20", amount: "300000", insurable: "300000"}, &prior)
		var u *pay.Unsupported
		if errors.As(err, &u); c.refused != "" {
			if u == nil || u.Code != pay.PolicyChangesWithinWindow || u.Object != c.refused {
				t.Errorf("%s: %v, want %s refused", c.name, err, c.refused)
			}
			continue
		}
		if err != nil || got[pension].Employee != c.pension || got[incomeTax].Employee != c.tax {
			t.Errorf("%s: pension %d, tax %d (%v); want %d, %d", c.name, got[pension].Employee, got[incomeTax].Employee, err, c.pension, c.tax)
		}
	}
}

// A window the old law left open is not forgotten because the new law has another, or none.
func TestWindowLeftOpen(t *testing.T) {
	quarter := func(change func(r *pay.Rule)) pay.Bundle {
		return taxland(t, func(b *pay.Bundle) {
			e := b.Elements[1]
			e.From, e.Who = "2027-05-01", slices.Clone(e.Who)
			change(&e.Who[1])
			b.Elements[1].Who[1].Accumulate.Window.Every = pay.EveryQuarter
			b.Elements = append(b.Elements, e)
		})
	}
	monthly := func(pool string) func(r *pay.Rule) {
		return func(r *pay.Rule) {
			a := *r.Accumulate
			a.Pool, a.Window.Every = pool, pay.EveryMonth
			r.Accumulate = &a
		}
	}
	for _, c := range []struct {
		name          string
		change        func(r *pay.Rule)
		first, second string
		ok            bool
	}{
		{"a month within the quarter", monthly("progressive"), "2027-04-10", "2027-05-10", false},
		{"a pool renamed", monthly("income"), "2027-04-10", "2027-05-10", false},
		{"payment by payment", func(r *pay.Rule) { r.Accumulate = nil }, "2027-04-10", "2027-05-10", false},
		{"a quarter that had ended", monthly("progressive"), "2027-03-31", "2027-05-10", true},
		{"a pool that had ended", monthly("income"), "2027-03-31", "2027-05-10", true},
	} {
		b := quarter(c.change)
		var prior []pay.Prior
		if _, err := next(t, b, payment{on: c.first, amount: "250000"}, &prior); err != nil {
			t.Fatal(c.name, err)
		}
		_, err := next(t, b, payment{on: c.second, amount: "250000"}, &prior)
		var u *pay.Unsupported
		if c.ok != (err == nil) || !c.ok && (!errors.As(err, &u) || u.Code != pay.PolicyChangesWithinWindow || u.Object != incomeTax) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}

// A window owes the same however its total is cut, by a law that looks at nothing but the total.
func TestCuttingATotalChangesNothing(t *testing.T) {
	b := taxland(t, progressiveIs(pay.Refund, pay.Refuse))
	r := rand.New(rand.NewPCG(1, 2))
	for range 300 {
		total, cuts := r.Int64N(15_000_000), 2+r.IntN(5)
		payments, left := make([]payment, cuts), decimal.New(total, -1)
		whole := payment{on: "2027-05-31", amount: left.String(), insurable: left.String()}
		for i := range payments {
			// A part may be more than what is left, so later ones take some back.
			part := left
			if i < cuts-1 {
				part = decimal.New(r.Int64N(8_000_000)-2_000_000, -1)
			}
			left = left.Sub(part)
			payments[i] = payment{on: "2027-05-1" + string(rune('0'+i/2)), seq: i, amount: part.String(), insurable: part.String()}
		}
		want := ledger(t, b, whole)[0]
		sum := map[string][2]int64{}
		for _, got := range ledger(t, b, payments...) {
			for id, r := range got {
				sum[id] = [2]int64{sum[id][0] + r.Employee, sum[id][1] + r.Employer}
			}
		}
		for id, w := range want {
			if sum[id] != [2]int64{w.Employee, w.Employer} {
				t.Fatalf("%s of %s cut into %+v: %v, want %d and %d", id, whole.amount, payments, sum[id], w.Employee, w.Employer)
			}
		}
	}
}

// Whatever the law does with the excess, and in both roundings: withheld, less returned and set
// aside, is what the window owes and what is carried.
func TestNothingWithheldIsLost(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for _, mode := range []platform.Rounding{platform.RoundLine, platform.RoundTotal} {
		for _, way := range []pay.OverWithheld{pay.Refund, pay.CarryForward, pay.SettleAnnually, pay.ManualReview} {
			b := taxland(t, func(b *pay.Bundle) {
				progressiveIs(way, pay.Refuse)(b)
				b.Elements[0].Who[0].Accumulate.OverWithheld = way
				// What a tax deducts is what was withheld, which the excess is part of.
				b.Elements[1].Base.Deduct = nil
			})
			p := on(t, b, "2027-05-10", "")
			for range 40 {
				const people = 7
				prior, totals := make([][]pay.Prior, people), make([]decimal.Decimal, people)
				held := make([]map[string]int64, people)
				for i := range held {
					held[i] = map[string]int64{}
				}
				var last [][]pay.Result
				for seq := range 5 {
					cases := make([]pay.Case, people)
					for i := range cases {
						part := decimal.New(r.Int64N(8_000_000)-3_000_000, -1)
						totals[i] = totals[i].Add(part)
						cases[i] = payment{seq: seq, amount: part.String(), insurable: part.String()}.of(i, prior[i])
					}
					var err error
					if last, err = p.Compute(mode, cases); err != nil {
						t.Fatal(err)
					}
					for i, person := range last {
						for _, r := range person {
							k := r.Running.Kept
							prior[i] = append(prior[i], k)
							held[i][r.Element] += k.Employee.Withheld - k.Employee.Returned - k.Employee.SetAside
							if s := r.Running.Employee; held[i][r.Element] != s.Due+s.Carried || s.Carried < 0 {
								t.Fatalf("%s %s: holds %d, standing %+v", mode, way, held[i][r.Element], s)
							}
							if r.Employee != k.Employee.Withheld-k.Employee.Returned || r.Employee < 0 && way != pay.Refund {
								t.Fatalf("%s %s: pays %d, kept %+v", mode, way, r.Employee, k.Employee)
							}
							if r.Running.Review && way != pay.ManualReview {
								t.Fatalf("%s %s: left to a person", mode, way)
							}
						}
					}
				}
				// The window owes what one payment of its total would, rounding over everyone included.
				once := make([]pay.Case, people)
				for i := range once {
					once[i] = payment{amount: totals[i].String(), insurable: totals[i].String()}.of(i, nil)
				}
				want, err := p.Compute(mode, once)
				if err != nil {
					t.Fatal(err)
				}
				for i := range want {
					for j, w := range want[i] {
						if got := last[i][j].Running; got.Employee.Due != w.Employee || got.Employer.Due != w.Employer {
							t.Fatalf("%s %s, %s: owes %+v and %+v, want %d and %d", mode, way, w.Element, got.Employee, got.Employer, w.Employee, w.Employer)
						}
					}
				}
			}
		}
	}
}

// Allocating a total moves a unit between two people from one payment to the next. Nobody has to
// decide about it, and it is not handed back.
func TestUnitMovedByRounding(t *testing.T) {
	b := taxland(t, func(b *pay.Bundle) { b.Elements[0].Who[0].Accumulate.OverWithheld = pay.ManualReview })
	p := on(t, b, "2027-05-10", "")
	run := func(seq int, before [2][]pay.Prior, amounts ...string) [][]pay.Result {
		var cases []pay.Case
		for i, a := range amounts {
			cases = append(cases, payment{seq: seq, amount: "0", insurable: a}.of(i, before[i]))
		}
		res, err := p.Compute(platform.RoundTotal, cases)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	// 10.4 and 10.3 make 21: the first has the larger fraction. Then 10.4 and 10.45.
	first := run(1, [2][]pay.Prior{}, "104", "103")
	if a, b := first[0][0].Employee, first[1][0].Employee; a != 11 || b != 10 {
		t.Fatalf("%d and %d", a, b)
	}
	keep := func(i int) []pay.Prior { return []pay.Prior{first[i][0].Running.Kept, first[i][1].Running.Kept} }
	then := run(2, [2][]pay.Prior{keep(0), keep(1)}, "0", "1.5")
	if r := then[0][0]; r.Employee != 0 || r.Running.Employee != (pay.Standing{Due: 10, Carried: 1}) || r.Running.Review {
		t.Errorf("%+v", *r.Running)
	}
	if r := then[1][0]; r.Employee != 1 {
		t.Errorf("the other pays %d", r.Employee)
	}
}

// Rounded person by person, one unit too many is an excess like any other.
func TestUnitInExcess(t *testing.T) {
	got := ledger(t, taxland(t, nil), payment{on: "2027-05-10", amount: "0", insurable: "6"}, payment{on: "2027-05-11", amount: "0", insurable: "-2"})
	if a, b := got[0][pension], got[1][pension]; a.Employee != 1 || b.Employee != -1 {
		t.Errorf("%d then %d", a.Employee, b.Employee)
	}
}

// A rule's own base counts as read and asked, like the element's.
func TestRuleWithItsOwnBase(t *testing.T) {
	b := taxland(t, func(b *pay.Bundle) {
		b.Params = append(b.Params, pay.Param{ID: "xx.temporary_cap", Kind: pay.Amount, From: "2026-01-01", Value: "150000"},
			pay.Param{ID: "xx.per_child", Kind: pay.Amount, From: "2026-01-01", Value: "10000"})
		own := b.Elements[1].Who[0].Base
		own.Cap = &pay.Limit{Of: "$xx.temporary_cap"}
		own.Allowances = []pay.Allowance{{Amount: "$xx.per_child", Per: "dependents"}}
	})
	for _, id := range []string{"xx.temporary_cap", "xx.per_child"} {
		if period, payDate := b.ReadBy(id); period || !payDate {
			t.Errorf("%s: read by the period %v, by the pay date %v", id, period, payDate)
		}
	}
	p := on(t, b, "2027-05-10", "")
	if !p.Asks("dependents") {
		t.Error("the allowance of a rule asks for nothing")
	}
	c := payment{amount: "155000", choices: map[string]string{"xx.contract": "temporary"}}.asCase(nil)
	c.Facts["dependents"] = dec("2")
	if r := one(t, p, c)[incomeTax]; r.Employee != 20_250 || !slices.Equal(r.Allowances, []int64{20_000}) {
		t.Errorf("15%% of 135,000: %d after %v", r.Employee, r.Allowances)
	}
	c.Amounts["xx.paid"] = dec("300000")
	if r := one(t, p, c)[incomeTax]; r.Employee != 22_500 {
		t.Errorf("15%% of the cap: %d", r.Employee)
	}
}

func TestAccumulationIsCheckedWithTheBundle(t *testing.T) {
	const progressive = `{"pool": "progressive", "window": {"every": "month"}, "over_withheld": "manual_review", "policy_change": "refuse"}`
	raw := string(file(t, "xland_tax.json"))
	for name, c := range map[string]struct{ old, new, says string }{
		"no pool":               {`"pool": "progressive", `, ``, "without a name"},
		"no window":             {`"window": {"every": "month"}, `, ``, "unknown window"},
		"an unknown window":     {`"every": "month"`, `"every": "payment"`, "unknown window"},
		"a start past the 28th": {`"start": "04-06"`, `"start": "04-30"`, "up to the 28th"},
		"nothing on the excess": {`"over_withheld": "manual_review", `, ``, "beyond the amount due"},
		"nothing on a change":   {`, "policy_change": "refuse"`, ``, "change of the law"},
		"an unknown field":      {`"pool": "progressive"`, `"pool": "progressive", "clamp": true`, "clamp"},
		"an undeclared tag":     {`"base": {"include": ["xx.paid"]}`, `"base": {"include": ["xx.gross"]}`, "undeclared tag"},
		"an empty base":         {`"base": {"include": ["xx.paid"]}`, `"base": {"include": []}`, "includes nothing"},
		"a rate for no one": {`"coverage": "covered",
          "method": "rate",
          "args": {"rate": "$xx.temporary_rate"},`, `"coverage": "not_covered",`, "nothing to compute"},
		"no rate":               {`"args": {"rate": "$xx.temporary_rate"}`, `"args": {}`, "not a plain number"},
		"one pool, two windows": {`"base": {"include": ["xx.paid"]}`, `"accumulate": ` + strings.Replace(progressive, "month", "year", 1), "otherwise than the rule before it"},
	} {
		if !strings.Contains(raw, c.old) {
			t.Fatalf("%s: nothing to change", name)
		}
		if _, err := pay.Parse([]byte(strings.Replace(raw, c.old, c.new, 1)), pay.Extension{}); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
