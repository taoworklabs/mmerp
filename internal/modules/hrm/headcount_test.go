package hrm_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// smallFixture is C, an enterprise converted from a household business in February 2027, with people
// on 10,000,000 a month: 0.3% of one is 30,000.
type smallFixture struct {
	*payrollFixture
	people []member
	sheets map[string]int64
}

type member struct {
	id       int64
	from, to string
}

func newSmallFixture(t *testing.T, people int) *smallFixture {
	f := &smallFixture{payrollFixture: newPayrollFixture(t), sheets: map[string]int64{}}
	for range people {
		f.join("2027-02-01", "2029-12-31", nil)
	}
	f.check(f.hrm.AnswerLegalEntities(f.pay, answers("small_converted", str("2027-02-10"), []hrm.AnsweredLegalEntity{{ID: f.c}})))
	return f
}

// join hires someone under a labour contract; previous is the profile they had before.
func (f *smallFixture) join(from, to string, previous *int64) int64 {
	f.t.Helper()
	e := employee(fmt.Sprintf("S%02d", len(f.people)+1), f.a)
	e.HireDate, e.PreviousID = from, previous
	id := must(f.t)(f.hrm.CreateEmployee(f.pay, e))
	f.contract(id, sample{salary: 10_000_000}, from, to)
	f.people = append(f.people, member{id, from, to})
	return id
}

func (f *smallFixture) leave(emp int64, day string) {
	f.t.Helper()
	f.terminate(emp, day, "mutual_agreement", 0)
	for i := range f.people {
		if f.people[i].id == emp {
			f.people[i].to = day
		}
	}
}

// sheet posts a month's timesheet, in place of the one there was: everyone but those absent worked
// each day they were there.
func (f *smallFixture) sheet(month string, absent ...int64) {
	f.t.Helper()
	if id, ok := f.sheets[month]; ok {
		f.check(errOf(f.rec.Transition(f.hr, record.Ref{Type: "hrm.timesheet", ID: id}, 3, record.Cancelled)))
	}
	worked := map[int64][]string{}
	for _, m := range f.people {
		if m.from <= lastDay(month) && m.to >= month+"-01" && !slices.Contains(absent, m.id) {
			worked[m.id] = workdays(max(m.from, month+"-01"), min(m.to, lastDay(month)))
		}
	}
	f.sheets[month] = f.timesheet(f.a, month, worked)
}

// month computes a payroll everyone but those absent worked all of.
func (f *smallFixture) month(month string, absent ...int64) int64 {
	f.t.Helper()
	f.sheet(month, absent...)
	return f.payroll(month)
}

func (f *smallFixture) cancel(payroll int64) {
	f.t.Helper()
	f.check(errOf(f.rec.Transition(f.pay, payrollRef(payroll), f.payrollDoc(payroll).Version, record.Cancelled)))
}

// standing is what a payroll says of its legal entity: people for sure to at most, its classes, the
// months it waits for, and those that came to another rate with what they would cost.
func (f *smallFixture) standing(payroll int64) string {
	f.t.Helper()
	e := f.payrollDoc(payroll).LegalEntity
	if e == nil {
		return "none"
	}
	out := []string{fmt.Sprintf("%d-%d", *e.Least, *e.Most)}
	for _, c := range e.Classes {
		out = append(out, c.Value)
	}
	for _, m := range e.MissingMonths {
		out = append(out, "missing "+m)
	}
	for _, m := range e.ChangedMonths {
		out = append(out, fmt.Sprintf("%s costs %d", m.Month, *m.Cost))
	}
	return strings.Join(out, ", ")
}

func (f *smallFixture) want(payroll, accident int64, standing string) {
	f.t.Helper()
	if a, s := f.accident(payroll), f.standing(payroll); a != accident || s != standing {
		f.t.Errorf("pays %d for accidents, %s; want %d, %s", a, s, accident, standing)
	}
}

// say states a month's count, or that it was put right.
func (f *smallFixture) say(month string, count ...int) error {
	in := hrm.LegalEntityMonthInput{LegalEntityID: f.c, Month: month, Basis: "Mẫu D02-LT đã nộp"}
	if len(count) == 2 {
		in.Least, in.Most = &count[0], &count[1]
	}
	return f.hrm.StateLegalEntityMonth(f.pay, in)
}

