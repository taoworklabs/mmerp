package hrm_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/core/setting"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

func amountOf(p *int64) string {
	if p == nil {
		return "hidden"
	}
	return itoa(*p)
}

func countOf(p *int) string {
	if p == nil {
		return "few"
	}
	return fmt.Sprint(*p)
}

// impact is what a waiting change (0: the bundle) would make of a legal entity, a month a line.
func (f *payrollFixture) impact(ctx context.Context, change, entity int64) string {
	f.t.Helper()
	v, err := f.hrm.PolicyImpact(ctx, change)
	if err != nil {
		return errCode(err)
	}
	i := slices.IndexFunc(v.LegalEntities, func(e hrm.EntityImpact) bool { return e.ID == entity })
	if i < 0 {
		return "not listed"
	}
	var out []string
	for _, m := range v.LegalEntities[i].Months {
		s := fmt.Sprintf("%s from %s %s/%d net %s cost %s", m.Month, deref(m.EffectiveFrom), countOf(m.Affected), m.Employees, amountOf(m.NetChange), amountOf(m.CostChange))
		if m.Unpriced == nil || *m.Unpriced > 0 {
			s += " unpriced " + countOf(m.Unpriced)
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
	t.Parallel()
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	low := f.hire("LOW", f.a, "2026-01-05", 6_000_000)
	other := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{Kind: "company", Name: "C2"}))
	if got := f.impact(f.pay, 0, f.c); got != "not_found" {
		t.Fatalf("nothing waits: %s", got)
	}
	id := f.close(f.c, "2026-04", map[int64]map[int64][]string{f.a: {f.emp: full("2026-04"), low: full("2026-04")}})
	kept := f.lines(id)
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		set(b, "vn.ui_employee", "0.02")
		b.Params = append(b.Params, pay.Param{ID: "vn.hi_employer", Kind: pay.Rate, From: "2026-09-01", Value: "0.04"})
	}))
	// 1% more of 22,000,000 and of 6,000,000 for unemployment, of which E saves 5% in tax; from
	// September another 1% on the employer.
	if got, want := f.impact(f.pay, 0, f.c), "2026-04 from 2026-01-01 2/2 net -269000 cost 0; 2026-09 from 2026-09-01 2/2 net -269000 cost 280000"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if got := f.impact(f.pay, 0, other); got != "" {
		t.Errorf("no closed payroll: %s", got)
	}
	views := f.auditCount("hrm.payroll_lines_viewed")
	v, err := f.hrm.PolicyImpactPeople(f.pay, 0, f.c, "2026-09")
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
		_, err := f.hrm.PolicyImpactPeople(f.pay, 0, f.c, month)
		wantErr(t, err, "not_found")
	}
	_, err = f.hrm.PolicyImpactPeople(f.pay, 0, other, "2026-04")
	wantErr(t, err, "not_found")

	// What was closed stays, and what the preview said is what approving brings.
	if now := f.lines(id); now[0].Net != kept[0].Net || f.payrollDoc(id).Status != "posted" {
		t.Error("the preview changed the payroll")
	}
	u := f.policy(f.pay).Update
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: u.Digest, Decision: "approve"}))
	f.timesheet(f.a, "2026-09", map[int64][]string{f.emp: full("2026-09"), low: full("2026-09")})
	for _, l := range f.lines(f.payroll("2026-09")) {
		i := slices.IndexFunc(v.People, func(p hrm.ImpactPerson) bool { return p.EmployeeID == l.EmployeeID })
		if p := v.People[i]; p.NewNet != l.Net || p.NewCost != l.Cost {
			t.Errorf("%s: previewed %d and %d, computed %d and %d", p.Code, p.NewNet, p.NewCost, l.Net, l.Cost)
		}
	}
	if got := f.impact(f.pay, 0, f.c); got != "not_found" {
		t.Errorf("once approved: %s", got)
	}
}

