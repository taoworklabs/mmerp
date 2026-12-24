package hrm_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

func amountOf(p *int64) string {
	if p == nil {
		return "hidden"
	}
	return itoa(*p)
}

// impact is a legal entity's preview, a month a line.
func (f *payrollFixture) impact(ctx context.Context, entity int64) string {
	f.t.Helper()
	v, err := f.hrm.PolicyImpact(ctx)
	f.check(err)
	i := slices.IndexFunc(v.LegalEntities, func(e hrm.EntityImpact) bool { return e.ID == entity })
	if i < 0 {
		return "not listed"
	}
	var out []string
	for _, m := range v.LegalEntities[i].Months {
		s := fmt.Sprintf("%s %d/%d net %s cost %s", m.Month, m.Affected, m.Employees, amountOf(m.NetChange), amountOf(m.CostChange))
		if m.Unpriced > 0 {
			s += fmt.Sprintf(" unpriced %d", m.Unpriced)
		}
		if m.Problem != nil {
			s += " " + m.Problem.Code + " " + m.Problem.Key
		}
		out = append(out, s)
	}
	return strings.Join(out, "; ")
}

// Whoever decides on an update sees what it does to the latest closed payroll: in its own month,
// and in each later one something takes effect in. Nothing is saved.
func TestPolicyImpact(t *testing.T) {
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	low := f.hire("LOW", f.a, "2026-01-05", 6_000_000)
	other := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{Kind: "company", Name: "C2"}))
	if v, err := f.hrm.PolicyImpact(f.pay); err != nil || v.Digest != "" || len(v.LegalEntities) != 0 {
		t.Fatalf("without an update: %+v, %v", v, err)
	}
	id := f.close(f.c, "2026-04", map[int64]map[int64][]string{f.a: {f.emp: full("2026-04"), low: full("2026-04")}})
	kept := f.lines(id)
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		set(b, "vn.ui_employee", "0.02")
		b.Params = append(b.Params, pay.Param{ID: "vn.hi_employer", Kind: pay.Rate, From: "2026-09-01", Value: "0.04"})
	}))
	// 1% more of 22,000,000 and of 6,000,000 for unemployment, of which E saves 5% in tax; from
	// September another 1% on the employer.
	if got, want := f.impact(f.pay, f.c), "2026-04 2/2 net -269000 cost 0; 2026-09 2/2 net -269000 cost 280000"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if got := f.impact(f.pay, other); got != "" {
		t.Errorf("no closed payroll: %s", got)
	}
	views := f.auditCount("hrm.payroll_lines_viewed")
	v, err := f.hrm.PolicyImpactPeople(f.pay, f.c, "2026-09")
	f.check(err)
	if len(v.People) != 2 || v.People[1].Code != "LOW" || v.People[1].EmployeeID != low {
		t.Fatalf("people %+v", v.People)
	}
	var items []string
	for _, i := range v.People[1].Items {
		items = append(items, fmt.Sprintf("%s %s %d→%d", i.Code, i.Class, i.Old, i.New))
	}
	if want := []string{"vn.ui contribution 60000→120000", "vn.hi employer 180000→240000"}; !slices.Equal(items, want) || len(v.People[1].Coverage) != 0 || v.People[1].NewNet-v.People[1].OldNet != -60_000 {
		t.Errorf("LOW: %q, %+v", items, v.People[1])
	}
	if !slices.ContainsFunc(v.Columns, func(c hrm.PayColumn) bool { return c.Code == "vn.ui" && deref(c.Name) == "BHTN" }) {
		t.Errorf("columns %+v", v.Columns)
	}
	if n := f.auditCount("hrm.payroll_lines_viewed"); n != views+1 {
		t.Errorf("%d reads recorded, then %d", views, n)
	}
	for _, month := range []string{"2026-05", "2027-01"} {
		_, err := f.hrm.PolicyImpactPeople(f.pay, f.c, month)
		wantErr(t, err, "not_found")
	}
	_, err = f.hrm.PolicyImpactPeople(f.pay, other, "2026-04")
	wantErr(t, err, "not_found")

	// What was closed stays, and what the preview said is what approving brings.
	if now := f.lines(id); now[0].Net != kept[0].Net || f.payrollDoc(id).Status != "posted" {
		t.Error("the preview changed the payroll")
	}
	u := f.policy(f.pay).Update
	if v.Digest != u.Digest {
		t.Errorf("of %s, waiting %s", v.Digest, u.Digest)
	}
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: u.Digest, Decision: "approve"}))
	f.timesheet(f.a, "2026-09", map[int64][]string{f.emp: full("2026-09"), low: full("2026-09")})
	for _, l := range f.lines(f.payroll("2026-09")) {
		i := slices.IndexFunc(v.People, func(p hrm.ImpactPerson) bool { return p.EmployeeID == l.EmployeeID })
		if p := v.People[i]; p.NewNet != l.Net || p.NewCost != l.Cost {
			t.Errorf("%s: previewed %d and %d, computed %d and %d", p.Code, p.NewNet, p.NewCost, l.Net, l.Cost)
		}
	}
	if got := f.impact(f.pay, f.c); got != "not listed" {
		t.Errorf("once approved: %s", got)
	}
}

