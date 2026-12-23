package hrm_test

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

func (f *reportFixture) yearParams(entity int64) string {
	return `{"legal_entity_id":` + itoa(entity) + `,"year":2026}`
}

// cell reads an amount of a report.
func cell(t *testing.T, row []string, col int) int64 {
	t.Helper()
	return must(t)(strconv.ParseInt(row[col], 10, 64))
}

// child gives emp a dependant deducted from a month on.
func (f *reportFixture) child(emp int64, name, from string) {
	f.t.Helper()
	must(f.t)(f.hrm.SaveDependent(f.pay, emp, 0, hrm.DependentInput{FullName: name, Relationship: "child", DeductionFrom: &from}))
}

// closeYear posts 2026's twelve payrolls of C for unit A, each paid at the end of its month but
// for December when it is paid on another date; days gives who worked in a month.
func (f *reportFixture) closeYear(december string, days func(m int, month string) map[int64][]string) {
	f.t.Helper()
	for m := 1; m <= 12; m++ {
		month := "2026-" + pad2(m)
		if m == 12 && december != "" {
			f.timesheet(f.a, month, days(m, month))
			f.check(f.send(f.paidOn(month, december)))
			continue
		}
		f.close(f.c, month, map[int64]map[int64][]string{f.a: days(m, month)})
	}
}

// Hired in July on 30,000,000, G had six months deducted from six pays. The year gives them
// twelve, so nothing is due and all that was withheld comes back.
func TestPITYearOfHalfAYear(t *testing.T) {
	f := newReportFixture(t)
	k := f.hire("K", f.a, "2026-01-01", 30_000_000)
	g := f.hire("G", f.a, "2026-07-01", 30_000_000)
	h := f.hire("H", f.a, "2026-07-01", 90_000_000)
	f.child(h, "Con H1", "2024-05")
	f.child(h, "Con H2", "2026-09")
	f.closeYear("", func(m int, month string) map[int64][]string {
		days := map[int64][]string{k: full(month)}
		if m >= 7 {
			days[g], days[h] = full(month), full(month)
		}
		return days
	})
	f.check(f.hrm.SavePITAuthorisations(f.rep, f.c, 2026, authorise(g, h)))

	rows, _ := f.exportReport(f.rep, "hrm.report.pit_05_1bk", f.yearParams(f.c))
	gr := rowOf(t, rows, 1, "Nhân viên G")
	wantCells(t, gr, map[int]string{bk(10): "x", bk(12): "180000000", bk(16): "186000000", bk(18): "18900000",
		bk(20): "0", bk(21): "3810000", bk(22): "0", bk(23): "3810000", bk(24): "0"})
	// Twelve months of H and of the first child, four of the second.
	hr := rowOf(t, rows, 1, "Nhân viên H")
	taxable, insurance := cell(t, hr, bk(12)), cell(t, hr, bk(18))
	entitled := int64(12*15_500_000 + 12*6_200_000 + 4*6_200_000)
	due := yearTax(taxable - insurance - entitled)
	wantCells(t, hr, map[int]string{bk(15): "2", bk(16): itoa(entitled), bk(20): itoa(taxable - insurance - entitled), bk(22): itoa(due)})
	// K did not authorise: what the payrolls deducted, and no result.
	wantCells(t, rowOf(t, rows, 1, "Nhân viên K"), map[int]string{bk(10): "", bk(16): "186000000", bk(21): "7620000", bk(22): ""})

	rows, _ = f.exportReport(f.rep, "hrm.report.pit_05qtt", f.yearParams(f.c))
	withheld := 3_810_000 + cell(t, hr, bk(21))
	wantIndicators(t, indicators(t, rows), map[string]int64{"[37]": 2, "[38]": withheld, "[40]": due,
		"[44]": 0, "[45]": withheld - due})

	// The list of dependants says the months the deduction counts.
	rows, _ = f.exportReport(f.rep, "hrm.report.pit_05_3bk", f.yearParams(f.c))
	wantCells(t, rowOf(t, rows, bk(9), "Con H1"), map[int]string{bk(15): "01/2026", bk(16): "12/2026"})
	wantCells(t, rowOf(t, rows, bk(9), "Con H2"), map[int]string{bk(15): "09/2026", bk(16): "12/2026"})
}

// December is paid in January, so the year has eleven pays and still twelve months. The bundle in
// force knew no annual rule: the one that does holds up no payroll, only the finalisation.
func TestPITYearOfElevenPays(t *testing.T) {
	f := newReportFixture(t)
	now, err := vn.Bundle()
	f.check(err)
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		b.Params = slices.DeleteFunc(b.Params, func(p pay.Param) bool { return p.Use == pay.Annual })
	}))
	k := f.hire("K", f.a, "2026-01-01", 30_000_000)
	f.closeYear("2027-01-05", func(m int, month string) map[int64][]string {
		if m == 12 {
			f.hrm.Ship(now)
		}
		return map[int64][]string{k: full(month)}
	})
	f.check(f.hrm.SavePITAuthorisations(f.rep, f.c, 2026, authorise(k)))
	job := f.reportJob(f.rep, "hrm.report.pit_05_1bk", f.yearParams(f.c), "report_policy_waiting")
	if out := f.jobError(job); !strings.Contains(out, now.Revision) {
		t.Errorf("waits for %s", out)
	}
	u := f.policy(f.pay).Update
	if u == nil || len(u.Changes) != 1 || u.Changes[0].Key != "personal_deduction_months" {
		t.Fatalf("update %+v", u)
	}
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: u.Digest, Decision: "approve"}))

	rows, _ := f.exportReport(f.rep, "hrm.report.pit_05_1bk", f.yearParams(f.c))
	wantCells(t, rowOf(t, rows, 1, "Nhân viên K"), map[int]string{bk(11): "", bk(12): "330000000", bk(16): "186000000", bk(18): "34650000",
		bk(20): "109350000", bk(21): "6985000", bk(22): "5467500", bk(23): "1517500"})

	// A foreigner here for seven months has seven, not the eleven they were paid in.
	seven := 7
	f.check(f.hrm.SavePITAuthorisations(f.rep, f.c, 2026, []hrm.PITAuthorisation{{EmployeeID: k, PresentMonths: &seven}}))
	rows, _ = f.exportReport(f.rep, "hrm.report.pit_05_1bk", f.yearParams(f.c))
	wantCells(t, rowOf(t, rows, 1, "Nhân viên K"), map[int]string{bk(10): "x", bk(11): "x", bk(16): "108500000", bk(20): "186850000"})
	if a, err := f.hrm.PITAuthorisations(f.rep, f.c, 2026); err != nil || a.People[0].PresentMonths == nil || *a.People[0].PresentMonths != 7 || a.People[0].MonthsPaid != 11 {
		t.Errorf("listed as %+v, %v", a.People, err)
	}
}

