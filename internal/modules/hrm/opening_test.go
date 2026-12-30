package hrm_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/taoworklabs/mmerp/internal/core/approval"
	"github.com/taoworklabs/mmerp/internal/core/dataio"
	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

var (
	paysHeader = []any{"Mã NV", "Họ tên", "Tháng trả", "Diện thuế", "Thu nhập chịu thuế", "Thu nhập miễn thuế", "Bảo hiểm nhân viên đóng",
		"Giảm trừ bản thân", "Giảm trừ người phụ thuộc", "Số người phụ thuộc", "Thuế đã khấu trừ"}
	peopleHeader = []any{"Mã NV", "Họ tên", "Lương đóng BHXH tháng cuối", "Giờ tăng ca từ đầu năm"}
)

func openingRef(id int64) record.Ref { return record.Ref{Type: "hrm.payroll_opening", ID: id} }

func (f *payrollFixture) openingVersion(id int64) int32 {
	f.t.Helper()
	d, err := f.rec.Get(f.admin, openingRef(id))
	f.check(err)
	return d.Version
}

func (f *payrollFixture) moveOpening(id int64, to record.Status) error {
	f.t.Helper()
	return errOf(f.rec.Transition(f.pay, openingRef(id), f.openingVersion(id), to))
}

// importOpening brings rows into opening figures as ctx's actor.
func (f *payrollFixture) importOpening(ctx context.Context, id int64, kind, want string, rows ...[]any) dataio.Job {
	f.t.Helper()
	header := map[string][]any{"pays": paysHeader, "people": peopleHeader}[kind]
	x := excelize.NewFile()
	for r, row := range append([][]any{header}, rows...) {
		cell, _ := excelize.CoordinatesToCellName(1, r+1)
		f.check(x.SetSheetRow("Sheet1", cell, &row))
	}
	b, err := x.WriteToBuffer()
	f.check(err)
	job, err := f.core.DataIO.StartImport(ctx, "hrm.payroll_opening_"+kind, "o.xlsx", b, json.RawMessage(fmt.Sprintf(`{"opening_id":%d,"version":%d}`, id, f.openingVersion(id))))
	f.check(err)
	f.wantJob(job, want)
	j, err := f.core.DataIO.Job(ctx, job)
	f.check(err)
	return j
}

// statePays puts opening figures in force.
func (f *payrollFixture) statePays(entity int64, first string, pays, people [][]any) int64 {
	f.t.Helper()
	id := must(f.t)(f.hrm.CreateOpening(f.pay, hrm.NewOpening{LegalEntityID: entity, FirstMonth: first, NothingPaid: len(pays) == 0}))
	if len(pays) > 0 {
		f.importOpening(f.pay, id, "pays", "completed", pays...)
	}
	if len(people) > 0 {
		f.importOpening(f.pay, id, "people", "completed", people...)
	}
	f.check(f.moveOpening(id, record.Posted))
	return id
}

// unopened forgets the opening figures the fixtures come with.
func (f *payrollFixture) unopened() {
	f.t.Helper()
	f.exec(`DROP TRIGGER test_opening ON hrm.payrolls`)
}

