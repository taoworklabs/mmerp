package hrm_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// law is a change that follows a new legal document.
func law(key, from, value string) hrm.NewPolicyChange {
	return hrm.NewPolicyChange{Key: key, EffectiveFrom: from, Kind: "statutory_update", Content: hrm.PolicyContent{Value: &value},
		Document: "Nghị định 1/2026/NĐ-CP", PromulgatedOn: str("2026-01-02")}
}

func back(key, from string) hrm.NewPolicyChange {
	return hrm.NewPolicyChange{Key: key, EffectiveFrom: from, Kind: "return"}
}

var approve = hrm.PolicyDecision{Decision: "approve"}

func (f *payrollFixture) approver() context.Context {
	if f.boss == nil {
		f.boss = f.ctxFor("boss", "policy_approver@*")
	}
	return f.boss
}

// change puts a value in force: proposed by payroll, approved by someone else.
func (f *payrollFixture) change(key, from, value string) {
	f.t.Helper()
	f.approved(law(key, from, value))
}

func (f *payrollFixture) approved(c hrm.NewPolicyChange) {
	f.t.Helper()
	id, err := f.hrm.ProposePolicyChange(f.pay, c)
	f.check(err)
	f.check(f.hrm.DecidePolicyChange(f.approver(), id, approve))
}

func (f *payrollFixture) policy(ctx context.Context) hrm.Policy {
	f.t.Helper()
	p, err := f.hrm.Policy(ctx)
	f.check(err)
	return p
}

// value reads one version: its number, where it is from and what the bundle says.
func (f *payrollFixture) value(key, from string) string {
	f.t.Helper()
	for _, v := range f.policy(f.pay).Values {
		if v.Key == key && v.EffectiveFrom == from {
			out := deref(v.Content.Value) + " " + v.Source
			if v.Bundle != nil {
				out += " over " + deref(v.Bundle.Value)
			}
			return out
		}
	}
	return ""
}

// One person proposes, another decides; nothing changes in between.
func TestPolicyTakesTwoPeople(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	both := f.ctxFor("both", "payroll@*", "policy_approver@*")
	id, err := f.hrm.ProposePolicyChange(both, law("si_employee", "2026-01-01", "0.09"))
	f.check(err)
	if got := f.value("si_employee", "2026-01-01"); got != "0.08 bundle" {
		t.Fatalf("in force before anyone approved: %s", got)
	}
	// Holding both permissions is still one person.
	for _, d := range []hrm.PolicyDecision{approve, {Decision: "reject", Reason: "x"}, {Decision: "defer", Reason: "x", Until: str("2099-01-01")}} {
		wantErr(t, f.hrm.DecidePolicyChange(both, id, d), "policy_own_change")
	}
	wantErr(t, f.hrm.DecidePolicyChange(f.pay, id, approve), "forbidden")
	wantErr(t, f.hrm.WithdrawPolicyChange(f.pay, id), "forbidden")
	_, err = f.hrm.ProposePolicyChange(f.approver(), law("si_employee", "2026-01-01", "0.09"))
	wantErr(t, err, "forbidden")
	// A grant at one legal entity does not reach a value every one of them uses.
	one := f.ctxFor("one", "payroll@A")
	_, err = f.hrm.ProposePolicyChange(one, law("si_employee", "2026-01-01", "0.09"))
	wantErr(t, err, "forbidden")

	waiting := func(ctx context.Context) []string {
		p := f.policy(ctx)
		if len(p.Waiting) != 1 || *p.Waiting[0].Current.Value != "0.08" || *p.Waiting[0].Content.Value != "0.09" || deref(p.Waiting[0].CreatedBy) == "" {
			t.Fatalf("waiting %+v", p.Waiting)
		}
		return p.Waiting[0].AllowedActions
	}
	if a := waiting(both); !slices.Equal(a, []string{"withdraw"}) {
		t.Errorf("its author may %v", a)
	}
	if a := waiting(f.approver()); !slices.Equal(a, []string{"approve", "reject", "defer"}) {
		t.Errorf("an approver may %v", a)
	}
	if a := waiting(one); len(a) != 0 {
		t.Errorf("payroll of one unit may %v", a)
	}
	// Proposals name people and quote their reasons: not for everyone signed in.
	nobody := f.ctxFor("nobody", "hr@*")
	_, err = f.hrm.Policy(nobody)
	wantErr(t, err, "forbidden")
	_, err = f.hrm.PolicyHistory(nobody, "si_employee")
	wantErr(t, err, "forbidden")
	_, err = f.hrm.ProposePolicyChange(f.pay, law("si_employee", "2026-01-01", "0.1"))
	wantErr(t, err, "policy_change_waiting")

	f.check(f.hrm.DecidePolicyChange(f.approver(), id, approve))
	if got := f.value("si_employee", "2026-01-01"); got != "0.09 own over 0.08" {
		t.Errorf("approved: %s", got)
	}
	wantErr(t, f.hrm.DecidePolicyChange(f.approver(), id, approve), "policy_change_decided")
	wantErr(t, f.hrm.WithdrawPolicyChange(both, id), "policy_change_decided")
	// The database holds the rule too.
	if _, err := f.system.Exec(f.admin, `UPDATE hrm.policy_changes SET decided_by = created_by`); err == nil {
		t.Error("the database let one person propose and decide")
	}
}

