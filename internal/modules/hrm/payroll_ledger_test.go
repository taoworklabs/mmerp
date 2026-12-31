package hrm_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// addingUp is the bundle with an income tax that adds up what is paid in a month, but for pay under
// a contract for services: a tenth of that, each time.
func addingUp(t *testing.T, change ...func(tax *pay.Element, b *pay.Bundle)) pay.Bundle {
	return before(t, func(b *pay.Bundle) {
		b.Facts = slices.Clone(b.Facts)
		tax := &b.Elements[slices.IndexFunc(b.Elements, func(e pay.Element) bool { return e.ID == "vn.pit" })]
		progressive := tax.Who[len(tax.Who)-1]
		progressive.Accumulate = &pay.Accumulation{Pool: "progressive", Window: pay.Window{Every: pay.EveryMonth}, OverWithheld: pay.ManualReview, PolicyChange: pay.Refuse}
		tax.Who = []pay.Rule{{ID: "service", When: []pay.Condition{{Fact: "relationship", In: []string{"service"}}}, Coverage: pay.Covered, Method: "rate",
			Args: json.RawMessage(`{"rate": "0.1"}`), Base: &pay.Base{Include: []string{"vn.taxable"}}}, progressive}
		for _, c := range change {
			c(tax, b)
		}
	})
}

// adding is E on 30,000,000 a month from January, under rules that add payments up, with the
// timesheets of April and May.
func adding(t *testing.T, change ...func(tax *pay.Element, b *pay.Bundle)) *payrollFixture {
	f := newPayrollFixture(t)
	f.hrm.Ship(addingUp(t, change...))
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-12-31")
	for _, m := range []string{"2026-04", "2026-05"} {
		f.timesheet(f.a, m, map[int64][]string{f.emp: full(m)})
	}
	return f
}

// paidBy creates a payroll of a legal entity and works its job to an end.
func (f *payrollFixture) paidBy(entity int64, month, date, want string) int64 {
	f.t.Helper()
	p, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{LegalEntityID: entity, Month: month, PayDate: date})
	f.check(err)
	f.wantJob(p.JobID, want)
	return p.ID
}

func (f *payrollFixture) recompute(id int64, want string) {
	f.t.Helper()
	f.wantJob(must(f.t)(f.hrm.RecomputePayroll(f.pay, id, f.payrollDoc(id).Version)), want)
}

func (f *payrollFixture) cancelPayroll(id int64) error {
	f.t.Helper()
	return errOf(f.rec.Transition(f.pay, payrollRef(id), f.payrollDoc(id).Version, record.Cancelled))
}

// second is another legal entity with one department.
func (f *payrollFixture) second() (entity, unit int64) {
	f.t.Helper()
	entity = must(f.t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{Kind: "company", Name: "C2"}))
	return entity, must(f.t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{ParentID: &entity, Kind: "department", Name: "D2"}))
}

// taxed is what a line says of the tax: the deductions, what is taxed and the tax.
func (f *payrollFixture) taxed(payroll, emp int64) string {
	f.t.Helper()
	l := f.line(payroll, emp)
	return fmt.Sprintf("%d %d %d %d", l.PersonalDeduction, l.DependentDeduction, l.Taxable, l.IncomeTax)
}

func wantTaxed(t *testing.T, name, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %s, want %s", name, got, want)
	}
}

// April and May both paid in May owe the tax of 60,000,000, 4,140,000, not twice that of 30,000,000.
func TestPaymentsOfAMonthAddUp(t *testing.T) {
	t.Parallel()
	f := adding(t)
	april := f.paidBy(f.c, "2026-04", "2026-05-05", "completed")
	may := f.paidBy(f.c, "2026-05", "2026-05-29", "completed")
	alone := "15500000 0 11350000 635000"
	wantTaxed(t, "April", f.taxed(april, f.emp), alone)
	// April is a draft, which may never be paid.
	wantTaxed(t, "May before April closed", f.taxed(may, f.emp), alone)
	if d := f.payrollDoc(may); len(d.PaidSameMonth) != 0 {
		t.Errorf("warns of %+v though it adds up", d.PaidSameMonth)
	}
	f.check(f.send(april))
	if !f.payrollDoc(may).SourcesChanged {
		t.Error("April closed, and May is still up to date")
	}
	wantErr(t, f.send(may), "payroll_sources_changed")
	f.recompute(may, "completed")
	wantTaxed(t, "May", f.taxed(may, f.emp), "0 0 26850000 3505000")
	f.check(f.send(may))

	err := f.cancelPayroll(april)
	wantErr(t, err, "payroll_added_up")
	if got := errParams(err)["payrolls"]; got != f.payrollDoc(may).Number {
		t.Errorf("held by %v", got)
	}
	f.check(f.cancelPayroll(may))
	f.check(f.cancelPayroll(april))

	// Paid in June, May stands alone.
	may = f.paidBy(f.c, "2026-05", "2026-06-05", "completed")
	wantTaxed(t, "May paid in June", f.taxed(may, f.emp), alone)
}