// The August salary was paid on 5 September elsewhere, September's on the 30th here: the tax of the
// month is that of both, less what was withheld.
func TestOpeningAddsUp(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	f.unopened()
	f.timesheet(f.a, "2026-09", attended("2026-09", staff...))
	alone := f.paidOn("2026-09", "2026-09-30")
	if l := f.line(alone, f.emp); l.IncomeTax != 635_000 || !f.payrollDoc(alone).OpeningMissing {
		t.Errorf("alone: tax %d, asked %v", l.IncomeTax, f.payrollDoc(alone).OpeningMissing)
	}
	wantErr(t, f.send(alone), "payroll_opening_missing")
	pay := func(code string, tax int64) []any {
		return []any{code, "", "09/2026", "Lũy tiến", 30_000_000, 0, 3_150_000, 15_500_000, 0, 0, tax}
	}
	id := f.statePays(f.c, "2026-09", [][]any{pay("E", 635_000), pay("V", 535_000), pay("W", 5_000_000),
		// Taxed at 10%, it stays out of the schedule's sum.
		{"V", "", "09/2026", "10%", 10_000_000, 0, 0, 0, 0, 0, 1_000_000}}, nil)
	if !f.payrollDoc(alone).SourcesChanged || f.payrollDoc(alone).OpeningMissing {
		t.Error("the draft does not see what was paid before")
	}
	f.recompute(alone, "completed")
	for emp, tax := range map[int64]int64{staff[0]: 3_505_000, staff[1]: 3_605_000, staff[2]: 0} {
		if l := f.line(alone, emp); l.IncomeTax != tax {
			t.Errorf("tax %d, want %d", l.IncomeTax, tax)
		}
	}
	// W had 860,000 too much withheld: someone says what becomes of it.
	wantErr(t, f.send(alone), "over_withheld_open")
	p := f.payrollDoc(alone)
	if len(p.OverWithheld) != 1 || p.OverWithheld[0].Amount != 860_000 {
		t.Fatalf("over withheld %+v", p.OverWithheld)
	}
	f.enter(alone, bonuses(f.component("Thưởng", ""), 20_000_000, staff[2])...)
	if l := f.line(alone, staff[2]); l.IncomeTax <= 0 {
		t.Errorf("with a bonus: tax %d", l.IncomeTax)
	}
	f.check(f.send(alone))
	wantErr(t, f.moveOpening(id, record.Cancelled), "payroll_opening_used")
	f.check(f.cancelPayroll(alone))
	f.check(f.moveOpening(id, record.Cancelled))
}

// 190 of the year's 200 hours free of tax were worked before: of 20 more, 10 are.
func TestOpeningOvertime(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	f.unopened()
	opening := f.statePays(f.c, "2026-09", nil, [][]any{{"E", "", 30_000_000, 190}})
	// One recorded in August is among the 190.
	for _, d := range []string{"2026-08-10", "2026-09-07", "2026-09-08", "2026-09-09", "2026-09-10", "2026-09-11"} {
		o := must(t)(f.hrm.CreateOvertime(f.hr, hrm.NewOvertime{EmployeeID: &f.emp, OvertimeFields: ot(d, "weekday", "4", "0")}))
		f.post(record.Ref{Type: "hrm.overtime_request", ID: o}, 1)
	}
	f.timesheet(f.a, "2026-09", attended("2026-09", staff...))
	id := f.paidOn("2026-09", "2026-09-30")
	l := f.line(id, f.emp)
	if !slices.Contains(l.Warnings, "overtime_year_limit") || l.Exempt*2 != l.Overtime {
		t.Errorf("exempt %d of %d, %v", l.Exempt, l.Overtime, l.Warnings)
	}
	f.check(f.send(id))
	wantErr(t, f.moveOpening(opening, record.Cancelled), "payroll_opening_used")
}

// A draft from before the figures were stated is of a period they cover: it is not closed too.
func TestOpeningBeforeFirst(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	f.unopened()
	f.timesheet(f.a, "2026-08", attended("2026-08", staff...))
	august := f.paidOn("2026-08", "2026-09-05")
	apart := f.separate("2026-09-20")
	pays := [][]any{}
	for _, code := range []string{"E", "V", "W"} {
		pays = append(pays, []any{code, "", "09/2026", "Lũy tiến", 30_000_000, 0, 3_150_000, 15_500_000, 0, 0, 635_000})
	}
	// Books locked long since do not keep the figures out.
	f.check(f.rec.SetPeriodLock(f.admin, f.c, str("2026-10-31")))
	f.statePays(f.c, "2026-09", pays, nil)
	f.check(f.rec.SetPeriodLock(f.admin, f.c, nil))
	f.recompute(august, "completed")
	wantErr(t, f.send(august), "payroll_before_opening")
	_, err := f.hrm.SetPayDate(f.pay, apart, hrm.PayDateUpdate{Version: f.payrollDoc(apart).Version, PayDate: "2026-08-20"})
	wantErr(t, err, "payroll_before_opening")
}

