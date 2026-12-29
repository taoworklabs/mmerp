package hrm_test

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/taoworklabs/mmerp/internal/core/approval"
	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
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

// read is the legal entities as someone about to answer sees them now.
func (f *factFixture) read(entities ...int64) []hrm.AnsweredLegalEntity {
	f.t.Helper()
	var out []hrm.AnsweredLegalEntity
	for _, id := range entities {
		out = append(out, hrm.AnsweredLegalEntity{ID: id, Replaces: f.entity(f.pay, id).Last})
	}
	return out
}

func answers(option string, date *string, read []hrm.AnsweredLegalEntity) hrm.LegalEntityAnswerInput {
	return hrm.LegalEntityAnswerInput{Key: oaCase, LegalEntities: read, Option: option, Date: date, Basis: "Giấy chứng nhận đăng ký doanh nghiệp"}
}

func (f *factFixture) answer(option string, date *string, entities ...int64) error {
	f.t.Helper()
	return f.hrm.AnswerLegalEntities(f.pay, answers(option, date, f.read(entities...)))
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
	t.Parallel()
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
	wantErr(t, f.answer("existing", nil, f.c, f.c2), "legal_entity_history_unknown") // C2's is not known
	f.check(f.answer("existing", nil, f.c))
	// The amounts were computed on what someone has said since.
	wantErr(t, f.send(first), "payroll_sources_changed")
	f.check(f.payrollJob(first))
	f.check(f.send(first))
	wantErr(t, f.send(second), "legal_entity_unconfirmed")

	// C's closed payroll shows it was there before the decree. Nothing shows it of C2.
	if c, c2 := f.entity(f.pay, f.c), f.entity(f.pay, f.c2); !c.Known || c2.Known || c.OpenFrom != "2027-03-01" || c2.OpenFrom != "2027-02-01" {
		t.Errorf("C %+v, C2 %+v", c, c2)
	}
	wantErr(t, f.answer("existing", nil, f.c2), "legal_entity_history_unknown")
	if n := len(f.entity(f.pay, f.c).Answers); n != 1 {
		t.Errorf("a refused answer left %d", n)
	}
	wantErr(t, f.answer("existing", str("2027-02-01"), f.c2), "invalid_request")
	f.check(f.answer("existing", str("2020-05-06"), f.c2))
	f.check(f.payrollJob(second))
	f.check(f.send(second))

	// 17.3% to the end of 2027, 17.5% again from 2028.
	for month, want := range map[string]int64{"2027-12": 3_460_000, "2028-01": 3_500_000} {
		id := f.draft(f.c, f.a, month)
		if got := f.lines(id)[0].EmployerSocial; got != want || f.open(id) != "" {
			t.Errorf("%s: %d, waits for %q", month, got, f.open(id))
		}
	}
}

// Every case of Decree 424/2026 is paid at its own rate, the exceptions while they last. The bundle
// before had no rate for these and held their payrolls up.
func TestPayrollOfEachCase(t *testing.T) {
	t.Parallel()
	f := newFactFixture(t)
	old := releasedBundle(t, "2026-12.5")
	f.hrm.Ship(old)
	f.check(f.answer("small_converted", str("2027-02-10"), f.c))
	f.check(f.answer("reduced_decision", str("2028-01-31"), f.c2))
	c, c2 := f.entity(f.pay, f.c).Answers[0], f.entity(f.pay, f.c2).Answers[0]
	if c.From != "2027-02-01" || deref(c.UnservedFrom) != "2027-02-01" || deref(c.UnservedTo) != "2028-01-31" || c.ConfirmedBy == "" || c.ConfirmedAt == "" || c.Basis == "" {
		t.Errorf("C: %+v", c)
	}
	if deref(c2.UnservedFrom) != "2028-01-01" || deref(c2.UnservedTo) != "2028-01-31" {
		t.Errorf("C2: %+v", c2)
	}
	held := f.draft(f.c, f.a, "2027-02")
	if got := f.open(held); got != "oa_case unserved small_converted" {
		t.Errorf("under the bundle before: waits for %q", got)
	}
	wantErr(t, f.send(held), "legal_entity_unserved")

	f.hrm.Ship(next(t, func(b *pay.Bundle) {}))
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: f.policy(f.pay).Update.Digest, Decision: "approve"}))
	f.check(f.payrollJob(held)) // nobody answers again
	f.check(f.send(held))
	if got := f.accident(held); got != 0 {
		t.Errorf("February pays %d", got)
	}
	for _, x := range []struct {
		entity, unit int64
		month        string
		want         int64
	}{
		{f.c, f.a, "2027-03", 0},
		{f.c2, f.d2, "2027-02", 60_000}, // the old 0.3% is the ordinary rate of 2027
		{f.c2, f.d2, "2027-12", 60_000},
		{f.c2, f.d2, "2028-01", 60_000},
		{f.c2, f.d2, "2028-02", 100_000},
	} {
		id := f.draft(x.entity, x.unit, x.month)
		if got := f.accident(id); got != x.want || f.open(id) != "" || f.opens(id) != "" {
			t.Errorf("%s: %d, want %d; waits for %q %q", x.month, got, x.want, f.open(id), f.opens(id))
		}
		f.check(f.send(id))
	}
}

