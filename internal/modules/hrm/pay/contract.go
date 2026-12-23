package pay

// ContractLine is a payment beside the salary: an allowance tied to the job, or a support that
// is not. What each counts towards is the country's rule. Amounts are in the minor unit.
type ContractLine struct {
	Kind    string `json:"kind" enum:"allowance,support"`
	Name    string `json:"name" minLength:"1" maxLength:"200"`
	Amount  int64  `json:"amount" minimum:"0"`
	Taxable bool   `json:"taxable"`
}

// ContractTerms are the money terms of a contract or appendix, stored encrypted.
type ContractTerms struct {
	Salary int64          `json:"salary" minimum:"0"`
	Lines  []ContractLine `json:"lines" nullable:"false" maxItems:"50"`
}
