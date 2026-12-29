package hrm_test

import (
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
)

// The details beside the sensitive numbers are kept by an import that leaves them empty, and
// written and exported like the other plain fields.
func TestEmployeeDetails(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*")
	id := must(t)(f.hrm.CreateEmployee(hr, employee("E1", f.a)))
	cells := map[int]any{16: "15/03/2021", 17: "Cục Cảnh sát", 18: "15/03/2031", 19: "BIDV", 20: "Lê Thị Hoa", 21: "Vợ", 22: "0900000001"}
	f.importEmployees(hr, "completed", eRow("E1", cells))
	f.importEmployees(hr, "completed", eRow("E1", map[int]any{1: "Tên mới"}))
	got := f.exportEmployees(hr, `{}`)[1]
	for col, want := range cells {
		if got[col] != want {
			t.Errorf("column %d = %q, want %q", col, got[col], want)
		}
	}
	e, err := f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: f.version(id), BankName: str("MB Bank")}, map[string]bool{"bank_name": true, "emergency_phone": true})
	f.check(err)
	if e.BankName == nil || *e.BankName != "MB Bank" || e.EmergencyPhone != nil || e.EmergencyName == nil || e.NationalIDIssuedOn == nil || *e.NationalIDIssuedOn != "2021-03-15" {
		t.Fatalf("patched %+v", e.EmployeeFields)
	}
	j := f.importEmployees(hr, "import_rows_invalid", eRow("E1", map[int]any{16: "hôm qua"}))
	wantRowError(t, j, 2, "Ngày cấp giấy tờ")
}
