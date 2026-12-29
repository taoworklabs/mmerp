package hrm_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
)

// The year 2026 of people the law treats differently (Decree 253/2026, Article 51.2), judged on
// the day the year is finalised.
func TestPITEligibility(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))                           // taxes everyone by the schedule: this is about contracts
	f.rep = f.ctxFor("rephr", "payroll@*", "sensitive_viewer@*", "hr@*") // may know who is about to leave
	const pay = 30_000_000
	hire := func(code, date string, contracts ...[2]string) int64 {
		t.Helper()
		e := employee(code, f.a)
		e.HireDate = date
		id := must(t)(f.hrm.CreateEmployee(f.hr, e))
		for _, c := range contracts {
			f.contract(id, sample{salary: pay}, c[0], c[1])
		}
		return id
	}
	year, next := [2]string{"2026-01-01", "2026-12-31"}, [2]string{"2027-01-01", "2027-12-31"}
	ids := map[string]int64{
		"whole":     hire("whole", "2026-01-01", year, next),
		"not":       hire("not", "2026-01-01", year, next),
		"withheld":  hire("withheld", "2026-01-01", year, next),
		"left":      hire("left", "2026-01-01", year, next),
		"later":     hire("later", "2026-01-01", year, next),
		"back":      hire("back", "2026-01-01", year),
		"foreigner": hire("foreigner", "2026-06-01", [2]string{"2026-06-01", "2027-05-31"}),
		// One contract of a year, a month of it worked by the end of 2026.
		"december": hire("december", "2026-12-01", [2]string{"2026-12-01", "2027-11-30"}),
		// To the day: three months, and a day less.
		"three": hire("three", "2026-10-01", [2]string{"2026-10-01", "2026-12-31"}, next),
		"less":  hire("less", "2026-10-02", [2]string{"2026-10-02", "2026-12-31"}, [2]string{"2027-01-01", "2027-03-30"}),
		// Six months in a row, a month at a time.
		"monthly": hire("monthly", "2026-10-01", [2]string{"2026-10-01", "2026-10-31"}, [2]string{"2026-11-01", "2026-11-30"}, [2]string{"2026-12-01", "2026-12-31"},
			[2]string{"2027-01-01", "2027-01-31"}, [2]string{"2027-02-01", "2027-02-28"}, [2]string{"2027-03-01", "2027-03-31"}),
		"longer":  hire("longer", "2026-11-01", [2]string{"2026-11-01", "2026-12-31"}, next),
		"expired": hire("expired", "2026-01-01", year),
		"shorter": hire("shorter", "2026-01-01", year, [2]string{"2027-03-01", "2027-03-31"}),
	}
	since := map[string]int{"foreigner": 6, "december": 12, "three": 10, "less": 10, "monthly": 10, "longer": 11}
	f.terminate(ids["back"], "2026-06-30", "mutual_agreement", 0)
	f.closeYear("", func(m int, month string) map[int64][]string {
		days := map[int64][]string{}
		for code, id := range ids {
			if m >= since[code] && (code != "back" || m <= 6) {
				days[id] = full(month)
			}
		}
		if m == 10 {
			days[ids["less"]] = workdays("2026-10-02", "2026-10-31")
		}
		return days
	})
	f.terminate(ids["left"], "2027-01-15", "mutual_agreement", 0)
	again := employee("back2", f.a)
	again.HireDate, again.PreviousID = "2027-02-01", new(ids["back"])
	f.contract(must(t)(f.hrm.CreateEmployee(f.pay, again)), sample{salary: pay}, "2027-02-01", "2027-12-31")

	judged := func(day string) map[string]string {
		t.Helper()
		a, err := f.hrm.PITAuthorisations(f.rep, f.c, 2026, &day)
		f.check(err)
		out := map[string]string{}
		for _, p := range a.People {
			out[p.Code] = strings.Join(append([]string{p.Eligibility}, p.Reasons...), " ")
		}
		return out
	}
	const march = "2027-03-20"
	for _, tt := range []struct{ name, code, day, want string }{
		{"there all year and still", "whole", march, "eligible"},
		{"worked through 31/12, left before the finalisation", "left", march, "ineligible left"},
		{"on their last day", "left", "2027-01-15", "eligible"},
		{"the day after", "left", "2027-01-16", "ineligible left"},
		{"left in June, back in February", "back", march, "eligible"},
		{"left in June, not back yet", "back", "2027-01-31", "ineligible left"},
		{"one contract of a year, a month worked", "december", march, "eligible"},
		{"exactly three months", "three", march, "eligible"},
		{"a day under three months", "less", march, "ineligible short_contract"},
		{"six contracts of a month in a row", "monthly", march, "ineligible short_contract"},
		{"short in the year, long since", "longer", march, "review contract_in_year"},
		{"contract over, none since", "expired", march, "review contract_now"},
		{"a month's contract since", "shorter", march, "review contract_now"},
	} {
		if got := judged(tt.day)[tt.code]; got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}

	save := func(in ...hrm.PITAuthorisation) error {
		return f.hrm.SavePITAuthorisations(f.rep, f.c, 2026, hrm.PITAuthorisationsInput{FinalisedOn: march, Authorised: in})
	}
	of := func(code string) hrm.PITAuthorisation {
		return hrm.PITAuthorisation{EmployeeID: ids[code], OtherIncome: "none"}
	}
	for code, want := range map[string]string{"left": "pit_authorisation_ineligible", "monthly": "pit_authorisation_ineligible", "less": "pit_authorisation_ineligible",
		"longer": "pit_authorisation_review", "expired": "pit_authorisation_review", "shorter": "pit_authorisation_review"} {
		in := of(code)
		if want == "pit_authorisation_ineligible" {
			in.ReviewNote = str("Vẫn nhận") // a note does not lift what the law says
		}
		if err := save(in); errCode(err) != want {
			t.Errorf("%s: %v, want %s", code, err, want)
		}
	}
	withheld, longer, foreigner := of("withheld"), of("longer"), of("foreigner")
	withheld.OtherIncome = "withheld_10"
	june := 6
	foreigner.ArrivedMonth = &june
	wantErr(t, save(foreigner), "pit_authorisation_review") // whether they are resident is not known here
	foreigner.ReviewNote = str("Cư trú từ 01/06/2026, hộ chiếu đã kiểm tra")
	longer.ReviewNote = str("Tổ chức quản lý một hợp đồng thử việc riêng")
	f.check(save(of("whole"), withheld, of("later"), of("back"), of("december"), foreigner, longer))

	rows, _ := f.exportReport(f.rep, "hrm.report.pit_05_1bk", f.yearParams(f.c))
	// 15,500,000 a month: twelve for the year however few were worked, seven for who came in June.
	for code, want := range map[string]struct{ authorised, partYear, deduction string }{
		"whole": {"x", "", "186000000"}, "withheld": {"x", "", "186000000"}, "back": {"x", "", "186000000"}, "december": {"x", "", "186000000"},
		"longer": {"x", "", "186000000"}, "foreigner": {"x", "x", "108500000"},
		"not": {"", "", "186000000"}, "three": {"", "", "46500000"}, "left": {"", "", "186000000"},
	} {
		row := rowOf(t, rows, 1, "Nhân viên "+code)
		wantCells(t, row, map[int]string{bk(10): want.authorised, bk(11): want.partYear, bk(16): want.deduction})
		if finalised := row[bk(22)] != ""; finalised != (want.authorised == "x") {
			t.Errorf("%s: due %q", code, row[bk(22)])
		}
	}
	if n := slices.IndexFunc(rows, func(r []string) bool { return r[1] == "Nhân viên back2" }); n >= 0 {
		t.Error("a profile not paid in the year has a row")
	}

	// Known only after it was recorded: the reports refuse until it is taken off.
	f.terminate(ids["later"], "2027-02-28", "mutual_agreement", 0)
	for _, kind := range []string{"pit_05_1bk", "pit_05qtt", "pit_05_3bk"} {
		job := f.reportJob(f.rep, "hrm.report."+kind, f.yearParams(f.c), "pit_authorisation_ineligible")
		if out := f.jobError(job); !strings.Contains(out, "later") || strings.Contains(out, "whole") {
			t.Errorf("%s names %s", kind, out)
		}
	}
	a, err := f.hrm.PITAuthorisations(f.rep, f.c, 2026, nil)
	f.check(err)
	for _, p := range a.People {
		if p.Unsettled != (p.Code == "later") {
			t.Errorf("%+v", p)
		}
	}
	// So does a confirmation of something else than what is unknown now.
	f.check(save(of("whole"), longer))
	f.exec(`UPDATE hrm.pit_authorisations SET review_reasons = '{arrival}' WHERE employee_id = $1`, ids["longer"])
	f.reportJob(f.rep, "hrm.report.pit_05qtt", f.yearParams(f.c), "pit_authorisation_review")
}