// May, paid later, closed without April: April cannot come in under it.
func TestPaidLaterClosedFirst(t *testing.T) {
	t.Parallel()
	f := adding(t)
	may := f.paidBy(f.c, "2026-05", "2026-05-29", "completed")
	f.check(f.send(may))
	april := f.paidBy(f.c, "2026-04", "2026-05-05", "payroll_paid_later")
	if d := f.payrollDoc(april); d.ComputedAt != nil {
		t.Error("April was computed")
	}
	// On the same day it is the second, whatever month it is of.
	f.wantJob(must(t)(f.hrm.SetPayDate(f.pay, april, hrm.PayDateUpdate{Version: f.payrollDoc(april).Version, PayDate: "2026-05-29"})), "completed")
	wantTaxed(t, "April on the same day", f.taxed(april, f.emp), "0 0 26850000 3505000")
	f.check(f.send(april))
	f.check(f.cancelPayroll(april))
	f.setPayDate(f.paidBy(f.c, "2026-04", "2026-04-29", "completed"), "2026-04-30")
}

// The second of two closed at once is refused only when the first moved what it was computed on.
func TestPayrollsOfAMonthClosedAtOnce(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, paid, want string }{
		{"in one window", "2026-05-29", "payroll_sources_changed"},
		{"in two windows", "2026-06-05", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := adding(t)
			april, may := f.paidBy(f.c, "2026-04", "2026-05-05", "completed"), f.paidBy(f.c, "2026-05", c.paid, "completed")
			v := f.payrollDoc(may).Version
			err := f.closing(april, func() error { return errOf(f.rec.Transition(f.pay, payrollRef(may), v, record.Posted)) })
			if c.want == "" {
				f.check(err)
			} else {
				wantErr(t, err, c.want)
			}
		})
	}
}

// A tenth of each payment is owed whatever else is paid in the month, so nothing of April moves May.
func TestPayThatDoesNotAddUp(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.hrm.Ship(addingUp(t))
	f.under(f.emp, f.kind("Dịch vụ", "service", true), "2026-01-05", "2026-12-31")
	for _, m := range []string{"2026-04", "2026-05"} {
		f.timesheet(f.a, m, map[int64][]string{f.emp: full(m)})
	}
	april, may := f.paidBy(f.c, "2026-04", "2026-05-05", "completed"), f.paidBy(f.c, "2026-05", "2026-05-29", "completed")
	wantTaxed(t, "a tenth", f.taxed(may, f.emp), "0 0 22000000 2200000")
	f.check(f.send(april))
	if f.payrollDoc(may).SourcesChanged {
		t.Error("April moved May")
	}
	f.check(f.send(may))
	f.check(f.cancelPayroll(april))
}

// The same person, first under a labour contract: April adds up with nothing of May, and is no
// reason to compute it again.
func TestPayOfAnotherKindAddsNothing(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.hrm.Ship(addingUp(t))
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-05-15")
	f.under(f.emp, f.kind("Dịch vụ", "service", true), "2026-05-16", "2026-12-31")
	for _, m := range []string{"2026-04", "2026-05"} {
		f.timesheet(f.a, m, map[int64][]string{f.emp: full(m)})
	}
	april := f.paidBy(f.c, "2026-04", "2026-05-05", "completed")
	if l := f.line(april, f.emp); l.PersonalDeduction != 15_500_000 {
		t.Fatalf("April is not of the other kind: %+v", l)
	}
	f.check(f.send(april))
	may := f.paidBy(f.c, "2026-05", "2026-05-29", "completed")
	if l := f.line(may, f.emp); l.PersonalDeduction != 0 || l.IncomeTax == 0 || l.IncomeTax != (l.Taxable+5)/10 {
		t.Errorf("not a tenth: deducted %d, tax %d on %d", l.PersonalDeduction, l.IncomeTax, l.Taxable)
	}
	if f.payrollDoc(may).SourcesChanged {
		t.Error("April moved May")
	}
	f.check(f.send(may))
}

