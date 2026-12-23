package vn_test

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

func TestBundle(t *testing.T) {
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	// Policy resolves the elements without a period: right only while each has one version.
	seen := map[string]bool{}
	for _, e := range b.Elements {
		if seen[e.ID] {
			t.Errorf("%s has a second version: resolve it by the payroll's period", e.ID)
		}
		seen[e.ID] = true
		if e.Names["vi"] == "" || e.Names["en"] == "" {
			t.Errorf("%s lacks a name", e.ID)
		}
	}
	// By itself the bundle prices a month, before and after the base salary rises on 1 July.
	for month, want := range map[string]int64{"2026-06": 3_744_000, "2026-07": 4_048_000} {
		p, err := b.Resolve(vn.Extension, month+"-01", month+"-28", "vn.r1")
		if err != nil {
			t.Fatal(err)
		}
		r, err := vn.Calc(p, "line", []vn.PayInput{person(60_000_000)})
		if err != nil || r[0].SocialInsurance != want {
			t.Errorf("%s: social insurance %d, want %d (%v)", month, r[0].SocialInsurance, want, err)
		}
	}
	var u *pay.Unsupported
	if _, err := b.Resolve(vn.Extension, "2026-06-15", "2026-07-14", "vn.r1"); !errors.As(err, &u) || u.Code != pay.PolicyChangesWithinPeriod || u.Object != "vn.base_salary" {
		t.Errorf("a period across 1 July: %v", err)
	}
}

func TestPolicyRefusesGaps(t *testing.T) {
	var u *pay.Unsupported
	if _, err := vn.Policy(map[string]decimal.Decimal{}, nil, "1"); !errors.As(err, &u) || u.Code != pay.ParamMissing {
		t.Errorf("no values: %v", err)
	}
}
