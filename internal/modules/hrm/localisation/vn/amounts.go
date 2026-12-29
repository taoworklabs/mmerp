package vn

import (
	"strconv"
	"strings"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

// Codes of the items that are not an element's own, as the app names them.
const (
	Earned             = "earned"
	Overtime           = "overtime"
	UnusedLeavePay     = "unused_leave"
	Adjustment         = "adjustment"
	SeverancePay       = "severance"
	Exempt             = "exempt"
	InsuredSalary      = "insurance_base"
	PersonalDeduction  = "personal_deduction"
	DependentDeduction = "dependent_deduction"
	Taxable            = "taxable"
)

const entryPrefix = "entry."

// EntryCode is the item of a pay component; its name comes with the entry.
func EntryCode(component int64) string { return entryPrefix + strconv.FormatInt(component, 10) }

func IsEntry(code string) bool { return strings.HasPrefix(code, entryPrefix) }

// Elements of the bundle the reports and the ledger know by name.
const (
	SocialInsurance       = "vn.si"
	AccidentInsurance     = "vn.oa"
	HealthInsurance       = "vn.hi"
	UnemploymentInsurance = "vn.ui"
	UnionFee              = "vn.union"
	IncomeTax             = "vn.pit"
)

// AmountsV1 is how payroll lines and payslips kept their amounts before items, one field per
// fund. It is only read: payrolls closed then stay as they were stored.
type AmountsV1 struct {
	Earned             int64 `json:"earned"`
	Overtime           int64 `json:"overtime"`
	UnusedLeave        int64 `json:"unused_leave"`
	Adjustment         int64 `json:"adjustment"`
	Gross              int64 `json:"gross"`
	Exempt             int64 `json:"exempt"`
	InsuranceBase      int64 `json:"insurance_base"`
	SocialInsurance    int64 `json:"social_insurance"`
	HealthInsurance    int64 `json:"health_insurance"`
	UnemploymentIns    int64 `json:"unemployment_insurance"`
	PersonalDeduction  int64 `json:"personal_deduction"`
	DependentDeduction int64 `json:"dependent_deduction"`
	Taxable            int64 `json:"taxable"`
	IncomeTax          int64 `json:"income_tax"`
	Net                int64 `json:"net"`
	EmployerSocial     int64 `json:"employer_social_insurance"`
	EmployerHealth     int64 `json:"employer_health_insurance"`
	EmployerUnemploy   int64 `json:"employer_unemployment_insurance"`
	EmployerUnion      int64 `json:"employer_union_fee"`
	Cost               int64 `json:"cost"`
	Severance          int64 `json:"severance"`
}

// Amounts turns them into items, in the order Calc gives them.
func (a AmountsV1) Amounts() pay.Amounts {
	return pay.NewAmounts([]pay.PayItem{
		{Code: Earned, Class: pay.EarningItem, Amount: a.Earned},
		{Code: Overtime, Class: pay.EarningItem, Amount: a.Overtime},
		{Code: UnusedLeavePay, Class: pay.EarningItem, Amount: a.UnusedLeave},
		{Code: Adjustment, Class: pay.EarningItem, Amount: a.Adjustment},
		{Code: Exempt, Class: pay.TaxBaseItem, Amount: a.Exempt},
		{Code: InsuredSalary, Class: pay.ContributionBaseItem, Amount: a.InsuranceBase},
		{Code: SocialInsurance, Class: pay.ContributionItem, Amount: a.SocialInsurance},
		{Code: HealthInsurance, Class: pay.ContributionItem, Amount: a.HealthInsurance},
		{Code: UnemploymentInsurance, Class: pay.ContributionItem, Amount: a.UnemploymentIns},
		{Code: PersonalDeduction, Class: pay.TaxBaseItem, Amount: a.PersonalDeduction},
		{Code: DependentDeduction, Class: pay.TaxBaseItem, Amount: a.DependentDeduction},
		{Code: Taxable, Class: pay.TaxBaseItem, Amount: a.Taxable},
		{Code: IncomeTax, Class: pay.TaxItem, Amount: a.IncomeTax},
		{Code: SocialInsurance, Class: pay.EmployerItem, Amount: a.EmployerSocial},
		{Code: HealthInsurance, Class: pay.EmployerItem, Amount: a.EmployerHealth},
		{Code: UnemploymentInsurance, Class: pay.EmployerItem, Amount: a.EmployerUnemploy},
		{Code: UnionFee, Class: pay.EmployerItem, Amount: a.EmployerUnion},
		{Code: SeverancePay, Class: pay.EarningItem, Amount: a.Severance},
	})
}
