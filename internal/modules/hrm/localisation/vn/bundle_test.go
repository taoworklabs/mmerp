package vn_test

import (
	"errors"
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
		r, err := vn.Calc(p, "line", []vn.PayInput{person(60_000_000)})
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
		r, err := vn.Calc(p, "line", []vn.PayInput{person(30_000_000)})
		if err != nil || r[0].Of(vn.PersonalDeduction, pay.TaxBaseItem) != want || r[0].Of(vn.SocialInsurance, pay.ContributionItem) != 2_400_000 {
			t.Errorf("paid %s: %+v (%v)", paid, r, err)
		}
	}
	var u *pay.Unsupported
	if _, err := b.Resolve(vn.Extension, pay.Period{Start: "2026-06-15", End: "2026-07-14", PayDate: "2026-07-14"}, "vn.r1"); !errors.As(err, &u) || u.Code != pay.PolicyChangesWithinPeriod || u.Object != "vn.base_salary" {
		t.Errorf("a period across 1 July: %v", err)
	}
}