// Moved to another legal entity after the year: it is not there they work when it finalises.
func TestPITMovedAfterTheYear(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	c2 := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{Kind: "company", Name: "C2"}))
	d2 := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{ParentID: &c2, Kind: "department", Name: "D2"}))
	id := f.hire("MV", f.a, "2026-01-01", 20_000_000)
	f.close(f.c, "2026-12", map[int64]map[int64][]string{f.a: {id: full("2026-12")}})
	f.place(id, d2)
	f.contract(id, sample{salary: 20_000_000}, "2027-01-01", "2027-12-31")
	wantErr(t, f.hrm.SavePITAuthorisations(f.rep, f.c, 2026, authorise(id)), "pit_authorisation_unsupported")
	a, err := f.hrm.PITAuthorisations(f.rep, f.c, 2026, str("2027-03-20"))
	f.check(err)
	if p := a.People[0]; p.Eligibility != "unsupported" || !slices.Equal(p.Reasons, []string{"moved"}) {
		t.Errorf("%+v", p)
	}
}

// Who may not know that someone is about to leave is not told by a refusal: to them the person
// stays until the last day has passed.
func TestPITEligibilityHidesLeaving(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	today, err := f.core.Setting.Today(f.hr)
	f.check(err)
	day := func(n int) string { return today.Time.AddDate(0, 0, n).Format("2006-01-02") }
	hire := func(code string) int64 {
		e := employee(code, f.a)
		e.HireDate = "2026-01-01"
		id := must(t)(f.hrm.CreateEmployee(f.hr, e))
		f.contract(id, sample{salary: 20_000_000}, "2026-01-01", day(400))
		return id
	}
	soon, gone := hire("SOON"), hire("GONE")
	f.closeYear("", func(_ int, month string) map[int64][]string {
		return map[int64][]string{soon: full(month), gone: full(month)}
	})
	f.exec(`UPDATE hrm.employees SET termination_date = $2 WHERE id = $1`, soon, day(10))
	f.exec(`UPDATE hrm.employees SET termination_date = $2 WHERE id = $1`, gone, day(-1))
	// GONE's last day is known by now to be before the December pay; SOON's is told to nobody.
	all, err := f.hrm.PITClasses(f.rep, f.c, 2026)
	f.check(err)
	for _, l := range all.Lines {
		if l.Code == "SOON" {
			t.Errorf("tells of SOON: %+v", l)
		}
	}
	f.classed(f.c, "progressive")
	on := day(30)
	save := func(ctx context.Context, id int64) error {
		return f.hrm.SavePITAuthorisations(ctx, f.c, 2026, hrm.PITAuthorisationsInput{FinalisedOn: on, Authorised: []hrm.PITAuthorisation{{EmployeeID: id, OtherIncome: "none"}}})
	}
	for _, r := range []struct {
		name string
		ctx  context.Context
		soon string
	}{
		{"payroll", f.rep, "eligible"},
		{"hr at another unit too", f.ctxFor("rep_b", "payroll@*", "sensitive_viewer@*", "hr@B"), "eligible"},
		{"hr at the unit too", f.ctxFor("rep_a", "payroll@*", "sensitive_viewer@*", "hr@A"), "ineligible"},
	} {
		a, err := f.hrm.PITAuthorisations(r.ctx, f.c, 2026, &on)
		f.check(err)
		got := map[string]string{}
		for _, p := range a.People {
			got[p.Code] = p.Eligibility
		}
		if got["SOON"] != r.soon || got["GONE"] != "ineligible" {
			t.Errorf("%s: %v", r.name, got)
		}
		if err := save(r.ctx, soon); (err == nil) != (r.soon == "eligible") {
			t.Errorf("%s saves: %v", r.name, err)
		}
		wantErr(t, save(r.ctx, gone), "pit_authorisation_ineligible")
		want := map[string]string{"eligible": "completed", "ineligible": "pit_authorisation_ineligible"}[r.soon]
		f.reportJob(r.ctx, "hrm.report.pit_05qtt", f.yearParams(f.c), want)
	}
	// Once the day has passed anyone may know, and an authorisation taken before is refused.
	f.exec(`UPDATE hrm.employees SET termination_date = $2 WHERE id = $1`, soon, day(-1))
	f.classed(f.c, "progressive")
	f.reportJob(f.rep, "hrm.report.pit_05qtt", f.yearParams(f.c), "pit_authorisation_ineligible")
}