// accident is what the employer pays for occupational accidents, over everyone.
func (f *payrollFixture) accident(payroll int64) (out int64) {
	f.t.Helper()
	for _, l := range f.lines(payroll) {
		out += l.Of(vn.AccidentInsurance, pay.EmployerItem)
	}
	return out
}

// releasedBundle is a revision an installation may still have in force.
func releasedBundle(t *testing.T, revision string) pay.Bundle {
	t.Helper()
	raw, err := os.ReadFile("localisation/vn/released/" + revision + ".json")
	if err != nil {
		t.Fatal(err)
	}
	b, err := pay.Parse(raw, vn.Extension)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// An answer is a new row, from a period still open on; who gave it and on what basis stay.
func TestLegalEntityAnswers(t *testing.T) {
	t.Parallel()
	f := newFactFixture(t)
	f.check(f.send(f.draft(f.c, f.a, "2027-01")))
	f.check(f.send(f.draft(f.c2, f.d2, "2027-01")))
	f.check(f.answer("existing", nil, f.c, f.c2)) // both known now, at once
	f.check(f.send(f.draft(f.c, f.a, "2027-02")))

	in := hrm.LegalEntityAnswerInput{Key: oaCase, LegalEntities: f.read(f.c), Option: "reduced_decision", Date: str("2028-06-30"), FromMonth: str("2027-02"), Basis: "Quyết định 12/QĐ"}
	wantErr(t, f.hrm.AnswerLegalEntities(f.pay, in), "invalid_request") // February is closed
	in.FromMonth = str("2027-05")
	f.check(f.hrm.AnswerLegalEntities(f.pay, in))
	e := f.entity(f.pay, f.c)
	if len(e.Answers) != 2 || e.Answers[0].Option != "reduced_decision" || e.Answers[0].From != "2027-05-01" || e.Answers[0].Basis != "Quyết định 12/QĐ" || e.Answers[1].Option != "existing" {
		t.Errorf("answers %+v", e.Answers)
	}
	// Given again for the same period, the later one holds.
	wantErr(t, f.hrm.AnswerLegalEntities(f.pay, in), "legal_entity_answered") // by the one just given
	in.Option, in.Date, in.LegalEntities = "existing", nil, f.read(f.c)
	f.check(f.hrm.AnswerLegalEntities(f.pay, in))
	in.LegalEntities = f.read(f.c)
	if got := f.open(f.draft(f.c, f.a, "2028-01")); got != "" {
		t.Errorf("January 2028 waits for %s", got)
	}

	for name, bad := range map[string]func(*hrm.LegalEntityAnswerInput){
		"several at once with an exception": func(i *hrm.LegalEntityAnswerInput) {
			i.LegalEntities, i.Option, i.Date = f.read(f.c, f.c2), "reduced_decision", str("2028-06-30")
		},
		"several at once with one date": func(i *hrm.LegalEntityAnswerInput) { i.LegalEntities, i.Date = f.read(f.c, f.c2), str("2020-01-01") },
		"an exception without its date": func(i *hrm.LegalEntityAnswerInput) { i.Option = "small_converted" },
		"formed after the last day":     func(i *hrm.LegalEntityAnswerInput) { i.Option, i.Date = "small_converted", str("2031-01-01") },
		"formed before the decree":      func(i *hrm.LegalEntityAnswerInput) { i.Option, i.Date = "formed_later", str("2027-01-31") },
		"one named twice":               func(i *hrm.LegalEntityAnswerInput) { i.LegalEntities = f.read(f.c, f.c) },
		"no such option":                func(i *hrm.LegalEntityAnswerInput) { i.Option = "other" },
		"no basis":                      func(i *hrm.LegalEntityAnswerInput) { i.Basis = "  " },
		"a period before the question":  func(i *hrm.LegalEntityAnswerInput) { i.LegalEntities, i.FromMonth = f.read(f.c2), str("2027-01") },
	} {
		i := in
		bad(&i)
		if err := f.hrm.AnswerLegalEntities(f.pay, i); errCode(err) != "invalid_request" {
			t.Errorf("%s: %v", name, err)
		}
	}
	in.Key = "nothing"
	wantErr(t, f.hrm.AnswerLegalEntities(f.pay, in), "not_found")
	in.Key, in.LegalEntities = oaCase, []hrm.AnsweredLegalEntity{{ID: f.a}}
	wantErr(t, f.hrm.AnswerLegalEntities(f.pay, in), "not_a_legal_entity")

	// Only where it covers every legal entity does the permission reach a rate they share.
	one := f.ctxFor("one", "payroll@C")
	in.LegalEntities = f.read(f.c)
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
	t.Parallel()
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
	wantErr(t, f.appr.Approve(second, *doc.ApprovalTicket, 1), "payroll_sources_changed")
	f.check(f.answer("existing", str("2020-05-06"), f.c))
	f.check(f.appr.Approve(second, *doc.ApprovalTicket, 1))
}

// beforeDecree makes a bundle that knows nothing of Decree 424/2026.
func beforeDecree(b *pay.Bundle) {
	b.Revision, b.Questions = "2026-old", nil
	b.Params = slices.DeleteFunc(b.Params, func(p pay.Param) bool { return strings.HasPrefix(p.ID, "vn.oa_") && p.From != "2026-01-01" })
	b.Elements = slices.DeleteFunc(b.Elements, func(e pay.Element) bool { return e.From == "2027-02-01" })
	b.Classifications = slices.DeleteFunc(slices.Clone(b.Classifications), func(c pay.Classification) bool { return c.ID == "vn.oa_class" })
	b.Facts = slices.DeleteFunc(slices.Clone(b.Facts), func(f pay.Fact) bool { return f.ID == "months_since_formed" || strings.HasPrefix(f.ID, "insured_peak") })
}

// The bundle in force decides what a payroll waits for; the one waiting can be answered already.
func TestQuestionOfABundleNotInForce(t *testing.T) {
	t.Parallel()
	f := newFactFixture(t)
	now := next(t, func(b *pay.Bundle) { b.Revision = "2027-01" })
	f.hrm.Ship(next(t, beforeDecree))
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

// Someone ticks a list, someone else answers for one of them, then the list is sent: nothing of
// it is recorded, and the answer given meanwhile stays.
func TestAnswersFromAnOldList(t *testing.T) {
	t.Parallel()
	f := newFactFixture(t)
	f.check(f.send(f.draft(f.c, f.a, "2027-01")))
	f.check(f.send(f.draft(f.c2, f.d2, "2027-01")))
	old := f.read(f.c, f.c2)
	f.check(f.answer("reduced_decision", str("2028-06-30"), f.c))
	keeps := func(when string) {
		t.Helper()
		c, c2 := f.entity(f.pay, f.c).Answers, f.entity(f.pay, f.c2).Answers
		if len(c) != 1 || c[0].Option != "reduced_decision" || len(c2) != 0 {
			t.Errorf("%s: C %+v, C2 %+v", when, c, c2)
		}
	}
	wantErr(t, f.hrm.AnswerLegalEntities(f.pay, answers("existing", nil, old)), "legal_entity_answered")
	keeps("the old list")
	// Nor by one who read the answer: several at once never replace one that stands.
	wantErr(t, f.hrm.AnswerLegalEntities(f.pay, answers("existing", nil, f.read(f.c, f.c2))), "legal_entity_answered")
	keeps("the new list")
	// One of the list alone, as read before.
	wantErr(t, f.hrm.AnswerLegalEntities(f.pay, answers("existing", nil, old[:1])), "legal_entity_answered")
	keeps("one of the old list")
	// On purpose, one replaces it.
	f.check(f.hrm.AnswerLegalEntities(f.pay, answers("existing", nil, f.read(f.c))))
}

// Someone's answer is under way when another, read from the same page, comes in: the second waits
// for the first and is refused.
func TestAnswerWhileAnotherIsGiven(t *testing.T) {
	t.Parallel()
	f := newFactFixture(t)
	f.check(f.send(f.draft(f.c, f.a, "2027-01")))
	f.check(f.send(f.draft(f.c2, f.d2, "2027-01")))
	both := f.read(f.c, f.c2)
	second := make(chan error, 1)
	// As far as the first has come: a share of the lock is all it may leave to others.
	f.check(platform.InTx(f.admin, func(ctx context.Context) error {
		for _, q := range []string{
			`SELECT legal_entity_id FROM hrm.payroll_locks WHERE legal_entity_id = $1 FOR SHARE`,
			`INSERT INTO hrm.legal_entity_facts (legal_entity_id, key, value, from_date, basis, confirmed_by)
			 SELECT $1, 'oa_case', '{"option": "reduced_decision", "kind": "until", "date": "2028-06-30"}', '2027-02-01', 'Quyết định 12', min(id) FROM iam.users`,
		} {
			if _, err := platform.DBFrom(ctx).Exec(ctx, q, f.c); err != nil {
				return err
			}
		}
		go func() { second <- f.hrm.AnswerLegalEntities(f.pay, answers("existing", nil, both)) }()
		select {
		case err := <-second:
			return fmt.Errorf("the second did not wait: %v", err)
		case <-time.After(500 * time.Millisecond):
			return nil
		}
	}))
	wantErr(t, <-second, "legal_entity_answered")
	if c, c2 := f.entity(f.pay, f.c).Answers, f.entity(f.pay, f.c2).Answers; len(c) != 1 || c[0].Option != "reduced_decision" || len(c2) != 0 {
		t.Errorf("C %+v, C2 %+v", c, c2)
	}
}

// question ships a bundle that asks the question otherwise and puts it in force.
func (f *factFixture) question(change func(*pay.Question)) {
	f.t.Helper()
	f.hrm.Ship(next(f.t, func(b *pay.Bundle) {
		b.Questions = slices.Clone(b.Questions)
		b.Questions[0].Options = slices.Clone(b.Questions[0].Options)
		change(&b.Questions[0])
	}))
	u := f.policy(f.pay).Update
	if u == nil {
		f.t.Fatal("no update")
	}
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: u.Digest, Decision: "approve"}))
}