// A change of who a fund applies to shows as one, and someone the new rules cannot price is told
// apart instead of hiding everyone else.
func TestPolicyImpactOfRules(t *testing.T) {
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	low := f.hire("LOW", f.a, "2026-01-05", 6_000_000)
	f.close(f.c, "2026-04", map[int64]map[int64][]string{f.a: {f.emp: full("2026-04"), low: full("2026-04")}})
	under := pay.Condition{Amount: "vn.insured", Op: "<", Value: "10000000"}
	ship := func(when ...pay.Condition) {
		f.hrm.Ship(next(t, func(b *pay.Bundle) {
			b.Facts = append(slices.Clone(b.Facts), pay.Fact{ID: "vn.years", Names: map[string]string{"vi": "Số năm"}, Kind: pay.NumberFact, Owner: pay.OfPerson})
			b.Elements[2].Who = slices.Insert(slices.Clone(b.Elements[2].Who), 0, pay.Rule{ID: "little", When: when, Coverage: pay.NotCovered})
		}))
	}
	ship(under)
	if got, want := f.impact(f.pay, f.c), "2026-04 1/2 net 60000 cost -60000"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	v, err := f.hrm.PolicyImpactPeople(f.pay, f.c, "2026-04")
	f.check(err)
	if len(v.People) != 1 || v.People[0].EmployeeID != low || !slices.Equal(v.People[0].Coverage, []hrm.CoverageChange{{Element: "vn.ui", Name: "BHTN", Old: "covered", New: "not_covered"}}) {
		t.Errorf("people %+v", v.People)
	}
	ship(under, pay.Condition{Fact: "vn.years", Op: ">", Value: "1"})
	if got, want := f.impact(f.pay, f.c), "2026-04 0/2 net 0 cost 0 unpriced 1"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if v, err = f.hrm.PolicyImpactPeople(f.pay, f.c, "2026-04"); err != nil || len(v.People) != 1 || v.People[0].Problem == nil || v.People[0].Problem.Code != "fact_missing" || v.People[0].Problem.Key != "years" || deref(v.People[0].Problem.Name) != "Số năm" {
		t.Errorf("people %+v, %v", v.People, err)
	}
	// A rule that starts within a month leaves that month without a payroll.
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		b.Params = append(b.Params, pay.Param{ID: "vn.ui_employee", Kind: pay.Rate, From: "2026-08-15", Value: "0.02"})
	}))
	if got, want := f.impact(f.pay, f.c), "2026-04 0/2 net 0 cost 0; 2026-08 0/0 net 0 cost 0 policy_changes_within_period ui_employee"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// The sums tell nobody's pay to who may not see it, and the list asks for the permission.
