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

// recognised is Xland with its national tax going by the pay date.
func recognised(t *testing.T, params ...pay.Param) pay.Bundle {
	t.Helper()
	b := bundle(t, "xland.json", pay.Extension{})
	b.Params, b.Elements = append(slices.Clone(b.Params), params...), slices.Clone(b.Elements)
	for i := range b.Elements {
		if b.Elements[i].ID == "xx.national_tax" {
			b.Elements[i].Recognition = pay.ByPayDate
		}
	}
	if err := b.Check(pay.Extension{}); err != nil {
		t.Fatal(err)
	}
	return b
}

func flat(rate, from string) pay.Param {
	return pay.Param{ID: "xx.tax_table", Kind: pay.Brackets, From: from, Brackets: []pay.Bracket{{Rate: dec(rate)}}}
}

// Tax follows the law of the day it is paid, contributions that of the month worked.
func TestTaxGoesByPayDate(t *testing.T) {
	b := recognised(t, flat("0.5", "2026-10-01"))
	in := pay.Case{Jurisdiction: "xx.north", Amounts: map[string]decimal.Decimal{"xx.insurable": dec("400000"), "xx.taxable": dec("400000")},
		Facts: map[string]decimal.Decimal{"age": dec("45"), "dependents": dec("1"), "personal_allowances": dec("1")}}
	for _, c := range []struct {
		name         string
		at           pay.Period
		pension, tax int64
	}{
		{"paid in the month", pay.Period{Start: "2026-09-01", End: "2026-09-30", PayDate: "2026-09-30"}, 24_000, 23_000},
		// The pension rate of September, half of 260,000 by October's table.
		{"paid in the next one", pay.Period{Start: "2026-09-01", End: "2026-09-30", PayDate: "2026-10-05"}, 24_000, 130_000},
		// A table that changes within the days worked is no ambiguity: one day pays.
		{"paid before the change, worked across it", pay.Period{Start: "2026-08-20", End: "2026-08-31", PayDate: "2026-09-01"}, 24_000, 23_000},
	} {
		p, err := b.Resolve(pay.Extension{}, c.at, "xx.north")
		if err != nil {
			t.Fatal(c.name, err)
		}
		got := compute(t, p, platform.RoundLine, in)[0]
		if got["xx.pension"][0] != c.pension || got["xx.national_tax"][0] != c.tax {
			t.Errorf("%s: pension %d, tax %d; want %d, %d", c.name, got["xx.pension"][0], got["xx.national_tax"][0], c.pension, c.tax)
		}
	}

	within := pay.Period{Start: "2026-09-01", End: "2026-09-30", PayDate: "2026-09-30"}
	mid := recognised(t, flat("0.5", "2026-09-15"))
	if _, err := mid.Resolve(pay.Extension{}, within, "xx.north"); err != nil {
		t.Errorf("a tax table changing while the days are worked: %v", err)
	}
	var u *pay.Unsupported
	rate := recognised(t, pay.Param{ID: "xx.health_rate", Kind: pay.Rate, From: "2026-09-15", Value: "0.03"})
	if _, err := rate.Resolve(pay.Extension{}, within, "xx.north"); !errors.As(err, &u) || u.Object != "xx.health_rate" {
		t.Errorf("a contribution rate changing within the period: %v", err)
	}
	if _, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-09-01", End: "2026-09-30"}, "xx.north"); err == nil {
		t.Error("resolved without a pay date")
	}
}