// An answer stands under a new bundle while it still answers what is asked; what follows from it
// is the new bundle's to say. Either way it stays in the history as it was given.
func TestAnswerUnderANewBundle(t *testing.T) {
	t.Parallel()
	existing, converted := 0, 3
	for name, c := range map[string]struct {
		option string
		date   *string // none: C's closed January tells
		change func(*pay.Question)
		want   string
	}{
		"nothing it depends on":  {"existing", str("2027-01-20"), func(q *pay.Question) { q.Basis = "Nghị định khác" }, ""},
		"an earlier last day":    {"existing", str("2027-01-20"), func(q *pay.Question) { q.Options[existing].To = "2026-12-31" }, "oa_case outdated existing"},
		"a day still allowed":    {"existing", str("2020-05-06"), func(q *pay.Question) { q.Options[existing].To = "2026-12-31" }, ""},
		"known without its date": {"existing", nil, func(q *pay.Question) { q.Options[existing].To = "2027-01-15" }, ""},
		"no longer known":        {"existing", nil, func(q *pay.Question) { q.Options[existing].To = "2026-12-31" }, "oa_case outdated existing"},
		"a date for everyone":    {"existing", nil, func(q *pay.Question) { q.Options[existing].Usual = false }, "oa_case outdated existing"},
		"another date":           {"existing", str("2020-05-06"), func(q *pay.Question) { q.Options[existing].Date, q.Options[existing].To = pay.Until, "" }, "oa_case outdated existing"},
		"no date at all":         {"existing", str("2020-05-06"), func(q *pay.Question) { q.Options[existing].Date, q.Options[existing].To = "", "" }, "oa_case outdated existing"},
		"another meaning":        {"existing", str("2020-05-06"), func(q *pay.Question) { q.Options[existing].Revision = 1 }, "oa_case outdated existing"},
		"the option is gone":     {"existing", str("2020-05-06"), func(q *pay.Question) { q.Options = q.Options[1:] }, "oa_case outdated existing"},
		// Rates no rule has yet hold its payrolls up again, for as long as it lasts.
		"no rate for it": {"small_converted", str("2027-03-10"), func(q *pay.Question) { q.Options[converted].UnservedFrom = "2027-02-01" }, "oa_case unserved small_converted"},
		"no rate for it, a time": {"small_converted", str("2027-03-10"), func(q *pay.Question) {
			q.Options[converted].UnservedFrom, q.Options[converted].Months = "2027-02-01", 12
		}, "oa_case unserved small_converted"},
		"no rate for it, not yet": {"small_converted", str("2027-03-10"), func(q *pay.Question) { q.Options[converted].UnservedFrom = "2028-01-01" }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFactFixture(t)
			if c.date == nil {
				f.check(f.send(f.draft(f.c, f.a, "2027-01")))
			}
			f.check(f.answer(c.option, c.date, f.c))
			id := f.draft(f.c, f.a, "2027-03")
			before := f.entity(f.pay, f.c).Answers[0]
			f.question(c.change)
			if got := f.open(id); got != c.want {
				t.Errorf("waits for %q, want %q", got, c.want)
			}
			f.check(f.payrollJob(id))
			code := map[string]string{"": "", "oa_case outdated " + c.option: "legal_entity_outdated", "oa_case unserved " + c.option: "legal_entity_unserved"}[c.want]
			if err := f.send(id); errCode(err) != code {
				t.Errorf("sent: %v, want %q", err, code)
			}
			after := f.entity(f.pay, f.c).Answers[0]
			if after.Outdated != (code == "legal_entity_outdated") || after.Option != before.Option || deref(after.Date) != deref(before.Date) || after.DateKind != before.DateKind || after.Basis != before.Basis {
				t.Errorf("history %+v, was %+v", after, before)
			}
		})
	}
}

