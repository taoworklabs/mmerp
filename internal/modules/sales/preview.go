package sales

import (
	"context"
	"errors"

	"github.com/taoworklabs/mmerp/internal/platform"
)

// PreviewInput is a quotation's or order's priced fields as they are being typed: what the
// lines would cost if the draft were saved now. A line's net needs neither date nor org unit;
// VAT needs both (the rates the date allows, the rounding of the unit's legal entity), so
// until both are given the preview has no VAT and no total.
type PreviewInput struct {
	Date      *string       `json:"date,omitempty" format:"date"`
	OrgUnitID *int64        `json:"org_unit_id,omitempty"`
	Lines     []PreviewLine `json:"lines" maxItems:"200" nullable:"false"`
}

// PreviewLine carries only what a line's amounts depend on. Values are not pattern-checked:
// one still being typed fails its own line, not the request.
type PreviewLine struct {
	Quantity        string `json:"quantity" maxLength:"20"`
	UnitPrice       int64  `json:"unit_price" minimum:"0"`
	DiscountPercent string `json:"discount_percent" maxLength:"10"`
	VatRate         string `json:"vat_rate" maxLength:"5"`
}

// LinePreview is one line's amounts, in the request's order. Error is the code a save would
// refuse the line with; the line is then left out of the totals.
type LinePreview struct {
	Amount   int64  `json:"amount"`
	Discount int64  `json:"discount"`
	Net      int64  `json:"net" doc:"Amount less discount"`
	Vat      *int64 `json:"vat" doc:"Null until the date and org unit are given"`
	Error    string `json:"error,omitempty" enum:"invalid_quantity,invalid_discount,invalid_vat_rate,line_amount_too_large"`
}

// PreviewTotals are the document's totals; VAT and total are null until the date and org unit are given.
type PreviewTotals struct {
	Subtotal      int64  `json:"subtotal"`
	DiscountTotal int64  `json:"discount_total"`
	VatTotal      *int64 `json:"vat_total"`
	Total         *int64 `json:"total"`
}

type Preview struct {
	Lines  []LinePreview `json:"lines" nullable:"false"`
	Totals PreviewTotals `json:"totals"`
}

func (s *Service) PreviewQuote(ctx context.Context, in PreviewInput) (Preview, error) {
	return s.preview(ctx, quoteKind, in)
}

func (s *Service) PreviewOrder(ctx context.Context, in PreviewInput) (Preview, error) {
	return s.preview(ctx, orderKind, in)
}

// preview computes the amounts the way a save would, through compute, and writes nothing.
// It checks no customer or item: a save checks them, and always computes again.
func (s *Service) preview(ctx context.Context, k kind, in PreviewInput) (Preview, error) {
	if platform.ProductGate(ctx, "sales", platform.ClassWrite) != nil {
		return Preview{}, platform.ErrForbidden
	}
	// At the org unit when given, else anywhere: the figures are the request's own.
	if in.OrgUnitID != nil {
		if ok, err := s.d.IAM.Allowed(ctx, "sales", k.edit, *in.OrgUnitID); err != nil {
			return Preview{}, err
		} else if !ok {
			return Preview{}, platform.ErrForbidden
		}
	} else if sc, err := s.d.IAM.Scope(ctx, "sales", k.edit); err != nil {
		return Preview{}, err
	} else if !sc.Any() {
		return Preview{}, platform.ErrForbidden
	}
	withVat := in.Date != nil && in.OrgUnitID != nil
	// Without both, any rate passes and the VAT worked out is dropped: the nets do not depend on it.
	mode, validRate := platform.RoundLine, func(string) bool { return true }
	if withVat {
		var err error
		if mode, err = s.d.Setting.RoundingOf(ctx, *in.OrgUnitID); err != nil {
			return Preview{}, err
		}
		if validRate, err = s.d.Tax.ValidOn(ctx, *in.Date); err != nil {
			return Preview{}, err
		}
	}
	lines := make([]LineInput, len(in.Lines))
	for i, l := range in.Lines {
		lines[i] = LineInput{Quantity: l.Quantity, UnitPrice: l.UnitPrice, DiscountPercent: l.DiscountPercent, VatRate: l.VatRate}
	}
	out := Preview{Lines: make([]LinePreview, len(lines))}
	// left are the lines still counted; a line compute refuses drops out and the rest run
	// again, since VAT rounded over the document depends on which lines are in it.
	left := make([]int, len(lines))
	for i := range left {
		left[i] = i
	}
	for {
		sub := make([]LineInput, len(left))
		for j, i := range left {
			sub[j] = lines[i]
		}
		// No catalogue prices: they only weigh the approval discount, which a preview leaves out.
		amts, totals, _, err := compute(sub, make([]int64, len(sub)), validRate, mode)
		if err == nil {
			for j, i := range left {
				a := amts[j]
				out.Lines[i] = LinePreview{Amount: a.amount, Discount: a.discount, Net: a.amount - a.discount}
				if withVat {
					out.Lines[i].Vat = &a.vat
				}
			}
			out.Totals = PreviewTotals{Subtotal: totals.Subtotal, DiscountTotal: totals.DiscountTotal}
			if withVat {
				out.Totals.VatTotal, out.Totals.Total = &totals.VatTotal, &totals.Total
			}
			return out, nil
		}
		e, ok := errors.AsType[*platform.Error](err)
		n, _ := lineOf(e)
		if !ok || n < 1 || n > len(left) {
			return Preview{}, err
		}
		out.Lines[left[n-1]].Error = e.Code
		left = append(left[:n-1], left[n:]...)
	}
}

// lineOf is the 1-based line a line error names.
func lineOf(e *platform.Error) (int, bool) {
	if e == nil {
		return 0, false
	}
	n, ok := e.Params["line"].(int)
	return n, ok
}
