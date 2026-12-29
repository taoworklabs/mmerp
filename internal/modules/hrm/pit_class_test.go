package hrm_test

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

// classed confirms every line of 2026 still open under one class.
func (f *reportFixture) classed(entity int64, class string) {
	f.t.Helper()
	all, err := f.hrm.PITClasses(f.rep, entity, 2026)
	f.check(err)
	in := hrm.PITClassesInput{Class: class, Note: "Theo kế toán"}
	for _, l := range all.Lines {
		if l.Open {
			in.Lines = append(in.Lines, hrm.PITClassKey{PayrollID: l.PayrollID, EmployeeID: l.EmployeeID, Signs: l.Signs, Was: l.Class})
		}
	}
	if len(in.Lines) > 0 {
		f.check(f.hrm.ConfirmPITClasses(f.rep, entity, 2026, in))
	}
}

// classing is the bundle that says with each payment how it is taxed: at 20% a non-resident's, at
// 10% whole what is paid after leaving, for services or under a contract of less than three months.
func classing(t *testing.T) pay.Bundle {
	return before(t, func(b *pay.Bundle) {
		is := func(id, class string, when ...pay.Condition) pay.ClassRule {
			return pay.ClassRule{ID: id, When: when, Is: class}
		}
		names := map[string]string{"vi": "Diện tính thuế", "en": "Tax class"}
		b.Classifications = append(slices.Clone(b.Classifications), pay.Classification{ID: "vn.tax_class", Names: names, Owner: pay.OfEmployment, From: "2026-01-01", Recognition: pay.ByPayDate,
			Values: []pay.Choice{{ID: "non_resident", Names: names}, {ID: "flat", Names: names}, {ID: "progressive", Names: names}},
			Rules: []pay.ClassRule{
				is("abroad", "non_resident", pay.Condition{Fact: "vn.tax_residence", In: []string{"non_resident"}}),
				is("left", "flat", pay.Condition{Fact: "contract_standing", In: []string{"ended"}}),
				is("service", "flat", pay.Condition{Fact: "relationship", In: []string{"service"}}),
				is("short", "flat", pay.Condition{Fact: "contract_term", In: []string{"fixed"}}, pay.Condition{Fact: "contract_months", Op: "<", Value: "3"}),
			}, Otherwise: "progressive"})
		tax := &b.Elements[slices.IndexFunc(b.Elements, func(e pay.Element) bool { return e.ID == "vn.pit" })]
		whole := func(class, rate string) pay.Rule {
			return pay.Rule{ID: class, When: []pay.Condition{{Class: "vn.tax_class", In: []string{class}}}, Coverage: pay.Covered, Method: "rate",
				Args: json.RawMessage(`{"rate": "` + rate + `"}`), Base: &pay.Base{Include: []string{"vn.taxable"}}}
		}
		tax.Who = append([]pay.Rule{whole("non_resident", "0.2"), whole("flat", "0.1")}, tax.Who...)
	})
}

func quarterParams(entity int64, quarter string) string {
	return `{"legal_entity_id":` + itoa(entity) + `,"quarter":"` + quarter + `"}`
}

