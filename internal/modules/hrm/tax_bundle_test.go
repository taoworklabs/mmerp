package hrm_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
)

// shipTaxClasses brings the released bundle, after an older one, and has it approved.
func (f *payrollFixture) shipTaxClasses() {
	f.t.Helper()
	b, err := vn.Bundle()
	f.check(err)
	f.hrm.Ship(b)
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: f.policy(f.pay).Update.Digest, Decision: "approve"}))
}

// opened lists what keeps a payroll from being sent, with whom it is about.
func (f *payrollFixture) opened(id int64) string {
	f.t.Helper()
	var out []string
	for _, o := range f.payrollDoc(id).OpenItems {
		s := o.Key
		for _, p := range o.People {
			s += " " + p.Code
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}

// Whoever approves the rules that tax by class sees who is newly taxed otherwise and by how much, and
// the payrolls after it come to those amounts. What was closed stays, and is not added up with.
func TestTaxClassesBroughtIn(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))
	service := f.kind("Dịch vụ", "service", true)
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2027-12-31")
	v, n := f.hired("V", "2026-01-05", f.a, nil), f.hired("N", "2026-01-05", f.a, nil)
	f.under(v, service, "2026-01-05", "2027-12-31")
	f.contract(n, sample{salary: 30_000_000}, "2026-01-05", "2027-12-31")
	f.check(f.state(n, "vn.nationality", "foreign", "2026-09"))
	f.check(f.state(n, "vn.foreign_case", "treaty", "2026-09"))
	f.check(f.state(n, "vn.tax_residence", "non_resident", "2026-09"))
	days := func(month string) map[int64]map[int64][]string {
		return map[int64]map[int64][]string{f.a: {f.emp: full(month), v: full(month), n: full(month)}}
	}
	september := f.close(f.c, "2026-09", days("2026-09"))
	was := f.line(september, v).IncomeTax

	b, err := vn.Bundle()
	f.check(err)
	f.hrm.Ship(b)
	people := func(hidden bool) string {
		ctx := f.rep
		if hidden {
			ctx = f.ctxFor("plain", "payroll@*")
		}
		got, err := f.hrm.PolicyImpactPeople(ctx, 0, f.c, "2026-09")
		f.check(err)
		var out []string
		for _, p := range got.People {
			i := slices.IndexFunc(p.Items, func(i hrm.ItemChange) bool { return i.Code == vn.IncomeTax })
			out = append(out, fmt.Sprintf("%s %s %d→%d", p.Code, deref(p.TaxClass), p.Items[i].Old, p.Items[i].New))
		}
		slices.Sort(out)
		return strings.Join(out, ", ")
	}
	tax := func(id, emp int64) int64 { return f.line(id, emp).IncomeTax }
	flat, abroad := "Khấu trừ 10%, không giảm trừ", "Không cư trú, thuế suất 20%"
	if got, want := people(false), fmt.Sprintf("N %s %d→6000000, V %s %d→2200000", abroad, tax(september, n), flat, was); got != want {
		t.Errorf("previews %s, want %s", got, want)
	}
	// That N is no resident is what they stated.
	if got := people(true); strings.Contains(got, abroad) || !strings.Contains(got, flat) {
		t.Errorf("to who may not read statements: %s", got)
	}

	f.shipTaxClasses()
	october := f.close(f.c, "2026-10", days("2026-10"))
	if a, b, c := tax(october, f.emp), tax(october, v), tax(october, n); a != 635_000 || b != 2_200_000 || c != 6_000_000 {
		t.Errorf("October withholds %d, %d, %d", a, b, c)
	}
	if got := tax(september, v); got != was {
		t.Errorf("September now withholds %d", got)
	}
	// The returns take the classes from the payroll, and ask only of the one before.
	all, err := f.hrm.PITClasses(f.rep, f.c, 2026)
	f.check(err)
	for _, l := range all.Lines {
		if l.PayrollID == october {
			t.Errorf("asks of October: %+v", l)
		}
	}
}

// Paid in one month with a payroll the old rules closed, the next is worked out and not sent. The
// preview says so of the payroll before it.
func TestTaxClassesWithinAMonth(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2027-12-31")
	f.timesheet(f.a, "2026-08", map[int64][]string{f.emp: full("2026-08")})
	f.timesheet(f.a, "2026-09", map[int64][]string{f.emp: full("2026-09")})
	august := f.paidOn("2026-08", "2026-09-05")
	f.check(f.send(august))
	september := f.paidOn("2026-09", "2026-09-30")
	f.check(f.send(september))
	b, err := vn.Bundle()
	f.check(err)
	f.hrm.Ship(b)
	got, err := f.hrm.PolicyImpactPeople(f.pay, 0, f.c, "2026-09")
	f.check(err)
	if want := []string{f.payrollDoc(august).Number}; len(got.People) != 1 || !got.People[0].Open || !slices.Equal(got.People[0].Unadded, want) {
		t.Errorf("previews %+v, want %v", got.People, want)
	}
	f.check(f.cancelPayroll(september))
	f.shipTaxClasses()
	wantErr(t, f.send(f.paidOn("2026-09", "2026-09-30")), "accumulation_incomplete")
}

