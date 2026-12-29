package hrm_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

// opens is what a payroll waits for, with how many people.
func (f *payrollFixture) opens(id int64) string {
	f.t.Helper()
	var out []string
	for _, i := range f.payrollDoc(id).OpenItems {
		out = append(out, i.Kind+" "+i.Key+" "+countOf(i.Employees))
	}
	return strings.Join(out, ", ")
}

func (f *payrollFixture) coverage(payroll, emp int64) string {
	return marks(f.line(payroll, emp).Coverage)
}

// A contract type nobody said the nature of computes as a labour contract, and pays nobody until
// someone says.
func TestInsuranceContractUndeclared(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	f.exec(`UPDATE hrm.contract_types SET category = NULL WHERE id = $1`, f.fixed) // from before it was asked
	id := f.payroll("2026-04")
	if got := f.opens(id); got != "fact relationship 1" {
		t.Errorf("waits for %q", got)
	}
	if got := f.coverage(id, f.emp); got != "? ? ? ? ?" || f.lines(id)[0].SocialInsurance != 1_760_000 {
		t.Errorf("%s, %d", got, f.lines(id)[0].SocialInsurance)
	}
	wantErr(t, f.send(id), "assumptions_unconfirmed")
	in := hrm.ContractTypeInput{Name: "Xác định thời hạn", FixedTerm: true, Active: true, Category: "probation"}
	must(t)(f.hrm.SaveContractType(f.hr, f.fixed, in))
	wantErr(t, f.send(id), "payroll_sources_changed")
	f.check(f.payrollJob(id))
	if got := f.coverage(id, f.emp); got != "- - ? - -" {
		t.Errorf("as a probation contract: %s", got)
	}
	wantErr(t, f.send(id), "policy_unsettled")
	in.Category = "employment"
	must(t)(f.hrm.SaveContractType(f.hr, f.fixed, in))
	f.check(f.payrollJob(id))
	if got := f.opens(id); got != "" {
		t.Errorf("still waits for %q", got)
	}
	f.check(f.send(id))
}

// A contract nobody said the nature of keeps a month open, whatever contract follows it in there.
func TestInsuranceUndeclaredThenAnother(t *testing.T) {
	t.Parallel()
	for _, next := range []string{"service", "employment"} {
		t.Run(next, func(t *testing.T) {
			f := newPayrollFixture(t)
			f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-04-20")
			f.exec(`UPDATE hrm.contract_types SET category = NULL WHERE id = $1`, f.fixed)
			kind := must(t)(f.hrm.SaveContractType(f.hr, 0, hrm.ContractTypeInput{Name: "Loại sau", FixedTerm: true, Active: true, Category: next}))
			end := "2026-12-31"
			c := must(t)(f.hrm.CreateContract(f.pay, hrm.NewContract{EmployeeID: f.emp, ContractFields: hrm.ContractFields{ContractTypeID: kind, StartDate: "2026-04-21", EndDate: &end,
				Terms: hrm.ContractTerms{Salary: 22_000_000, Lines: []hrm.ContractLine{}}}}))
			f.post(record.Ref{Type: "hrm.contract", ID: c}, 1)
			f.timesheet(f.a, "2026-04", map[int64][]string{f.emp: full("2026-04")})
			id := f.payroll("2026-04")
			if got := f.opens(id); got != "fact relationship 1" {
				t.Errorf("waits for %q", got)
			}
			if got := f.lines(id)[0].SocialInsurance; got != 1_760_000 {
				t.Errorf("computed on trial: %d", got)
			}
			wantErr(t, f.send(id), "assumptions_unconfirmed")
		})
	}
}

// An appendix that says nothing of the hours leaves them as the one before it did.
func TestInsurancePartTimeByAppendix(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.contract(f.emp, sample{salary: 2_000_000}, "2026-01-01", "2026-12-31")
	var parent int64
	f.check(f.system.QueryRow(f.admin, `SELECT id FROM hrm.contracts WHERE employee_id = $1`, f.emp).Scan(&parent))
	for _, a := range []hrm.ContractFields{{StartDate: "2026-02-01", PartTime: new(true)}, {StartDate: "2026-03-01"}} {
		a.Terms = hrm.ContractTerms{Salary: 2_100_000, Lines: []hrm.ContractLine{}}
		c := must(t)(f.hrm.CreateContract(f.pay, hrm.NewContract{EmployeeID: f.emp, ParentID: &parent, ContractFields: a}))
		f.post(record.Ref{Type: "hrm.contract", ID: c}, 1)
	}
	f.timesheet(f.a, "2026-04", map[int64][]string{f.emp: full("2026-04")})
	if got := f.coverage(f.payroll("2026-04"), f.emp); got != "- - - - -" {
		t.Errorf("part time below the floor: %s", got)
	}
}

