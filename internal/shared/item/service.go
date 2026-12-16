// Package item owns the item catalogue: goods and services every product sells or buys.
package item

import (
	"cmp"
	"context"
	"errors"
	"reflect"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/platform"
	"github.com/taoworklabs/mmerp/internal/platform/data"
	"github.com/taoworklabs/mmerp/internal/shared/item/internal/store"
)

// Type is the item's record type; its code series has the same name.
const Type = "item.item"

type Service struct{ d Deps }

// NewService registers the item roles, code series and record type; no product gates them.
func NewService(d Deps) *Service {
	data.RegisterConstraints(data.Constraints{"item.items_code_key": ErrCodeTaken, "item.items_negative_quantity": ErrNegativeNotQuantity,
		"item.items_vat_rate_fkey": ErrInvalidVatRate})
	d.IAM.RegisterRoles("item", map[string][]string{
		"viewer": {PermView},
		"admin":  {PermView, PermManage},
	}, "admin")
	d.Numbering.RegisterSeries(Type, "", "HH")
	// Managing is granted tenant-wide only, so holding it anywhere covers every item.
	d.Record.Register(record.Type{Code: Type, Product: "item", Kind: record.Catalog, Shared: true, Anywhere: true,
		Perms:  record.Perms{View: PermView, Edit: PermManage, ViewFiles: PermView, Attach: PermManage},
		Locate: locate})
	return &Service{d: d}
}

func locate(ctx context.Context, id int64) (int64, error) {
	_, err := store.GetItem.Run(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, platform.ErrNotFound
	}
	return 0, err
}

// Items lists the catalogue to anyone who may view it at some org unit.
func (s *Service) Items(ctx context.Context, f ItemFilter) (ItemList, error) {
	out := ItemList{Items: []Item{}}
	sc, err := s.d.IAM.Scope(ctx, "item", PermView)
	if err != nil {
		return out, err
	}
	if !sc.Any() {
		return out, platform.ErrForbidden
	}
	page, err := itemList.Run(ctx, itemQuery(f))
	if err != nil {
		return out, err
	}
	out.Total = page.Total
	for _, r := range page.Items {
		out.Items = append(out.Items, toItem(r))
	}
	return out, nil
}

// Item returns one item; one the actor may not view does not exist.
func (s *Service) Item(ctx context.Context, id int64) (ItemDetail, error) {
	ref := record.Ref{Type: Type, ID: id}
	if err := s.d.Record.Visible(ctx, ref, record.View); err != nil {
		return ItemDetail{}, err
	}
	r, err := store.GetItem.Run(ctx, id)
	if err != nil {
		return ItemDetail{}, err
	}
	actions, err := s.d.Record.Actions(ctx, record.Doc{Ref: ref})
	return ItemDetail{Item: toItem(r), Version: r.Version, AllowedActions: actions}, err
}

// CreateItem adds an item; the catalogue is managed tenant-wide.
func (s *Service) CreateItem(ctx context.Context, in NewItem) (int64, error) {
	var id int64
	err := s.write(ctx, func(ctx context.Context) error {
		var err error
		if in.Code, err = s.d.Numbering.Code(ctx, Type, in.Code, store.ItemCodeTaken.Run); err != nil {
			return err
		}
		in.ItemFields = trim(in.ItemFields)
		in.Tracking = ptr(cmp.Or(deref(in.Tracking), TrackNone))
		in.AllowNegative = ptr(deref(in.AllowNegative))
		id, err = store.CreateItem.Run(ctx, store.CreateItemParams{Code: in.Code, Name: in.Name, Unit: in.Unit, Price: in.Price, VatRate: in.VatRate, Active: in.Active,
			Tracking: *in.Tracking, AllowNegative: *in.AllowNegative})
		if err != nil {
			return err
		}
		return s.d.Audit.RecordChanges(ctx, "item.item_created", audit.Ref{Type: Type, ID: id},
			append([]audit.Change{{Field: "code", New: in.Code}}, changes(ItemFields{}, in.ItemFields)...))
	})
	return id, err
}

// UpdateItem replaces an item's fields; its code never changes. Tracking and allow_negative left
// out keep what is stored.
func (s *Service) UpdateItem(ctx context.Context, id int64, in ItemFields) error {
	return s.update(ctx, id, nil, func(old ItemFields) ItemFields {
		in.Tracking = cmp.Or(in.Tracking, old.Tracking)
		in.AllowNegative = cmp.Or(in.AllowNegative, old.AllowNegative)
		return in
	})
}

