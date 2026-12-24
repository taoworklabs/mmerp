package hrm_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/approval"
	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

const oaCase = "oa_case"

// factFixture is C and C2, each paying one person 20,000,000 a month through 2028.
type factFixture struct {
	*reportFixture
	c2, d2 int64
	people map[int64]int64 // by unit
}

func newFactFixture(t *testing.T) *factFixture {
	f := &factFixture{reportFixture: newReportFixture(t), people: map[int64]int64{}}
	f.c2 = must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{Kind: "company", Name: "C2"}))
	f.d2 = must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{ParentID: &f.c2, Kind: "department", Name: "D2"}))
	for code, unit := range map[string]int64{"P1": f.a, "P2": f.d2} {
		e := employee(code, unit)
		e.HireDate = "2026-12-01"
		id := must(t)(f.hrm.CreateEmployee(f.pay, e))
		f.contract(id, sample{salary: 20_000_000}, "2026-12-01", "2029-12-31")
		f.people[unit] = id
	}
	return f
}

// draft computes a month's payroll of a legal entity whose one unit is unit.
func (f *factFixture) draft(entity, unit int64, month string) int64 {
	f.t.Helper()
	f.timesheet(unit, month, map[int64][]string{f.people[unit]: workdays(month+"-01", lastDay(month))})
	p, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{LegalEntityID: entity, Month: month, PayDate: lastDay(month)})
	f.check(err)
	f.wantJob(p.JobID, "completed")
	return p.ID
}

func (f *factFixture) answer(option string, date *string, entities ...int64) error {
	return f.hrm.AnswerLegalEntities(f.pay, hrm.LegalEntityAnswerInput{Key: oaCase, LegalEntityIDs: entities, Option: option, Date: date, Basis: "Giấy chứng nhận đăng ký doanh nghiệp"})
}

func (f *factFixture) entity(ctx context.Context, id int64) hrm.LegalEntityAnswers {
	f.t.Helper()
	q, err := f.hrm.LegalEntityQuestions(ctx)
	f.check(err)
	i := slices.IndexFunc(q.Questions[0].LegalEntities, func(e hrm.LegalEntityAnswers) bool { return e.ID == id })
	if q.Questions[0].Key != oaCase || i < 0 {
		f.t.Fatalf("questions %+v", q)
	}
	return q.Questions[0].LegalEntities[i]
}

// open says what a payroll waits for: status and answer.
func (f *factFixture) open(payroll int64) string {
	f.t.Helper()
	var out []string
	for _, q := range f.payrollDoc(payroll).OpenQuestions {
		out = append(out, strings.TrimSpace(q.Key+" "+q.Status+" "+deref(q.Option)))
	}
	return strings.Join(out, ", ")
}

// From February 2027 the rate of occupational accident insurance turns on a case of Decree
// 424/2026 no data tells. A payroll computes without the answer and is not sent; one of a legal
// entity that has it, or of an earlier month, is.
func TestPayrollNeedsTheCase(t *testing.T) {
	f := newFactFixture(t)
	january := f.draft(f.c, f.a, "2027-01")
	if got := f.open(january); got != "" {
		t.Errorf("January waits for %s", got)
	}
	f.check(f.send(january))
	first, second := f.draft(f.c, f.a, "2027-02"), f.draft(f.c2, f.d2, "2027-02")
	// 17.5% until January, 17.3% from February, of 20,000,000.
	for id, want := range map[int64]int64{january: 3_500_000, first: 3_460_000, second: 3_460_000} {
		if got := f.lines(id)[0].EmployerSocial; got != want {
			t.Errorf("employer's share %d, want %d", got, want)
		}
	}
	for _, id := range []int64{first, second} {
		if got := f.open(id); got != "oa_case unconfirmed" {
			t.Errorf("waits for %q", got)
		}
		wantErr(t, f.send(id), "legal_entity_unconfirmed")
	}
	f.check(f.answer("existing", nil, f.c))
	f.check(f.send(first))
	wantErr(t, f.send(second), "legal_entity_unconfirmed")

	// C's closed payroll shows it was there before the decree. Nothing shows it of C2.
	if c, c2 := f.entity(f.pay, f.c), f.entity(f.pay, f.c2); !c.Known || c2.Known || c.OpenFrom != "2027-03-01" || c2.OpenFrom != "2027-02-01" {
		t.Errorf("C %+v, C2 %+v", c, c2)
	}
	wantErr(t, f.answer("existing", nil, f.c2), "legal_entity_history_unknown")
	wantErr(t, f.answer("existing", nil, f.c, f.c2), "legal_entity_history_unknown")
	if n := len(f.entity(f.pay, f.c).Answers); n != 1 {
		t.Errorf("a refused answer left %d", n)
	}
	wantErr(t, f.answer("existing", str("2027-02-01"), f.c2), "invalid_request")
	f.check(f.answer("existing", str("2020-05-06"), f.c2))
	f.check(f.send(second))

	// 17.5% again from 2028.
	if got := f.lines(f.draft(f.c, f.a, "2028-01"))[0].EmployerSocial; got != 3_500_000 {
		t.Errorf("January 2028: %d", got)
	}
}

