package stock

import (
	"context"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/platform"
	"github.com/taoworklabs/mmerp/internal/shared/stock/internal/store"
)

// CommitmentSource is what one product has promised of an item and not yet moved (Sales: posted
// orders not yet delivered), across the company; it runs one query.
type CommitmentSource func(ctx context.Context, item int64) (decimal.Decimal, error)

// SetCommitmentSources is called once by the composition root: the products sit above stock, so
// they hand their commitments in rather than stock reading their tables.
func (s *Service) SetCommitmentSources(src ...CommitmentSource) { s.commitments = src }

// ItemLevels is an item's stock across the company, to anyone who may view stock somewhere:
// on hand in each warehouse, what the products have promised of it, and what is left.
func (s *Service) ItemLevels(ctx context.Context, item int64) (ItemStock, error) {
	out := ItemStock{Warehouses: []WarehouseLevel{}}
	if err := s.requireView(ctx); err != nil {
		return out, err
	}
	switch ok, err := store.ItemExists.Run(ctx, item); {
	case err != nil:
		return out, err
	case !ok:
		return out, platform.ErrNotFound
	}
	rows, err := store.ItemLevels.Run(ctx, item)
	if err != nil {
		return out, err
	}
	on := decimal.Zero
	for _, r := range rows {
		q, err := decimal.NewFromString(r.OnHand)
		if err != nil {
			return out, err
		}
		on = on.Add(q)
		out.Warehouses = append(out.Warehouses, WarehouseLevel{WarehouseID: r.ID, WarehouseCode: r.Code, WarehouseName: r.Name, OnHand: r.OnHand})
	}
	committed := decimal.Zero
	for _, src := range s.commitments {
		c, err := src(ctx, item)
		if err != nil {
			return out, err
		}
		committed = committed.Add(c)
	}
	out.OnHand, out.Committed, out.Available = on.StringFixed(3), committed.StringFixed(3), on.Sub(committed).StringFixed(3)
	return out, nil
}
