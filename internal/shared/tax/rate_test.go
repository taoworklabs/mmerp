package tax_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/coretest"
	"github.com/taoworklabs/mmerp/internal/platform"
	"github.com/taoworklabs/mmerp/internal/shared/tax"
)

func TestRates(t *testing.T) {
	core := coretest.New(t)
	s := tax.NewService(tax.Deps{IAM: core.IAM, Audit: core.Audit})
	l, err := s.Rates(core.Admin)
	codes := func(l tax.RateList) (out []string) {
		for _, r := range l.Rates {
			out = append(out, r.Code)
		}
		return out
	}
	if err != nil || !slices.Equal(codes(l), []string{"10", "8", "5", "0", "none"}) {
		t.Fatalf("seeded rates %v %v", codes(l), err)
	}

	// A new rate needs no code change; the 8 % reduction ends on a date.
	if err := s.CreateRate(core.Admin, tax.Rate{Code: "5.5"}); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateRate(core.Admin, "8", tax.RateDates{ValidTo: new("2026-12-31")}); err != nil {
		t.Fatal(err)
	}
	for date, want := range map[string]bool{"2026-12-31": true, "2027-01-01": false} {
		valid, err := s.ValidOn(core.Admin, date)
		if err != nil || valid("8") != want || !valid("5.5") || !valid("none") || valid("7") {
			t.Fatalf("on %s: 8 valid %v, want %v (%v)", date, valid("8"), want, err)
		}
	}

	for code, want := range map[string]error{"8": tax.ErrRateTaken, "8.0": tax.ErrInvalidRate, "08": tax.ErrInvalidRate, "100": tax.ErrInvalidRate, "vat": tax.ErrInvalidRate} {
		if err := s.CreateRate(core.Admin, tax.Rate{Code: code}); !errors.Is(err, want) {
			t.Errorf("create %q: %v, want %v", code, err, want)
		}
	}
	if err := s.UpdateRate(core.Admin, "10", tax.RateDates{ValidFrom: new("2027-01-01"), ValidTo: new("2026-01-01")}); !errors.Is(err, tax.ErrRateDates) {
		t.Errorf("dates reversed: %v", err)
	}
	if err := s.UpdateRate(core.Admin, "7", tax.RateDates{}); !errors.Is(err, platform.ErrNotFound) {
		t.Errorf("unknown rate: %v", err)
	}
	id, err := core.IAM.CreateUser(core.Admin, "clerk", "clerk", "long enough")
	if err != nil {
		t.Fatal(err)
	}
	clerk := platform.WithActor(core.Ctx, id)
	if _, err := s.Rates(clerk); err != nil {
		t.Errorf("anyone signed in lists rates: %v", err)
	}
	if err := s.CreateRate(clerk, tax.Rate{Code: "7"}); !errors.Is(err, platform.ErrForbidden) {
		t.Errorf("clerk creates: %v", err)
	}
}
