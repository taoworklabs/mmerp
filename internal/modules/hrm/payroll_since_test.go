package hrm_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

// day is a date some days from today, by the organisation's clock.
func (f *reportFixture) day(n int) string {
	f.t.Helper()
	today, err := f.core.Setting.Today(f.hr)
	f.check(err)
	return today.Time.AddDate(0, 0, n).Format("2006-01-02")
}

// paying is E's closed payroll of April 2026, by rules that ask the pay date, or by those of
// 2026-12.7, which do not. It is paid on 5 May.
func paying(t *testing.T, asks bool) (*reportFixture, int64) {
	f := newReportFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))
	if asks {
		f.hrm.Ship(classing(t))
	}
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", f.day(400))
	f.timesheet(f.a, "2026-04", map[int64][]string{f.emp: full("2026-04")})
	id := f.paidOn("2026-04", "2026-05-05")
	f.check(f.send(id))
	return f, id
}

// paidIn has a payroll paid some days from today, whatever today is.
func (f *reportFixture) paidIn(id int64, days int) {
	f.t.Helper()
	f.exec(`UPDATE hrm.payrolls SET pay_date = $2 WHERE id = $1`, id, f.day(days))
}

// leaving drafts a termination of E.
func (f *reportFixture) leaving(date string) int64 {
	f.t.Helper()
	return must(f.t)(f.hrm.CreateTermination(f.hr, hrm.NewTermination{EmployeeID: f.emp, TerminationFields: quit(date, "mutual_agreement")}))
}

func (f *reportFixture) move(termination int64, to record.Status) error {
	f.t.Helper()
	d, err := f.rec.Get(f.admin, terminationRef(termination))
	f.check(err)
	return errOf(f.rec.Transition(f.hr, terminationRef(termination), d.Version, to))
}

func (f *reportFixture) warns(termination int64) string {
	f.t.Helper()
	x, err := f.hrm.Termination(f.hr, termination)
	f.check(err)
	var out []string
	for _, w := range x.Warnings {
		if strings.Contains(w.Code, "payroll") || strings.Contains(w.Code, "paid") {
			out = append(out, fmt.Sprint(w.Code, " ", w.Params["number"], " ", w.Params["date"]))
		}
	}
	return strings.Join(out, ", ")
}

// Closed with E at work, paid in ten days: a last day before that makes the tax wrong before anyone
// is paid, so it waits until the payroll is computed again.
func TestLeavingBeforeAClosedPayrollIsPaid(t *testing.T) {
	t.Parallel()
	f, id := paying(t, true)
	f.paidIn(id, 10)
	number := f.payrollDoc(id).Number
	term := f.leaving(f.day(5))
	if got, want := f.warns(term), "payroll_to_recompute "+number+" "+f.day(10); got != want {
		t.Errorf("warns %q, want %q", got, want)
	}
	err := f.move(term, record.Posted)
	wantErr(t, err, "payroll_turns_on_leaving")
	if got := fmt.Sprint(errParams(err)["payrolls"]); !strings.HasPrefix(got, number+" (") {
		t.Errorf("names %s", got)
	}
	// One on or after the pay date moves nothing but the day itself.
	f.check(f.move(f.leavingInstead(term, f.day(11)), record.Posted))
	f.check(f.move(term, record.Cancelled))

	f.check(f.cancelPayroll(id))
	again := f.leaving(f.day(5))
	f.check(f.move(again, record.Posted))
	if got := f.warns(again); got != "" {
		t.Errorf("warns %q of a cancelled payroll", got)
	}
	next := f.paidOn("2026-04", "2026-05-05")
	f.paidIn(next, 10)
	f.check(f.payrollJob(next))
	if got := f.statedLine(next, f.emp).taxRule(); got != "flat" {
		t.Errorf("taxed as %s", got)
	}
	f.check(f.send(next))
	// Nor can the last day be taken back from under it.
	wantErr(t, f.move(again, record.Cancelled), "payroll_turns_on_leaving")
	// Computed knowing of it, it stands whatever rules come after.
	f.otherRules(classing(t))
	if got := f.warns(again); got != "" {
		t.Errorf("warns %q under other rules", got)
	}
}

func (f *reportFixture) leavingInstead(id int64, date string) int64 {
	f.t.Helper()
	d, err := f.rec.Get(f.admin, terminationRef(id))
	f.check(err)
	f.check(f.hrm.UpdateTermination(f.hr, id, hrm.TerminationUpdate{Version: d.Version, TerminationFields: quit(date, "mutual_agreement")}))
	return id
}