// Rejecting keeps the value and the reason; withdrawing leaves nothing but the audit.
func TestPolicyRejectAndWithdraw(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	id := must(t)(f.hrm.ProposePolicyChange(f.pay, law("personal_deduction", "2027-01-01", "17000000")))
	wantErr(t, f.hrm.DecidePolicyChange(f.approver(), id, hrm.PolicyDecision{Decision: "reject", Reason: " "}), "policy_reason_required")
	f.check(f.hrm.DecidePolicyChange(f.approver(), id, hrm.PolicyDecision{Decision: "reject", Reason: "Chưa ban hành"}))
	id = must(t)(f.hrm.ProposePolicyChange(f.pay, law("personal_deduction", "2027-01-01", "18000000")))
	f.check(f.hrm.WithdrawPolicyChange(f.pay, id))
	if got := f.value("personal_deduction", "2027-01-01"); got != "" || len(f.policy(f.pay).Waiting) != 0 {
		t.Errorf("left behind: %q", got)
	}
	h, err := f.hrm.PolicyHistory(f.pay, "personal_deduction")
	if err != nil || len(h) != 1 || h[0].Status != "rejected" || deref(h[0].DecisionNote) != "Chưa ban hành" || deref(h[0].DecidedBy) == "" {
		t.Errorf("history %+v (%v)", h, err)
	}
	for action, n := range map[string]int{"hrm.policy_change_proposed": 2, "hrm.policy_change_rejected": 1, "hrm.policy_change_withdrawn": 1} {
		if got := f.auditCount(action); got != n {
			t.Errorf("%s audited %d times", action, got)
		}
	}
}

// Each approved value replaces the one before it; going back drops the company's own.
func TestPolicyReplaceAndReturn(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	_, err := f.hrm.ProposePolicyChange(f.pay, back("hi_employee", "2026-01-01"))
	wantErr(t, err, "policy_nothing_own")
	f.change("hi_employee", "2026-01-01", "0.02")
	f.change("hi_employee", "2026-01-01", "0.015")
	// Equal to the bundle and still the company's.
	if got := f.value("hi_employee", "2026-01-01"); got != "0.015 own over 0.015" {
		t.Errorf("own value: %s", got)
	}
	f.approved(back("hi_employee", "2026-01-01"))
	if got := f.value("hi_employee", "2026-01-01"); got != "0.015 bundle" {
		t.Errorf("after going back: %s", got)
	}
	// A date only the company had goes away with its value.
	f.change("hi_employee", "2026-09-01", "0.03")
	f.approved(back("hi_employee", "2026-09-01"))
	if got := f.value("hi_employee", "2026-09-01"); got != "" {
		t.Errorf("a version of no one: %s", got)
	}
	h, err := f.hrm.PolicyHistory(f.pay, "hi_employee")
	f.check(err)
	var told []string
	for _, c := range h {
		told = append(told, c.EffectiveFrom+" "+deref(c.Kind)+" "+c.Status)
	}
	if !slices.Equal(told, []string{"2026-09-01 return approved", "2026-09-01 statutory_update replaced",
		"2026-01-01 return approved", "2026-01-01 statutory_update replaced", "2026-01-01 statutory_update replaced"}) {
		t.Errorf("history %v", told)
	}
}