// Someone who left and came back within the month is paid on two profiles, and owes the tax of one.
func TestTwoProfilesInOnePayroll(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.hrm.Ship(addingUp(t))
	f.contract(f.emp, sample{salary: 60_000_000}, "2026-01-01", "2026-12-31")
	f.terminate(f.emp, "2026-04-15", "mutual_agreement", 0)
	again := f.hired("E2", "2026-04-16", f.a, &f.emp)
	f.contract(again, sample{salary: 60_000_000}, "2026-04-16", "2026-12-31")
	f.timesheet(f.a, "2026-04", map[int64][]string{f.emp: workdays("2026-04-01", "2026-04-15"), again: workdays("2026-04-16", "2026-04-30", "2026-04-27", "2026-04-30")})
	id := f.paidBy(f.c, "2026-04", "2026-05-05", "completed")
	a, b := f.line(id, f.emp), f.line(id, again)
	taxable := a.Gross + b.Gross - a.Exempt - b.Exempt - a.SocialInsurance - a.HealthInsurance - a.UnemploymentIns - b.SocialInsurance - b.HealthInsurance - b.UnemploymentIns - 15_500_000
	if a.PersonalDeduction != 15_500_000 || b.PersonalDeduction != 0 || a.Taxable+b.Taxable != taxable {
		t.Errorf("deducted %d and %d, taxed on %d and %d of %d", a.PersonalDeduction, b.PersonalDeduction, a.Taxable, b.Taxable, taxable)
	}
	if owed := 500_000 + 2_000_000 + (taxable-30_000_000)/5; taxable < 30_000_000 || taxable > 60_000_000 || a.IncomeTax+b.IncomeTax != owed {
		t.Errorf("tax %d and %d, want %d on %d", a.IncomeTax, b.IncomeTax, owed, taxable)
	}
	if len(b.Warnings) != 0 {
		t.Errorf("warned of %v", b.Warnings)
	}
	f.check(f.send(id))
}

// What is chosen by the policy itself is nobody's to choose, and no news.
func TestOverWithheldByThePolicy(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.hrm.Ship(addingUp(t, func(tax *pay.Element, _ *pay.Bundle) {
		tax.Who[len(tax.Who)-1].Accumulate.OverWithheld = pay.CarryForward
	}))
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-12-31")
	f.timesheet(f.a, "2026-04", map[int64][]string{f.emp: full("2026-04")})
	f.timesheet(f.a, "2026-05", map[int64][]string{f.emp: {"2026-05-04"}})
	f.check(f.send(f.paidBy(f.c, "2026-04", "2026-05-05", "completed")))
	must(t)(f.hrm.SaveDependent(f.pay, f.emp, 0, hrm.DependentInput{FullName: "Con 1", Relationship: "child", DeductionFrom: str("2026-05")}))
	may := f.paidBy(f.c, "2026-05", "2026-05-29", "completed")
	if d := f.payrollDoc(may); len(d.OverWithheld) != 0 || f.line(may, f.emp).IncomeTax != 0 {
		t.Errorf("asks of %+v, tax %d", d.OverWithheld, f.line(may, f.emp).IncomeTax)
	}
	f.check(f.send(may))
}

// A preview stands where the payroll did: on what was paid before it, not on what was paid since.
func TestPreviewLeavesOutLaterPayments(t *testing.T) {
	t.Parallel()
	f := adding(t)
	f.check(f.send(f.paidBy(f.c, "2026-05", "2026-05-28", "completed")))
	f.check(f.send(f.paidBy(f.c, "2026-04", "2026-05-29", "completed")))
	f.hrm.Ship(addingUp(t, func(_ *pay.Element, b *pay.Bundle) {
		b.Revision = "2027-02"
		set(b, "vn.hi_employer", "0.04")
	}))
	if got := f.impact(f.pay, 0, f.c); !strings.HasPrefix(got, "2026-05 from 2026-01-01 1/1 net 0 cost 300000") {
		t.Errorf("preview %s", got)
	}
}

// The preview of rules that add up says of two profiles what computing under them then gives, though
// the older rules gave the later profile no dependents.
func TestPreviewOfTwoProfiles(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.contract(f.emp, sample{salary: 60_000_000}, "2026-01-01", "2026-12-31")
	must(t)(f.hrm.SaveDependent(f.pay, f.emp, 0, hrm.DependentInput{FullName: "Con E", Relationship: "child", DeductionFrom: str("2026-01")}))
	f.terminate(f.emp, "2026-04-15", "mutual_agreement", 0)
	again := f.hired("E2", "2026-04-16", f.a, &f.emp)
	f.contract(again, sample{salary: 60_000_000}, "2026-04-16", "2026-12-31")
	f.timesheet(f.a, "2026-04", map[int64][]string{f.emp: workdays("2026-04-01", "2026-04-15"), again: workdays("2026-04-16", "2026-04-30", "2026-04-27", "2026-04-30")})
	old := f.paidBy(f.c, "2026-04", "2026-05-05", "completed")
	f.check(f.send(old))
	f.hrm.Ship(addingUp(t))
	preview, audited := f.impact(f.pay, 0, f.c), f.auditCount("hrm.dependents_viewed")
	_, err := f.hrm.PolicyImpactPeople(f.pay, 0, f.c, "2026-04")
	f.check(err)
	if n := f.auditCount("hrm.dependents_viewed") - audited; n != 1 {
		t.Errorf("audited %d reads of dependents", n)
	}
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: f.policy(f.pay).Update.Digest, Decision: "approve"}))
	f.check(f.cancelPayroll(old))
	now := f.paidBy(f.c, "2026-04", "2026-05-05", "completed")
	a, b := f.line(now, f.emp), f.line(now, again)
	change := a.Net + b.Net - f.line(old, f.emp).Net - f.line(old, again).Net
	if a.DependentDeduction+b.DependentDeduction != 6_200_000 || change == 0 || !strings.Contains(preview, fmt.Sprintf(" net %d ", change)) {
		t.Errorf("preview %s, then %d, deducting %d and %d", preview, change, a.DependentDeduction, b.DependentDeduction)
	}
}

