package purchase_test

import (
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/setting"
	"github.com/taoworklabs/mmerp/internal/modules/purchase"
)

func (f *fixture) previewOf(date string) purchase.PreviewInput {
	in := purchase.PreviewInput{Date: &date, OrgUnitID: &f.a}
	for _, l := range f.orderFields(date).Lines {
		in.Lines = append(in.Lines, purchase.PreviewLine{Quantity: l.Quantity, UnitPrice: l.UnitPrice, DiscountPercent: l.DiscountPercent, VatRate: l.VatRate})
	}
	return in
}

func TestPreviewMatchesSave(t *testing.T) {
	f := newFixture(t)
	for _, mode := range []string{"line", "total"} {
		f.check(f.core.Setting.SetFor(f.admin, f.c, setting.Rounding, mode))
		in := f.previewOf("2026-03-10")
		in.Lines[2].DiscountPercent = "12.5"
		p, err := f.purchase.PreviewOrder(f.staff, in)
		f.check(err)
		fields := f.orderFields("2026-03-10")
		fields.Lines[2].DiscountPercent = "12.5"
		id := must(t)(f.purchase.CreateOrder(f.staff, purchase.NewOrder{RequestID: newRequest(), OrderFields: fields}))
		o, err := f.purchase.Order(f.staff, id)
		f.check(err)
		if p.Totals.Subtotal != o.Subtotal || p.Totals.DiscountTotal != o.DiscountTotal ||
			p.Totals.VatTotal == nil || *p.Totals.VatTotal != o.VatTotal || p.Totals.Total == nil || *p.Totals.Total != o.Total {
			t.Fatalf("%s: preview %+v, saved %+v", mode, p.Totals, o.Totals)
		}
		for i, l := range o.Lines {
			if got := p.Lines[i]; got.Amount != l.Amount || got.Discount != l.Discount || got.Net != l.Amount-l.Discount || got.Vat == nil || *got.Vat != l.Vat || got.Error != "" {
				t.Fatalf("%s line %d: preview %+v, saved %+v", mode, i+1, got, l)
			}
		}
	}
}

func TestPreviewLineErrors(t *testing.T) {
	f := newFixture(t)
	in := f.previewOf("2026-03-10")
	in.Lines[1].DiscountPercent = "101"
	p, err := f.purchase.PreviewOrder(f.staff, in)
	f.check(err)
	if p.Lines[1].Error != "invalid_discount" || p.Lines[0].Error != "" || p.Lines[2].Error != "" || p.Lines[1].Net != 0 {
		t.Fatalf("lines %+v", p.Lines)
	}
	if p.Totals.Subtotal != 1_000_000 {
		t.Fatalf("totals %+v", p.Totals)
	}
}

func TestPreviewNeedsEdit(t *testing.T) {
	f := newFixture(t)
	in := f.previewOf("2026-03-10")
	in.OrgUnitID = &f.b
	_, err := f.purchase.PreviewOrder(f.staff, in)
	wantCode(t, err, "forbidden")
}

// Before the date and org unit are chosen the nets are already known; VAT and total are not.
func TestPreviewWithoutHeader(t *testing.T) {
	f := newFixture(t)
	full, err := f.purchase.PreviewOrder(f.staff, f.previewOf("2026-03-10"))
	f.check(err)
	in := f.previewOf("2026-03-10")
	in.Date, in.OrgUnitID = nil, nil
	p, err := f.purchase.PreviewOrder(f.staff, in)
	f.check(err)
	for i, l := range p.Lines {
		if l.Net != full.Lines[i].Net || l.Vat != nil || l.Error != "" {
			t.Fatalf("line %d: %+v, with header %+v", i+1, l, full.Lines[i])
		}
	}
	if p.Totals.Subtotal != full.Totals.Subtotal || p.Totals.VatTotal != nil || p.Totals.Total != nil {
		t.Fatalf("totals %+v", p.Totals)
	}
}
