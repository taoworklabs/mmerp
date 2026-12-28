package vn

import "github.com/taoworklabs/mmerp/internal/modules/hrm/pay"

// TaxClass is the classification a bundle says with how a payment is taxed, and so where the tax
// returns have it: by the schedule, at 10% whole (Decree 253/2026, Article 50.2), or as a
// non-resident's.
const (
	TaxClass    = "vn.tax_class"
	Progressive = "progressive"
	Flat        = "flat"
	NonResident = "non_resident"
)

// Residence and Nationality are what an employee states of them.
const (
	Residence   = "vn.tax_residence"
	Nationality = "vn.nationality"
)

// ShortContractMonths is the term a labour contract has to reach for its pay to be taxed by the
// schedule. It only finds the lines to ask about, of payrolls whose rules did not tell classes.
const ShortContractMonths = 3

// TaxClassOf is the class a payment was computed under, empty when its rules asked none: that
// everything went by the schedule then proves nothing of it.
func TaxClassOf(why pay.Trace) string {
	for _, a := range why.Asked {
		if a.What == TaxClass {
			return a.Value
		}
	}
	return ""
}

// WithheldFlat tells whether a payment had the 10% withheld that leaves it out of a finalisation.
func WithheldFlat(taxable, tax int64) bool { return tax*10 >= taxable-5 }