// Left and hired again within a month, both paid before mmerp: one person, one sum.
func TestOpeningOfTwoProfiles(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	f.unopened()
	f.terminate(f.emp, "2026-08-20", "mutual_agreement", 0)
	again := f.hired("E2", "2026-08-25", f.a, &f.emp)
	f.contract(again, sample{salary: 30_000_000}, "2026-08-25", "2026-12-31")
	f.statePays(f.c, "2026-09", [][]any{
		{"E", "", "09/2026", "Lũy tiến", 20_000_000, 0, 3_150_000, 15_500_000, 0, 0, 0},
		{"E2", "", "09/2026", "Lũy tiến", 10_000_000, 0, 0, 0, 0, 0, 635_000},
	}, nil)
	f.timesheet(f.a, "2026-09", attended("2026-09", again, staff[1], staff[2]))
	if l := f.line(f.paidOn("2026-09", "2026-09-30"), again); l.IncomeTax != 3_505_000 {
		t.Errorf("tax %d", l.IncomeTax)
	}
}

// The insurance list of the first month: nobody it can compare with refuses it; who was there without
// being insured comes back, who was not is new, and who had another salary is adjusted.
func TestOpeningInsuranceList(t *testing.T) {
	t.Parallel()
	for _, people := range [][][]any{nil, {{"E", "", 30_000_000, 0}, {"V", "", 0, 0}, {"W", "", 25_000_000, 0}}} {
		f, staff := staffed(t)
		f.unopened()
		fresh := f.hire("N", f.a, "2026-09-01", 20_000_000)
		for _, id := range append(slices.Clone(staff), fresh) {
			f.setIdentifiers(id, "012345678"+itoa(id), "800000000"+itoa(id), "00109900000"+itoa(id))
		}
		f.statePays(f.c, "2026-09", nil, people)
		f.timesheet(f.a, "2026-09", attended("2026-09", append(slices.Clone(staff), fresh)...))
		f.check(f.send(f.paidOn("2026-09", "2026-09-30")))
		params := `{"legal_entity_id":` + itoa(f.c) + `,"month":"2026-09"}`
		if people == nil {
			f.reportJob(f.rep, "hrm.report.d02lt", params, "report_opening_people_missing")
			continue
		}
		rows, _ := f.exportReport(f.rep, "hrm.report.d02lt", params)
		if len(rows) != 4 {
			t.Fatalf("rows %v", rows)
		}
		for code, kind := range map[string]string{"N": "Tăng lao động", "V": "Đi làm lại", "W": "Điều chỉnh tiền lương"} {
			wantCells(t, rowOf(t, rows, dName, "Nhân viên "+code), map[int]string{dKind: kind, dEff: "01/09/2026"})
		}
	}
}

// Who may not see pay does not put the figures in force; whoever leaves on a day still to come is told
// to nobody by the list of who was employed.
func TestOpeningKeepsToItself(t *testing.T) {
	t.Parallel()
	f, _ := staffed(t)
	f.unopened()
	f.check(f.appr.SaveRule(f.admin, "hrm.payroll_opening", record.Post, approval.RuleInput{
		Flow: approval.Flow{{Step: &approval.StepDef{Approver: approval.Approver{Kind: "role", Product: "hrm", Role: "payroll_viewer"}}}}, MaxLevels: 1, FallbackProduct: "hrm", FallbackRole: "payroll_viewer",
	}))
	viewer := f.ctxFor("totals", "payroll_viewer@*")
	id := must(t)(f.hrm.CreateOpening(f.pay, hrm.NewOpening{LegalEntityID: f.c, FirstMonth: "2026-09", NothingPaid: true}))
	f.check(f.moveOpening(id, record.Posted))
	d, err := f.rec.Get(f.admin, openingRef(id))
	f.check(err)
	wantErr(t, f.appr.Approve(viewer, *d.ApprovalTicket, 1), "forbidden")

	f.exec(`UPDATE hrm.contracts SET end_date = NULL`)
	f.exec(`UPDATE hrm.employees SET termination_date = '2098-06-30' WHERE id = $1`, f.emp)
	late := must(t)(f.hrm.CreateOpening(f.pay, hrm.NewOpening{LegalEntityID: f.c, FirstMonth: "2099-09"}))
	if rows, _ := f.exportReport(f.pay, "hrm.payroll_opening_pays", `{"opening_id":`+itoa(late)+`}`); len(rows) != 4 {
		t.Errorf("tells who leaves: %q", rows)
	}
}

