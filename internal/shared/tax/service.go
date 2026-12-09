// Package tax holds the VAT rates and the VAT computation shared by every product.
package tax

import (
	"context"
	"slices"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/platform"
	"github.com/taoworklabs/mmerp/internal/platform/data"
	"github.com/taoworklabs/mmerp/internal/shared/tax/internal/store"
)

var hundred = decimal.NewFromInt(100)

type Service struct{ d Deps }

// NewService registers the tax role; no product gates it.
func NewService(d Deps) *Service {
	data.RegisterConstraints(data.Constraints{"tax.vat_rates_pkey": ErrRateTaken, "tax.vat_rates_code_check": ErrInvalidRate,
		"tax.vat_rates_dates_check": ErrRateDates})
	d.IAM.RegisterRoles("tax", map[string][]string{"admin": {PermManage}}, "admin")
	return &Service{d: d}
}

// Rates lists every rate to anyone signed in: they are the law, not business data.
func (s *Service) Rates(ctx context.Context) (RateList, error) {
	rows, err := store.VatRates.Run(ctx)
	out := RateList{Rates: make([]Rate, len(rows))}
	for i, r := range rows {
		out.Rates[i] = Rate{Code: r.Code, RateDates: RateDates{ValidFrom: platform.DatePtr(r.ValidFrom), ValidTo: platform.DatePtr(r.ValidTo)}}
	}
	return out, err
}

func (s *Service) CreateRate(ctx context.Context, in Rate) error {
	return s.write(ctx, in, func(ctx context.Context) error {
		return store.CreateVatRate.Run(ctx, store.CreateVatRateParams{Code: in.Code, ValidFrom: platform.NullDate(in.ValidFrom), ValidTo: platform.NullDate(in.ValidTo)})
	})
}

// UpdateRate moves a rate's dates; saved documents keep their amounts, later saves follow the new dates.
func (s *Service) UpdateRate(ctx context.Context, code string, in RateDates) error {
	return s.write(ctx, Rate{Code: code, RateDates: in}, func(ctx context.Context) error {
		n, err := store.UpdateVatRate.Run(ctx, store.UpdateVatRateParams{Code: code, ValidFrom: platform.NullDate(in.ValidFrom), ValidTo: platform.NullDate(in.ValidTo)})
		if err == nil && n == 0 {
			return platform.ErrNotFound
		}
		return err
	})
}

func (s *Service) write(ctx context.Context, r Rate, fn func(context.Context) error) error {
	if err := s.d.IAM.RequireTenantWide(ctx, "tax", PermManage); err != nil {
		return err
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		if err := fn(ctx); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, "tax.vat_rate_saved", map[string]any{"code": r.Code, "valid_from": r.ValidFrom, "valid_to": r.ValidTo})
	})
}

// ValidOn reports which rate codes a line dated date (YYYY-MM-DD) may carry.
func (s *Service) ValidOn(ctx context.Context, date string) (func(code string) bool, error) {
	codes, err := store.VatRatesOn.Run(ctx, platform.NullDate(&date))
	return func(code string) bool { return slices.Contains(codes, code) }, err
}

// VAT is the VAT of each line's net amount. RoundLine rounds each line; RoundTotal works out
// each rate once over the document and allocates it back to that rate's lines.
func VAT(nets []int64, rates []string, mode platform.Rounding) []int64 {
	out := make([]int64, len(nets))
	vats := make([]decimal.Decimal, len(nets)) // unrounded
	for i, n := range nets {
		vats[i] = decimal.NewFromInt(n).Mul(fraction(rates[i]))
	}
	if mode != platform.RoundTotal {
		for i, v := range vats {
			out[i] = platform.Round(v)
		}
		return out
	}
	seen := map[string]bool{}
	for _, rate := range rates {
		if seen[rate] {
			continue
		}
		seen[rate] = true
		var idx []int
		var parts []decimal.Decimal
		for i, r := range rates {
			if r == rate {
				idx, parts = append(idx, i), append(parts, vats[i])
			}
		}
		for j, v := range platform.Allocate(parts) {
			out[idx[j]] = v
		}
	}
	return out
}

// fraction is a rate code as a fraction; none is zero.
func fraction(code string) decimal.Decimal {
	if code == "none" {
		return decimal.Zero
	}
	return decimal.RequireFromString(code).Div(hundred)
}