// What an employee states changes the payroll it counts for, and no other.
func TestInsuranceStatementMovesPayroll(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	id := f.payroll("2026-04")
	f.check(f.state(f.emp, "insured_elsewhere", "1", "2026-05"))
	if f.payrollDoc(id).SourcesChanged {
		t.Error("a statement from May changes April")
	}
	f.check(f.state(f.emp, "vn.pension", "receiving", "2026-04"))
	wantErr(t, f.send(id), "payroll_sources_changed")
	f.check(f.payrollJob(id))
	if got := f.coverage(id, f.emp); got != "- - a - -" {
		t.Errorf("drawing a pension: %s", got)
	}
	f.check(f.send(id))
}

// Stated under a question that has come to ask something else, a pension is no longer known: not
// "none", which silence means.
func TestInsuranceStatementLapses(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	f.check(f.state(f.emp, "vn.pension", "eligible", "2026-04"))
	first := f.payroll("2026-04")
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		b.Facts = slices.Clone(b.Facts)
		i := slices.IndexFunc(b.Facts, func(x pay.Fact) bool { return x.ID == "vn.pension" })
		b.Facts[i].Revision++
	}))
	u := f.policy(f.pay).Update
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: u.Digest, Decision: "approve"}))
	f.check(f.payrollJob(first))
	if got := f.opens(first); got != "fact vn.pension 1" {
		t.Errorf("waits for %q", got)
	}
	wantErr(t, f.send(first), "assumptions_unconfirmed")
	f.check(f.state(f.emp, "vn.pension", "eligible", "2026-04"))
	f.check(f.payrollJob(first))
	if got := f.coverage(first, f.emp); got != "+ + + - +" {
		t.Errorf("stated again: %s", got)
	}
	f.check(f.send(first))
}

// Someone insured in May who comes to draw a pension in June leaves the fund while still at work:
// the report says why, and a pension is no unpaid leave.
func TestD02LTNoLongerInsured(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	old := f.hire("OLD", f.a, "2026-01-05", 15_000_000)
	leaver := f.hire("BYE", f.a, "2026-01-05", 15_000_000)
	f.close(f.c, "2026-05", map[int64]map[int64][]string{f.a: {f.emp: full("2026-05"), old: full("2026-05"), leaver: full("2026-05")}})
	f.check(f.state(old, "vn.pension", "receiving", "2026-06"))
	f.appendix(old, "2026-06-15", 16_000_000) // which is not why
	f.check(f.state(leaver, "vn.pension", "receiving", "2026-06"))
	f.terminate(leaver, "2026-06-19", "mutual_agreement", 0)
	// Two weeks first, which nobody is insured for.
	e := employee("NEW", f.a)
	e.HireDate = "2026-06-01"
	joiner := must(t)(f.hrm.CreateEmployee(f.hr, e))
	f.contract(joiner, sample{salary: 15_000_000}, "2026-06-01", "2026-06-14")
	f.contract(joiner, sample{salary: 15_000_000}, "2026-06-15", "2027-06-14")
	f.close(f.c, "2026-06", map[int64]map[int64][]string{f.a: {f.emp: full("2026-06"), old: full("2026-06"), leaver: workdays("2026-06-01", "2026-06-19"), joiner: full("2026-06")}})
	rows, _ := f.exportReport(f.rep, "hrm.report.d02lt", `{"legal_entity_id":`+itoa(f.c)+`,"month":"2026-06"}`)
	r := rowOf(t, rows, dName, "Nhân viên OLD")
	wantCells(t, r, map[int]string{dKind: "Giảm lao động", dEff: "01/06/2026", dTo: ""})
	if !strings.Contains(r[dNote], "lương hưu") || len(rows) != 4 {
		t.Errorf("rows %v", rows)
	}
	r = rowOf(t, rows, dName, "Nhân viên BYE")
	wantCells(t, r, map[int]string{dKind: "Giảm lao động", dEff: "01/06/2026"})
	if !strings.Contains(r[dNote], "lương hưu") {
		t.Errorf("leaves the company after the fund: %v", r)
	}
	wantCells(t, rowOf(t, rows, dName, "Nhân viên NEW"), map[int]string{dKind: "Tăng lao động", dEff: "15/06/2026"})
}