// Told after the pay date, it is written down against the payroll, which stays; the returns ask what
// class the pay was.
func TestLeavingToldAfterPay(t *testing.T) {
	t.Parallel()
	f, id := paying(t, true)
	number, withheld := f.payrollDoc(id).Number, f.line(id, f.emp).IncomeTax
	if got := f.payrollDoc(id).PaidOnOtherFacts; got == nil || len(got) != 0 {
		t.Fatalf("before: %+v", got)
	}
	term := f.leaving("2026-05-02")
	f.check(f.move(term, record.Posted))
	if got, want := f.warns(term), "paid_on_other_standing "+number+" 2026-05-05"; got != want {
		t.Errorf("warns %q, want %q", got, want)
	}
	f.since(id, withheld, 3_000_000, "changed_standing")
	list := func() string {
		t.Helper()
		all, err := f.hrm.PITClasses(f.rep, f.c, 2026)
		f.check(err)
		out := ""
		for _, l := range all.Lines {
			out += fmt.Sprintln(l.Code, l.Signs, *l.Computed, l.Open)
		}
		return out
	}
	if got := list(); got != "E [after_leaving changed_standing] progressive true\n" {
		t.Errorf("to confirm: %s", got)
	}
	f.classed(f.c, "flat")
	if got := list(); got != "E [after_leaving changed_standing] progressive false\n" {
		t.Errorf("confirmed: %s", got)
	}
	eligible := func() string {
		t.Helper()
		a, err := f.hrm.PITAuthorisations(f.rep, f.c, 2026, str(f.day(380)))
		f.check(err)
		return fmt.Sprint(a.People[0].Eligibility, a.People[0].Reasons)
	}
	if got := eligible(); got != "ineligible[left]" {
		t.Errorf("left: %s", got)
	}
	// Taken back, the payroll was right after all, and what was confirmed counts for nothing.
	f.check(f.move(term, record.Cancelled))
	if got := eligible(); got != "eligible[]" {
		t.Errorf("back: %s", got)
	}
	f.since(id, 0, 0)
	if got := list(); got != "" {
		t.Errorf("taken back: %s", got)
	}
}

// otherRules puts a bundle in force that differs from the one shipped by one amount.
func (f *reportFixture) otherRules(b pay.Bundle) {
	f.t.Helper()
	b.Revision = "2027-02"
	set(&b, "vn.personal_deduction", "16000000")
	f.hrm.Ship(b)
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: f.policy(f.pay).Update.Digest, Decision: "approve"}))
}

// since checks what a closed payroll says has changed for E, and what its rules make of it.
func (f *reportFixture) since(id, withheld, now int64, changed ...string) {
	f.t.Helper()
	got := f.payrollDoc(id).PaidOnOtherFacts
	if len(changed) == 0 {
		if len(got) != 0 {
			f.t.Errorf("still says %+v", got)
		}
		return
	}
	if len(got) != 1 || got[0].EmployeeID != f.emp || !slices.Equal(got[0].Changed, changed) || got[0].Withheld != withheld || got[0].Now == nil || *got[0].Now != now {
		f.t.Errorf("says %+v, want %v from %d to %d", got, changed, withheld, now)
	}
}

// A statement and a contract may change once the period is closed too. What someone stated is not
// told to who may not read it.
func TestFactsChangedAfterClosing(t *testing.T) {
	t.Parallel()
	f, id := paying(t, true)
	withheld := f.line(id, f.emp).IncomeTax
	f.check(f.state(f.emp, "vn.tax_residence", "resident", "2026-05")) // taxed all the same
	f.since(id, 0, 0)
	f.check(f.state(f.emp, "vn.tax_residence", "non_resident", "2026-05"))
	f.since(id, withheld, 6_000_000, "changed_statement")
	seen, err := f.hrm.Payroll(f.ctxFor("paymaster", "payroll@*"), id)
	f.check(err)
	if len(seen.PaidOnOtherFacts) != 0 {
		t.Errorf("tells of a statement: %+v", seen.PaidOnOtherFacts)
	}
	seen, err = f.hrm.Payroll(f.ctxFor("viewer", "payroll_viewer@*"), id)
	f.check(err)
	if seen.PaidOnOtherFacts != nil {
		t.Errorf("tells who sees no pay: %+v", seen.PaidOnOtherFacts)
	}
	f.check(f.state(f.emp, "vn.tax_residence", "resident", "2026-05"))

	f.exec(`UPDATE hrm.contract_types SET category = 'service' WHERE id = (SELECT contract_type_id FROM hrm.contracts WHERE employee_id = $1)`, f.emp)
	f.since(id, withheld, 3_000_000, "changed_contract", "changed_statement")
	seen, err = f.hrm.Payroll(f.ctxFor("paymaster2", "payroll@*"), id)
	f.check(err)
	if x := seen.PaidOnOtherFacts; len(x) != 1 || !slices.Equal(x[0].Changed, []string{"changed_contract"}) || x[0].Now != nil {
		t.Errorf("of the contract alone: %+v", x)
	}

	// By other rules than its own there is no saying what it would have withheld.
	f.otherRules(classing(t))
	if got := f.payrollDoc(id).PaidOnOtherFacts; len(got) != 1 || got[0].Now != nil {
		t.Errorf("under other rules: %+v", got)
	}
	seen, err = f.hrm.Payroll(f.ctxFor("paymaster3", "payroll@*"), id)
	f.check(err)
	if x := seen.PaidOnOtherFacts; len(x) != 1 || !slices.Equal(x[0].Changed, []string{"changed_contract"}) {
		t.Errorf("under other rules, of the contract alone: %+v", x)
	}
}