// Answers a new bundle outdated can be given again for several at once; what stands cannot.
func TestAnswersGivenAgain(t *testing.T) {
	t.Parallel()
	f := newFactFixture(t)
	f.check(f.send(f.draft(f.c, f.a, "2027-01")))
	f.check(f.send(f.draft(f.c2, f.d2, "2027-01")))
	f.check(f.answer("existing", nil, f.c, f.c2))
	f.question(func(q *pay.Question) { q.Options[0].Revision = 1 })
	f.check(f.answer("existing", nil, f.c, f.c2))
	if e := f.entity(f.pay, f.c); len(e.Answers) != 2 || e.Answers[0].Outdated || !e.Answers[1].Outdated {
		t.Errorf("answers %+v", e.Answers)
	}
	wantErr(t, f.answer("existing", nil, f.c, f.c2), "legal_entity_answered")
}

// A bundle that only asks otherwise holds up the payrolls it asks about until it is decided on.
func TestPayrollWaitsForAQuestion(t *testing.T) {
	t.Parallel()
	f := newFactFixture(t)
	f.check(f.answer("existing", str("2020-05-06"), f.c))
	january, february := f.draft(f.c, f.a, "2027-01"), f.draft(f.c, f.a, "2027-02")
	ship := func(change func(*pay.Question)) {
		f.hrm.Ship(next(t, func(b *pay.Bundle) {
			b.Questions = slices.Clone(b.Questions)
			b.Questions[0].Options = slices.Clone(b.Questions[0].Options)
			change(&b.Questions[0])
		}))
	}
	ship(func(q *pay.Question) { q.Basis = "Trích dẫn khác" })
	if u := f.payrollDoc(february).PolicyUpdates; len(u) != 0 {
		t.Errorf("another citation holds it up: %+v", u)
	}
	ship(func(q *pay.Question) { q.Options[0].To = "2026-12-31" })
	if u := f.payrollDoc(january).PolicyUpdates; len(u) != 0 {
		t.Errorf("January is not asked about: %+v", u)
	}
	wantErr(t, f.send(february), "policy_updates_waiting")
	f.check(f.send(january))
}