type ledgerLine struct {
	Input struct {
		Registered *struct {
			Personal, Dependents struct {
				Here bool
				By   string
			}
		}
	}
}

// placed is where a line takes the personal and the dependent deductions, and how that is known.
func (f *payrollFixture) placed(payroll, emp int64) string {
	f.t.Helper()
	var data []byte
	f.check(f.system.QueryRow(f.admin, `SELECT data FROM hrm.payroll_lines WHERE payroll_id = $1 AND employee_id = $2`, payroll, emp).Scan(&data))
	raw, err := platform.Decrypt(f.admin, "hrm.payroll_lines.data", data)
	f.check(err)
	var l ledgerLine
	f.check(json.Unmarshal(raw, &l))
	r := l.Input.Registered
	if r == nil {
		return "none"
	}
	at := map[bool]string{true: "here", false: "elsewhere"}
	return at[r.Personal.Here] + " " + r.Personal.By + ", " + at[r.Dependents.Here] + " " + r.Dependents.By
}

// moved is E, who left C on 15 April for C2, with a child on both profiles.
func moved(t *testing.T) (f *payrollFixture, c2, id int64) {
	f = newPayrollFixture(t)
	f.hrm.Ship(addingUp(t))
	c2, d2 := f.second()
	f.contract(f.emp, sample{salary: 60_000_000}, "2026-01-01", "2026-12-31")
	must(t)(f.hrm.SaveDependent(f.pay, f.emp, 0, hrm.DependentInput{FullName: "Con E", Relationship: "child", DeductionFrom: str("2026-01")}))
	f.terminate(f.emp, "2026-04-15", "mutual_agreement", 0)
	id = f.hired("E2", "2026-04-16", d2, &f.emp)
	f.contract(id, sample{salary: 60_000_000}, "2026-04-16", "2026-12-31")
	f.timesheet(f.a, "2026-04", map[int64][]string{f.emp: workdays("2026-04-01", "2026-04-15")})
	f.timesheet(d2, "2026-04", map[int64][]string{id: workdays("2026-04-16", "2026-04-30", "2026-04-27", "2026-04-30")})
	f.timesheet(d2, "2026-05", map[int64][]string{id: full("2026-05")})
	f.timesheet(d2, "2026-06", map[int64][]string{id: full("2026-06")})
	return f, c2, id
}