// An installation keeps the rules it approved: the same amounts and no stale payroll, until it
// approves the bundle that asks who joins which fund.
func TestInsuranceUpgrade(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	was, err := vn.Seeded()
	f.check(err)
	f.hrm.Ship(was)
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	trial := f.hire("TRY", f.a, "2026-04-01", 10_000_000)
	probation := must(t)(f.hrm.SaveContractType(f.hr, 0, hrm.ContractTypeInput{Name: "Thử việc", FixedTerm: true, Active: true, Category: "probation"}))
	f.exec(`UPDATE hrm.contracts SET contract_type_id = $1 WHERE employee_id = $2`, probation, trial)
	f.close(f.c, "2026-04", map[int64]map[int64][]string{f.a: {f.emp: full("2026-04"), trial: full("2026-04")}})
	f.timesheet(f.a, "2026-05", map[int64][]string{f.emp: full("2026-05"), trial: full("2026-05")})
	id := f.payroll("2026-05")
	before := f.line(id, f.emp)
	if got := before.Of(vn.SocialInsurance, pay.EmployerItem); got != 3_850_000 || f.line(id, trial).SocialInsurance != 800_000 {
		t.Fatalf("17.5%% in one fund: %d", got)
	}

	b, err := vn.Bundle()
	f.check(err)
	f.hrm.Ship(b)
	if p := f.payrollDoc(id); p.SourcesChanged || len(p.OpenItems) != 0 {
		t.Errorf("before approval: stale %v, open %+v", p.SourcesChanged, p.OpenItems)
	}
	f.check(f.payrollJob(id))
	if got := f.line(id, f.emp); got.AmountsV1 != before.AmountsV1 || len(got.Coverage) != 0 {
		t.Errorf("before approval: %+v, was %+v", got.AmountsV1, before.AmountsV1)
	}
	wantErr(t, f.send(id), "policy_updates_waiting")

	// The split of a fund moves nobody; the probation contract is out of four, and open in one.
	v, err := f.hrm.PolicyImpact(f.pay, 0)
	f.check(err)
	m := v.LegalEntities[slices.IndexFunc(v.LegalEntities, func(e hrm.EntityImpact) bool { return e.ID == f.c })].Months[0]
	if countOf(m.Affected) != "1" || countOf(m.Open) != "1" || m.Employees != 2 {
		t.Errorf("preview: %s affected, %s open", countOf(m.Affected), countOf(m.Open))
	}
	u := f.policy(f.pay).Update
	if len(u.Conflicts) != 0 {
		t.Fatalf("conflicts %+v", u.Conflicts)
	}
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: u.Digest, Decision: "approve"}))
	f.check(f.payrollJob(id))
	after := f.line(id, f.emp)
	if after.AmountsV1 != before.AmountsV1 || after.Of(vn.AccidentInsurance, pay.EmployerItem) != 110_000 {
		t.Errorf("an ordinary labour contract: %+v, was %+v", after.AmountsV1, before.AmountsV1)
	}
	if got := f.coverage(id, trial); got != "- - ? - -" {
		t.Errorf("probation contract: %s", got)
	}
}

// Whoever paid salaries before there were bundles goes on with the rules those had.
func TestInsuranceUpgradeFromBeforeBundles(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	if got := f.policy(f.pay); got.Update != nil {
		t.Fatalf("a new installation waits for %+v", got.Update)
	}
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	f.close(f.c, "2026-04", map[int64]map[int64][]string{f.a: {f.emp: full("2026-04")}})
	f.exec(`TRUNCATE hrm.policy_reviews, hrm.policy_bundles CASCADE`)
	if got := f.policy(f.pay); got.Revision != "2026-12.4" || got.Update == nil {
		t.Errorf("goes on with %s, update %v", got.Revision, got.Update)
	}
}