// A change of who a fund applies to shows as one, and someone the new rules cannot price is told
// apart instead of hiding everyone else.
func TestPolicyImpactOfRules(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	low := f.hire("LOW", f.a, "2026-01-05", 6_000_000)
	f.close(f.c, "2026-04", map[int64]map[int64][]string{f.a: {f.emp: full("2026-04"), low: full("2026-04")}})
	under := pay.Condition{Amount: "vn.insured", Op: "<", Value: "10000000"}
	ship := func(when ...pay.Condition) {
		f.hrm.Ship(next(t, func(b *pay.Bundle) {
			b.Facts = append(slices.Clone(b.Facts), pay.Fact{ID: "vn.years", Names: map[string]string{"vi": "Số năm"}, Kind: pay.NumberFact, Owner: pay.OfPerson})
			ui := slices.IndexFunc(b.Elements, func(e pay.Element) bool { return e.ID == "vn.ui" })
			b.Elements[ui].Who = slices.Insert(slices.Clone(b.Elements[ui].Who), 0, pay.Rule{ID: "little", When: when, Coverage: pay.NotCovered})
		}))
	}
	ship(under)
	if got, want := f.impact(f.pay, 0, f.c), "2026-04 from 2026-01-01 1/2 net 60000 cost -60000"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	v, err := f.hrm.PolicyImpactPeople(f.pay, 0, f.c, "2026-04")
	f.check(err)
	if len(v.People) != 1 || v.People[0].EmployeeID != low || !slices.Equal(v.People[0].Coverage, []hrm.CoverageChange{{Element: "vn.ui", Name: "BHTN", Old: "covered", New: "not_covered"}}) {
		t.Errorf("people %+v", v.People)
	}
	ship(under, pay.Condition{Fact: "vn.years", Op: ">", Value: "1"})
	if got, want := f.impact(f.pay, 0, f.c), "2026-04 from 2026-01-01 0/2 net 0 cost 0 unpriced 1"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if v, err = f.hrm.PolicyImpactPeople(f.pay, 0, f.c, "2026-04"); err != nil || len(v.People) != 1 || v.People[0].Problem == nil || v.People[0].Problem.Code != "fact_missing" || v.People[0].Problem.Key != "years" || deref(v.People[0].Problem.Name) != "Số năm" {
		t.Errorf("people %+v, %v", v.People, err)
	}
	// A rule that starts within a month leaves that month without a payroll.
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		b.Params = append(b.Params, pay.Param{ID: "vn.ui_employee", Kind: pay.Rate, From: "2026-08-15", Value: "0.02"})
	}))
	if got, want := f.impact(f.pay, 0, f.c), "2026-08 from 2026-08-15 0/0 net 0 cost 0 policy_changes_within_period ui_employee"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// Draft a value, see what it does, approve it, compute the month, post: what was previewed is what