// Two legal entities pay E in May: nobody's deductions count twice, and neither is closed on a guess.
func TestDeductionsRegistered(t *testing.T) {
	t.Parallel()
	f, c2, id := moved(t)
	a := f.paidBy(f.c, "2026-04", "2026-05-05", "completed")
	wantTaxed(t, "the only payer", f.placed(a, f.emp), "here only, here only")
	b := f.paidBy(c2, "2026-04", "2026-05-05", "completed")
	wantTaxed(t, "the second", f.placed(b, id), "elsewhere suggested, elsewhere suggested")
	if l := f.line(b, id); l.PersonalDeduction+l.DependentDeduction != 0 || !slices.Contains(l.Warnings, "deducted_elsewhere") {
		t.Errorf("%+v", l)
	}
	// The other one's draft makes the first a guess too.
	wantErr(t, f.send(a), "payroll_sources_changed")
	f.recompute(a, "completed")
	wantTaxed(t, "the first again", f.placed(a, f.emp), "here suggested, here suggested")
	for _, p := range []int64{a, b} {
		wantErr(t, f.send(p), "assumptions_unconfirmed")
		var keys []string
		for _, o := range f.payrollDoc(p).OpenItems {
			keys = append(keys, o.Key)
		}
		if !slices.Equal(keys, []string{"dependent_deduction_place", "personal_deduction_place"}) {
			t.Errorf("asks %v", keys)
		}
	}

	// What tells of another payer is only for who may read statements.
	seen, err := f.hrm.Payroll(f.ctxFor("paymaster", "payroll@*"), b)
	f.check(err)
	for _, l := range seen.Lines {
		if slices.Contains(l.Warnings, "deducted_elsewhere") {
			t.Error("told to whoever sees pay")
		}
	}

	// Said on either profile, it is of the person.
	c, second := itoa(f.c), itoa(c2)
	personal := f.fact(id, "personal_deduction_place")
	var options []string
	for _, o := range personal.Options {
		options = append(options, o.ID+" "+o.Name)
	}
	if want := []string{c + " " + "C", second + " C2", "external "}; !slices.Equal(options, want) {
		t.Errorf("options %q, want %q", options, want)
	}
	f.check(f.state(id, "personal_deduction_place", second, "2026-05"))
	if s := said(f.fact(f.emp, "personal_deduction_place")); s != second+" 2026-05-01" {
		t.Errorf("on the other profile: %s", s)
	}
	wantErr(t, f.hrm.StateEmployeeFact(f.pay, f.emp, hrm.EmployeeFactInput{Key: "personal_deduction_place", Value: c, FromMonth: "2026-05"}), "employee_fact_changed")
	wantErr(t, f.hrm.StateEmployeeFact(f.pay, f.emp, hrm.EmployeeFactInput{Key: "dependent_deduction_place", Value: "7", FromMonth: "2026-05"}), "invalid_request")
	f.recompute(a, "completed")
	wantErr(t, f.send(a), "assumptions_unconfirmed") // the child is a choice of its own
	f.check(f.state(id, "dependent_deduction_place", c, "2026-05"))
	f.recompute(a, "completed")
	f.recompute(b, "completed")
	wantTaxed(t, "C", f.placed(a, f.emp), "elsewhere stated, here stated")
	wantTaxed(t, "C2", f.placed(b, id), "here stated, elsewhere stated")
	if x, y := f.line(a, f.emp), f.line(b, id); x.PersonalDeduction != 0 || x.DependentDeduction != 6_200_000 || y.PersonalDeduction != 15_500_000 || y.DependentDeduction != 0 {
		t.Errorf("C deducts %d and %d, C2 %d and %d", x.PersonalDeduction, x.DependentDeduction, y.PersonalDeduction, y.DependentDeduction)
	}

	// Closed at once, neither moves the other.
	v := f.payrollDoc(b).Version
	f.check(f.closing(a, func() error { return errOf(f.rec.Transition(f.pay, payrollRef(b), v, record.Posted)) }))

	// C took the child in May. In June it pays E no more, so what was said of it says nothing.
	may := f.paidBy(c2, "2026-05", "2026-05-29", "completed")
	wantTaxed(t, "May, paid in May", f.placed(may, id), "here used, elsewhere used")
	f.setPayDate(may, "2026-06-05")
	wantTaxed(t, "May, paid in June", f.placed(may, id), "here stated, here only")
	f.check(f.send(may))

	// A payer who is not here takes them from the next month on; June, already used, keeps them.
	f.check(f.state(id, "personal_deduction_place", "external", "2026-06"))
	june := f.paidBy(c2, "2026-06", "2026-06-30", "completed")
	wantTaxed(t, "June, paid in June", f.placed(june, id), "here used, here used")
	f.setPayDate(june, "2026-07-05")
	wantTaxed(t, "June, paid in July", f.placed(june, id), "elsewhere stated, here only")
	if l := f.line(june, id); l.PersonalDeduction != 0 || l.DependentDeduction != 6_200_000 {
		t.Errorf("deducted %d and %d", l.PersonalDeduction, l.DependentDeduction)
	}
	f.check(f.send(june))
}

// Said to be with C once C closed without them, the deductions stay with C2: nobody else is left to
// take them.
func TestDeductionsStatedTooLate(t *testing.T) {
	t.Parallel()
	f, c2, id := moved(t)
	a, b := f.paidBy(f.c, "2026-04", "2026-05-05", "completed"), f.paidBy(c2, "2026-04", "2026-05-06", "completed")
	for _, key := range []string{"personal_deduction_place", "dependent_deduction_place"} {
		f.check(f.state(id, key, itoa(c2), "2026-05"))
	}
	f.recompute(a, "completed")
	f.recompute(b, "completed")
	f.check(f.send(a))
	f.check(f.state(id, "personal_deduction_place", itoa(f.c), "2026-05"))
	f.recompute(b, "completed")
	wantTaxed(t, "C2", f.placed(b, id), "here only, here stated")
	f.check(f.send(b))
}