// Closed before any rule asked the pay date, it would be taxed otherwise once computed again.
func TestLeavingAfterTheRulesCameToAsk(t *testing.T) {
	t.Parallel()
	f, id := paying(t, false)
	f.paidIn(id, 10)
	f.hrm.Ship(classing(t))
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: f.policy(f.pay).Update.Digest, Decision: "approve"}))
	term := f.leaving(f.day(5))
	wantErr(t, f.move(term, record.Posted), "payroll_turns_on_leaving")
	// Under a contract for services they are taxed alike before leaving and after.
	f.exec(`UPDATE hrm.contract_types SET category = 'service' WHERE id = (SELECT contract_type_id FROM hrm.contracts WHERE employee_id = $1)`, f.emp)
	f.check(f.move(term, record.Posted))
}

// A last day still to come is known to who made it, not to everyone who sees the payroll.
func TestChangesHideLeaving(t *testing.T) {
	t.Parallel()
	f, id := paying(t, true)
	f.paidIn(id, 10)
	f.exec(`UPDATE hrm.employees SET termination_date = $2 WHERE id = $1`, f.emp, f.day(5))
	f.since(id, 0, 0)
	f.paidIn(id, 0)
	f.exec(`UPDATE hrm.employees SET termination_date = $2 WHERE id = $1`, f.emp, f.day(-1))
	if got := f.payrollDoc(id).PaidOnOtherFacts; len(got) != 1 {
		t.Errorf("once passed: %+v", got)
	}

	// Closed knowing of one: that what they stated has changed is told, not what comes of it, which
	// would be of someone still at work.
	f, id = paying(t, true)
	f.check(f.cancelPayroll(id))
	f.exec(`UPDATE hrm.employees SET termination_date = $2 WHERE id = $1`, f.emp, f.day(5))
	id = f.paidOn("2026-04", "2026-05-05")
	f.paidIn(id, 10)
	f.check(f.payrollJob(id))
	f.check(f.send(id))
	f.check(f.state(f.emp, "vn.tax_residence", "non_resident", "2026-05"))
	if got := f.payrollDoc(id).PaidOnOtherFacts; len(got) != 1 || !slices.Equal(got[0].Changed, []string{"changed_statement"}) || got[0].Now != nil {
		t.Errorf("closed knowing of it: %+v", got)
	}
}

// Pay for services is taxed at a tenth before leaving and after: nothing to compute again.
func TestLeavingTaxedAlike(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(classing(t))
	f.under(f.emp, f.kind("Dịch vụ", "service", true), "2026-01-01", f.day(400))
	f.timesheet(f.a, "2026-04", map[int64][]string{f.emp: full("2026-04")})
	id := f.paidOn("2026-04", "2026-05-05")
	f.check(f.send(id))
	f.paidIn(id, 10)
	term := f.leaving(f.day(5))
	if got := f.warns(term); got != "" {
		t.Errorf("warns %q", got)
	}
	f.check(f.move(term, record.Posted))
}

