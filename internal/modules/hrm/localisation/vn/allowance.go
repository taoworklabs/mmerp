package vn

import "github.com/shopspring/decimal"

// AllowanceKind is what leaving pays: the severance allowance (Art 46 Labour Code 2019),
// the job-loss allowance (Art 47) or nothing.
type AllowanceKind string

const (
	AllowanceNone      AllowanceKind = "none"
	AllowanceSeverance AllowanceKind = "severance"
	AllowanceJobLoss   AllowanceKind = "job_loss"
)

// Severance is what the payroll captured for a leaving employee's allowance.
type Severance struct {
	Kind    AllowanceKind   `json:"kind"`
	Years   decimal.Decimal `json:"years"`
	Monthly []int64         `json:"monthly"`
	Average decimal.Decimal `json:"average"`
}

// AllowanceAmount is half a month's average salary per year for severance, one for job
// loss with at least two months (Art 47.1). Unrounded.
func AllowanceAmount(kind AllowanceKind, years, average decimal.Decimal) decimal.Decimal {
	switch kind {
	case AllowanceSeverance:
		return years.Mul(average).Div(decimal.NewFromInt(2))
	case AllowanceJobLoss:
		return decimal.Max(years, decimal.NewFromInt(2)).Mul(average)
	}
	return decimal.Zero
}