// Rules that tax payment by payment do not add it up: the month's draft warns.
func TestOpeningOfOlderRules(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	f.unopened()
	id := f.paidOn("2026-04", "2026-04-30")
	if n := len(f.payrollDoc(id).PaidSameMonth); n != 0 {
		t.Errorf("%d payments of the month", n)
	}
	f.statePays(f.c, "2026-04", [][]any{{"E", "", "04/2026", "Lũy tiến", 22_000_000, 0, 0, 0, 0, 0, 0}}, nil)
	if o := f.payrollDoc(id).PaidSameMonth; len(o) != 1 || !strings.HasPrefix(o[0].Number, "DK-") || o[0].PeriodStart != "2026-04-01" {
		t.Errorf("warns of %+v", o)
	}
}

// A legal entity that closed payrolls before anyone asked goes on as it did, and may state its figures.
func TestOpeningAfterwards(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	f.unopened()
	f.timesheet(f.a, "2026-08", attended("2026-08", staff...))
	august := f.paidOn("2026-08", "2026-08-31")
	first := f.statePays(f.c, "2026-08", nil, nil)
	f.check(f.send(august))
	f.check(f.moveOpening(first, record.Cancelled))
	f.timesheet(f.a, "2026-09", attended("2026-09", staff...))
	september := f.paidOn("2026-09", "2026-09-30")
	was := f.line(september, f.emp)
	f.statePays(f.c, "2026-08", [][]any{{"E", "", "07/2026", "Lũy tiến", 30_000_000, 0, 3_150_000, 15_500_000, 0, 0, 635_000}}, nil)
	if f.payrollDoc(september).SourcesChanged {
		t.Error("out of date for the pay of another month")
	}
	f.recompute(september, "completed")
	if now := f.line(september, f.emp); now.IncomeTax != was.IncomeTax || now.Net != was.Net {
		t.Errorf("tax %d, was %d", now.IncomeTax, was.IncomeTax)
	}
	f.check(f.send(september))
}