// Who only works for C learns neither where else the person is employed nor what was said there.
func TestDeductionPlacesOfAnotherEntity(t *testing.T) {
	t.Parallel()
	f, c2, id := moved(t)
	f.check(f.state(id, "personal_deduction_place", itoa(c2), "2026-05"))
	narrow := f.ctxFor("narrow", "hr@C", "sensitive_viewer@C")
	all := f.facts(narrow, f.emp).Facts
	i := slices.IndexFunc(all, func(x hrm.EmployeeFact) bool { return x.Key == "personal_deduction_place" })
	if i < 0 {
		t.Fatalf("not asked: %+v", all)
	}
	x := all[i]
	if len(x.Options) != 2 || x.Options[0].Name != "C" || x.Options[1].ID != "external" {
		t.Errorf("options %+v", x.Options)
	}
	if said(x) != "another 2026-05-01" || x.Statements[0].CreatedBy != "" {
		t.Errorf("statements %+v", x.Statements)
	}
	state := func(value string) error {
		return f.hrm.StateEmployeeFact(narrow, f.emp, hrm.EmployeeFactInput{Key: x.Key, Value: value, FromMonth: "2026-05", Replaces: x.Last})
	}
	wantErr(t, state(itoa(c2)), "invalid_request")
	f.check(state(itoa(f.c)))
}

// The first closed while nobody else paid took the deductions of the month: the second has nothing
// left to ask.
func TestDeductionsAlreadyTaken(t *testing.T) {
	t.Parallel()
	f, c2, id := moved(t)
	f.check(f.send(f.paidBy(f.c, "2026-04", "2026-05-05", "completed")))
	f.check(f.state(id, "personal_deduction_place", itoa(c2), "2026-05"))
	b := f.paidBy(c2, "2026-04", "2026-05-05", "completed")
	wantTaxed(t, "the second", f.placed(b, id), "elsewhere used, elsewhere used")
	f.check(f.send(b))
	// Paid in another month, each has a month's deductions of its own.
	may := f.paidBy(c2, "2026-05", "2026-06-05", "completed")
	wantTaxed(t, "the next month", f.placed(may, id), "here stated, here only")
}

// Rules that go payment by payment ask nothing of it.
func TestDeductionsNotRegisteredYet(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))
	for _, x := range f.facts(f.pay, f.emp).Facts {
		if strings.HasSuffix(x.Key, "_deduction_place") {
			t.Errorf("asks %s", x.Key)
		}
	}
	id := f.payroll("2026-04")
	wantTaxed(t, "the line", f.placed(id, f.emp), "none")
	var none bool
	f.check(f.system.QueryRow(f.admin, `SELECT adds_up_to IS NULL FROM hrm.payrolls WHERE id = $1`, id).Scan(&none))
	if !none {
		t.Error("adds up")
	}
}