func TestPolicyRefuses(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	steps := func(b ...hrm.PolicyBracket) hrm.NewPolicyChange {
		c := law("pit_brackets", "2027-01-01", "")
		c.Content = hrm.PolicyContent{Brackets: b}
		return c
	}
	with := func(c hrm.NewPolicyChange, change func(*hrm.NewPolicyChange)) hrm.NewPolicyChange {
		change(&c)
		return c
	}
	good := law("si_employee", "2027-01-01", "0.09")
	for name, c := range map[string]struct {
		in   hrm.NewPolicyChange
		code string
	}{
		"unknown value":           {law("nope", "2027-01-01", "1"), "not_found"},
		"exponent":                {law("base_salary", "2027-01-01", "1e9"), "invalid_policy_value"},
		"negative":                {law("base_salary", "2027-01-01", "-1"), "invalid_policy_value"},
		"rate above 1":            {law("si_employee", "2027-01-01", "8"), "invalid_policy_value"},
		"number for a schedule":   {law("pit_brackets", "2027-01-01", "0.1"), "invalid_policy_value"},
		"schedule for a number":   {with(good, func(c *hrm.NewPolicyChange) { c.Content = steps(hrm.PolicyBracket{Rate: "0.1"}).Content }), "invalid_policy_value"},
		"steps that fall":         {steps(hrm.PolicyBracket{Upper: str("10"), Rate: "0.1"}, hrm.PolicyBracket{Upper: str("5"), Rate: "0.2"}, hrm.PolicyBracket{Rate: "0.3"}), "invalid_policy_value"},
		"no last step":            {steps(hrm.PolicyBracket{Upper: str("10"), Rate: "0.1"}), "invalid_policy_value"},
		"law without a document":  {with(good, func(c *hrm.NewPolicyChange) { c.Document = " " }), "policy_basis_required"},
		"law without a date":      {with(good, func(c *hrm.NewPolicyChange) { c.PromulgatedOn = nil }), "policy_basis_required"},
		"correction without what": {with(good, func(c *hrm.NewPolicyChange) { c.Kind = "bundle_correction" }), "policy_basis_required"},
	} {
		if _, err := f.hrm.ProposePolicyChange(f.pay, c.in); errCode(err) != c.code {
			t.Errorf("%s: %v, want %s", name, err, c.code)
		}
	}
	f.approved(steps(hrm.PolicyBracket{Upper: str("10000000"), Rate: "0.05"}, hrm.PolicyBracket{Rate: "0.1"}))

	// The July base salary covers July onward; closing August freezes it, not the January one.
	f.closePeriod("2026-08-01", "2026-08-31", must(t)(f.hrm.CreateTimesheet(f.hr, hrm.NewTimesheet{OrgUnitID: f.a, Month: "2026-08"})))
	_, err := f.hrm.ProposePolicyChange(f.pay, law("base_salary", "2026-07-01", "2600000"))
	wantErr(t, err, "payroll_period_closed")
	f.change("base_salary", "2026-01-01", "2340000")
	// Closed between the proposal and the decision.
	id := must(t)(f.hrm.ProposePolicyChange(f.pay, law("base_salary", "2026-09-01", "2600000")))
	f.closePeriod("2026-09-01", "2026-09-30", must(t)(f.hrm.CreateTimesheet(f.hr, hrm.NewTimesheet{OrgUnitID: f.a, Month: "2026-09"})))
	wantErr(t, f.hrm.DecidePolicyChange(f.approver(), id, approve), "payroll_period_closed")
}

// A draft is not sent while a change that would move it waits: it is decided, or put off with
// a reason until a day. One that would not move it holds nothing up.
func TestPayrollWaitsForPolicy(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	id := f.payroll("2026-04")
	for _, c := range []hrm.NewPolicyChange{
		law("si_employee", "2026-05-01", "0.09"),          // from the month after
		law("min_wage_region_3", "2026-01-01", "4200000"), // of another region
		law("hi_employee", "2026-01-01", "0.015"),         // the same as now
	} {
		must(t)(f.hrm.ProposePolicyChange(f.pay, c))
	}
	if u := f.payrollDoc(id).PolicyUpdates; len(u) != 0 {
		t.Fatalf("held up by %+v", u)
	}
	change := must(t)(f.hrm.ProposePolicyChange(f.pay, law("ui_employee", "2026-04-01", "0.02")))
	u := f.payrollDoc(id).PolicyUpdates
	if len(u) != 1 || deref(u[0].Key) != "ui_employee" || deref(u[0].EffectiveFrom) != "2026-04-01" {
		t.Fatalf("waits for %+v", u)
	}
	wantErr(t, f.send(id), "policy_updates_waiting")
	// It can still be computed and looked at.
	f.check(f.payrollJob(id))

	until := func(day string) hrm.PolicyDecision {
		return hrm.PolicyDecision{Decision: "defer", Reason: "Chờ hướng dẫn", Until: &day}
	}
	wantErr(t, f.hrm.DecidePolicyChange(f.approver(), change, until("2026-01-01")), "invalid_policy_deferral")
	wantErr(t, f.hrm.DecidePolicyChange(f.approver(), change, hrm.PolicyDecision{Decision: "defer", Until: str("2099-01-01")}), "policy_reason_required")
	f.check(f.hrm.DecidePolicyChange(f.approver(), change, until("2099-01-01")))
	if u := f.payrollDoc(id).PolicyUpdates; len(u) != 0 {
		t.Fatalf("deferred, still waits for %+v", u)
	}
	// Once its day has passed it holds payrolls up again.
	f.exec(`UPDATE hrm.policy_changes SET deferred_until = '2026-01-01' WHERE id = $1`, change)
	wantErr(t, f.send(id), "policy_updates_waiting")
	// Approved, the draft is out of date like after any change of its sources.
	f.check(f.hrm.DecidePolicyChange(f.approver(), change, approve))
	wantErr(t, f.send(id), "payroll_sources_changed")
	f.check(f.payrollJob(id))
	if l := f.lines(id)[0]; l.UnemploymentIns != 440_000 {
		t.Errorf("2%% of 22,000,000: %d", l.UnemploymentIns)
	}
	f.check(f.send(id))
}