// The rules of today tax everyone by the schedule, which proves nothing: whoever a contract or a
// statement says otherwise of is asked about, and no return is made before.
func TestPITClassesToConfirm(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7")) // which told no class
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-12-31")
	service, probation, labour := f.kind("Dịch vụ", "service", true), f.kind("Thử việc riêng", "probation", true), f.kind("Hợp đồng", "employment", true)
	ids := map[string]int64{"E": f.emp}
	join := func(code string, contracts ...func(id int64)) {
		id := f.hired(code, "2026-07-01", f.a, nil)
		for _, c := range contracts {
			c(id)
		}
		ids[code] = id
	}
	of := func(kind int64, from, to string) func(int64) { return func(id int64) { f.under(id, kind, from, to) } }
	join("SHORT", of(labour, "2026-07-01", "2026-08-31"))
	join("SERVICE", of(service, "2026-07-01", "2026-12-31"))
	join("MIXED", of(probation, "2026-07-01", "2026-07-15"), of(labour, "2026-07-16", "2027-07-15"))
	join("LEFT", of(labour, "2026-07-01", "2026-12-31"))
	join("LAST", of(labour, "2026-07-01", "2026-12-31"))
	join("ABROAD", of(labour, "2026-07-01", "2026-12-31"))
	join("FOREIGN", of(labour, "2026-07-01", "2026-12-31"))
	f.terminate(ids["LEFT"], "2026-07-20", "mutual_agreement", 0)
	f.terminate(ids["LAST"], "2026-07-31", "mutual_agreement", 0)
	f.check(f.state(ids["ABROAD"], "vn.tax_residence", "non_resident", "2026-07"))
	f.check(f.state(ids["FOREIGN"], "vn.nationality", "foreign", "2026-07"))
	days := map[int64][]string{}
	for code, id := range ids {
		days[id] = full("2026-07")
		if code == "LEFT" {
			days[id] = workdays("2026-07-01", "2026-07-20")
		}
	}
	july := f.close(f.c, "2026-07", map[int64]map[int64][]string{f.a: days})
	for _, m := range []string{"2026-08", "2026-09"} {
		f.close(f.c, m, map[int64]map[int64][]string{f.a: {f.emp: full(m)}})
	}

	list := func() hrm.PITClasses {
		t.Helper()
		all, err := f.hrm.PITClasses(f.rep, f.c, 2026)
		f.check(err)
		return all
	}
	signs := func() map[string]string {
		out := map[string]string{}
		for _, l := range list().Lines {
			if l.PayrollID == july {
				out[l.Code] = strings.Join(l.Signs, " ")
			}
		}
		return out
	}
	want := map[string]string{"SHORT": "short_contract", "SERVICE": "service", "MIXED": "mixed", "LEFT": "after_leaving", "LAST": "last_day", "ABROAD": "non_resident", "FOREIGN": "residence_unknown"}
	if got := signs(); !maps.Equal(got, want) {
		t.Fatalf("signs %v", got)
	}
	if all := list(); all.Inferred != 5 || !slices.Equal(all.AllowedActions, []string{"edit"}) {
		t.Errorf("%d inferred, may %v", all.Inferred, all.AllowedActions)
	}
	job := f.reportJob(f.rep, "hrm.report.pit_05kk", quarterParams(f.c, "2026-Q3"), "pit_class_unconfirmed")
	if out := f.jobError(job); !strings.Contains(out, "ABROAD, FOREIGN, LAST, LEFT, MIXED, SERVICE, SHORT") {
		t.Errorf("names %s", out)
	}

	confirm := func(class, note string, codes ...string) error {
		in := hrm.PITClassesInput{Class: class, Note: note}
		for _, l := range list().Lines { // in August and September too, where they are still employed
			if slices.Contains(codes, l.Code) {
				in.Lines = append(in.Lines, hrm.PITClassKey{PayrollID: l.PayrollID, EmployeeID: l.EmployeeID, Signs: l.Signs, Was: l.Class})
			}
		}
		if in.Lines == nil {
			in.Lines = []hrm.PITClassKey{{PayrollID: july, EmployeeID: ids[codes[0]], Signs: []string{}}}
		}
		return f.hrm.ConfirmPITClasses(f.rep, f.c, 2026, in)
	}
	wantErr(t, confirm("flat", " ", "SHORT"), "invalid_request")
	wantErr(t, confirm("flat", "x", "E"), "invalid_request") // nothing speaks against E
	wantErr(t, f.hrm.ConfirmPITClasses(f.rep, f.c, 2026, hrm.PITClassesInput{Class: "flat", Note: "x", Lines: []hrm.PITClassKey{{PayrollID: july, EmployeeID: ids["SHORT"], Signs: []string{"service"}}}}), "pit_class_changed")
	for _, who := range []struct {
		name   string
		grants []string
	}{{"no pay", []string{"hr@*", "sensitive_viewer@*"}}, {"no statements", []string{"payroll@*"}}} {
		ctx := f.ctxFor(strings.ReplaceAll(who.name, " ", "_"), who.grants...)
		if _, err := f.hrm.PITClasses(ctx, f.c, 2026); errCode(err) != "forbidden" {
			t.Errorf("%s: %v", who.name, err)
		}
		if err := f.hrm.ConfirmPITClasses(ctx, f.c, 2026, hrm.PITClassesInput{Class: "flat", Note: "x"}); errCode(err) != "forbidden" {
			t.Errorf("%s confirms: %v", who.name, err)
		}
	}
	f.check(confirm("flat", "Hợp đồng ngắn", "SHORT", "SERVICE", "LEFT"))
	f.check(confirm("non_resident", "Hộ chiếu", "ABROAD"))
	f.check(confirm("progressive", "Kế toán xác nhận", "MIXED", "LAST", "FOREIGN"))
	if n := f.auditCount("hrm.pit_class_confirmed"); n != len(list().Lines) || n < 7 {
		t.Errorf("audited %d of %d", n, len(list().Lines))
	}

	// Whoever still sees SHORT as nobody's word does not undo what was said since.
	i := slices.IndexFunc(list().Lines, func(l hrm.PITClassLine) bool { return l.Code == "SHORT" })
	l := list().Lines[i]
	wantErr(t, f.hrm.ConfirmPITClasses(f.rep, f.c, 2026, hrm.PITClassesInput{Class: "progressive", Note: "x",
		Lines: []hrm.PITClassKey{{PayrollID: l.PayrollID, EmployeeID: l.EmployeeID, Signs: l.Signs}}}), "pit_class_changed")

	// The amounts stay what the payrolls withheld; only where they are is new.
	gross := map[string]int64{}
	var tax, abroad int64
	taxed := map[string]bool{}
	for _, l := range f.lines(july) {
		gross[l.EmployeeCode] = l.Gross - l.Exempt
		tax += l.IncomeTax
		taxed[l.EmployeeCode] = l.IncomeTax > 0
		if l.EmployeeCode == "ABROAD" {
			abroad = l.IncomeTax
		}
	}
	rows, _ := f.exportReport(f.rep, "hrm.report.pit_05kk", quarterParams(f.c, "2026-Q3"))
	got := indicators(t, rows)
	wantIndicators(t, got, map[string]int64{"[15]": 8, "[16]": 6, "[22]": gross["ABROAD"], "[44]": abroad}) // not SERVICE, not ABROAD
	if got["[19]"] != itoa(int64(map[bool]int{true: 1}[taxed["ABROAD"]])) {
		t.Errorf("[19] %s", got["[19]"])
	}
	var three int64
	for _, m := range []string{"[20]", "[21]", "[22]"} {
		three += cellOf(t, got, m) * map[string]int64{"[20]": 1, "[21]": -1, "[22]": -1}[m]
	}
	if three != 0 {
		t.Errorf("[20] is not [21] and [22]: %v", got)
	}

	// Another contract than was looked at: asked again.
	f.exec(`UPDATE hrm.contract_types SET category = 'service' WHERE id = $1`, labour)
	open := map[string]bool{}
	for _, l := range list().Lines {
		open[l.Code] = l.Open
	}
	if !open["SHORT"] || open["SERVICE"] || !open["ABROAD"] {
		t.Errorf("open %v", open)
	}
	f.reportJob(f.rep, "hrm.report.pit_05kk", quarterParams(f.c, "2026-Q3"), "pit_class_unconfirmed")
}