// Two children from May on, told after April's tax was withheld: May owes less than it holds.
func TestOverWithheld(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.hrm.Ship(addingUp(t))
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-12-31")
	f.timesheet(f.a, "2026-04", map[int64][]string{f.emp: full("2026-04")})
	f.timesheet(f.a, "2026-05", map[int64][]string{f.emp: {"2026-05-04"}})
	f.check(f.send(f.paidBy(f.c, "2026-04", "2026-05-05", "completed")))
	for _, name := range []string{"Con 1", "Con 2"} {
		must(t)(f.hrm.SaveDependent(f.pay, f.emp, 0, hrm.DependentInput{FullName: name, Relationship: "child", DeductionFrom: str("2026-05")}))
	}
	may := f.paidBy(f.c, "2026-05", "2026-05-29", "completed")
	l := f.line(may, f.emp)
	over := f.payrollDoc(may).OverWithheld
	if l.IncomeTax != 0 || l.DependentDeduction != 12_400_000 || len(over) != 1 || over[0].Way != nil || over[0].Element != "vn.pit" || over[0].EmployeeID != f.emp || over[0].Amount <= 0 {
		t.Fatalf("%+v, over %+v", l, over)
	}
	amount := over[0].Amount
	wantErr(t, f.send(may), "over_withheld_open")
	settle := func(emp int64, way, note string) (int64, error) {
		return f.hrm.SettleOverWithheld(f.pay, may, hrm.OverWithheldChoice{Version: f.payrollDoc(may).Version, EmployeeID: emp, Element: "vn.pit", Way: way, Note: note})
	}
	wantErr(t, failed(settle(f.emp, "refund", "  ")), "invalid_request")
	wantErr(t, failed(settle(f.emp+1000, "refund", "Hỏi kế toán")), "invalid_request")
	viewer := f.ctxFor("over", "payroll_viewer@*")
	wantErr(t, failed(f.hrm.SettleOverWithheld(viewer, may, hrm.OverWithheldChoice{Version: f.payrollDoc(may).Version, EmployeeID: f.emp, Element: "vn.pit", Way: "refund", Note: "x"})), "forbidden")
	if p, err := f.hrm.Payroll(viewer, may); err != nil || p.OverWithheld != nil || p.Unadded != nil {
		t.Errorf("without the right to see pay: %+v %+v (%v)", p.OverWithheld, p.Unadded, err)
	}
	for _, c := range []struct {
		way string
		tax int64
	}{{"annual_reconciliation", 0}, {"carry_forward", 0}, {"refund", -amount}} {
		f.wantJob(must(t)(settle(f.emp, c.way, "Theo kế toán")), "completed")
		d := f.payrollDoc(may)
		if len(d.OverWithheld) != 1 || deref(d.OverWithheld[0].Way) != c.way || deref(d.OverWithheld[0].Note) != "Theo kế toán" || d.OverWithheld[0].Amount != amount {
			t.Errorf("%s: %+v", c.way, d.OverWithheld)
		}
		if got := f.line(may, f.emp); got.IncomeTax != c.tax || got.Net != l.Net-c.tax {
			t.Errorf("%s: tax %d, net %d after %d", c.way, got.IncomeTax, got.Net, l.Net)
		}
		// What April withheld is April's, whatever becomes of the excess.
		x := f.steps(f.pay, may, f.emp).Tax
		kept := map[string]int64{"annual_reconciliation": x.SetAside, "carry_forward": x.Carried}
		if x.Earlier == nil || x.Earlier.Withheld != 635_000 || x.Due != 635_000-amount || x.SetAside+x.Carried != kept[c.way] || c.way != "refund" && kept[c.way] != amount {
			t.Errorf("%s explained: %+v, earlier %+v", c.way, x, x.Earlier)
		}
		// Only what is kept for the settlement of the year is on the payslip as such.
		slips, err := f.hrm.Payslips(f.pay, may)
		f.check(err)
		if got := strings.Contains(string(slips[0].Data), fmt.Sprintf(`"set_aside":{"vn.pit":%d}`, amount)); got != (c.way == "annual_reconciliation") {
			t.Errorf("%s: set aside on the payslip: %v", c.way, got)
		}
	}
	if n := f.auditCount("hrm.payroll_over_withheld_settled"); n != 3 {
		t.Errorf("audited %d choices", n)
	}
	// The refund was chosen for that amount, not for whatever it grows to.
	must(t)(f.hrm.SaveDependent(f.pay, f.emp, 0, hrm.DependentInput{FullName: "Con 3", Relationship: "child", DeductionFrom: str("2026-05")}))
	f.recompute(may, "completed")
	if d := f.payrollDoc(may); len(d.OverWithheld) != 1 || d.OverWithheld[0].Way != nil || d.OverWithheld[0].Amount <= amount || f.line(may, f.emp).IncomeTax != 0 {
		t.Errorf("another amount: %+v, tax %d", d.OverWithheld, f.line(may, f.emp).IncomeTax)
	}
	wantErr(t, f.send(may), "over_withheld_open")
	f.wantJob(must(t)(settle(f.emp, "refund", "Theo kế toán")), "completed")
	f.check(f.send(may))
}

// A payroll closed under rules that added nothing up leaves its month without a sum.
func TestPaymentOfOlderRules(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-12-31")
	for _, m := range []string{"2026-04", "2026-05"} {
		f.timesheet(f.a, m, map[int64][]string{f.emp: full(m)})
	}
	april := f.paidBy(f.c, "2026-04", "2026-05-05", "completed")
	f.check(f.send(april))
	f.hrm.Ship(addingUp(t))
	// The preview adds up nothing it was not told of, and changes nobody in April's own month.
	if got := f.impact(f.pay, 0, f.c); strings.Contains(got, "accumulation") || !strings.Contains(got, "0/1") {
		t.Errorf("preview: %s", got)
	}
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: f.policy(f.pay).Update.Digest, Decision: "approve"}))
	may := f.paidBy(f.c, "2026-05", "2026-05-29", "completed")
	number := f.payrollDoc(april).Number
	if u := f.payrollDoc(may).Unadded; len(u) != 1 || u[0].EmployeeID != f.emp || !slices.Equal(u[0].Payrolls, []string{number}) {
		t.Errorf("not added: %+v", u)
	}
	err := f.send(may)
	wantErr(t, err, "accumulation_incomplete")
	if got := errParams(err)["payrolls"]; got != number {
		t.Errorf("names %v", got)
	}
	f.setPayDate(may, "2026-06-05")
	f.check(f.send(may))
	if got := f.impact(f.pay, 0, f.c); got == "" {
		t.Error("no preview")
	}
}