// next is the shipped bundle as a later version of the app might bring it.
func next(t *testing.T, change func(*pay.Bundle)) pay.Bundle {
	t.Helper()
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	b.Params, b.Elements = slices.Clone(b.Params), slices.Clone(b.Elements)
	b.Revision = "2027-01"
	change(&b)
	return b
}

// before is next from the rules of 2026-12.7, which taxed everyone by the schedule: for tests that put
// tax rules of their own on them.
func before(t *testing.T, change func(*pay.Bundle)) pay.Bundle {
	t.Helper()
	b := releasedBundle(t, "2026-12.7")
	b.Params, b.Elements = slices.Clone(b.Params), slices.Clone(b.Elements)
	b.Revision = "2027-01"
	change(&b)
	return b
}

func set(b *pay.Bundle, id, value string) {
	for i, p := range b.Params {
		if p.ID == id && p.From == "2026-01-01" {
			b.Params[i].Value = value
		}
	}
}

// A new version of the app brings a bundle; payrolls keep to the old one until someone
// approves it, and are not sent when it would move them.
func TestPolicyUpdate(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	id := f.payroll("2026-04") // records the bundle in force
	shipped := f.policy(f.pay).Revision
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		set(b, "vn.ui_employee", "0.02")
		b.Params = append(b.Params, pay.Param{ID: "vn.base_salary", Kind: pay.Amount, From: "2027-01-01", Value: "2700000"})
	}))
	p := f.policy(f.pay)
	if p.Revision != shipped || p.Update == nil || p.Update.Revision != "2027-01" || len(p.Update.Changes) != 2 || len(p.Update.Conflicts) != 0 {
		t.Fatalf("policy %s, update %+v", p.Revision, p.Update)
	}
	if got := f.value("ui_employee", "2026-01-01"); got != "0.01 bundle" {
		t.Errorf("in force before anyone approved: %s", got)
	}
	if doc := f.payrollDoc(id); doc.SourcesChanged || len(doc.PolicyUpdates) != 1 || deref(doc.PolicyUpdates[0].Revision) != "2027-01" {
		t.Errorf("draft: changed %v, waits for %+v", doc.SourcesChanged, doc.PolicyUpdates)
	}
	wantErr(t, f.send(id), "policy_updates_waiting")

	decide := func(ctx context.Context, d hrm.PolicyUpdateDecision) error { return f.hrm.DecidePolicyUpdate(ctx, d) }
	digest := p.Update.Digest
	wantErr(t, decide(f.pay, hrm.PolicyUpdateDecision{Digest: digest, Decision: "approve"}), "forbidden")
	wantErr(t, decide(f.approver(), hrm.PolicyUpdateDecision{Digest: "other", Decision: "approve"}), "policy_change_decided")
	f.check(decide(f.approver(), hrm.PolicyUpdateDecision{Digest: digest, Decision: "defer", Reason: "Chờ kế toán", Until: str("2099-01-01")}))
	if doc := f.payrollDoc(id); len(doc.PolicyUpdates) != 0 {
		t.Errorf("deferred, still waits for %+v", doc.PolicyUpdates)
	}
	f.check(decide(f.approver(), hrm.PolicyUpdateDecision{Digest: digest, Decision: "approve"}))
	if p := f.policy(f.pay); p.Revision != "2027-01" || p.Update != nil {
		t.Errorf("after approving: %s, %+v", p.Revision, p.Update)
	}
	if !f.payrollDoc(id).SourcesChanged {
		t.Error("the draft counts as current")
	}
	f.check(f.payrollJob(id))
	if s, _ := f.snapshot(id); s.Bundle.Revision != "2027-01" {
		t.Errorf("computed with %s", s.Bundle.Revision)
	}
	// Going back to the version before is another decision, not a loss.
	b, err := vn.Bundle()
	f.check(err)
	f.hrm.Ship(b)
	if p := f.policy(f.pay); p.Revision != "2027-01" || p.Update == nil || p.Update.Revision != shipped {
		t.Errorf("an older app: %s, %+v", p.Revision, p.Update)
	}
}

