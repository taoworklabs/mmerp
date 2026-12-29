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

// A line stored a field per fund reads as items that come to the same, and the engine gives the
// same again for its inputs.
func TestStoredLineFormats(t *testing.T) {
	t.Parallel()
	old, err := decodeLine([]byte(storedLine))
	if err != nil {
		t.Fatal(err)
	}
	r := old.Result
	if a := Flat(r.Amounts); a.Earned != 25_839_318 || a.Severance != 67_500_000 || a.SocialInsurance != 2_160_000 || a.EmployerUnion != 540_000 ||
		a.InsuranceBase != 27_000_000 || a.Exempt != 73_165_170 || a.DependentDeduction != 6_200_000 {
		t.Errorf("amounts %+v", a)
	}
	// The totals it was stored with.
	if r.Gross != 97_146_420 || r.Net != 94_311_420 || r.Cost != 103_491_420 || r.PaidDays.String() != "20.5" || len(r.Warnings) != 2 {
		t.Errorf("result %+v", r)
	}
	again, err := vn.Calc(policyOf(t, vn.Seeded), platform.RoundLine, []vn.PayInput{old.Input})
	if err != nil || mustJSON(t, again[0]) != mustJSON(t, r) {
		t.Errorf("computed again: %s, want %s (%v)", mustJSON(t, again), mustJSON(t, r), err)
	}
	// Written now, it reads back the same.
	l, err := decodeLine([]byte(mustJSON(t, old)))
	if err != nil || mustJSON(t, l) != mustJSON(t, old) || l.Format != lineFormat {
		t.Errorf("round trip: %+v (%v)", l, err)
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
	t.Parallel()
	b, err := formatBasis().hash()
	if err != nil {
		t.Fatal(err)
	}
	if got := hex.EncodeToString(b); got != "121120d5c2a3f97c6b47fdd8185ddd898c56de62f7cb713de18942727fd3cf18" {
		t.Errorf("hash %s", got)
	}
}

// formatBasis has every part of a payroll's basis filled.
func formatBasis() payrollBasis {
	return payrollBasis{LegalEntity: 3, Start: "2026-04-01", End: "2026-04-30", Rounding: platform.RoundLine, Policy: "abc", Engine: 1,
		Calendar: calendar{Weeks: []WorkWeek{{EffectiveFrom: "2026-01-01", OffDays: []int{0}}}, Holidays: map[string]string{"2026-04-30": "Lễ"}},
		Employees: []basisEmployee{{ID: 7, Code: "NV1", Name: "A", OrgUnitID: 4, Hire: "2024-03-01", Leave: new("2026-04-15"), Dependents: []byte{1, 2},
			LeaveBalance: "4.0", Allowance: &allowanceBasis{Kind: vn.AllowanceJobLoss, Worked: 25, Insured: 20, Pension: false}, DeductedAtPrevious: true}},
		Sources: []payrollSource{{DocType: contractType, DocID: 11, Version: 2}}, Worked: map[string]string{"7:2026-04-02": "1.0"},
		Leaves:   []basisLeave{{EmployeeID: 7, Start: "2026-04-06", End: "2026-04-07", Days: dec("1.5"), Paid: true, StartHalf: true}},
		Overtime: []basisOvertime{{EmployeeID: 7, OvertimeDay: vn.OvertimeDay{Date: "2026-04-07", DayKind: "weekday", DayHours: dec("2"), NightHours: dec("1.5")}}}}
}