// The cases the ordinary rate is not right for hold payrolls up while they last, and only then.
func TestPayrollOfACaseNotServed(t *testing.T) {
	f := newFactFixture(t)
	f.check(f.answer("small_converted", str("2027-02-10"), f.c))
	f.check(f.answer("reduced_decision", str("2028-01-15"), f.c2))
	c, c2 := f.entity(f.pay, f.c).Answers[0], f.entity(f.pay, f.c2).Answers[0]
	if c.From != "2027-02-01" || deref(c.UnservedFrom) != "2027-02-01" || deref(c.UnservedTo) != "2028-01-31" || c.ConfirmedBy == "" || c.ConfirmedAt == "" || c.Basis == "" {
		t.Errorf("C: %+v", c)
	}
	if deref(c2.UnservedFrom) != "2028-01-01" || deref(c2.UnservedTo) != "2028-01-15" {
		t.Errorf("C2: %+v", c2)
	}
	for _, x := range []struct {
		entity, unit int64
		month, want  string
	}{
		{f.c, f.a, "2027-02", "small_converted"}, // 0% for twelve months from the month formed in
		{f.c, f.a, "2028-01", "small_converted"},
		{f.c, f.a, "2028-02", ""},
		{f.c2, f.d2, "2027-02", ""}, // the old 0.3% is the ordinary rate of 2027
		{f.c2, f.d2, "2028-01", "reduced_decision"},
		{f.c2, f.d2, "2028-02", ""},
	} {
		id := f.draft(x.entity, x.unit, x.month)
		if x.want == "" {
			if got := f.open(id); got != "" {
				t.Errorf("%s waits for %s", x.month, got)
			}
			f.check(f.send(id))
			continue
		}
		if got := f.open(id); got != "oa_case unserved "+x.want {
			t.Errorf("%s waits for %q", x.month, got)
		}
		wantErr(t, f.send(id), "legal_entity_unserved")
	}
}

// An answer is a new row, from a period still open on; who gave it and on what basis stay.
func TestLegalEntityAnswers(t *testing.T) {
	f := newFactFixture(t)
	f.check(f.send(f.draft(f.c, f.a, "2027-01")))
	f.check(f.send(f.draft(f.c2, f.d2, "2027-01")))
	f.check(f.answer("existing", nil, f.c, f.c2, f.c)) // both known now, at once
	f.check(f.send(f.draft(f.c, f.a, "2027-02")))

	in := hrm.LegalEntityAnswerInput{Key: oaCase, LegalEntityIDs: []int64{f.c}, Option: "reduced_decision", Date: str("2028-06-30"), FromMonth: str("2027-02"), Basis: "Quyết định 12/QĐ"}
	wantErr(t, f.hrm.AnswerLegalEntities(f.pay, in), "invalid_request") // February is closed
	in.FromMonth = str("2027-05")
	f.check(f.hrm.AnswerLegalEntities(f.pay, in))
	e := f.entity(f.pay, f.c)
	if len(e.Answers) != 2 || e.Answers[0].Option != "reduced_decision" || e.Answers[0].From != "2027-05-01" || e.Answers[0].Basis != "Quyết định 12/QĐ" || e.Answers[1].Option != "existing" {
		t.Errorf("answers %+v", e.Answers)
	}
	// Given again for the same period, the later one holds.
	in.Option, in.Date = "existing", nil
	f.check(f.hrm.AnswerLegalEntities(f.pay, in))
	if got := f.open(f.draft(f.c, f.a, "2028-01")); got != "" {
		t.Errorf("January 2028 waits for %s", got)
	}

	for name, bad := range map[string]func(*hrm.LegalEntityAnswerInput){
		"several at once with an exception": func(i *hrm.LegalEntityAnswerInput) {
			i.LegalEntityIDs, i.Option, i.Date = []int64{f.c, f.c2}, "reduced_decision", str("2028-06-30")
		},
		"several at once with one date": func(i *hrm.LegalEntityAnswerInput) { i.LegalEntityIDs, i.Date = []int64{f.c, f.c2}, str("2020-01-01") },
		"an exception without its date": func(i *hrm.LegalEntityAnswerInput) { i.Option = "small_converted" },
		"formed after the last day":     func(i *hrm.LegalEntityAnswerInput) { i.Option, i.Date = "small_converted", str("2031-01-01") },
		"formed before the decree":      func(i *hrm.LegalEntityAnswerInput) { i.Option, i.Date = "formed_later", str("2027-01-31") },
		"no such option":                func(i *hrm.LegalEntityAnswerInput) { i.Option = "other" },
		"no basis":                      func(i *hrm.LegalEntityAnswerInput) { i.Basis = "  " },
		"a period before the question":  func(i *hrm.LegalEntityAnswerInput) { i.LegalEntityIDs, i.FromMonth = []int64{f.c2}, str("2027-01") },
	} {
		i := in
		bad(&i)
		if err := f.hrm.AnswerLegalEntities(f.pay, i); errCode(err) != "invalid_request" {
			t.Errorf("%s: %v", name, err)
		}
	}
	in.Key = "nothing"
	wantErr(t, f.hrm.AnswerLegalEntities(f.pay, in), "not_found")
	in.Key, in.LegalEntityIDs = oaCase, []int64{f.a}
	wantErr(t, f.hrm.AnswerLegalEntities(f.pay, in), "not_a_legal_entity")

	// Only where it covers every legal entity does the permission reach a rate they share.
	one := f.ctxFor("one", "payroll@C")
	in.LegalEntityIDs = []int64{f.c}
	wantErr(t, f.hrm.AnswerLegalEntities(one, in), "forbidden")
	wantErr(t, f.hrm.AnswerLegalEntities(f.approver(), in), "forbidden")
	q, err := f.hrm.LegalEntityQuestions(one)
	f.check(err)
	if le := q.Questions[0].LegalEntities; len(le) != 1 || le[0].ID != f.c || len(q.AllowedActions) != 0 {
		t.Errorf("seen from C: %+v, may %v", le, q.AllowedActions)
	}
	if _, err := f.hrm.LegalEntityQuestions(f.hr); errCode(err) != "forbidden" {
		t.Errorf("without a policy permission: %v", err)
	}
	if n := f.auditCount("hrm.legal_entity_fact_confirmed"); n != 3 {
		t.Errorf("%d answers audited", n)
	}
}