// A param both kinds of element read has a version for each, and both are kept.
func TestParamReadByBothDates(t *testing.T) {
	b := recognised(t, pay.Param{ID: "xx.personal_allowance", Kind: pay.Amount, From: "2026-10-01", Value: "90000"})
	for i := range b.Elements {
		if b.Elements[i].ID == "xx.health" {
			b.Elements[i].Base.Floor = &pay.Limit{Of: "$xx.personal_allowance"}
		}
	}
	if period, payDate := b.ReadBy("xx.personal_allowance"); !period || !payDate {
		t.Errorf("read by the period %v, by the pay date %v", period, payDate)
	}
	p, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-09-01", End: "2026-09-30", PayDate: "2026-10-05"}, "xx.north")
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, v := range p.Resolved().Params {
		if v.ID == "xx.personal_allowance" {
			kept = append(kept, v.Value)
		}
	}
	if !slices.Equal(kept, []string{"80000", "90000"}) {
		t.Errorf("kept %v", kept)
	}
	res, err := p.Compute(platform.RoundLine, []pay.Case{{Jurisdiction: "xx.north", Amounts: map[string]decimal.Decimal{"xx.insurable": dec("50000"), "xx.taxable": dec("500000")},
		Facts: map[string]decimal.Decimal{"age": dec("45"), "dependents": dec("0"), "personal_allowances": dec("1")}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res[0] {
		if r.Element == "xx.health" && r.Employee != 1_600 { // 2% of the floor of 80,000
			t.Errorf("health %d", r.Employee)
		}
		if r.Element == "xx.national_tax" && r.Allowances[0] != 90_000 {
			t.Errorf("allowance %d", r.Allowances[0])
		}
	}
}

// Which date picks a param's version, for who must know what a change of it reaches.
func TestReadBy(t *testing.T) {
	b := recognised(t)
	for param, want := range map[string][2]bool{
		"xx.tax_table":           {false, true}, // in the arguments
		"xx.dependent_allowance": {false, true},
		"xx.health_cap":          {true, false},
		"xx.pension_from_50":     {true, false},
		"xx.read_by_code_only":   {true, false},
	} {
		if period, payDate := b.ReadBy(param); period != want[0] || payDate != want[1] {
			t.Errorf("%s: by the period %v, by the pay date %v", param, period, payDate)
		}
	}
}

// The element itself is picked by its date too: a tax that begins on 1 October is due on
// September's pay handed over after that, and one replaced by then is not.
func TestElementGoesByPayDate(t *testing.T) {
	b := recognised(t)
	var old pay.Element
	for _, e := range b.Elements {
		if e.ID == "xx.national_tax" {
			old = e
		}
	}
	levy, later := old, old
	levy.ID, levy.From = "xx.solidarity_tax", "2026-10-01"
	later.From, later.Base.Allowances = "2026-10-01", nil
	b.Elements = append(b.Elements, levy, later)
	for paid, want := range map[string][2]int{"2026-09-30": {0, len(old.Base.Allowances)}, "2026-10-05": {1, 0}} {
		p, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-09-01", End: "2026-09-30", PayDate: paid}, "xx.north")
		if err != nil {
			t.Fatal(err)
		}
		levies, allowances := 0, -1
		for _, e := range p.Resolved().Elements {
			switch e.ID {
			case levy.ID:
				levies++
			case old.ID:
				allowances = len(e.Base.Allowances)
			}
		}
		if levies != want[0] || allowances != want[1] {
			t.Errorf("paid %s: %d new taxes, the old one with %d allowances; want %v", paid, levies, allowances, want)
		}
	}
}

// A value for settling a year is no part of a payroll's policy: neither one that comes nor one
// that changes, even within the period.
func TestAnnualParam(t *testing.T) {
	annual := func(from, value string) pay.Param {
		return pay.Param{ID: "xx.months_given", Kind: pay.Number, From: from, Value: value, Use: pay.Annual}
	}
	at := pay.Period{Start: "2026-09-01", End: "2026-09-30", PayDate: "2026-10-05"}
	digest := func(b pay.Bundle) string {
		t.Helper()
		p, err := b.Resolve(pay.Extension{}, at, "xx.north")
		if err != nil {
			t.Fatal(err)
		}
		d, err := pay.Digest(p.Resolved())
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	b := recognised(t, annual("2026-01-01", "12"), annual("2026-09-15", "13"))
	if digest(b) != digest(recognised(t)) {
		t.Error("it moves a payroll")
	}
	if period, payDate := b.ReadBy("xx.months_given"); period || payDate {
		t.Errorf("read by the period %v, by the pay date %v", period, payDate)
	}
	own, err := b.With([]pay.Param{{ID: "xx.months_given", From: "2027-01-01", Value: "11"}})
	if err != nil || own.Check(pay.Extension{}) != nil || digest(own) != digest(b) {
		t.Errorf("a customer's own value: %v, %v", err, own.Check(pay.Extension{}))
	}
	mixed := b
	mixed.Params = append(slices.Clone(b.Params), pay.Param{ID: "xx.months_given", Kind: pay.Number, From: "2028-01-01", Value: "12"})
	if err := mixed.Check(pay.Extension{}); err == nil || !strings.Contains(err.Error(), "changes use") {
		t.Errorf("one version for the year, another for payrolls: %v", err)
	}
}