func cellOf(t *testing.T, got map[string]string, code string) int64 {
	t.Helper()
	var n int64
	if err := json.Unmarshal([]byte(got[code]), &n); err != nil {
		t.Fatalf("%s: %q", code, got[code])
	}
	return n
}

// Payrolls computed under classes need no word from anyone, and each payment is reported under its
// own: S had a contract of two months, at 10%, then by the schedule.
func TestPITByClass(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(classing(t))
	f.contract(f.emp, sample{salary: 40_000_000}, "2026-01-01", "2026-12-31")
	f.child(f.emp, "Con E", "2026-01")
	labour := f.kind("Hợp đồng", "employment", true)
	hire := func(code string, contracts ...[3]any) int64 {
		id := f.hired(code, "2026-01-01", f.a, nil)
		for _, c := range contracts {
			f.under(id, c[0].(int64), c[1].(string), c[2].(string))
		}
		return id
	}
	service := f.kind("Dịch vụ", "service", true)
	s := hire("S", [3]any{labour, "2026-01-01", "2026-02-28"}, [3]any{labour, "2026-03-01", "2027-12-31"})
	f.child(s, "Con S", "2026-01")
	v, n := hire("V", [3]any{service, "2026-01-01", "2026-12-31"}), hire("N", [3]any{labour, "2026-01-01", "2027-12-31"})
	f.check(f.state(n, "vn.tax_residence", "non_resident", "2026-01"))
	f.closeYear("", func(_ int, month string) map[int64][]string {
		return map[int64][]string{f.emp: worked(month), s: full(month), v: full(month), n: full(month)}
	})
	if all, err := f.hrm.PITClasses(f.rep, f.c, 2026); err != nil || len(all.Lines) != 0 || all.Inferred != 0 {
		t.Fatalf("asks of %+v (%v)", all, err)
	}
	f.renew(f.emp)
	f.setIdentifiers(v, "", "8000000009", "001099000009")

	eligible := func(id int64) string {
		t.Helper()
		a, err := f.hrm.PITAuthorisations(f.rep, f.c, 2026, str("2027-03-20"))
		f.check(err)
		i := slices.IndexFunc(a.People, func(p hrm.PITAuthorisationPerson) bool { return p.EmployeeID == id })
		return strings.Join(append([]string{a.People[i].Eligibility}, a.People[i].Reasons...), " ")
	}
	for id, want := range map[int64]string{f.emp: "eligible", s: "review flat_income", n: "unsupported not_progressive"} {
		if got := eligible(id); got != want {
			t.Errorf("%d: %s, want %s", id, got, want)
		}
	}
	in := authorise(f.emp, s)
	wantErr(t, f.hrm.SavePITAuthorisations(f.rep, f.c, 2026, in), "pit_authorisation_review")
	in.Authorised[1].ReviewNote = str("Bình quân dưới 15 triệu")
	f.check(f.hrm.SavePITAuthorisations(f.rep, f.c, 2026, in))

	params := f.yearParams(f.c)
	rows, _ := f.exportReport(f.rep, "hrm.report.pit_05_1bk", params)
	if len(rows) != 4 { // the header, E, S and the total
		t.Fatalf("05-1/BK %v", rows)
	}
	sr := rowOf(t, rows, 1, "Nhân viên S")
	const month = 22_000_000
	if income := cell(t, sr, bk(12)); income != 10*month {
		t.Errorf("S by the schedule: %d", income)
	}
	er := rowOf(t, rows, 1, "Nhân viên E")

	rows, name := f.exportReport(f.rep, "hrm.report.pit_05_2bk", params)
	if name != "05-2BK-QTT-TNCN C 2026.xlsx" || len(rows) != 5 || len(rows[0]) != 16 {
		t.Fatalf("05-2/BK %s %v", name, rows)
	}
	for who, want := range map[string]struct {
		abroad string
		months int64
		rate   int64
	}{"Nhân viên S": {"", 2, 10}, "Nhân viên V": {"", 12, 10}, "Nhân viên N": {"x", 12, 5}} {
		wantCells(t, rowOf(t, rows, 1, who), map[int]string{bk(10): want.abroad, bk(11): itoa(want.months * month), bk(15): "0", bk(20): itoa(want.months * month / want.rate)})
	}
	wantCells(t, rowOf(t, rows, 1, "Nhân viên V"), map[int]string{bk(8): "8000000009", bk(9): "001099000009"})
	whole := int64(14*month/10 + 12*month/5)
	wantCells(t, rowOf(t, rows, 1, "Tổng"), map[int]string{bk(11): itoa(26 * month), bk(20): itoa(whole)})

	rows, _ = f.exportReport(f.rep, "hrm.report.pit_05qtt", params)
	scheduled, withheld := cell(t, er, bk(12))+cell(t, sr, bk(12)), cell(t, er, bk(21))+cell(t, sr, bk(21))
	wantIndicators(t, indicators(t, rows), map[string]int64{"[15]": 4, "[16]": 2, "[17]": 4, "[18]": 3, "[19]": 1, "[21]": 2,
		"[22]": scheduled + 26*month, "[23]": scheduled + 14*month, "[24]": 12 * month, "[32]": 12 * month,
		"[33]": withheld + whole, "[34]": withheld + 14*month/10, "[35]": 12 * month / 5, "[37]": 2, "[38]": withheld})

	// Nothing was deducted from what S was paid at 10%, but the year gives the child all twelve.
	rows, _ = f.exportReport(f.rep, "hrm.report.pit_05_3bk", params)
	wantCells(t, rowOf(t, rows, bk(9), "Con S"), map[int]string{bk(15): "01/2026", bk(16): "12/2026"})
	f.check(f.hrm.SavePITAuthorisations(f.rep, f.c, 2026, authorise(f.emp)))
	rows, _ = f.exportReport(f.rep, "hrm.report.pit_05_3bk", params)
	wantCells(t, rowOf(t, rows, bk(9), "Con S"), map[int]string{bk(15): "03/2026", bk(16): "12/2026"})
}