// PatchItem changes the fields sent, made on the item at p.Version, and returns the item as
// saved. The fields left out keep what is stored when the item is locked, so two edits of
// different fields never write each other's old values back.
func (s *Service) PatchItem(ctx context.Context, id int64, p ItemPatch) (ItemDetail, error) {
	err := s.update(ctx, id, &p.Version, func(f ItemFields) ItemFields {
		f.Name = *cmp.Or(p.Name, &f.Name)
		f.Unit = *cmp.Or(p.Unit, &f.Unit)
		f.Price = *cmp.Or(p.Price, &f.Price)
		f.VatRate = *cmp.Or(p.VatRate, &f.VatRate)
		f.Active = *cmp.Or(p.Active, &f.Active)
		f.Tracking = cmp.Or(p.Tracking, f.Tracking)
		f.AllowNegative = cmp.Or(p.AllowNegative, f.AllowNegative)
		return f
	})
	if err != nil {
		return ItemDetail{}, err
	}
	return s.Item(ctx, id)
}

// update writes the fields build makes of the locked item's. A nil version skips the version
// check: the catalogue's own list has always saved the item as it read it.
func (s *Service) update(ctx context.Context, id int64, version *int32, build func(ItemFields) ItemFields) error {
	return s.write(ctx, func(ctx context.Context) error {
		r, err := store.LockItem.Run(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return platform.ErrNotFound
		}
		if err != nil {
			return err
		}
		if version != nil && *version != r.Version {
			return record.ErrVersionConflict
		}
		old := fieldsOf(r)
		in := trim(build(old))
		if reflect.DeepEqual(old, in) {
			return nil
		}
		_, err = store.UpdateItem.Run(ctx, store.UpdateItemParams{ID: id, Name: in.Name, Unit: in.Unit, Price: in.Price, VatRate: in.VatRate, Active: in.Active,
			Tracking: pgtype.Text{String: *in.Tracking, Valid: true}, AllowNegative: pgtype.Bool{Bool: *in.AllowNegative, Valid: true}})
		if errors.Is(err, pgx.ErrNoRows) {
			// The row is locked and exists, so only a tracking change after moves refuses.
			return ErrTrackingLocked
		}
		if err != nil {
			return err
		}
		return s.d.Audit.RecordChanges(ctx, "item.item_updated", audit.Ref{Type: Type, ID: id}, changes(old, in))
	})
}

func (s *Service) write(ctx context.Context, fn func(context.Context) error) error {
	if err := s.d.IAM.RequireTenantWide(ctx, "item", PermManage); err != nil {
		return err
	}
	return platform.InTx(ctx, fn)
}

func deref[T any](p *T) (v T) {
	if p != nil {
		v = *p
	}
	return v
}

func ptr[T any](v T) *T { return &v }

func trim(in ItemFields) ItemFields {
	in.Name, in.Unit = strings.TrimSpace(in.Name), strings.TrimSpace(in.Unit)
	return in
}

func toItem(r store.ItemItem) Item {
	return Item{ID: r.ID, Code: r.Code, Name: r.Name, Unit: r.Unit, Price: r.Price, VatRate: r.VatRate, Active: r.Active,
		Tracking: r.Tracking, AllowNegative: r.AllowNegative}
}

func fieldsOf(r store.ItemItem) ItemFields {
	return ItemFields{Name: r.Name, Unit: r.Unit, Price: r.Price, VatRate: r.VatRate, Active: r.Active, Tracking: &r.Tracking, AllowNegative: &r.AllowNegative}
}

func changes(old, n ItemFields) []audit.Change {
	return []audit.Change{
		{Field: "name", Old: old.Name, New: n.Name},
		{Field: "unit", Old: old.Unit, New: n.Unit},
		{Field: "price", Old: old.Price, New: n.Price},
		{Field: "vat_rate", Old: old.VatRate, New: n.VatRate},
		{Field: "active", Old: old.Active, New: n.Active},
		{Field: "tracking", Old: deref(old.Tracking), New: deref(n.Tracking)},
		{Field: "allow_negative", Old: deref(old.AllowNegative), New: deref(n.AllowNegative)},
	}
}