// An update that only words things otherwise moves nothing and holds nothing up.
func TestPolicyUpdateOfWords(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	id := f.payroll("2026-04")
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		b.Params[0].Basis = "Another citation"
		b.Elements[0].Names = map[string]string{"vi": "Bảo hiểm xã hội", "en": "SI"}
	}))
	if p := f.policy(f.pay); p.Update == nil || len(p.Update.Changes) != 0 {
		t.Fatalf("update %+v", p.Update)
	}
	f.check(f.send(id))
}

// An update that only has employees state more, with no rule turning on it yet, is shown and
// moves no payroll.
func TestPolicyUpdateOfFacts(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	asks, err := vn.Seeded()
	f.check(err)
	old := asks
	old.Revision, old.Facts = "2026-old", nil
	f.hrm.Ship(old)
	id := f.payroll("2026-04")
	f.hrm.Ship(asks)
	u := f.policy(f.pay).Update
	if u == nil || len(u.Changes) != 4 || deref(u.Changes[1].Name) != "Quốc tịch" || !u.Changes[0].Fact || !u.Changes[3].Fact {
		t.Fatalf("update %+v", u)
	}
	f.check(f.send(id))
}

// An update that asks more of a case shows what it asks by, and holds up the payrolls whose rules
// it changes; the payroll keeps those rules. Until it is approved nothing moves.
func TestPolicyUpdateOfRules(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	old, err := vn.Seeded() // asks nothing of a contract
	f.check(err)
	f.hrm.Ship(old)
	id := f.payroll("2026-04")
	name := func(vi string) map[string]string { return map[string]string{"vi": vi, "en": vi} }
	ship := func(trial, unsettled string) {
		b := old
		b.Revision, b.Elements = "2027-01", slices.Clone(old.Elements)
		var open map[string]string
		if unsettled != "" {
			open = name(unsettled)
		}
		b.Facts = append(slices.Clone(b.Facts), pay.Fact{ID: "relationship", Trial: trial})
		b.Classifications = []pay.Classification{{ID: "vn.contract_class", Names: name("Diện hợp đồng"), Owner: pay.OfEmployment, From: "2026-01-01",
			Values: []pay.Choice{{ID: "service", Names: name("Dịch vụ")}, {ID: "ordinary", Names: name("Thường")}},
			Rules:  []pay.ClassRule{{ID: "service", When: []pay.Condition{{Fact: "relationship", In: []string{"service"}}}, Is: "service"}}, Otherwise: "ordinary"}}
		who := slices.Clone(b.Elements[0].Who)
		b.Elements[0].Who = slices.Insert(who, 0, pay.Rule{ID: "contract", When: []pay.Condition{{Class: "vn.contract_class", In: []string{"service"}}}, Coverage: pay.NotCovered, Unsettled: open})
		f.hrm.Ship(b)
	}
	insured := f.lines(id)[0].SocialInsurance
	ship("employment", "")
	u := f.policy(f.pay).Update
	var changed []string
	for _, d := range u.Changes {
		changed = append(changed, d.Key+" "+deref(d.Name)+" "+d.EffectiveFrom)
	}
	if want := []string{"vn.si BHXH 2026-01-01", "vn.contract_class Diện hợp đồng 2026-01-01", "relationship relationship 2026-01-01"}; !slices.Equal(changed, want) {
		t.Errorf("changes %q", changed)
	}
	wantErr(t, f.send(id), "policy_updates_waiting")
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: u.Digest, Decision: "approve"}))
	f.check(f.payrollJob(id))
	if got := f.lines(id)[0].SocialInsurance; got != insured || insured == 0 {
		t.Errorf("as an employee on trial: %d, was %d", got, insured)
	}
	if _, raw := f.snapshot(id); !strings.Contains(string(raw), `"vn.contract_class"`) || !strings.Contains(string(raw), `"trial"`) {
		t.Error("the payroll does not keep what its rules asked")
	}

	// Worded otherwise it changes nothing; asked otherwise it does.
	ship("employment", "whether it is so")
	if n := len(f.policy(f.pay).Update.Changes); n != 1 {
		t.Errorf("a rule left open: %d changes", n)
	}
	ship("service", "")
	if u := f.policy(f.pay).Update; len(u.Changes) != 1 || u.Changes[0].Key != "relationship" {
		t.Errorf("another trial: %+v", u.Changes)
	}
	wantErr(t, f.send(id), "policy_updates_waiting")
}