// Who left and came back within the quarter is one person, whatever they are paid under now: the
// dependants deducted by the schedule stay with it.
func TestPITClassOfTwoProfiles(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7")) // which told no class
	f.contract(f.emp, sample{salary: 60_000_000}, "2026-01-01", "2026-12-31")
	f.child(f.emp, "Con E", "2026-01")
	var again int64
	f.closeYear("", func(m int, month string) map[int64][]string {
		if m == 7 {
			f.terminate(f.emp, "2026-07-24", "mutual_agreement", 0)
			again = f.hired("E2", "2026-08-03", f.a, &f.emp)
			f.under(again, f.kind("Dịch vụ", "service", true), "2026-08-03", "2026-12-31")
		}
		days := map[int64][]string{}
		if m < 7 {
			days[f.emp] = worked(month)
		} else if m == 7 {
			days[f.emp] = workdays("2026-07-01", "2026-07-24")
		} else {
			days[again] = workdays(max(month+"-01", "2026-08-03"), lastDay(month))
		}
		return days
	})
	all, err := f.hrm.PITClasses(f.rep, f.c, 2026)
	f.check(err)
	in := hrm.PITClassesInput{Class: "flat", Note: "Hợp đồng dịch vụ"}
	for _, l := range all.Lines {
		if l.EmployeeID == again || slices.Contains(l.Signs, "after_leaving") {
			in.Lines = append(in.Lines, hrm.PITClassKey{PayrollID: l.PayrollID, EmployeeID: l.EmployeeID, Signs: l.Signs, Was: l.Class})
		}
	}
	f.check(f.hrm.ConfirmPITClasses(f.rep, f.c, 2026, in))

	rows, _ := f.exportReport(f.rep, "hrm.report.pit_05kk", quarterParams(f.c, "2026-Q3"))
	wantIndicators(t, indicators(t, rows), map[string]int64{"[15]": 1, "[16]": 1})
	rows, _ = f.exportReport(f.rep, "hrm.report.pit_05_1bk", f.yearParams(f.c))
	wantCells(t, rowOf(t, rows, 1, "Nhân viên E2"), map[int]string{bk(15): "1"})
	rows, _ = f.exportReport(f.rep, "hrm.report.pit_05_2bk", f.yearParams(f.c))
	if len(rows) != 3 {
		t.Fatalf("05-2/BK %v", rows)
	}
	// Of the 10% class with less withheld, that pay cannot be left out of a finalisation.
	a, err := f.hrm.PITAuthorisations(f.rep, f.c, 2026, str("2027-03-20"))
	f.check(err)
	if p := a.People[0]; p.Eligibility != "unsupported" || !slices.Equal(p.Reasons, []string{"not_progressive"}) {
		t.Errorf("%+v", p)
	}
	// July was taxed by the schedule, after insurance: the list says what was taken off.
	i := slices.IndexFunc(all.Lines, func(l hrm.PITClassLine) bool { return l.EmployeeID == f.emp })
	july := f.line(all.Lines[i].PayrollID, f.emp)
	insurance := july.SocialInsurance + july.HealthInsurance + july.UnemploymentIns
	if got := cell(t, rows[1], bk(15)); insurance == 0 || got != insurance {
		t.Errorf("[15] %d, want %d", got, insurance)
	}
}

