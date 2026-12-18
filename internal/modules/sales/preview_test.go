package sales_test

import (
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/setting"
	"github.com/taoworklabs/mmerp/internal/modules/sales"
	"github.com/taoworklabs/mmerp/internal/shared/tax"
)

// previewOf is the preview input for the same lines as fields(date).
func (f *fixture) previewOf(date string) sales.PreviewInput {
	in := sales.PreviewInput{Date: &date, OrgUnitID: &f.a}
	for _, l := range f.fields(date).Lines {
		in.Lines = append(in.Lines, sales.PreviewLine{Quantity: l.Quantity, UnitPrice: l.UnitPrice, DiscountPercent: l.DiscountPercent, VatRate: l.VatRate})
	}
	return in
}

// totalsOf reads a preview's totals as a saved document's, VAT and total zero when absent.
func totalsOf(p sales.Preview) sales.Totals {
	t := sales.Totals{Subtotal: p.Totals.Subtotal, DiscountTotal: p.Totals.DiscountTotal}
	if p.Totals.VatTotal != nil {
		t.VatTotal = *p.Totals.VatTotal
	}
	if p.Totals.Total != nil {
		t.Total = *p.Totals.Total
	}
	return t
}

func TestPreviewMatchesSave(t *testing.T) {
	f := newFixture(t)
	for _, mode := range []string{"line", "total"} {
		f.check(f.set.SetFor(f.admin, f.c, setting.Rounding, mode))
		p, err := f.sales.PreviewQuote(f.staff, f.previewOf("2026-03-10"))
		f.check(err)
		id := must(t)(f.sales.CreateQuote(f.staff, sales.NewDoc{RequestID: newRequest(), DocFields: f.fields("2026-03-10")}))
		q, err := f.sales.Quote(f.staff, id)
		f.check(err)
		if totalsOf(p) != q.Totals {
			t.Fatalf("%s: preview %+v, saved %+v", mode, p.Totals, q.Totals)
		}
		for i, l := range q.Lines {
			got := p.Lines[i]
			if got.Amount != l.Amount || got.Discount != l.Discount || got.Net != l.Amount-l.Discount || got.Vat == nil || *got.Vat != l.Vat || got.Error != "" {
				t.Fatalf("%s line %d: preview %+v, saved %+v", mode, i+1, got, l)
			}
		}
	}
}

// A line a save would refuse carries its code and stays out of the totals; the others still count.
func TestPreviewLineErrors(t *testing.T) {
	f := newFixture(t)
	in := f.previewOf("2026-03-10")
	in.Lines[0].Quantity = "1."
	in.Lines[1].VatRate = "99"
	p, err := f.sales.PreviewOrder(f.staff, in)
	f.check(err)
	if p.Lines[0].Error != "invalid_quantity" || p.Lines[1].Error != "invalid_vat_rate" || p.Lines[2].Error != "" {
		t.Fatalf("errors %+v", p.Lines)
	}
	// Repair alone: 375,000 less 37,500, VAT 33,750.
	if want := (sales.Totals{Subtotal: 375_000, DiscountTotal: 37_500, VatTotal: 33_750, Total: 371_250}); totalsOf(p) != want {
		t.Fatalf("totals %+v", p.Totals)
	}
}

func TestPreviewWritesNothing(t *testing.T) {
	f := newFixture(t)
	_, err := f.sales.PreviewQuote(f.staff, f.previewOf("2026-03-10"))
	f.check(err)
	if n := f.posted("sales.quote"); n != 0 {
		t.Fatalf("posted %d", n)
	}
	l, err := f.sales.Quotes(f.staff, sales.DocFilter{Sort: "-date"})
	f.check(err)
	if l.Total != 0 {
		t.Fatalf("quotes %d", l.Total)
	}
}

// Previewing needs the right to write the document type at the org unit.
func TestPreviewNeedsEdit(t *testing.T) {
	f := newFixture(t)
	in := f.previewOf("2026-03-10")
	in.OrgUnitID = &f.b
	_, err := f.sales.PreviewQuote(f.staff, in)
	wantCode(t, err, "forbidden")
}

// The rates the date allows: after 8 % ends, the pen lines fail and repair still counts.
func TestPreviewRateDates(t *testing.T) {
	f := newFixture(t)
	f.check(f.tax.UpdateRate(f.admin, "8", tax.RateDates{ValidTo: str("2026-03-31")}))
	p, err := f.sales.PreviewQuote(f.staff, f.previewOf("2026-04-01"))
	f.check(err)
	if p.Lines[0].Error != "invalid_vat_rate" || p.Lines[1].Error != "invalid_vat_rate" || totalsOf(p).Total != 371_250 {
		t.Fatalf("preview %+v", p)
	}
}

// Before the date and org unit are chosen the nets are already known; VAT and total are not.
func TestPreviewWithoutHeader(t *testing.T) {
	f := newFixture(t)
	full, err := f.sales.PreviewQuote(f.staff, f.previewOf("2026-03-10"))
	f.check(err)
	in := f.previewOf("2026-03-10")
	in.Date, in.OrgUnitID = nil, nil
	p, err := f.sales.PreviewQuote(f.staff, in)
	f.check(err)
	for i, l := range p.Lines {
		if l.Net != full.Lines[i].Net || l.Discount != full.Lines[i].Discount || l.Vat != nil || l.Error != "" {
			t.Fatalf("line %d: %+v, with header %+v", i+1, l, full.Lines[i])
		}
	}
	if p.Totals.Subtotal != full.Totals.Subtotal || p.Totals.DiscountTotal != full.Totals.DiscountTotal || p.Totals.VatTotal != nil || p.Totals.Total != nil {
		t.Fatalf("totals %+v", p.Totals)
	}
	// The date alone is not enough for VAT either.
	in.Date = str("2026-03-10")
	p, err = f.sales.PreviewQuote(f.staff, in)
	f.check(err)
	if p.Totals.VatTotal != nil {
		t.Fatalf("VAT without an org unit: %+v", p.Totals)
	}
}