func TestOpeningDocument(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	f.unopened()
	viewer := f.ctxFor("totals", "payroll_viewer@*")
	_, err := f.hrm.CreateOpening(viewer, hrm.NewOpening{LegalEntityID: f.c, FirstMonth: "2026-09"})
	wantErr(t, err, "forbidden")
	id := must(t)(f.hrm.CreateOpening(f.pay, hrm.NewOpening{LegalEntityID: f.c, FirstMonth: "2026-09"}))
	wantErr(t, f.moveOpening(id, record.Posted), "payroll_opening_empty")

	// The template lists who worked before; left as it is, it says nothing.
	params := `{"opening_id":` + itoa(id) + `}`
	rows, _ := f.exportReport(f.pay, "hrm.payroll_opening_pays", params)
	if len(rows) != 4 || rows[1][0] != "E" {
		t.Errorf("template %q", rows)
	}
	f.importOpening(f.pay, id, "pays", "import_empty", []any{"E", "Ai đó"})
	good := []any{"E", "", "03/2026", "lũy tiến", 77_000_000, 1_000_000, 0, 0, 6_200_000, 1, 5_000_000}
	other := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{Kind: "company", Name: "C2"}))
	must(t)(f.hrm.CreateEmployee(f.pay, employee("X", other)))
	j := f.importOpening(f.pay, id, "pays", "import_rows_invalid", good,
		[]any{"X", "", "03/2026", "Lũy tiến", 1}, []any{"E", "", "tháng 3", "Lũy tiến", 1}, []any{"E", "", "12/2025", "Lũy tiến", 1}, []any{"E", "", "11/2026", "Lũy tiến", 1},
		[]any{"E", "", "03/2026", "khác", 1}, []any{"E", "", "03/2026", "Lũy tiến", "77.000"}, []any{"E", "", "03/2026", "10%", 1, 0, 0, 5}, []any{"E", "", "03/2026", "Lũy tiến", 1, 0, 0, 0, 5, 0},
		[]any{"E", "", "03/2026", "Lũy tiến", 0, 0, 5}, good, []any{"", "Ai", "03/2026"})
	parts := []string{"X trong pháp nhân", "không hợp lệ", "từ 01/2026 đến 10/2026", "từ 01/2026 đến 10/2026", "Diện thuế", "Thu nhập chịu thuế", "không thuộc diện lũy tiến", "số người phụ thuộc", "không có thu nhập", "nhiều dòng", "Thiếu mã"}
	if len(j.RowErrors) != len(parts) {
		t.Fatalf("%d row errors: %+v", len(j.RowErrors), j.RowErrors)
	}
	for i, p := range parts {
		wantRowError(t, j, i+3, p)
		if strings.Contains(j.RowErrors[i].Message, "77") {
			t.Errorf("tells an amount: %s", j.RowErrors[i].Message)
		}
	}
	// Excel makes a day of a month and a fraction of 10%.
	f.importOpening(f.pay, id, "pays", "completed", good, []any{"V", "", 46_082, 0.1, 10_000_000, 0, 0, 0, 0, 0, 1_000_000}, []any{"W", ""})
	f.importOpening(f.pay, id, "people", "completed", []any{"E", "", 30_000_000, 12.5}, []any{"V", "", 0, 3})
	o, err := f.hrm.Opening(f.pay, id)
	f.check(err)
	if len(o.Pays) != 2 || o.Pays[0].Employee.Code != "E" || o.Pays[0].Month != "2026-03" || o.Pays[0].Taxable != 77_000_000 || o.Pays[0].Dependents != 1 || o.Pays[0].TaxDue == nil ||
		o.Pays[1].Class != "flat" || o.Pays[1].Month != "2026-03" || o.Pays[1].TaxDue != nil || len(o.People) != 2 || o.People[0].OvertimeHours != "12.5" ||
		len(o.Warnings) != 1 || o.Warnings[0].Employee.Code != "W" {
		t.Errorf("reads %+v", o)
	}
	var stored string
	f.check(f.system.QueryRow(f.admin, `SELECT string_agg(row_to_json(p)::text, '') FROM hrm.payroll_opening_pays p`).Scan(&stored))
	if strings.Contains(stored, "taxable") {
		t.Errorf("in clear: %s", stored)
	}
	v, err := f.hrm.Opening(viewer, id)
	f.check(err)
	if v.Pays != nil || v.People != nil || v.Warnings != nil || slices.Contains(v.AllowedActions, "import") {
		t.Errorf("viewer reads %+v", v)
	}
	job, err := f.core.DataIO.StartExport(viewer, "hrm.payroll_opening_pays", []byte(params))
	if err == nil {
		f.wantJob(job, "forbidden")
	} else {
		wantErr(t, err, "forbidden")
	}
	// Taken out and brought back, it is the same.
	rows, _ = f.exportReport(f.pay, "hrm.payroll_opening_pays", params)
	back := [][]any{}
	for _, r := range rows[1:] {
		row := make([]any, len(r))
		for i, c := range r {
			row[i] = c
		}
		back = append(back, row)
	}
	f.importOpening(f.pay, id, "pays", "completed", back...)
	again, err := f.hrm.Opening(f.pay, id)
	f.check(err)
	a, _ := json.Marshal(o.Pays)
	b, _ := json.Marshal(again.Pays)
	if string(a) != string(b) {
		t.Errorf("back again\n%s\nwas\n%s", b, a)
	}

	// Moved to start in January, March is not before it.
	update := func(first string, nothing bool) {
		t.Helper()
		f.check(f.hrm.UpdateOpening(f.pay, id, hrm.OpeningUpdate{Version: f.openingVersion(id), FirstMonth: first, NothingPaid: nothing}))
	}
	update("2026-01", false)
	wantErr(t, f.moveOpening(id, record.Posted), "payroll_opening_months")
	update("2026-09", false)
	second := must(t)(f.hrm.CreateOpening(f.pay, hrm.NewOpening{LegalEntityID: f.c, FirstMonth: "2026-09", NothingPaid: true}))
	f.check(f.moveOpening(id, record.Posted))
	wantErr(t, f.moveOpening(second, record.Posted), "payroll_opening_exists")
	f.importOpening(f.pay, id, "pays", "document_not_editable", good)
	_, err = f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{LegalEntityID: f.c, Month: "2026-08", PayDate: "2026-08-31"})
	wantErr(t, err, "payroll_before_opening")

	// Closed payrolls come before no first period.
	f.check(f.moveOpening(id, record.Cancelled))
	f.check(f.moveOpening(second, record.Posted))
	f.timesheet(f.a, "2026-09", attended("2026-09", staff...))
	f.check(f.send(f.paidOn("2026-09", "2026-09-30")))
	f.check(f.moveOpening(second, record.Cancelled))
	late := must(t)(f.hrm.CreateOpening(f.pay, hrm.NewOpening{LegalEntityID: f.c, FirstMonth: "2026-10", NothingPaid: true}))
	wantErr(t, f.moveOpening(late, record.Posted), "payroll_opening_late")
	// One that has closed payrolls is not asked.
	f.timesheet(f.a, "2026-10", attended("2026-10", staff...))
	f.check(f.send(f.paidOn("2026-10", "2026-10-31")))
}

