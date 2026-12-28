package pay_test

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// Payments of one account in one computation follow each other by their numbers, whatever the order
// they are given in, as if they had been computed apart.
func TestPaymentsInTurn(t *testing.T) {
	b := taxland(t, nil)
	p := on(t, b, "2027-05-10", "")
	third := payment{seq: 3, amount: "100000", insurable: "50000"}
	first := payment{seq: 1, amount: "250000", insurable: "100000"}
	second := payment{seq: 2, amount: "250000"}
	var prior []pay.Prior
	want := map[int]map[string]pay.Result{}
	for _, y := range []payment{first, second, third} {
		y.on = "2027-05-10"
		got, err := next(t, b, y, &prior)
		if err != nil {
			t.Fatal(err)
		}
		want[y.seq] = got
	}
	other := first.of(7, nil)
	for _, mode := range []platform.Rounding{platform.RoundLine, platform.RoundTotal} {
		res, err := p.Compute(mode, []pay.Case{third.asCase(nil), first.asCase(nil), other, second.asCase(nil)})
		if err != nil {
			t.Fatal(err)
		}
		for i, seq := range []int{3, 1, 1, 2} {
			for _, r := range res[i] {
				w := want[seq][r.Element]
				if r.Employee != w.Employee || r.Employer != w.Employer || !r.Base.Equal(w.Base) || !r.Given.Equal(w.Given) || !maps.Equal(r.Taken, w.Taken) {
					t.Errorf("%s: case %d, %s: %+v, want %+v", mode, i, r.Element, r, w)
				}
			}
		}
	}
	// The case refused is told by its place among those given, not in its turn.
	bad := third.asCase(nil)
	delete(bad.Amounts, "xx.taxable")
	_, err := p.Compute(platform.RoundLine, []pay.Case{first.asCase(nil), other, bad})
	if c, ok := errors.AsType[*pay.CaseError](err); !ok || c.Case != 2 || c.Element != incomeTax {
		t.Errorf("%v", err)
	}
}

// What each payment took of the allowances and gave to the base adds up to the window's.
func TestPartsOfAWindow(t *testing.T) {
	got := ledger(t, taxland(t, nil), payment{on: "2027-05-10", amount: "30000"}, payment{on: "2027-05-11", amount: "250000"}, payment{on: "2027-05-12", amount: "-40000"})
	taken, given := int64(0), decimal.Zero
	for i, want := range []struct {
		taken int64
		given string
	}{{50_000, "0"}, {0, "230000"}, {0, "-40000"}} {
		r := got[i][incomeTax]
		if r.Taken["personal_allowances"] != want.taken || !r.Given.Equal(dec(want.given)) {
			t.Errorf("payment %d took %v and gave %s", i+1, r.Taken, r.Given)
		}
		if k := r.Running.Kept; !maps.Equal(k.Taken, r.Taken) || !k.Given.Equal(r.Given) {
			t.Errorf("payment %d keeps %v and %s", i+1, k.Taken, k.Given)
		}
		taken, given = taken+r.Taken["personal_allowances"], given.Add(r.Given)
	}
	if last := got[2][incomeTax]; taken != last.Allowances[0] || !given.Equal(last.Base) {
		t.Errorf("%d and %s make %v and %s", taken, given, last.Allowances, last.Base)
	}
	// Payment by payment, the parts are the whole.
	flat := ledger(t, taxland(t, nil), payment{on: "2027-05-10", amount: "200000", choices: map[string]string{"xx.contract": "temporary"}})[0][incomeTax]
	if !flat.Given.Equal(flat.Base) || flat.Taken != nil {
		t.Errorf("%+v", flat)
	}
	// An allowance that ended within the window is handed back whole.
	var prior []pay.Prior
	b := taxland(t, progressiveIs(pay.Refund, pay.Restate))
	if _, err := next(t, b, payment{on: "2027-05-10", amount: "250000"}, &prior); err != nil {
		t.Fatal(err)
	}
	b.Elements[1].Base.Allowances = nil
	r, err := next(t, b, payment{on: "2027-05-11", amount: "0"}, &prior)
	if err != nil || r[incomeTax].Taken["personal_allowances"] != -50_000 || !r[incomeTax].Given.Equal(dec("50000")) {
		t.Errorf("without the allowance: %+v (%v)", r[incomeTax], err)
	}
}

