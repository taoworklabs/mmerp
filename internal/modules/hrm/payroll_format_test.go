package hrm

import (
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// storedLine is a payroll line as payrolls posted before the policy engine keep it.
const storedLine = `{"input":{"standard_days":22,"segments":[{"from":"2026-04-01","to":"2026-04-30","terms":{"salary":24000000,"lines":[{"kind":"allowance","name":"Trách nhiệm","amount":3000000,"taxable":true},{"kind":"support","name":"Ăn ca","amount":730000,"taxable":false}]},"paid_days":"20.5"}],"insured_terms":{"salary":24000000,"lines":[{"kind":"allowance","name":"Trách nhiệm","amount":3000000,"taxable":true},{"kind":"support","name":"Ăn ca","amount":730000,"taxable":false}]},"unpaid_days":"1.5","overtime":[{"date":"2026-04-07","day_kind":"weekday","day_hours":"2","night_hours":"1.5"}],"overtime_hours_before":"197.5","unused_leave":{"salary":24000000,"standard_days":22,"days":"4"},"severance":{"kind":"job_loss","years":"2.5","monthly":[27000000],"average":"27000000"},"adjustment":-1500000,"dependents":1,"work_on_leave_days":1},"result":{"earned":25839318,"overtime":943466,"unused_leave":4363636,"adjustment":-1500000,"gross":97146420,"exempt":73165170,"insurance_base":27000000,"social_insurance":2160000,"health_insurance":405000,"unemployment_insurance":270000,"personal_deduction":15500000,"dependent_deduction":6200000,"taxable":0,"income_tax":0,"net":94311420,"employer_social_insurance":4725000,"employer_health_insurance":810000,"employer_unemployment_insurance":270000,"employer_union_fee":540000,"cost":103491420,"severance":67500000,"paid_days":"20.5","overtime_hours":"3.5","warnings":["overtime_year_limit","work_on_leave_day"]}}`

// Stored lines are read back for as long as the payroll exists: the same bytes come out.
func TestStoredLineFormat(t *testing.T) {
	var l payrollLine
	if err := json.Unmarshal([]byte(storedLine), &l); err != nil {
		t.Fatal(err)
	}
	if got, err := json.Marshal(l); err != nil || string(got) != storedLine {
		t.Errorf("got  %s\nwant %s (%v)", got, storedLine, err)
	}
	policy := policy2026(t)
	got := calc(t, policy, platform.RoundLine, []vn.PayInput{l.Input})
	if raw, err := json.Marshal(got[0]); err != nil || string(raw) != mustJSON(t, l.Result) {
		t.Errorf("computed again: %s (%v)", raw, err)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A changed hash marks every draft and pending payroll as computed from other sources.
func TestInputsHashIsStable(t *testing.T) {
	b, err := formatBasis().hash()
	if err != nil {
		t.Fatal(err)
	}
	if got := hex.EncodeToString(b); got != "5adf507f2e6d0e5347f583ea1d72dc4a5e1735ac6a53cc17fa6722e8cedb8da9" {
		t.Errorf("hash %s", got)
	}
}

// formatBasis has every part of a payroll's basis filled.
func formatBasis() payrollBasis {
	return payrollBasis{LegalEntity: 3, Start: "2026-04-01", End: "2026-04-30", Rounding: platform.RoundLine, Region: "1",
		Params:   map[string]LegalParam{"base_salary": {Key: "base_salary", EffectiveFrom: "2026-01-01", Value: "2340000"}},
		Calendar: calendar{Weeks: []WorkWeek{{EffectiveFrom: "2026-01-01", OffDays: []int{0}}}, Holidays: map[string]string{"2026-04-30": "Lễ"}},
		Employees: []basisEmployee{{ID: 7, Code: "NV1", Name: "A", OrgUnitID: 4, Hire: "2024-03-01", Leave: new("2026-04-15"), Dependents: []byte{1, 2},
			LeaveBalance: "4.0", Allowance: &allowanceBasis{Kind: vn.AllowanceJobLoss, Worked: 25, Insured: 20, Pension: false}, DeductedAtPrevious: true}},
		Sources: []payrollSource{{DocType: contractType, DocID: 11, Version: 2}}, Worked: map[string]string{"7:2026-04-02": "1.0"},
		Leaves:   []basisLeave{{EmployeeID: 7, Start: "2026-04-06", End: "2026-04-07", Days: dec("1.5"), Paid: true, StartHalf: true}},
		Overtime: []basisOvertime{{EmployeeID: 7, OvertimeDay: vn.OvertimeDay{Date: "2026-04-07", DayKind: "weekday", DayHours: dec("2"), NightHours: dec("1.5")}}}}
}