// Someone hired again within the month has two lines on the payroll: it is named once.
func TestLeavingOfTwoProfiles(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.hrm.Ship(classing(t))
	f.contract(f.emp, sample{salary: 60_000_000}, "2026-01-01", "2026-12-31")
	f.terminate(f.emp, "2026-04-10", "mutual_agreement", 0)
	again := f.hired("E2", "2026-04-13", f.a, &f.emp)
	f.contract(again, sample{salary: 60_000_000}, "2026-04-13", f.day(400))
	f.timesheet(f.a, "2026-04", map[int64][]string{f.emp: workdays("2026-04-01", "2026-04-10"), again: workdays("2026-04-13", "2026-04-30", "2026-04-27", "2026-04-30")})
	id := f.paidOn("2026-04", "2026-05-05")
	f.check(f.send(id))
	f.paidIn(id, 10)
	f.emp = again
	number := f.payrollDoc(id).Number
	term := f.leaving(f.day(5))
	if got, want := f.warns(term), "payroll_to_recompute "+number+" "+f.day(10); got != want {
		t.Errorf("warns %q, want %q", got, want)
	}
	if got := fmt.Sprint(errParams(f.move(term, record.Posted))["payrolls"]); strings.Count(got, number) != 1 {
		t.Errorf("names %s", got)
	}
}

// What was earned earlier in the year is for the person to say while no payroll here proves it.
func TestEarlierIncomeStatedAfterClosing(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	b := askingEarlier(t)
	f.hrm.Ship(b)
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2026-03-31")
	f.under(f.emp, f.kind("Dịch vụ", "service", true), "2026-04-01", "2026-12-31")
	other := f.hired("O", "2026-04-01", f.a, nil)
	f.under(other, f.kind("Dịch vụ khác", "service", true), "2026-04-01", "2026-12-31")
	f.timesheet(f.a, "2026-03", map[int64][]string{f.emp: full("2026-03")})
	f.check(f.send(f.paidOn("2026-03", "2026-03-31")))
	f.timesheet(f.a, "2026-04", map[int64][]string{f.emp: full("2026-04"), other: full("2026-04")})
	id := f.paidOn("2026-04", "2026-05-05")
	f.check(f.send(id))
	if a, b := f.statedLine(id, f.emp).taxRule(), f.statedLine(id, other).taxRule(); a != "flat" || b != "free" {
		t.Fatalf("taxed as %s and %s", a, b)
	}
	// March's pay proves it of E, whatever is said now, by these rules and after them.
	f.check(f.state(f.emp, "vn.progressive_paid", "0", "2026-05"))
	f.since(id, 0, 0)
	proven := f.emp
	f.emp = other
	f.check(f.state(other, "vn.progressive_paid", "1", "2026-05"))
	f.since(id, 0, 2_200_000, "changed_statement")
	f.otherRules(askingEarlier(t))
	for _, x := range f.payrollDoc(id).PaidOnOtherFacts {
		if x.EmployeeID == proven {
			t.Errorf("under other rules: %+v", x)
		}
	}
}

// askingEarlier frees pay for services of tax until its earner had income by the schedule this year.
func askingEarlier(t *testing.T) pay.Bundle {
	t.Helper()
	b := classing(t)
	b.Facts = append(slices.Clone(b.Facts), pay.Fact{ID: "vn.progressive_paid", Names: map[string]string{"vi": "Đã có thu nhập lũy tiến", "en": "Had progressive income"}, Kind: pay.NumberFact, Owner: pay.OfPerson,
		Trial: "0", Earlier: &pay.Earlier{Element: "vn.pit", Pool: "progressive", Window: pay.Window{Every: pay.EveryYear}}})
	tax := &b.Elements[slices.IndexFunc(b.Elements, func(e pay.Element) bool { return e.ID == "vn.pit" })]
	last := &tax.Who[len(tax.Who)-1]
	last.Accumulate = &pay.Accumulation{Pool: "progressive", Window: pay.Window{Every: pay.EveryMonth}, OverWithheld: pay.ManualReview, PolicyChange: pay.Refuse}
	free := tax.Who[1]
	free.ID, free.Args = "free", json.RawMessage(`{"rate": "0"}`)
	free.When = append(slices.Clone(free.When), pay.Condition{Fact: "vn.progressive_paid", Op: "=", Value: "0"})
	tax.Who = append([]pay.Rule{tax.Who[0], free}, tax.Who[1:]...)
	return b
}

// The rules of 2026-12.7 ask nothing of the pay date, so nothing it closed stands in the way.
func TestLeavingUnderRulesThatDoNotAsk(t *testing.T) {
	t.Parallel()
	f, id := paying(t, false)
	f.paidIn(id, 10)
	term := f.leaving(f.day(5))
	if got := f.warns(term); got != "" {
		t.Errorf("warns %q", got)
	}
	f.check(f.move(term, record.Posted))
	if got := f.payrollDoc(id).PaidOnOtherFacts; len(got) != 0 {
		t.Errorf("%+v", got)
	}
}