// A value of the company's own is never overtaken: it stays where the bundle did not move
// under it, and any other case waits for someone to choose.
func TestPolicyUpdateKeepsOwnValues(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		own, value string
		from       string
		change     func(*pay.Bundle)
		conflicts  int
	}{
		"the bundle did not move":      {"hi_employee", "0.02", "2026-01-01", func(b *pay.Bundle) { set(b, "vn.ui_employee", "0.02") }, 0},
		"the bundle now says the same": {"ui_employee", "0.02", "2026-01-01", func(b *pay.Bundle) { set(b, "vn.ui_employee", "0.02") }, 0},
		"the bundle says another":      {"ui_employee", "0.03", "2026-01-01", func(b *pay.Bundle) { set(b, "vn.ui_employee", "0.02") }, 1},
		"a later version would end it": {"personal_deduction", "16000000", "2026-01-01", func(b *pay.Bundle) {
			b.Params = append(b.Params, pay.Param{ID: "vn.personal_deduction", Kind: pay.Amount, From: "2027-01-01", Value: "17000000"})
		}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			f := newPayrollFixture(t)
			f.change(c.own, c.from, c.value)
			f.hrm.Ship(next(t, c.change))
			u := f.policy(f.pay).Update
			if u == nil || len(u.Conflicts) != c.conflicts {
				t.Fatalf("update %+v", u)
			}
			err := f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: u.Digest, Decision: "approve"})
			if c.conflicts > 0 {
				wantErr(t, err, "policy_update_conflicts")
				return
			}
			f.check(err)
			// Kept as the company's own, equal or not.
			if got := f.value(c.own, c.from); !strings.HasPrefix(got, c.value+" own") {
				t.Errorf("after the update: %s", got)
			}
		})
	}
}

// A conflict is settled by a value of the company's own on the new date, or by dropping the old
// one; a value the bundle ended long ago is no conflict.
func TestPolicyUpdateConflictSettled(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.change("personal_deduction", "2026-01-01", "16000000")
	f.change("base_salary", "2026-01-01", "2400000") // the bundle's July version ended it
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		b.Params = append(b.Params, pay.Param{ID: "vn.personal_deduction", Kind: pay.Amount, From: "2027-01-01", Value: "17000000"},
			pay.Param{ID: "vn.base_salary", Kind: pay.Amount, From: "2027-01-01", Value: "2700000"})
	}))
	u := f.policy(f.pay).Update
	if u == nil || len(u.Conflicts) != 1 || u.Conflicts[0].Key != "personal_deduction" {
		t.Fatalf("update %+v", u)
	}
	f.change("personal_deduction", "2027-01-01", "17000000")
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: u.Digest, Decision: "approve"}))
	if a, b := f.value("personal_deduction", "2026-01-01"), f.value("personal_deduction", "2027-01-01"); a != "16000000 own over 15500000" || b != "17000000 own over 17000000" {
		t.Errorf("after the update: %s, then %s", a, b)
	}
}

// An approval says in the audit what was in force and what replaced it.
func TestPolicyApprovalAudited(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.change("ui_employer", "2026-01-01", "0.02")
	var raw []byte
	f.check(f.system.QueryRow(f.admin, `SELECT data FROM audit.log WHERE action = 'hrm.policy_change_approved'`).Scan(&raw))
	var told struct {
		Key        string
		ProposedBy int64 `json:"proposed_by"`
		Old, New   struct{ Value decimal.Decimal }
	}
	f.check(json.Unmarshal(raw, &told))
	if told.Key != "ui_employer" || told.ProposedBy == 0 || told.Old.Value.String() != "0.01" || told.New.Value.String() != "0.02" {
		t.Errorf("audited %s", raw)
	}
}