// Leave the company gave on top of the law's is taxed meanwhile, and nobody is paid on it until it is
// known whether it is; what was taken in the year comes off the law's days first.
func TestLeaveBeyondTheLaw(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, given string
		taken       bool
		open        string
		beyond      int64 // days' pay taxed
	}{
		// Left on 10 July after six whole months: six days are the law's.
		{"the law's days", "6", false, "", 0},
		{"two more", "8", false, "vn.pit/progressive_leave E", 2},
		{"the law's, some taken", "8", true, "vn.pit/progressive_leave E", 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newPayrollFixture(t)
			f.exec(`UPDATE hrm.employees SET hire_date = '2026-01-01' WHERE id = $1`, f.emp)
			f.contract(f.emp, sample{salary: 60_000_000}, "2026-01-01", "2027-12-31")
			f.check(f.hrm.AdjustLeaveBalance(f.pay, f.emp, 2026, hrm.BalanceAdjustment{Delta: c.given, Reason: "đầu năm"}))
			if c.taken {
				kind := must(t)(f.hrm.SaveLeaveType(f.hr, 0, hrm.LeaveTypeInput{Name: "Nghỉ trừ phép", DeductsBalance: true, Paid: true, Active: true}))
				f.leaveTaken(kind, "2026-06-02", "2026-06-03", "2")
			}
			// Paid before the last day, by the schedule whatever they are after it.
			f.terminate(f.emp, "2026-07-10", "mutual_agreement", 0)
			f.timesheet(f.a, "2026-07", map[int64][]string{f.emp: workdays("2026-07-01", "2026-07-10")})
			id := f.paidOn("2026-07", "2026-07-09")
			if got := f.opened(id); got != c.open {
				t.Errorf("open %q, want %q", got, c.open)
			}
			l := f.line(id, f.emp)
			days := int64(6)
			if c.beyond > 0 || c.given != "6" {
				days = map[bool]int64{true: 6, false: 8}[c.taken]
			}
			if want := l.UnusedLeave * c.beyond / days; l.UnusedLeave-l.Exempt < want-1 || l.UnusedLeave-l.Exempt > want+1 || l.UnusedLeave == 0 {
				t.Errorf("leave %d, exempt %d, want %d taxed", l.UnusedLeave, l.Exempt, want)
			}
		})
	}
}

func (f *payrollFixture) leaveTaken(kind int64, start, end, days string) {
	f.t.Helper()
	id := must(f.t)(f.hrm.CreateLeave(f.hr, hrm.NewLeave{EmployeeID: &f.emp, LeaveFields: hrm.LeaveFields{LeaveTypeID: kind, StartDate: start, EndDate: end, Days: days}}))
	f.post(record.Ref{Type: "hrm.leave_request", ID: id}, 1)
}

// A contract type nobody said the nature of holds the payroll up and does not keep it from being
// computed: neither its kind nor whether another kind was worked under is known.
func TestTaxClassOfUndeclaredContract(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2027-12-31")
	f.exec(`UPDATE hrm.contract_types SET category = NULL WHERE id = $1`, f.fixed)
	f.timesheet(f.a, "2026-10", map[int64][]string{f.emp: full("2026-10")})
	id := f.paidOn("2026-10", "2026-11-05")
	if got := f.opens(id); got != "fact mixed_relationships 1, fact relationship 1" {
		t.Errorf("waits for %q", got)
	}
	if got := f.line(id, f.emp).IncomeTax; got != 635_000 {
		t.Errorf("withholds %d", got)
	}
	wantErr(t, f.send(id), "assumptions_unconfirmed")
}

// Pay for work under a contract of a year and one of two months is open, whichever is in force when
// it is paid.
func TestTaxClassOfTwoContracts(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ firstEnd, secondEnd, want string }{
		"the short one last": {"2026-10-15", "2026-12-15", "vn.pit/flat_insured E, vn.tax_class/short_mixed E"},
		"the long one last":  {"", "2027-10-15", "vn.tax_class/mixed_short E"},
		"both long":          {"2026-10-15", "2027-10-15", ""},
	} {
		t.Run(name, func(t *testing.T) {
			f := newPayrollFixture(t)
			if c.firstEnd == "" {
				f.under(f.emp, f.fixed, "2026-08-16", "2026-10-15")
			} else {
				f.under(f.emp, f.fixed, "2026-01-01", c.firstEnd)
			}
			f.under(f.emp, f.fixed, "2026-10-16", c.secondEnd)
			f.timesheet(f.a, "2026-10", map[int64][]string{f.emp: full("2026-10")})
			if got := f.opened(f.paidOn("2026-10", "2026-11-05")); got != c.want {
				t.Errorf("open %q, want %q", got, c.want)
			}
		})
	}
}

