package hrm_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/taoworklabs/mmerp/internal/core/approval"
	"github.com/taoworklabs/mmerp/internal/core/dataio"
	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
)

var entryHeader = []any{"Mã NV", "Họ tên", "Khoản chi trả", "Số tiền", "Ghi chú"}

// importEntries brings rows under the entries' header into a payroll as ctx's actor.
func (f *payrollFixture) importEntries(ctx context.Context, payroll int64, want string, rows ...[]any) dataio.Job {
	f.t.Helper()
	return f.importEntriesAt(ctx, payroll, f.payrollDoc(payroll).Version, want, rows...)
}

func (f *payrollFixture) importEntriesAt(ctx context.Context, payroll int64, version int32, want string, rows ...[]any) dataio.Job {
	f.t.Helper()
	x := excelize.NewFile()
	for r, row := range append([][]any{entryHeader}, rows...) {
		cell, _ := excelize.CoordinatesToCellName(1, r+1)
		f.check(x.SetSheetRow("Sheet1", cell, &row))
	}
	b, err := x.WriteToBuffer()
	f.check(err)
	job, err := f.core.DataIO.StartImport(ctx, "hrm.payroll_entries", "t.xlsx", b, json.RawMessage(fmt.Sprintf(`{"payroll_id":%d,"version":%d}`, payroll, version)))
	f.check(err)
	f.wantJob(job, want)
	j, err := f.core.DataIO.Job(ctx, job)
	f.check(err)
	if want == "completed" {
		if j.NextJob == nil {
			f.t.Fatalf("nothing to follow: %+v", j)
		}
		f.wantJob(*j.NextJob, "completed") // it changes the version
	}
	return j
}

func (f *payrollFixture) entered(payroll int64) string {
	f.t.Helper()
	var out []string
	for _, x := range f.payrollDoc(payroll).Entries {
		out = append(out, fmt.Sprintf("%s %s %d %s", x.EmployeeCode, x.ComponentName, x.Amount, x.Note))
	}
	slices.Sort(out)
	return strings.Join(out, "; ")
}

// The file replaces what was entered, computes the payroll, and comes back as it went out.
func TestImportPayrollEntries(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	bonus, meal := f.component("Thưởng Tết", ""), f.component("Trợ cấp", "Khoản không chịu thuế")
	id := f.separate("2026-08-10")
	f.enter(id, bonuses(meal, 7, staff...)...)
	f.importEntries(f.pay, id, "completed",
		[]any{"E", "ai cũng được", "thưởng tết", 30_000_000, "Quý 4"}, []any{"v", "", "Thưởng Tết", "1.5E7"}, []any{},
		[]any{" W ", "", "Thưởng Tết", "999999.9999999999"}, []any{"W", "", "Trợ cấp", "500000.0"})
	want := "E Thưởng Tết 30000000 Quý 4; V Thưởng Tết 15000000 ; W Thưởng Tết 1000000 ; W Trợ cấp 500000 "
	if got := f.entered(id); got != want {
		t.Errorf("entered %s", got)
	}
	if p := f.payrollDoc(id); p.ComputedAt == nil || p.SourcesChanged || f.line(id, f.emp).IncomeTax != 950_000 {
		t.Errorf("computed %+v", p)
	}
	if n := f.auditCount("hrm.payroll_entries_changed"); n != 2 {
		t.Errorf("audited %d times", n)
	}

	rows, name := f.exportReport(f.pay, "hrm.payroll_entries", `{"payroll_id":`+itoa(id)+`}`)
	if len(rows) != 5 || !strings.HasPrefix(name, f.payrollDoc(id).Number) {
		t.Fatalf("%s: %q", name, rows)
	}
	f.enter(id, bonuses(bonus, 1, f.emp)...)
	back := make([][]any, 0, 4)
	for _, r := range rows[1:] {
		row := make([]any, len(r))
		for i, c := range r {
			row[i] = c
		}
		back = append(back, row)
	}
	f.importEntries(f.pay, id, "completed", back...)
	if got := f.entered(id); got != want {
		t.Errorf("back again %s", got)
	}

	// One retired stays with who has it.
	_, err := f.hrm.SavePayComponent(f.pay, meal, hrm.PayComponentInput{Name: "Trợ cấp", Basis: str("Khoản không chịu thuế")})
	f.check(err)
	f.importEntries(f.pay, id, "completed", []any{"E", "", "Trợ cấp", 5})
	f.importEntries(f.pay, id, "completed", []any{"E", "", "Thưởng Tết", 5})
	wantRowError(t, f.importEntries(f.pay, id, "import_rows_invalid", []any{"E", "", "Trợ cấp", 5}), 2, "ngừng dùng")
}