func (f *smallFixture) months() string {
	f.t.Helper()
	q, err := f.hrm.LegalEntityQuestions(f.pay)
	f.check(err)
	var out []string
	for _, e := range q.Months {
		for _, m := range e.Months {
			s := m.Month + " " + m.Source
			if m.Most != nil {
				s += fmt.Sprintf(" %d-%d", *m.Least, *m.Most)
			}
			if m.Changed {
				s += " changed"
			}
			out = append(out, s)
		}
	}
	return strings.Join(out, ", ")
}

const zeroRate = "Doanh nghiệp mới từ hợp tác xã, hộ kinh doanh: 0%"

// Ten people are at 0%, the eleventh ends it for the whole of the month they join in, and leaving
// again does not bring it back without the law saying so.
func TestHeadcountEleventhPerson(t *testing.T) {
	t.Parallel()
	f := newSmallFixture(t, 10)
	f.hrm.Ship(releasedBundle(t, "2026-12.7")) // leaves open how the last day's pay is taxed: not what this is about
	february := f.month("2027-02")
	f.want(february, 0, "10-10, "+zeroRate)
	f.check(f.send(february))

	march := f.month("2027-03")
	f.want(march, 0, "10-10, "+zeroRate)
	eleventh := f.join("2027-03-08", "2029-12-31", nil)
	wantErr(t, f.send(march), "payroll_sources_changed")
	f.sheet("2027-03")
	f.check(f.payrollJob(march))
	f.want(march, 330_000, "11-11")
	f.leave(eleventh, "2027-03-31") // the last day still counts
	f.check(f.payrollJob(march))
	f.want(march, 330_000, "11-11")
	f.check(f.send(march))

	april := f.month("2027-04")
	f.want(april, 300_000, "10-10")
	if got := f.opens(april); got != "law vn.oa_class/fell few" {
		t.Errorf("waits for %q", got)
	}
	for _, i := range f.payrollDoc(april).OpenItems {
		if !i.LegalEntity || i.People != nil || i.Note == nil {
			t.Errorf("about the legal entity: %+v", i)
		}
	}
	for _, l := range f.lines(april) {
		if len(l.Coverage) != 0 { // told once, not of each employee
			t.Errorf("%s: %+v", l.EmployeeCode, l.Coverage)
		}
	}
	wantErr(t, f.send(april), "policy_unsettled")
	// Eleven again: over the limit however it is read.
	f.join("2027-04-01", "2029-12-31", nil)
	f.sheet("2027-04")
	f.check(f.payrollJob(april))
	f.want(april, 330_000, "11-11")
	f.check(f.send(april))
}

// One person is one, whatever profiles and payrolls they have in the month, and whoever does no
// work in it, or is insured through another employer, still belongs. The law does not say whether
// these count: only a rate that turns on it waits.
func TestHeadcountCountsPeople(t *testing.T) {
	t.Parallel()
	f := newSmallFixture(t, 10)
	// The tenth left and was hired again within the month.
	tenth := f.people[9].id
	f.leave(tenth, "2027-02-10")
	f.join("2027-02-15", "2029-12-31", &tenth)
	first := f.month("2027-02")
	f.want(first, 0, "10-10, "+zeroRate)
	if n := len(f.lines(first)); n != 11 {
		t.Errorf("%d lines", n)
	}
	f.want(f.payroll("2027-02"), 0, "10-10, "+zeroRate) // a second payroll of the month
	f.check(f.send(first))

	march := f.month("2027-03", f.people[0].id)
	f.want(march, 0, "9-10, "+zeroRate)
	f.check(f.send(march))

	f.check(f.state(f.people[1].id, "insured_elsewhere", "1", "2027-04"))
	april := f.month("2027-04")
	f.want(april, 0, "9-10, "+zeroRate)
	if got := f.opens(april); got != "law vn.union/elsewhere 1" { // of another fund, and one person
		t.Errorf("April waits for %q", got)
	}

	f.join("2027-05-03", "2029-12-31", nil)
	f.month("2027-05")
	f.check(f.say("2027-04", 9, 10))
	may := f.payroll("2027-05")
	f.want(may, 330_000, "10-11")
	if got := f.opens(may); got != "law vn.oa_class/count few, law vn.union/elsewhere 1" {
		t.Errorf("waits for %q", got)
	}
	wantErr(t, f.send(may), "policy_unsettled")

	// Among few people a count tells of one: only who may see what they state gets it.
	blind := f.ctxFor("blind", "payroll@*")
	p, err := f.hrm.Payroll(blind, march)
	f.check(err)
	if e := p.LegalEntity; e == nil || e.Least != nil || e.Most != nil || len(e.Classes) != 1 {
		t.Errorf("to who may not: %+v", e)
	}
	q, err := f.hrm.LegalEntityQuestions(blind)
	f.check(err)
	for _, m := range q.Months[0].Months[:2] {
		if m.Source != "payroll" || m.Least != nil || m.Most != nil || m.PayrollNumber == nil {
			t.Errorf("month to who may not: %+v", m)
		}
	}
}