// is paid, to the đồng, and the payroll keeps the rules it was paid by whatever comes after.
func TestPolicyFromDraftToPayroll(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"line", "total"} {
		t.Run(mode, func(t *testing.T) {
			f := newReportFixture(t)
			f.check(f.core.Setting.SetFor(f.admin, f.c, setting.Rounding, mode))
			f.contract(f.emp, sample{salary: 22_345_678}, "2026-01-01", "2026-12-31")
			days := map[int64][]string{f.emp: full("2026-04")}
			next := map[int64][]string{f.emp: full("2026-05")}
			for i, salary := range []int64{6_111_111, 31_999_999, 61_234_567} {
				id := f.hire(fmt.Sprintf("D%d", i), f.a, "2026-01-05", salary)
				days[id], next[id] = full("2026-04"), full("2026-05")
			}
			f.close(f.c, "2026-04", map[int64]map[int64][]string{f.a: days})

			change := must(t)(f.hrm.ProposePolicyChange(f.pay, law("ui_employee", "2026-05-01", "0.0175")))
			other := must(t)(f.hrm.ProposePolicyChange(f.pay, law("hi_employer", "2026-05-01", "0.0333")))
			v, err := f.hrm.PolicyImpactPeople(f.pay, change, f.c, "2026-05")
			f.check(err)
			if len(v.People) != 4 {
				t.Fatalf("people %+v", v.People)
			}
			if got := f.impact(f.pay, change, f.c); !strings.HasPrefix(got, "2026-05 from 2026-05-01 4/4 net -") || !strings.HasSuffix(got, " cost 0") {
				t.Errorf("%s", got) // the other change, waiting too, is not in it
			}
			for _, p := range v.People {
				for _, i := range p.Items {
					if i.Code == "vn.hi" {
						t.Errorf("%s: %+v is of the other change", p.Code, i)
					}
				}
			}
			f.check(f.hrm.DecidePolicyChange(f.approver(), change, approve))
			f.check(f.hrm.DecidePolicyChange(f.approver(), other, hrm.PolicyDecision{Decision: "reject", Reason: "x"}))
			if got := f.impact(f.pay, change, f.c); got != "not_found" {
				t.Errorf("once decided: %s", got)
			}

			f.timesheet(f.a, "2026-05", next)
			id := f.payroll("2026-05")
			compare := func(when string) {
				t.Helper()
				for _, l := range f.lines(id) {
					p := v.People[slices.IndexFunc(v.People, func(p hrm.ImpactPerson) bool { return p.EmployeeID == l.EmployeeID })]
					if p.NewNet != l.Net || p.NewCost != l.Cost {
						t.Errorf("%s, %s: previewed %d and %d, paid %d and %d", when, p.Code, p.NewNet, p.NewCost, l.Net, l.Cost)
					}
					for _, i := range p.Items {
						if got := l.Of(i.Code, i.Class); got != i.New {
							t.Errorf("%s, %s, %s %s: previewed %d, paid %d", when, p.Code, i.Code, i.Class, i.New, got)
						}
					}
				}
			}
			compare("computed")
			f.check(f.send(id))
			kept, raw := f.snapshot(id)
			own := slices.IndexFunc(kept.Resolved.Params, func(p struct{ ID, From, Value string }) bool { return p.ID == "vn.ui_employee" })
			if p := kept.Resolved.Params[own]; p.From != "2026-05-01" || p.Value != "0.0175" || len(kept.Overrides) != 1 || kept.Overrides[0].ID != "vn.ui_employee" || kept.Overrides[0].By == nil {
				t.Errorf("snapshot %+v, own %+v", p, kept.Overrides)
			}
			// Another value later touches neither what was paid nor what it was paid by.
			f.change("ui_employee", "2026-06-01", "0.03")
			compare("posted")
			if _, now := f.snapshot(id); string(now) != string(raw) {
				t.Error("the snapshot changed")
			}
		})
	}
}