// A wrong row is named without its amount, and nothing is written.
func TestImportPayrollEntriesRefused(t *testing.T) {
	t.Parallel()
	f, _ := staffed(t)
	f.component("Thưởng", "")
	c2 := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{Kind: "company", Name: "C2"}))
	must(t)(f.hrm.CreateEmployee(f.pay, employee("X", c2)))
	id := f.separate("2026-08-10")
	good := []any{"E", "", "Thưởng", 1}
	f.importEntries(f.pay, id, "completed", good)
	was := f.entered(id)
	j := f.importEntries(f.pay, id, "import_rows_invalid", good,
		[]any{"", "Ai", "Thưởng", 1}, []any{"NOPE", "", "Thưởng", 1}, []any{"X", "", "Thưởng", 1}, []any{"V", "", "", 1}, []any{"V", "", "Quà", 1},
		[]any{"V", "", "Thưởng", "30.000"}, []any{"V", "", "Thưởng", "77,000"}, []any{"V", "", "Thưởng", -77}, []any{"V", "", "Thưởng", 0}, []any{"V", "", "Thưởng", 77.5},
		[]any{"V", "", "Thưởng"}, []any{"V", "", "Thưởng", "1000000000001"}, []any{"V", "", "Thưởng", "1E99"}, []any{"V", "", "Thưởng", 1, strings.Repeat("ă", 1001)}, []any{"V", "", "77000000", 1}, []any{"V", "", "Thưởng", "30.000000"}, []any{"e", "", "THƯỞNG", 2})
	parts := []string{"Thiếu mã", "NOPE", "X trong pháp nhân", "Thiếu tên khoản", "Quà", "không hợp lệ", "không hợp lệ", "không hợp lệ", "không hợp lệ", "không hợp lệ", "không hợp lệ", "không hợp lệ", "không hợp lệ", "1000 ký tự", "Thiếu tên khoản", "không hợp lệ", "nhiều dòng"}
	if len(j.RowErrors) != len(parts) {
		t.Fatalf("%d row errors: %+v", len(j.RowErrors), j.RowErrors)
	}
	for i, p := range parts {
		wantRowError(t, j, i+3, p)
		if m := j.RowErrors[i].Message; strings.Contains(m, "77") || strings.Contains(m, "30.000") {
			t.Errorf("tells the amount: %s", m)
		}
	}
	if got := f.entered(id); got != was {
		t.Errorf("wrong rows changed it to %s", got)
	}
	too := make([][]any, 5001)
	for i := range too {
		too[i] = good
	}
	f.importEntries(f.pay, id, "import_too_many_rows", too...)
	// Someone entered more since the file's reader looked.
	seen := f.payrollDoc(id).Version
	f.enter(id, hrm.PayrollEntryInput{EmployeeID: f.emp, ComponentID: f.component("Khác", ""), Amount: 9})
	was = f.entered(id)
	f.importEntriesAt(f.pay, id, seen, "version_conflict", good)
	// The template sent back empty clears nothing.
	f.importEntries(f.pay, id, "import_empty")
	if got := f.entered(id); got != was {
		t.Errorf("entered %s, was %s", got, was)
	}

	// Pay is for who may see it, and a closed payroll keeps its own.
	params := json.RawMessage(`{"payroll_id":` + itoa(id) + `}`)
	for _, ctx := range map[string]context.Context{"hr": f.hr, "totals": f.ctxFor("totals", "payroll_viewer@*")} {
		f.importEntries(ctx, id, "forbidden", good)
		_, err := f.core.DataIO.Template(ctx, "hrm.payroll_entries", params)
		wantErr(t, err, "forbidden")
		job, err := f.core.DataIO.StartExport(ctx, "hrm.payroll_entries", params)
		if err == nil {
			f.wantJob(job, "forbidden")
		} else {
			wantErr(t, err, "forbidden")
		}
	}
	if got := f.entered(id); got != was {
		t.Errorf("who may not see pay changed it to %s", got)
	}
	monthly := f.component("Thưởng tháng", "")
	f.timesheet(f.a, "2026-09", attended("2026-09", f.emp))
	f.exec(`UPDATE hrm.employees SET termination_date = '2026-08-31' WHERE id <> $1 AND termination_date IS NULL`, f.emp)
	closed := f.payroll("2026-09")
	f.enter(closed, bonuses(monthly, 5, f.emp)...)
	f.check(f.send(closed))
	f.importEntries(f.pay, closed, "document_not_editable", good)
	if rows, _ := f.exportReport(f.pay, "hrm.payroll_entries", `{"payroll_id":`+itoa(closed)+`}`); len(rows) != 2 || rows[1][2] != "Thưởng tháng" || rows[1][3] != "5" {
		t.Errorf("closed, it exports %q", rows)
	}
}