// An own rate of the employer's covers two funds in the old bundle and one in the new: nobody pays
// the second on top without having said so.
func TestInsuranceUpgradeWithOwnRate(t *testing.T) {
	t.Parallel()
	approve := func(f *payrollFixture) error {
		return f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: f.policy(f.pay).Update.Digest, Decision: "approve"})
	}
	conflicts := func(f *payrollFixture) string {
		var out []string
		for _, c := range f.policy(f.pay).Update.Conflicts {
			out = append(out, c.Key+" "+c.EffectiveFrom)
		}
		return strings.Join(out, ", ")
	}
	settle := func(f *payrollFixture) {
		if got := conflicts(f); !strings.HasPrefix(got, "si_employer 2026-01-01") {
			t.Errorf("conflicts %q", got)
		}
		wantErr(t, approve(f), "policy_update_conflicts")
	}
	t.Run("under the bundle before", func(t *testing.T) {
		f := payrollAprilFixture(t)
		was, err := vn.Seeded()
		f.check(err)
		f.hrm.Ship(was)
		f.change("si_employer", "2026-01-01", "0.173")
		b, err := vn.Bundle()
		f.check(err)
		f.hrm.Ship(b)
		settle(f)
	})
	t.Run("from a day in between", func(t *testing.T) {
		f := payrollAprilFixture(t)
		was, err := vn.Seeded()
		f.check(err)
		f.hrm.Ship(was)
		f.change("si_employer", "2026-06-01", "0.173")
		b, err := vn.Bundle()
		f.check(err)
		f.hrm.Ship(b)
		if got := conflicts(f); got != "si_employer 2026-06-01" {
			t.Errorf("conflicts %q", got)
		}
		wantErr(t, approve(f), "policy_update_conflicts")
	})
	// Set before there were bundles; no payroll was computed since.
	t.Run("from before bundles", func(t *testing.T) {
		f := payrollAprilFixture(t)
		f.exec(`INSERT INTO hrm.policy_changes (object_id, effective_from, content, origin, status) VALUES ('vn.si_employer', '2026-01-01', '{"value": "0.173"}', 'legacy_unknown', 'approved')`)
		if got := f.policy(f.pay).Revision; got != "2026-12.4" {
			t.Fatalf("starts with %s", got)
		}
		settle(f)
		id := f.payroll("2026-04")
		if got := f.line(id, f.emp); got.EmployerSocial != 3_806_000 || got.Of(vn.AccidentInsurance, pay.EmployerItem) != 0 {
			t.Errorf("17.3%% of 22,000,000 is %d", got.EmployerSocial)
		}
		settle(f) // still, now that a payroll recorded the bundle
	})
}

// What is previewed keeps what employees state from who may not see it, and says who read it.
func TestInsurancePreviewKeepsStatements(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	pensioner := f.hire("OLD", f.a, "2026-01-05", 15_000_000)
	away := f.hire("TWO", f.a, "2026-01-05", 15_000_000)
	was, err := vn.Seeded()
	f.check(err)
	f.hrm.Ship(was)
	f.close(f.c, "2026-04", map[int64]map[int64][]string{f.a: {f.emp: full("2026-04"), pensioner: full("2026-04"), away: full("2026-04")}})
	b, err := vn.Bundle()
	f.check(err)
	f.hrm.Ship(b)
	f.check(f.state(pensioner, "vn.pension", "receiving", "2026-05"))
	f.check(f.state(away, "insured_elsewhere", "1", "2026-05"))
	// From May on: the preview of April asks what held in April, so move them by hand.
	f.exec(`UPDATE hrm.employee_facts SET from_date = '2026-04-01'`)

	views := f.auditCount("hrm.employee_facts_viewed")
	all, err := f.hrm.PolicyImpactPeople(f.pay, 0, f.c, "2026-04")
	f.check(err)
	if n := f.auditCount("hrm.employee_facts_viewed") - views; n != 2 {
		t.Errorf("%d reads of statements audited, want 2", n)
	}
	if len(all.People) != 2 || len(all.People[0].Coverage)+len(all.People[1].Coverage) == 0 {
		t.Fatalf("people %+v", all.People)
	}
	blind := f.ctxFor("blind", "payroll@*", "policy_approver@*")
	some, err := f.hrm.PolicyImpactPeople(blind, 0, f.c, "2026-04")
	f.check(err)
	for _, p := range some.People {
		if p.Open || slices.ContainsFunc(p.Coverage, func(c hrm.CoverageChange) bool {
			return c.New == "covered_elsewhere" || c.New == "not_covered" && c.Old == "covered"
		}) {
			t.Errorf("%s: open %v, %+v", p.Code, p.Open, p.Coverage)
		}
	}
	v, err := f.hrm.PolicyImpact(blind, 0)
	f.check(err)
	if got := countOf(v.LegalEntities[slices.IndexFunc(v.LegalEntities, func(e hrm.EntityImpact) bool { return e.ID == f.c })].Months[0].Open); got != "few" {
		t.Errorf("one on trial for what they stated: told %s", got)
	}
}