// An organisation with a value of its own: the new rates wait until it settles that value, its
// own then counts, and a legal entity in an exception still pays the rate of that.
func TestCaseUnderAnOwnValue(t *testing.T) {
	t.Parallel()
	f := newFactFixture(t)
	f.hrm.Ship(next(t, beforeDecree))
	f.change("oa_employer", "2026-01-01", "0.003")
	f.hrm.Ship(next(t, func(*pay.Bundle) {}))
	u := f.policy(f.pay).Update
	approveIt := func() error {
		return f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: u.Digest, Decision: "approve"})
	}
	if len(u.Conflicts) != 2 {
		t.Fatalf("conflicts %+v", u.Conflicts)
	}
	wantErr(t, approveIt(), "policy_update_conflicts")
	f.change("oa_employer", "2027-02-01", "0.003")
	f.change("oa_employer", "2028-01-01", "0.005")
	f.check(approveIt())
	f.change("oa_employer", "2027-02-01", "0.004")
	id := f.draft(f.c, f.a, "2027-02")
	if got := f.lines(id)[0].EmployerSocial; got != 3_480_000 {
		t.Errorf("own 0.4%%: %d", got)
	}
	wantErr(t, f.send(id), "legal_entity_unconfirmed")
	f.check(f.answer("small_converted", str("2027-02-10"), f.c))
	f.check(f.payrollJob(id))
	if got := f.accident(id); got != 0 {
		t.Errorf("an exception under the own rate: %d", got)
	}
	f.check(f.send(id))
}