// An answer changed while a payroll waits for approval counts when it is approved.
func TestAnswerChangedWhileWaiting(t *testing.T) {
	f := newFactFixture(t)
	second := f.ctxFor("second", "payroll@*")
	f.check(f.answer("existing", str("2020-05-06"), f.c))
	f.check(f.appr.SaveRule(f.admin, "hrm.payroll", record.Post, approval.RuleInput{
		Flow: approval.Flow{{Step: &approval.StepDef{Approver: approval.Approver{Kind: "role", Product: "hrm", Role: "payroll"}}}}, MaxLevels: 1, FallbackProduct: "hrm", FallbackRole: "payroll",
	}))
	id := f.draft(f.c, f.a, "2027-02")
	f.check(f.send(id))
	if s := f.payrollDoc(id).Status; s != "pending_approval" {
		t.Fatalf("status %s", s)
	}
	doc, err := f.rec.Get(f.admin, payrollRef(id))
	f.check(err)
	f.check(f.answer("small_converted", str("2027-02-10"), f.c))
	if got := f.open(id); got != "oa_case unserved small_converted" {
		t.Errorf("waits for %q", got)
	}
	wantErr(t, f.appr.Approve(second, *doc.ApprovalTicket, 1), "legal_entity_unserved")
	f.check(f.answer("existing", str("2020-05-06"), f.c))
	f.check(f.appr.Approve(second, *doc.ApprovalTicket, 1))
}

// The bundle in force decides what a payroll waits for; the one waiting can be answered already.
func TestQuestionOfABundleNotInForce(t *testing.T) {
	f := newFactFixture(t)
	now := next(t, func(b *pay.Bundle) { b.Revision = "2027-01" })
	old := next(t, func(b *pay.Bundle) {
		b.Revision, b.Questions = "2026-old", nil
		b.Params = slices.DeleteFunc(b.Params, func(p pay.Param) bool { return p.ID == "vn.si_employer" && p.From != "2026-01-01" })
	})
	f.hrm.Ship(old)
	id := f.draft(f.c, f.a, "2027-02")
	f.hrm.Ship(now)
	if got := f.open(id); got != "" {
		t.Errorf("waits for %s", got)
	}
	wantErr(t, f.send(id), "policy_updates_waiting")
	f.check(f.answer("existing", str("2020-05-06"), f.c))
	u := f.policy(f.pay).Update
	if u == nil || !slices.ContainsFunc(u.Changes, func(d hrm.PolicyDiff) bool { return d.Question && d.Key == oaCase && d.EffectiveFrom == "2027-02-01" }) {
		t.Fatalf("update %+v", u)
	}
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: u.Digest, Decision: "approve"}))
	f.check(f.payrollJob(id))
	f.check(f.send(id))
}
