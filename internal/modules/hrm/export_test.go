package hrm

import (
	"context"

	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/core/printing"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

func (s *Service) ContractAt(ctx context.Context, employeeID int64, date string) (ContractTerms, bool, error) {
	return s.contractAt(ctx, employeeID, date)
}

var DayKinds = dayKinds

func (s *Service) Payslips(ctx context.Context, id int64) ([]printing.Part, error) {
	return s.payslips(ctx, id)
}

var (
	UnitPaths     = unitPaths
	WriteRowError = writeRowError
)

func ResolveUnit(units []iam.OrgUnit, cell string) (int64, int) {
	return resolveUnit(unitIndex(units), cell)
}

var PunchAllowed = punchAllowed

// Ship makes b the policy bundle this version of the app brings.
func (s *Service) Ship(b pay.Bundle) {
	s.shipped = func() (pay.Bundle, string, error) {
		digest, err := pay.Digest(b)
		return b, digest, err
	}
}

// Flat is amounts field by field, as they were before items, for tests to name them.
func Flat(a pay.Amounts) vn.AmountsV1 {
	of := a.Of
	base := func(code string) int64 { return a.Of(code, pay.TaxBaseItem) }
	return vn.AmountsV1{
		Earned: of(vn.Earned, pay.EarningItem), Overtime: of(vn.Overtime, pay.EarningItem), UnusedLeave: of(vn.UnusedLeavePay, pay.EarningItem),
		Adjustment: of(vn.Adjustment, pay.EarningItem), Severance: of(vn.SeverancePay, pay.EarningItem), Gross: a.Gross, Net: a.Net, Cost: a.Cost,
		Exempt: base(vn.Exempt), PersonalDeduction: base(vn.PersonalDeduction), DependentDeduction: base(vn.DependentDeduction), Taxable: base(vn.Taxable),
		InsuranceBase:   of(vn.InsuredSalary, pay.ContributionBaseItem),
		SocialInsurance: of(vn.SocialInsurance, pay.ContributionItem), HealthInsurance: of(vn.HealthInsurance, pay.ContributionItem),
		UnemploymentIns: of(vn.UnemploymentInsurance, pay.ContributionItem), IncomeTax: of(vn.IncomeTax, pay.TaxItem),
		// One rate before 2026-12.5, two funds since.
		EmployerSocial: of(vn.SocialInsurance, pay.EmployerItem) + of(vn.AccidentInsurance, pay.EmployerItem), EmployerHealth: of(vn.HealthInsurance, pay.EmployerItem),
		EmployerUnemploy: of(vn.UnemploymentInsurance, pay.EmployerItem), EmployerUnion: of(vn.UnionFee, pay.EmployerItem),
	}
}
