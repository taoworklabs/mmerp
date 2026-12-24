package vn_test

import (
	"errors"
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

func TestBundle(t *testing.T) {
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range b.Elements {
		if e.Names["vi"] == "" || e.Names["en"] == "" {
			t.Errorf("%s lacks a name", e.ID)
		}
	}
	// By itself the bundle prices a month, before and after the base salary rises on 1 July.
	for month, want := range map[string]int64{"2026-06": 3_744_000, "2026-07": 4_048_000} {
		p, err := b.Resolve(vn.Extension, pay.Period{Start: month + "-01", End: month + "-28", PayDate: month + "-28"}, "vn.r1")
		if err != nil {
			t.Fatal(err)
		}
		r, err := vn.Calc(p, "line", []vn.PayInput{ordinary(person(60_000_000))})
		if err != nil || r[0].Of(vn.SocialInsurance, pay.ContributionItem) != want {
			t.Errorf("%s: social insurance %d, want %d (%v)", month, r[0].Of(vn.SocialInsurance, pay.ContributionItem), want, err)
		}
	}
	// December's pay handed over in January is taxed by January's law, insured by December's.
	next, err := b.With([]pay.Param{{ID: "vn.personal_deduction", From: "2027-01-01", Value: "20000000"}, {ID: "vn.si_employee", From: "2027-01-01", Value: "0.1"}})
	if err != nil {
		t.Fatal(err)
	}
	for paid, want := range map[string]int64{"2026-12-31": 15_500_000, "2027-01-05": 20_000_000} {
		p, err := next.Resolve(vn.Extension, pay.Period{Start: "2026-12-01", End: "2026-12-31", PayDate: paid}, "vn.r1")
		if err != nil {
			t.Fatal(err)
		}
		r, err := vn.Calc(p, "line", []vn.PayInput{ordinary(person(30_000_000))})
		if err != nil || r[0].Of(vn.PersonalDeduction, pay.TaxBaseItem) != want || r[0].Of(vn.SocialInsurance, pay.ContributionItem) != 2_400_000 {
			t.Errorf("paid %s: %+v (%v)", paid, r, err)
		}
	}
	var u *pay.Unsupported
	if _, err := b.Resolve(vn.Extension, pay.Period{Start: "2026-06-15", End: "2026-07-14", PayDate: "2026-07-14"}, "vn.r1"); !errors.As(err, &u) || u.Code != pay.PolicyChangesWithinPeriod || u.Object != "vn.base_salary" {
		t.Errorf("a period across 1 July: %v", err)
	}
}

// released is the fingerprint of each revision an installation may have in force, whose file is
// kept in released. An installation knows its bundle by it and reads the bundle back with
// whatever version of the app it runs: a field once released stays readable, and neither the
// content of a revision nor how the engine writes it may change. New content is a new revision.
var released = map[string]string{
	"2026-12.3": "371741b7224e1f0661a1beeead1cb0804fd48f88fffa4c5c82f32236d264caa5",
	"2026-12.4": "25ea77dd4fb70c700efec73f2a27f22c32edd1ee8b2870820bac798af32efe4e",
	"2026-12.5": "cb72a0262a340e905e10be9f7e32401038204e531770a4843936f492b5364e22",
}

func TestReleasedBundles(t *testing.T) {
	for revision, want := range released {
		raw, err := os.ReadFile("released/" + revision + ".json")
		if err != nil {
			t.Fatal(err)
		}
		b, err := pay.Parse(raw, vn.Extension)
		if err != nil {
			t.Errorf("%s cannot be read any more: %v", revision, err)
			continue
		}
		if d, err := pay.Digest(b); err != nil || d != want {
			t.Errorf("%s is %s now (%v), released as %s", revision, d, err, want)
		}
	}
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	if d, err := pay.Digest(b); err != nil || d != released[b.Revision] {
		t.Errorf("the bundle says it is %s, with another content: %s (%v)", b.Revision, d, err)
	}
}

// What the tables of rules say that someone should have meant. Which rule comes first where two may
// hold is the law's: an order is written here once someone has read it, "?" on a rule the law leaves
// open. What takes someone out for good comes before what does for the month, and both before what is
// open, so that nobody waits for an answer their case does not turn on.
func TestBundleTables(t *testing.T) {
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	notes, err := b.Tables(vn.Extension)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range notes {
		if n.Kind != pay.Overlap {
			t.Errorf("%s (from %s, %s)", n, n.On, n.In)
		}
	}
	got := map[string]string{}
	for _, e := range b.Elements {
		for _, r := range e.Who {
			mark := ""
			if r.Unsettled != nil {
				mark = "?"
			}
			got[e.ID] = strings.TrimSpace(got[e.ID] + " " + r.ID + mark)
		}
	}
	for _, c := range b.Classifications {
		for _, r := range c.Rules {
			got[c.ID] = strings.TrimSpace(got[c.ID] + " " + r.ID)
		}
	}
	want := map[string]string{
		"vn.si":             "contract pension foreign_short foreign_exempt elsewhere absent allowance? changed? mixed? foreign_mixed? foreign_open? insured",
		"vn.oa":             "contract pension foreign_short foreign_exempt absent allowance? changed? mixed? foreign_mixed? foreign_open? insured",
		"vn.hi":             "contract pension foreign_short foreign_exempt elsewhere absent probation? changed? mixed? foreign_mixed? foreign_open? insured",
		"vn.ui":             "contract foreign pension elsewhere absent allowance? changed? mixed? insured",
		"vn.union":          "contract pension foreign_short foreign_exempt absent elsewhere? allowance? changed? mixed? foreign_mixed? foreign_open? insured",
		"vn.pit":            "resident",
		"vn.contract_class": "service short below_floor probation",
	}
	if !maps.Equal(got, want) {
		t.Errorf("rules in order\n%v, want\n%v", got, want)
	}
}