// Who may not see pay gets no amount at all, and no count of one or two. A sum over many people is
// no protection: the test sets two of them against each other and finds the newcomer's pay.
func TestPolicyImpactKeepsPayPrivate(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	days := map[int64][]string{f.emp: nil}
	for _, code := range []string{"P2", "P3"} {
		days[f.hire(code, f.a, "2026-01-05", 6_000_000)] = nil
	}
	closed := func(month string) {
		t.Helper()
		for id := range days {
			days[id] = full(month)
		}
		f.close(f.c, month, map[int64]map[int64][]string{f.a: days})
	}
	closed("2026-04")
	boss := f.approver()
	// leaves takes whoever is insured on more or less than ten million out of a fund.
	leaves := func(id, op string) func(*pay.Bundle) {
		return func(b *pay.Bundle) {
			element := slices.IndexFunc(b.Elements, func(e pay.Element) bool { return e.ID == id })
			b.Elements[element].Who = slices.Insert(slices.Clone(b.Elements[element].Who), 0,
				pay.Rule{ID: "some", When: []pay.Condition{{Amount: "vn.insured", Op: op, Value: "10000000"}}, Coverage: pay.NotCovered})
		}
	}
	for _, c := range []struct {
		name, want string
		change     func(*pay.Bundle)
	}{
		{"everyone", "3/3", func(b *pay.Bundle) { set(b, "vn.ui_employer", "0.02") }},
		{"nobody", "0/3", func(b *pay.Bundle) { set(b, "vn.ot_hours_per_day", "9") }},
		{"one", "few/3", leaves("vn.hi", ">")},
		{"two", "few/3", leaves("vn.hi", "<")},
		{"one amount among three", "3/3", func(b *pay.Bundle) {
			set(b, "vn.ui_employee", "0.02")
			leaves("vn.ui", ">")(b)
		}},
	} {
		f.hrm.Ship(next(t, c.change))
		if got, want := f.impact(boss, 0, f.c), "2026-04 from 2026-01-01 "+c.want+" net hidden cost hidden"; got != want {
			t.Errorf("%s: got %s, want %s", c.name, got, want)
		}
		if got := f.impact(f.pay, 0, f.c); strings.Contains(got, "hidden") || strings.Contains(got, "few") {
			t.Errorf("%s, to who may see pay: %s", c.name, got)
		}
	}
	// Before and after a month closes: each sum is of three people or more, their difference of one.
	f.hrm.Ship(next(t, func(b *pay.Bundle) { set(b, "vn.ui_employer", "0.02") }))
	sums := func(ctx context.Context) *int64 {
		v, err := f.hrm.PolicyImpact(ctx, 0)
		f.check(err)
		return v.LegalEntities[0].Months[0].CostChange
	}
	before, hidden := sums(f.pay), sums(boss)
	u := f.policy(f.pay).Update
	f.check(f.hrm.DecidePolicyUpdate(boss, hrm.PolicyUpdateDecision{Digest: u.Digest, Decision: "defer", Reason: "x", Until: str("2099-01-01")}))
	days[f.hire("NEW", f.a, "2026-05-01", 15_000_000)] = nil
	closed("2026-05")
	if after := sums(f.pay); *after-*before != 150_000 {
		t.Errorf("the attack finds %d, not 1%% of 15,000,000", *after-*before)
	}
	if hidden != nil || sums(boss) != nil {
		t.Error("who may not see pay can make it")
	}

	// An administrator may propose values without the right to see pay. Of their own they get no
	// count, not even zero: caps tried one after another would tell the highest pay.
	for cap, approver := range map[string]string{"15": "0/4", "7": "few/4", "1": "4/4"} {
		id := must(t)(f.hrm.ProposePolicyChange(f.admin, law("insurance_cap_multiplier", "2026-07-01", cap)))
		if got, want := f.impact(f.admin, id, f.c), "2026-07 from 2026-07-01 few/4 net hidden cost hidden"; got != want {
			t.Errorf("cap %s, to who proposed it: got %s, want %s", cap, got, want)
		}
		if got, want := f.impact(boss, id, f.c), "2026-07 from 2026-07-01 "+approver+" net hidden cost hidden"; got != want {
			t.Errorf("cap %s, to who decides: got %s, want %s", cap, got, want)
		}
		f.check(f.hrm.DecidePolicyChange(boss, id, hrm.PolicyDecision{Decision: "reject", Reason: "x"}))
	}

	_, err := f.hrm.PolicyImpactPeople(boss, 0, f.c, "2026-05")
	wantErr(t, err, "forbidden")
	if got := f.impact(f.hr, 0, f.c); got != "forbidden" {
		t.Errorf("without a policy permission: %s", got)
	}
	if got := f.impact(f.ctxFor("at_b", "payroll@B"), 0, f.c); got != "not listed" {
		t.Errorf("another unit's: %s", got)
	}
	if got := f.impact(f.pay, 999, f.c); got != "not_found" {
		t.Errorf("no such change: %s", got)
	}
}
