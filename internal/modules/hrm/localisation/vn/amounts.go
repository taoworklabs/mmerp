package vn

// PayrollAmounts are the money columns of a payroll, in đồng, for one employee or summed. One
// column per fund: the API and the stored lines have this shape.
type PayrollAmounts struct {
	Earned             int64 `json:"earned" doc:"Pay for the paid days"`
	Overtime           int64 `json:"overtime"`
	UnusedLeave        int64 `json:"unused_leave" doc:"Unused leave paid on leaving"`
	Adjustment         int64 `json:"adjustment" doc:"Back pay (+) or recovery (-)"`
	Gross              int64 `json:"gross"`
	Exempt             int64 `json:"exempt" doc:"Tax-free income"`
	InsuranceBase      int64 `json:"insurance_base"`
	SocialInsurance    int64 `json:"social_insurance"`
	HealthInsurance    int64 `json:"health_insurance"`
	UnemploymentIns    int64 `json:"unemployment_insurance"`
	PersonalDeduction  int64 `json:"personal_deduction"`
	DependentDeduction int64 `json:"dependent_deduction"`
	Taxable            int64 `json:"taxable" doc:"Income the tax brackets apply to"`
	IncomeTax          int64 `json:"income_tax"`
	Net                int64 `json:"net"`
	EmployerSocial     int64 `json:"employer_social_insurance"`
	EmployerHealth     int64 `json:"employer_health_insurance"`
	EmployerUnemploy   int64 `json:"employer_unemployment_insurance"`
	EmployerUnion      int64 `json:"employer_union_fee"`
	Cost               int64 `json:"cost" doc:"Gross plus the employer's contributions"`
	Severance          int64 `json:"severance" doc:"Severance or job-loss allowance on leaving; in gross and exempt"`
}

// Add adds b to a, column by column.
func (a *PayrollAmounts) Add(b PayrollAmounts) {
	a.Earned += b.Earned
	a.Overtime += b.Overtime
	a.UnusedLeave += b.UnusedLeave
	a.Severance += b.Severance
	a.Adjustment += b.Adjustment
	a.Gross += b.Gross
	a.Exempt += b.Exempt
	a.InsuranceBase += b.InsuranceBase
	a.SocialInsurance += b.SocialInsurance
	a.HealthInsurance += b.HealthInsurance
	a.UnemploymentIns += b.UnemploymentIns
	a.PersonalDeduction += b.PersonalDeduction
	a.DependentDeduction += b.DependentDeduction
	a.Taxable += b.Taxable
	a.IncomeTax += b.IncomeTax
	a.Net += b.Net
	a.EmployerSocial += b.EmployerSocial
	a.EmployerHealth += b.EmployerHealth
	a.EmployerUnemploy += b.EmployerUnemploy
	a.EmployerUnion += b.EmployerUnion
	a.Cost += b.Cost
}

// EmployeeInsurance is what the employee pays: social, health and unemployment insurance.
func (a PayrollAmounts) EmployeeInsurance() int64 {
	return a.SocialInsurance + a.HealthInsurance + a.UnemploymentIns
}

// EmployerInsurance is what the company pays on top: the three insurances and the union fee.
func (a PayrollAmounts) EmployerInsurance() int64 {
	return a.EmployerSocial + a.EmployerHealth + a.EmployerUnemploy + a.EmployerUnion
}