// Two legal entities alike, one with every month here and one that starts in September with what it
// paid before: every return of the year is the same, cell by cell.
func TestOpeningReturns(t *testing.T) {
	t.Parallel()
	files := map[bool]string{}
	for _, starts := range []bool{false, true} {
		f, staff := staffed(t)
		f.unopened()
		f.hrm.Ship(settledTax(t))
		f.child(f.emp, "Con E", "2026-01")
		gone := f.hire("G", f.a, "2026-01-05", 25_000_000)
		f.terminate(gone, "2026-07-31", "employee_resignation", 6)
		for _, id := range append(slices.Clone(staff), gone) {
			f.setIdentifiers(id, "012345678"+itoa(id), "800000000"+itoa(id), "00109900000"+itoa(id))
		}
		months := []string{"2026-07", "2026-08", "2026-09", "2026-10", "2026-11", "2026-12"}
		if !starts {
			f.statePays(f.c, "2026-07", nil, nil)
		}
		var pays, people [][]any
		for _, m := range months {
			days := attended(m, staff...)
			if m == "2026-07" {
				days[gone] = full(m)
			}
			f.timesheet(f.a, m, days)
			if starts && m == "2026-09" {
				f.exec(`UPDATE record.documents SET status = 'cancelled' WHERE doc_type = 'hrm.payroll'`)
				f.exec(`UPDATE hrm.payroll_periods SET posted_payroll_id = NULL`)
				f.exec(`UPDATE record.documents SET status = 'cancelled' WHERE doc_type = 'hrm.payroll_opening'`)
				f.statePays(f.c, "2026-09", pays, people)
			}
			// Paid on the 5th of the next month, but December's.
			date := map[string]string{"2026-07": "2026-08-05", "2026-08": "2026-09-05", "2026-09": "2026-10-05", "2026-10": "2026-11-05", "2026-11": "2026-12-05", "2026-12": "2026-12-31"}[m]
			if starts && m == "2026-07" {
				f.statePays(f.c, "2026-07", nil, nil)
			}
			id := f.paidOn(m, date)
			f.check(f.send(id))
			people = [][]any{}
			for _, l := range f.lines(id) {
				class := "Lũy tiến"
				if l.EmployeeID == gone {
					class = "10%"
				}
				n := 0
				if l.DependentDeduction > 0 {
					n = 1
				}
				insurance := l.SocialInsurance + l.HealthInsurance + l.UnemploymentIns
				pays = append(pays, []any{l.EmployeeCode, "", date[5:7] + "/2026", class, l.Gross - l.Exempt, l.Exempt, insurance, l.PersonalDeduction, l.DependentDeduction, n, l.IncomeTax})
				people = append(people, []any{l.EmployeeCode, "", l.InsuranceBase, 0})
			}
		}
		var out strings.Builder
		for _, q := range []string{"2026-Q3", "2026-Q4"} {
			rows, _ := f.exportReport(f.rep, "hrm.report.pit_05kk", quarterParams(f.c, q))
			fmt.Fprintln(&out, q, rows)
		}
		a, err := f.hrm.PITAuthorisations(f.rep, f.c, 2026, str("2027-03-01"))
		f.check(err)
		for _, p := range a.People {
			fmt.Fprintln(&out, p.Code, p.MonthsPaid, p.Eligibility, p.Reasons)
		}
		f.check(f.hrm.SavePITAuthorisations(f.rep, f.c, 2026, hrm.PITAuthorisationsInput{FinalisedOn: "2027-03-01", Authorised: []hrm.PITAuthorisation{{EmployeeID: f.emp, OtherIncome: "none"}}}))
		for _, form := range []string{"05qtt", "05_1bk", "05_2bk", "05_3bk"} {
			rows, _ := f.exportReport(f.rep, "hrm.report.pit_"+form, f.yearParams(f.c))
			fmt.Fprintln(&out, form, rows)
		}
		fmt.Fprintln(&out, f.d02("2026-09"), f.d02("2026-10"))
		files[starts] = out.String()
	}
	if a, b := strings.Split(files[false], "\n"), strings.Split(files[true], "\n"); !slices.Equal(a, b) {
		for i := range min(len(a), len(b)) {
			if a[i] != b[i] {
				t.Errorf("all here\n%s\nstarting in September\n%s", a[i], b[i])
			}
		}
	}
	if !strings.Contains(files[true], "Con E") || !strings.Contains(files[true], "Nhân viên G") {
		t.Errorf("reports %s", files[true])
	}
}