func TestOpenWindows(t *testing.T) {
	p := on(t, taxland(t, nil), "2027-05-10", "")
	open := p.Open()
	if len(open) != 2 {
		t.Fatalf("%+v", open)
	}
	want := []pay.Open{{Element: pension, Pool: "wages", By: pay.ByPayDate, On: "2027-05-10", From: "2027-04-06", To: "2028-04-05", OverWithheld: pay.Refund},
		{Element: incomeTax, Pool: "progressive", By: pay.ByPayDate, On: "2027-05-10", From: "2027-05-01", To: "2027-05-31", OverWithheld: pay.ManualReview, Allowances: []string{"personal_allowances"}}}
	for i, w := range want {
		o := open[i]
		if !slices.Equal(o.Allowances, w.Allowances) {
			t.Errorf("%s takes %v", w.Element, o.Allowances)
		}
		o.Allowances, w.Allowances = nil, nil
		if o.Element != w.Element || o.Pool != w.Pool || o.By != w.By || o.On != w.On || o.From != w.From || o.To != w.To || o.OverWithheld != w.OverWithheld {
			t.Errorf("%+v, want %+v", o, w)
		}
	}
	tax := open[1]
	kept := pay.Prior{Element: incomeTax, Pool: "progressive", From: "2027-05-01", To: "2027-05-31"}
	for name, change := range map[string]func(k *pay.Prior){
		"another element": func(k *pay.Prior) { k.Element = pension },
		"another pool":    func(k *pay.Prior) { k.Pool = "bonus" },
		"a month before":  func(k *pay.Prior) { k.From, k.To = "2027-04-01", "2027-04-30" },
		"a month after":   func(k *pay.Prior) { k.From, k.To = "2027-06-01", "2027-06-30" },
	} {
		k := kept
		if change(&k); tax.Counts(k) {
			t.Errorf("%s counts", name)
		}
	}
	longer := kept
	longer.From, longer.To = "2027-01-01", "2027-12-31"
	if !tax.Counts(kept) || !tax.Counts(longer) {
		t.Error("a window that overlaps does not count")
	}
	gone := kept
	gone.Pool = "bonus"
	if p.Forgets(kept) || !p.Forgets(gone) {
		t.Errorf("forgets %v and %v", p.Forgets(kept), p.Forgets(gone))
	}
	if flat := on(t, taxland(t, func(b *pay.Bundle) { b.Elements[0].Who[0].Accumulate, b.Elements[1].Who[1].Accumulate = nil, nil }), "2027-05-10", ""); flat.Open() != nil {
		t.Errorf("payment by payment: %+v", flat.Open())
	}
}

// What an earlier payment keeps survives being stored.
func TestKeptIsStored(t *testing.T) {
	var prior []pay.Prior
	b := taxland(t, nil)
	if _, err := next(t, b, payment{on: "2027-05-10", amount: "250000", insurable: "100000"}, &prior); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(prior)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{`"account":{"subject":"anna","payer":"acme"}`, `"taken":{"personal_allowances":50000}`, `"withheld":19000`} {
		if !strings.Contains(string(raw), name) {
			t.Errorf("%s is not in %s", name, raw)
		}
	}
	var again []pay.Prior
	if err := json.Unmarshal(raw, &again); err != nil {
		t.Fatal(err)
	}
	then := payment{on: "2027-05-11", amount: "250000"}
	x, err := next(t, b, then, &prior)
	if err != nil {
		t.Fatal(err)
	}
	y, err := next(t, b, then, &again)
	if err != nil || x[incomeTax].Employee != y[incomeTax].Employee {
		t.Errorf("%d, once stored %d (%v)", x[incomeTax].Employee, y[incomeTax].Employee, err)
	}
}

func TestFactOfEarlierPay(t *testing.T) {
	fact := pay.Fact{ID: "xx.paid_before", Names: map[string]string{"en": "Paid before"}, Kind: pay.NumberFact, Owner: pay.OfPerson, Trial: "0",
		Earlier: &pay.Earlier{Element: incomeTax, Pool: "progressive", Window: pay.Window{Every: pay.EveryYear}}}
	for name, c := range map[string]struct {
		change func(f *pay.Fact)
		says   string
	}{
		"as it is":             {func(*pay.Fact) {}, ""},
		"of an employment":     {func(f *pay.Fact) { f.Owner = pay.OfEmployment }, "a person's own"},
		"without a trial":      {func(f *pay.Fact) { f.Trial = "" }, "needs a trial value"},
		"of no pool":           {func(f *pay.Fact) { f.Earlier.Pool = "bonus" }, "has no pool"},
		"of an unknown window": {func(f *pay.Fact) { f.Earlier.Window.Every = "week" }, "unknown window"},
	} {
		f, e := fact, *fact.Earlier
		f.Earlier = &e
		c.change(&f)
		b := bundle(t, "xland_tax.json", pay.Extension{})
		b.Facts = append(slices.Clone(b.Facts), f)
		err := b.Check(pay.Extension{})
		if (err == nil) != (c.says == "") || err != nil && !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if !fact.Flag() || fact.Allows("2") || !fact.Allows("1") {
		t.Error("it is not a yes or a no")
	}
}

func TestTraceAsks(t *testing.T) {
	inner := pay.Trace{Asked: []pay.Asked{{What: "a"}}}
	outer := pay.Trace{Asked: []pay.Asked{{What: "b"}, {What: "class", Why: &inner}}}
	if !outer.Asks("a") || !outer.Asks("b") || outer.Asks("c") {
		t.Error("asks what it did not, or not what it did")
	}
}