// A rule may ask a payroll's kind: here only separate ones wait for someone.
func TestApprovalByPayrollKind(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	f.ctxFor("second", "payroll@*") // who submits does not approve
	f.check(f.appr.SaveRule(f.admin, "hrm.payroll", record.Post, kindRule("separate")))
	apart := f.separate("2026-08-10")
	field := func(id int64) string {
		d, err := f.rec.Get(f.admin, payrollRef(id))
		f.check(err)
		return d.Fields["kind"]
	}
	if got := field(apart); got != "separate" {
		t.Errorf("created as %q", got)
	}
	f.enter(apart, bonuses(f.component("Thưởng", ""), 1_000_000, staff...)...)
	f.timesheet(f.a, "2026-08", attended("2026-08", staff...))
	monthly := f.paidOn("2026-08", "2026-08-31")
	if a, b := field(apart), field(monthly); a != "separate" || b != "monthly" {
		t.Errorf("computed as %q and %q", a, b)
	}
	f.check(f.send(monthly))
	if got := f.payrollDoc(monthly).Status; got != "posted" {
		t.Errorf("the monthly one is %s", got)
	}
	later := f.separate("2026-09-10")
	f.enter(later, bonuses(f.component("Thưởng 2", ""), 1_000_000, staff...)...)
	f.check(f.send(later))
	if got := f.payrollDoc(later).Status; got != "pending_approval" {
		t.Errorf("the separate one is %s", got)
	}
	// Emptied, it is still one.
	job, err := f.hrm.SavePayrollEntries(f.pay, apart, hrm.PayrollEntries{Version: f.payrollDoc(apart).Version, Items: []hrm.PayrollEntryInput{}})
	if f.check(err); job != 0 || field(apart) != "separate" {
		t.Errorf("emptied, job %d, %q", job, field(apart))
	}
	// One drawn up before documents carried it gets it as mmerp is upgraded.
	migration, err := os.ReadFile("../../../migrations/20270103080000_hrm_payroll_kind_field.sql")
	f.check(err)
	f.exec(`UPDATE record.documents SET fields = '{}'`)
	f.exec(string(migration))
	if a, b := field(apart), field(monthly); a != "separate" || b != "monthly" {
		t.Errorf("upgraded to %q and %q", a, b)
	}
	rules, err := f.appr.Rules(f.admin, "hrm")
	f.check(err)
	i := slices.IndexFunc(rules, func(r approval.TypeRule) bool { return r.DocType == "hrm.payroll" && r.Action == "post" })
	if raw, _ := json.Marshal(rules[i].Fields); !strings.Contains(string(raw), "Đợt trả riêng") {
		t.Errorf("offers %s", raw)
	}
}

// kindRule sends payrolls of a kind to the role payroll, and lets the others through.
func kindRule(kind string) approval.RuleInput {
	step := approval.Element{Step: &approval.StepDef{Approver: approval.Approver{Kind: "role", Product: "hrm", Role: "payroll"}}}
	return approval.RuleInput{MaxLevels: 1, FallbackProduct: "hrm", FallbackRole: "payroll", Flow: approval.Flow{{Split: &approval.Split{Mode: approval.ChooseOne,
		Branches: []approval.Branch{{Condition: &approval.Expr{Field: "kind", Op: approval.OpEq, Value: kind}, Body: approval.Flow{step}}}}}}}
}