// A month whose pay took no deduction for a dependant is not on the list of dependants, though they
// are registered from January.
func TestOpeningDependants(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	f.unopened()
	f.hrm.Ship(settledTax(t))
	f.child(f.emp, "Con E", "2026-01")
	for _, id := range staff {
		f.setIdentifiers(id, "012345678"+itoa(id), "800000000"+itoa(id), "00109900000"+itoa(id))
	}
	pays := [][]any{}
	for m := 1; m <= 11; m++ {
		dependants, tax := 1, 0
		if m <= 3 {
			dependants, tax = 0, 635_000
		}
		pays = append(pays, []any{"E", "", fmt.Sprintf("%02d/2026", m), "Lũy tiến", 30_000_000, 0, 3_150_000, 15_500_000, 6_200_000 * dependants, dependants, tax})
	}
	f.statePays(f.c, "2026-12", pays, nil)
	f.timesheet(f.a, "2026-12", attended("2026-12", staff...))
	f.check(f.send(f.paidOn("2026-12", "2026-12-31")))
	rows, _ := f.exportReport(f.rep, "hrm.report.pit_05_3bk", f.yearParams(f.c))
	if len(rows) != 2 || !slices.Contains(rows[1], "04/2026") || !slices.Contains(rows[1], "12/2026") {
		t.Errorf("dependants %q", rows)
	}
}

// Starting on 1 January, the December salary paid on the 5th elsewhere is of the first quarter.
func TestOpeningFirstQuarter(t *testing.T) {
	t.Parallel()
	f, staff := staffed(t)
	f.unopened()
	f.exec(`UPDATE hrm.contracts SET end_date = '2027-12-31'`)
	rows := [][]any{}
	for _, code := range []string{"E", "V", "W"} {
		rows = append(rows, []any{code, "", "01/2027", "Lũy tiến", 30_000_000, 0, 3_150_000, 15_500_000, 0, 0, 635_000})
	}
	f.statePays(f.c, "2027-01", rows, nil)
	f.timesheet(f.a, "2027-01", attended("2027-01", staff...))
	// So late that February's belongs to the next quarter.
	f.check(f.send(f.paidOn("2027-01", "2027-03-31")))
	got, _ := f.exportReport(f.rep, "hrm.report.pit_05kk", quarterParams(f.c, "2027-Q1"))
	if v := indicators(t, got); v["[21]"] != "180000000" || v["[35]"] != "3810000" || v["[15]"] != "3" || v["[16]"] != "3" {
		t.Errorf("first quarter %v", v)
	}
	// The year before is still not here.
	f.reportJob(f.rep, "hrm.report.pit_05qtt", `{"legal_entity_id":`+itoa(f.c)+`,"year":2026}`, "report_payroll_missing")
	if _, err := f.hrm.Openings(f.pay, hrm.OpeningFilter{Paging: platform.Paging{Page: 1, PageSize: 50}}); err != nil {
		t.Error(err)
	}
}