// Pay for services is free of tax until the person had income of the other kind in the year, from
// whichever legal entity; a payroll of older rules proves neither.
func TestIncomeEarlierInTheYear(t *testing.T) {
	t.Parallel()
	free := func(tax *pay.Element, b *pay.Bundle) {
		b.Facts = append(b.Facts, pay.Fact{ID: "vn.progressive_paid", Names: map[string]string{"vi": "Đã có thu nhập lũy tiến", "en": "Had progressive income"}, Kind: pay.NumberFact, Owner: pay.OfPerson,
			Trial: "0", Earlier: &pay.Earlier{Element: "vn.pit", Pool: "progressive", Window: pay.Window{Every: pay.EveryYear}}})
		none := tax.Who[0]
		none.ID, none.Args = "free", json.RawMessage(`{"rate": "0"}`)
		none.When = append(slices.Clone(none.When), pay.Condition{Fact: "vn.progressive_paid", Op: "=", Value: "0"})
		tax.Who = append([]pay.Rule{none}, tax.Who...)
	}
	f := newPayrollFixture(t)
	f.hrm.Ship(addingUp(t, free))
	c2, d2 := f.second()
	service := f.kind("Dịch vụ", "service", true)
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-12-31")
	f.terminate(f.emp, "2026-04-30", "mutual_agreement", 0)
	again, only := f.hired("E2", "2026-05-04", d2, &f.emp), f.hired("ONLY", "2026-05-04", d2, nil)
	f.under(again, service, "2026-05-04", "2026-12-31")
	f.under(only, service, "2026-05-04", "2026-12-31")
	f.timesheet(f.a, "2026-04", map[int64][]string{f.emp: full("2026-04")})
	worked := workdays("2026-05-04", "2026-05-31")
	f.timesheet(d2, "2026-05", map[int64][]string{again: worked, only: worked})

	may := f.paidBy(c2, "2026-05", "2026-05-29", "completed")
	rule := func(emp int64) string { return f.statedLine(may, emp).taxRule() }
	if a, b := rule(again), rule(only); a != "free" || b != "free" {
		t.Errorf("before April closed: %s and %s", a, b)
	}
	april := f.paidBy(f.c, "2026-04", "2026-05-05", "completed")
	// Closed at once by two legal entities, which no payroll lock keeps apart: the second still sees it.
	v := f.payrollDoc(may).Version
	wantErr(t, f.closing(april, func() error { return errOf(f.rec.Transition(f.pay, payrollRef(may), v, record.Posted)) }), "payroll_sources_changed")
	f.recompute(may, "completed")
	if a, b := rule(again), rule(only); a != "service" || b != "free" {
		t.Errorf("after: %s and %s", a, b)
	}
	// Said to have none, they had some all the same; said to have some elsewhere, there is no proof
	// here against it.
	f.check(f.state(again, "vn.progressive_paid", "0", "2026-05"))
	f.check(f.state(only, "vn.progressive_paid", "1", "2026-05"))
	f.recompute(may, "completed")
	if a, b := rule(again), rule(only); a != "service" || b != "service" {
		t.Errorf("stated: %s and %s", a, b)
	}
	f.check(f.send(may))
}

// Under the older rules April proves nothing of the year: the answer is a person's to give.
func TestIncomeOfOlderRules(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.under(f.emp, f.kind("Dịch vụ", "service", true), "2026-01-05", "2026-12-31")
	for _, m := range []string{"2026-04", "2026-05"} {
		f.timesheet(f.a, m, map[int64][]string{f.emp: full(m)})
	}
	f.check(f.send(f.paidBy(f.c, "2026-04", "2026-05-05", "completed")))
	f.hrm.Ship(addingUp(t, func(tax *pay.Element, b *pay.Bundle) {
		b.Facts = append(b.Facts, pay.Fact{ID: "vn.progressive_paid", Names: map[string]string{"vi": "Đã có thu nhập lũy tiến", "en": "Had progressive income"}, Kind: pay.NumberFact, Owner: pay.OfPerson,
			Trial: "0", Earlier: &pay.Earlier{Element: "vn.pit", Pool: "progressive", Window: pay.Window{Every: pay.EveryYear}}})
		tax.Who[0].When = append(slices.Clone(tax.Who[0].When), pay.Condition{Fact: "vn.progressive_paid", Op: "=", Value: "0"})
	}))
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: f.policy(f.pay).Update.Digest, Decision: "approve"}))
	may := f.paidBy(f.c, "2026-05", "2026-05-29", "completed")
	wantErr(t, f.send(may), "assumptions_unconfirmed")
	f.check(f.state(f.emp, "vn.progressive_paid", "0", "2026-05"))
	f.recompute(may, "completed")
	f.check(f.send(may))
}
