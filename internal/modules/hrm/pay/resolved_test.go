package pay_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

// A customer's value takes the place of the bundle's of the same date, or is a version of its
// own; the bundle stays as it was shipped.
func TestWith(t *testing.T) {
	b := bundle(t, "xland.json", pay.Extension{})
	before, err := pay.Digest(b)
	if err != nil {
		t.Fatal(err)
	}
	own, err := b.With([]pay.Param{
		{ID: "xx.health_rate", From: "2026-01-01", Value: "0.03"},
		{ID: "xx.health_rate", From: "2026-05-01", Value: "0.04"},
		{ID: "xx.local_rate", Jurisdiction: "xx.south", From: "2026-01-01", Value: "0.05"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ day, place, param, want string }{
		{"2026-02-01", "xx.north", "$xx.health_rate", "0.03"},
		{"2026-05-01", "xx.north", "$xx.health_rate", "0.04"},
		{"2026-05-01", "xx.north", "$xx.local_rate", "0.01"},
		{"2026-05-01", "xx.south", "$xx.local_rate", "0.05"},
	} {
		p, err := own.Resolve(pay.Extension{}, pay.Period{Start: c.day, End: c.day, PayDate: c.day}, c.place)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := p.Number(pay.Operand(c.param)); err != nil || got.String() != c.want {
			t.Errorf("%s on %s in %s: %s, want %s (%v)", c.param, c.day, c.place, got, c.want, err)
		}
	}
	if after, _ := pay.Digest(b); after != before {
		t.Error("laying values over the bundle changed it")
	}
	if _, err := b.With([]pay.Param{{ID: "xx.nothing", From: "2026-01-01", Value: "1"}}); err == nil {
		t.Error("a value for no param of the bundle was accepted")
	}
}

// The fingerprint is of the content: a jsonb column reorders keys, inside arguments too.
func TestDigestIgnoresOrder(t *testing.T) {
	var a, b, c pay.Rule
	for raw, into := range map[string]*pay.Rule{
		`{"id":"r","coverage":"covered","method":"m","args":{"x":"1","y":"2"}}`:    &a,
		`{"method":"m","args":{ "y":"2", "x":"1" },"coverage":"covered","id":"r"}`: &b,
		`{"id":"r","coverage":"covered","method":"m","args":{"x":"2","y":"1"}}`:    &c,
	} {
		if err := json.Unmarshal([]byte(raw), into); err != nil {
			t.Fatal(err)
		}
	}
	da, err := pay.Digest(a)
	if err != nil {
		t.Fatal(err)
	}
	if db, _ := pay.Digest(b); db != da {
		t.Error("the same rule in another order has another digest")
	}
	if dc, _ := pay.Digest(c); dc == da {
		t.Error("another rule has the same digest")
	}
}

// What a policy was made of reads back from JSON to a policy that computes the same.
func TestResolvedRoundTrip(t *testing.T) {
	b := bundle(t, "xland.json", pay.Extension{})
	p, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-10-01", End: "2026-10-31", PayDate: "2026-10-31"}, "xx.north")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(p.Resolved())
	if err != nil {
		t.Fatal(err)
	}
	var kept pay.Resolved
	if err := json.Unmarshal(raw, &kept); err != nil {
		t.Fatal(err)
	}
	b.Params, b.Elements = kept.Params, kept.Elements
	again, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-10-01", End: "2026-10-31", PayDate: "2026-10-31"}, "xx.north")
	if err != nil {
		t.Fatal(err)
	}
	d1, _ := pay.Digest(p.Resolved())
	if d2, _ := pay.Digest(again.Resolved()); d1 != d2 {
		t.Error("what was kept resolves to something else")
	}
}

func TestAmounts(t *testing.T) {
	items := func(earned, own, tax, employer int64) []pay.PayItem {
		return []pay.PayItem{{Code: "earned", Class: pay.EarningItem, Amount: earned}, {Code: "base", Class: pay.ContributionBaseItem, Amount: 999},
			{Code: "xx.f", Class: pay.ContributionItem, Amount: own}, {Code: "xx.t", Class: pay.TaxItem, Amount: tax}, {Code: "xx.f", Class: pay.EmployerItem, Amount: employer}}
	}
	a := pay.NewAmounts(items(100, 8, 5, 17))
	if a.Gross != 100 || a.Net != 87 || a.Cost != 117 {
		t.Errorf("%+v", a)
	}
	b := pay.NewAmounts(append(items(200, 16, 10, 35), pay.PayItem{Code: "bonus", Class: pay.EarningItem, Amount: -50}))
	sum := a.Plus(b)
	if sum.Gross != 250 || sum.Net != 211 || sum.Cost != 302 || sum.Of("xx.f", pay.ContributionItem) != 24 || sum.Of("xx.f", pay.EmployerItem) != 52 || sum.Of("bonus", pay.EarningItem) != -50 {
		t.Errorf("sum %+v", sum)
	}
	if !slices.Equal(a.Items, items(100, 8, 5, 17)) {
		t.Error("adding changed what was added to")
	}
	if n := (pay.Amounts{}).Plus(pay.Amounts{}); n.Items == nil || n.Gross != 0 {
		t.Errorf("nothing %+v", n)
	}
}