// Months before mmerp are stated, each with its basis; none is taken for one below the limit.
func TestHeadcountStatedMonths(t *testing.T) {
	t.Parallel()
	f := newSmallFixture(t, 3)
	april := f.month("2027-04")
	f.want(april, 0, "3-3, "+zeroRate+", missing 2027-02, missing 2027-03")
	if got := f.opens(april); got != "fact insured_peak few" {
		t.Errorf("waits for %q", got)
	}
	missing := func(want string) {
		t.Helper()
		err := f.send(april)
		wantErr(t, err, "headcount_missing")
		if e, ok := errors.AsType[*platform.Error](err); !ok || fmt.Sprint(e.Params["months"]) != want {
			t.Errorf("names %v, want %s", err, want)
		}
	}
	missing("[2027-02 2027-03]")
	if got := f.months(); got != "2027-02 missing, 2027-03 missing" {
		t.Errorf("months %s", got)
	}
	f.check(f.say("2027-02", 9, 10))
	missing("[2027-03]")
	f.check(f.say("2027-03", 12, 12))
	f.check(f.say("2027-03", 10, 10)) // the latest holds
	wantErr(t, f.send(april), "payroll_sources_changed")
	f.check(f.payrollJob(april))
	f.want(april, 0, "3-3, "+zeroRate)
	f.check(f.send(april))
	f.month("2027-05")
	if got := f.months(); got != "2027-02 stated 9-10, 2027-03 stated 10-10, 2027-04 payroll 3-3" {
		t.Errorf("months %s", got)
	}

	wantErr(t, f.say("2027-04", 3, 3), "headcount_counted")
	in := hrm.LegalEntityMonthInput{LegalEntityID: f.c, Month: "2027-02", Least: new(1), Most: new(1), Basis: "x"}
	noBasis, half := in, in
	noBasis.Basis, half.Least = " ", nil
	for name, err := range map[string]error{
		"before it was formed":      f.say("2027-01", 3, 3),
		"a month to come":           f.say("2027-05", 3, 3),
		"fewer at most than surely": f.say("2027-02", 5, 4),
		"nothing to put right":      f.say("2027-04"),
		"a month not closed here":   f.say("2027-02"),
		"no basis":                  f.hrm.StateLegalEntityMonth(f.pay, noBasis),
		"half a count":              f.hrm.StateLegalEntityMonth(f.pay, half),
	} {
		if errCode(err) != "invalid_request" {
			t.Errorf("%s: %v", name, err)
		}
	}
	wantErr(t, f.hrm.StateLegalEntityMonth(f.approver(), in), "forbidden")
	wantErr(t, f.hrm.StateLegalEntityMonth(f.ctxFor("one", "payroll@C"), in), "forbidden")
	if n := f.auditCount("hrm.legal_entity_headcount_stated"); n != 3 {
		t.Errorf("%d audited", n)
	}
}