// Paid in July for June, L had left before the quarter: a person of it, with no labour contract in it.
func TestPITLeftBeforeTheQuarter(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7")) // which told no class
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-12-31")
	l := f.hire("L", f.a, "2026-01-05", 30_000_000)
	f.terminate(l, "2026-06-20", "mutual_agreement", 0)
	f.timesheet(f.a, "2026-06", map[int64][]string{f.emp: full("2026-06"), l: workdays("2026-06-01", "2026-06-20")})
	f.check(f.send(f.paidOn("2026-06", "2026-07-05")))
	for _, m := range []string{"2026-07", "2026-08", "2026-09"} {
		f.close(f.c, m, map[int64]map[int64][]string{f.a: {f.emp: full(m)}})
	}
	f.classed(f.c, "flat")
	rows, _ := f.exportReport(f.rep, "hrm.report.pit_05kk", quarterParams(f.c, "2026-Q3"))
	wantIndicators(t, indicators(t, rows), map[string]int64{"[15]": 2, "[16]": 1})
}

// A last day still to come speaks of nothing before it has passed, even on pay dated after it.
func TestPITClassesHideLeaving(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7")) // which told no class
	today, err := f.core.Setting.Today(f.hr)
	f.check(err)
	day := func(n int) string { return today.Time.AddDate(0, 0, n).Format("2006-01-02") }
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", day(400))
	id := f.close(f.c, "2026-12", map[int64]map[int64][]string{f.a: {f.emp: full("2026-12")}})
	f.exec(`UPDATE hrm.payrolls SET pay_date = $2 WHERE id = $1`, id, day(20))
	for _, c := range []struct {
		leaves int
		lines  int
	}{{10, 0}, {0, 0}, {-1, 1}} {
		f.exec(`UPDATE hrm.employees SET termination_date = $2 WHERE id = $1`, f.emp, day(c.leaves))
		all, err := f.hrm.PITClasses(f.rep, f.c, today.Time.AddDate(0, 0, 20).Year())
		f.check(err)
		if len(all.Lines) != c.lines || c.lines == 1 && !slices.Equal(all.Lines[0].Signs, []string{"after_leaving"}) {
			t.Errorf("leaves in %d days: %+v", c.leaves, all.Lines)
		}
	}
}