// What the law leaves open of a non-resident tells that they are one: who may not read statements
// learns neither who nor why.
func TestNonResidentStaysUntold(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.exec(`UPDATE hrm.employees SET hire_date = '2026-01-01' WHERE id = $1`, f.emp)
	f.contract(f.emp, sample{salary: 60_000_000}, "2026-01-01", "2027-12-31")
	f.check(f.state(f.emp, "vn.tax_residence", "non_resident", "2026-07"))
	f.check(f.hrm.AdjustLeaveBalance(f.pay, f.emp, 2026, hrm.BalanceAdjustment{Delta: "8", Reason: "đầu năm"}))
	f.terminate(f.emp, "2026-07-10", "mutual_agreement", 0)
	f.timesheet(f.a, "2026-07", map[int64][]string{f.emp: workdays("2026-07-01", "2026-07-10")})
	id := f.paidOn("2026-07", "2026-07-09")
	if got := f.opened(id); got != "vn.pit/non_resident_leave E" {
		t.Errorf("open %q", got)
	}
	p, err := f.hrm.Payroll(f.ctxFor("plain", "payroll@*"), id)
	f.check(err)
	raw, err := json.Marshal(p)
	f.check(err)
	for _, told := range []string{"non_resident", "Không cư trú", "Non-resident"} {
		if strings.Contains(string(raw), told) {
			t.Errorf("tells %q", told)
		}
	}
	if len(p.OpenItems) != 1 || p.OpenItems[0].People != nil || p.OpenItems[0].Employees != nil {
		t.Errorf("open %+v", p.OpenItems)
	}
}

// The preview of new rules tells no last day still to come, and leaves a trace of the other payrolls
// it read.
func TestPreviewKeepsToItself(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", f.day(400))
	f.timesheet(f.a, "2026-08", map[int64][]string{f.emp: full("2026-08")})
	f.timesheet(f.a, "2026-09", map[int64][]string{f.emp: full("2026-09")})
	f.check(f.send(f.paidOn("2026-08", "2026-09-05")))
	september := f.paidOn("2026-09", "2026-09-30")
	f.check(f.send(september))
	b, err := vn.Bundle()
	f.check(err)
	f.hrm.Ship(b)
	class := func() string {
		got, err := f.hrm.PolicyImpactPeople(f.rep, 0, f.c, "2026-09")
		f.check(err)
		if len(got.People) != 1 {
			return fmt.Sprintf("%d people", len(got.People))
		}
		return deref(got.People[0].TaxClass)
	}
	before := f.auditCount("hrm.payroll_lines_viewed")
	if got := class(); got != "" {
		t.Errorf("newly taxed as %q", got)
	}
	// Those of September itself, and of August, which it is added up on.
	if n := f.auditCount("hrm.payroll_lines_viewed") - before; n != 2 {
		t.Errorf("%d payrolls audited", n)
	}
	f.paidIn(september, 5)
	f.check(f.move(f.leaving(f.day(2)), record.Posted))
	if got := class(); got != "" && got != "0 people" {
		t.Errorf("tells a last day still to come: %q", got)
	}
}

// A payroll closed by older rules did not set apart the leave beyond the law's: the preview of new
// ones works it out, and says that such a payroll could not be sent.
func TestPreviewOfLeaveBeyond(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))
	f.exec(`UPDATE hrm.employees SET hire_date = '2026-01-01' WHERE id = $1`, f.emp)
	f.contract(f.emp, sample{salary: 60_000_000}, "2026-01-01", "2027-12-31")
	f.check(f.hrm.AdjustLeaveBalance(f.pay, f.emp, 2026, hrm.BalanceAdjustment{Delta: "8", Reason: "đầu năm"}))
	f.terminate(f.emp, "2026-07-10", "mutual_agreement", 0)
	f.timesheet(f.a, "2026-07", map[int64][]string{f.emp: workdays("2026-07-01", "2026-07-10")})
	id := f.paidOn("2026-07", "2026-07-09")
	f.check(f.send(id))
	b, err := vn.Bundle()
	f.check(err)
	f.hrm.Ship(b)
	got, err := f.hrm.PolicyImpactPeople(f.rep, 0, f.c, "2026-07")
	f.check(err)
	if len(got.People) != 1 || !got.People[0].Open {
		t.Fatalf("previews %+v", got.People)
	}
	// Two of the eight days.
	leave := f.line(id, f.emp).UnusedLeave
	i := slices.IndexFunc(got.People[0].Items, func(i hrm.ItemChange) bool { return i.Code == vn.Exempt })
	if i < 0 || leave == 0 {
		t.Fatalf("leave %d, items %+v", leave, got.People[0].Items)
	}
	if taxed := got.People[0].Items[i].Old - got.People[0].Items[i].New; taxed < leave/4-1 || taxed > leave/4+1 {
		t.Errorf("%d of %d newly taxed", taxed, leave)
	}
}