// February is done again with an eleventh person after March closed at 0%: March is named with what
// it lacks, and the next payroll waits until March is done again or put right.
func TestHeadcountCorrectedBackwards(t *testing.T) {
	t.Parallel()
	f := newSmallFixture(t, 10)
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))
	february := f.month("2027-02")
	f.check(f.send(february))
	f.check(f.send(f.month("2027-03")))
	april := f.month("2027-04")
	f.want(april, 0, "10-10, "+zeroRate)

	f.cancel(february)
	f.check(f.payrollJob(april))
	f.want(april, 0, "10-10, "+zeroRate+", missing 2027-02")
	wantErr(t, f.send(april), "headcount_missing")

	f.join("2027-02-01", "2027-02-28", nil)
	february = f.month("2027-02")
	f.want(february, 330_000, "11-11")
	f.check(f.send(february))
	// The rules since ask of the pay date what March did not keep: its cost is told all the same.
	f.shipTaxClasses()
	f.join("2027-04-01", "2029-12-31", nil)
	f.sheet("2027-04")
	f.check(f.payrollJob(april))
	f.want(april, 330_000, "11-11, 2027-03 costs 300000")
	err := f.send(april)
	wantErr(t, err, "headcount_changed")
	if e, ok := errors.AsType[*platform.Error](err); !ok || fmt.Sprint(e.Params["months"]) != "[2027-03]" {
		t.Errorf("names %v", err)
	}
	if got := f.months(); got != "2027-02 payroll 11-11, 2027-03 payroll 10-10 changed" {
		t.Errorf("months %s", got)
	}
	// Who may not see pay is not told what it comes to.
	p, err := f.hrm.Payroll(f.ctxFor("viewer", "payroll_viewer@*"), april)
	f.check(err)
	if m := p.LegalEntity.ChangedMonths; len(m) != 1 || m[0].Cost != nil || p.LegalEntity.Most != nil {
		t.Errorf("to who may not see pay: %+v", p.LegalEntity)
	}

	f.check(f.say("2027-03"))
	if got := f.months(); got != "2027-02 payroll 11-11, 2027-03 payroll 10-10" {
		t.Errorf("months %s", got)
	}
	f.want(april, 330_000, "11-11")
	f.check(f.send(april))
	if n := f.auditCount("hrm.legal_entity_month_settled"); n != 1 {
		t.Errorf("%d audited", n)
	}
}

// Another month's count is stated while that month closes: it waits, and what closed counts.
func TestHeadcountStatedWhileClosing(t *testing.T) {
	t.Parallel()
	f := newSmallFixture(t, 2)
	f.check(f.send(f.month("2027-02")))
	march := f.month("2027-03")
	f.month("2027-04")
	wantErr(t, f.closing(march, func() error { return f.say("2027-03", 1, 1) }), "headcount_counted")
}

// A preview goes by the people of the payroll it computes again, and takes as many for each month
// since: only a limit they are over moves anyone.
func TestHeadcountPreview(t *testing.T) {
	t.Parallel()
	f := newSmallFixture(t, 10)
	f.check(f.send(f.month("2027-02")))
	at := func(id, from, value string) func(*pay.Bundle) {
		return func(b *pay.Bundle) {
			i := slices.IndexFunc(b.Params, func(p pay.Param) bool { return p.ID == id })
			p := b.Params[i]
			p.From, p.Value = from, value
			b.Params = append(slices.DeleteFunc(b.Params, func(q pay.Param) bool { return q.ID == id && q.From == from }), p)
		}
	}
	for _, c := range []struct {
		name   string
		change func(*pay.Bundle)
		want   string
	}{
		{"a lower limit", at("vn.oa_new_max_people", "2027-02-01", "9"), "2027-02: 10 moved, 0 open, 300000"},
		{"a lower limit later", at("vn.oa_new_max_people", "2027-06-01", "9"), "2027-06: 10 moved, 0 open, 300000"},
		{"another fund later", at("vn.ui_employer", "2027-06-01", "0.02"), "2027-06: 10 moved, 0 open, 1000000"},
	} {
		f.hrm.Ship(next(t, c.change))
		v, err := f.hrm.PolicyImpact(f.pay, 0)
		f.check(err)
		var got []string
		for _, e := range v.LegalEntities {
			for _, m := range e.Months {
				got = append(got, fmt.Sprintf("%s: %s moved, %s open, %d", m.Month, countOf(m.Affected), countOf(m.Open), *m.CostChange))
			}
		}
		if strings.Join(got, "; ") != c.want {
			t.Errorf("%s: %v, want %s", c.name, got, c.want)
		}
	}
}