func TestPolicyImpactKeepsPayPrivate(t *testing.T) {
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	days := map[int64][]string{f.emp: full("2026-04")}
	for _, code := range []string{"P2", "P3"} {
		days[f.hire(code, f.a, "2026-01-05", 6_000_000)] = full("2026-04")
	}
	f.close(f.c, "2026-04", map[int64]map[int64][]string{f.a: days})
	raise := func(b *pay.Bundle) { set(b, "vn.ui_employee", "0.02") }
	f.hrm.Ship(next(t, raise))
	boss := f.approver()
	if got := f.impact(boss, f.c); got != "2026-04 3/3 net -329000 cost 0" {
		t.Errorf("three people: %s", got)
	}
	much := func(b *pay.Bundle, element int, coverage pay.Coverage) { // of E alone
		b.Elements[element].Who = slices.Insert(slices.Clone(b.Elements[element].Who), 0, pay.Rule{ID: "much", When: []pay.Condition{{Amount: "vn.insured", Op: ">", Value: "10000000"}}, Coverage: coverage})
	}
	f.hrm.Ship(next(t, func(b *pay.Bundle) { much(b, 2, pay.NotCovered) }))
	if got := f.impact(boss, f.c); got != "2026-04 1/3 net hidden cost hidden" {
		t.Errorf("one person: %s", got)
	}
	f.hrm.Ship(next(t, func(b *pay.Bundle) { // of the other two
		b.Elements[2].Who = slices.Insert(slices.Clone(b.Elements[2].Who), 0, pay.Rule{ID: "little", When: []pay.Condition{{Amount: "vn.insured", Op: "<", Value: "10000000"}}, Coverage: pay.NotCovered})
	}))
	if got := f.impact(boss, f.c); got != "2026-04 2/3 net hidden cost hidden" {
		t.Errorf("two people: %s", got)
	}
	// All three join the unemployment fund on other terms, and only E's money moves: three names
	// do not hide one amount.
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		set(b, "vn.ui_employee", "0")
		set(b, "vn.ui_employer", "0")
	}))
	u := f.policy(f.pay).Update
	f.check(f.hrm.DecidePolicyUpdate(boss, hrm.PolicyUpdateDecision{Digest: u.Digest, Decision: "approve"}))
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		b.Revision = "2027-02"
		set(b, "vn.ui_employee", "0")
		set(b, "vn.ui_employer", "0")
		b.Elements[2].Who = []pay.Rule{{ID: "none", Coverage: pay.NotCovered}}
		b.Elements[1].Who = slices.Insert(slices.Clone(b.Elements[1].Who), 0, pay.Rule{ID: "much", When: []pay.Condition{{Amount: "vn.insured", Op: ">", Value: "10000000"}}, Coverage: pay.NotCovered})
	}))
	if got := f.impact(boss, f.c); got != "2026-04 3/3 net hidden cost hidden" {
		t.Errorf("one amount among three affected: %s", got)
	}
	// Everyone leaves the health fund.
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		set(b, "vn.hi_employee", "0")
		set(b, "vn.hi_employer", "0")
		b.Elements[1].Who = []pay.Rule{{ID: "none", Coverage: pay.NotCovered}}
		b.Params = append(b.Params, pay.Param{ID: "vn.ui_employer", Kind: pay.Rate, From: "2026-06-01", Value: "0.02"})
	}))
	if got := f.impact(f.pay, f.c); strings.Contains(got, "hidden") || !strings.HasPrefix(got, "2026-04 3/3") {
		t.Errorf("who may see pay: %s", got)
	}
	// Two months of sums could be set against each other: only the last has any.
	if got := f.impact(boss, f.c); !strings.HasPrefix(got, "2026-04 3/3 net hidden cost hidden; 2026-06 3/3 net ") || strings.Count(got, "hidden") != 2 {
		t.Errorf("two months: %s", got)
	}
	_, err := f.hrm.PolicyImpactPeople(boss, f.c, "2026-04")
	wantErr(t, err, "forbidden")
	if _, err := f.hrm.PolicyImpact(f.hr); errCode(err) != "forbidden" {
		t.Errorf("without a policy permission: %v", err)
	}
	if got := f.impact(f.ctxFor("at_b", "payroll@B"), f.c); got != "not listed" {
		t.Errorf("another unit's: %s", got)
	}
}