// E leaves C in March and is back in May on a second profile: one person, one row, one deduction.
func TestPITYearRehired(t *testing.T) {
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-12-31")
	f.child(f.emp, "Con E", "2025-01")
	k := f.hire("K", f.a, "2026-01-01", 30_000_000)
	f.terminate(f.emp, "2026-03-31", "mutual_agreement", 0)
	again := employee("E2", f.a)
	again.HireDate, again.PreviousID = "2026-05-01", &f.emp
	id := must(t)(f.hrm.CreateEmployee(f.pay, again))
	f.contract(id, sample{salary: 30_000_000}, "2026-05-01", "2026-12-31")
	var taxable, withheld int64
	f.closeYear("", func(m int, month string) map[int64][]string {
		days := map[int64][]string{k: full(month)}
		if m < 4 {
			days[f.emp] = worked(month)
		} else if m > 4 {
			days[id] = full(month)
		}
		return days
	})
	report := func(kind string) [][]string {
		rows, _ := f.exportReport(f.rep, "hrm.report."+kind, f.yearParams(f.c))
		return rows
	}
	rows := report("pit_05_1bk")
	if len(rows) != 4 { // the headings, E, K, the totals
		t.Fatalf("rows %v", rows)
	}
	er := rowOf(t, rows, 1, "Nhân viên E2")
	taxable, withheld = cell(t, er, bk(12)), cell(t, er, bk(21))
	if taxable <= 10*30_000_000 || withheld == 0 { // ten months and a holiday short of a full January
		t.Errorf("taxable %d, withheld %d", taxable, withheld)
	}
	wantCells(t, rowOf(t, report("pit_05_3bk"), bk(9), "Con E"), map[int]string{bk(7): "Nhân viên E2", bk(15): "01/2026", bk(16): "12/2026"})

	// Named by the profile left, recorded on the one that counts.
	f.check(f.hrm.SavePITAuthorisations(f.rep, f.c, 2026, authorise(f.emp, id)))
	a, err := f.hrm.PITAuthorisations(f.rep, f.c, 2026)
	f.check(err)
	if len(a.People) != 2 || a.People[0].EmployeeID != id || !a.People[0].Authorised || a.People[0].MonthsPaid != 11 {
		t.Fatalf("listed as %+v", a.People)
	}
	er = rowOf(t, report("pit_05_1bk"), 1, "Nhân viên E2")
	entitled := int64(12*15_500_000 + 12*6_200_000)
	wantCells(t, er, map[int]string{bk(10): "x", bk(12): itoa(taxable), bk(15): "1", bk(16): itoa(entitled),
		bk(20): itoa(max(0, taxable-cell(t, er, bk(18))-entitled)), bk(21): itoa(withheld)})
	if rows := report("pit_05_3bk"); len(rows) != 2 {
		t.Errorf("one dependant, on %d rows", len(rows)-1)
	}
	wantIndicators(t, indicators(t, report("pit_05qtt")), map[string]int64{"[15]": 2, "[21]": 1, "[37]": 1, "[38]": withheld})
}

// Who may not authorise the legal entity, as far as mmerp can tell.
func TestPITIneligible(t *testing.T) {
	f := newReportFixture(t)
	hired := map[string]string{"S": "2026-10-02", "T": "2026-10-01", "L": "2026-01-05", "R": "2026-01-05"}
	ids, days := map[string]int64{}, map[int64][]string{}
	for code, date := range hired {
		ids[code] = f.hire(code, f.a, date, 9_000_000)
		days[ids[code]] = full("2026-12")
	}
	f.terminate(ids["L"], "2026-12-31", "mutual_agreement", 0)
	f.terminate(ids["R"], "2027-01-01", "mutual_agreement", 0)
	f.close(f.c, "2026-12", map[int64]map[int64][]string{f.a: days})
	a, err := f.hrm.PITAuthorisations(f.rep, f.c, 2026)
	f.check(err)
	got := map[string]string{}
	for _, p := range a.People {
		got[p.Code] = p.Ineligible
	}
	// S has a day less than three months; T has three; R left after the year.
	if want := map[string]string{"S": "short_contract", "T": "", "L": "left", "R": ""}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	for code, id := range ids {
		if err := f.hrm.SavePITAuthorisations(f.rep, f.c, 2026, authorise(id)); (err == nil) != (got[code] == "") {
			t.Errorf("%s: %v", code, err)
		}
	}
}
