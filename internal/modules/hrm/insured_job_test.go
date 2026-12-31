package hrm_test

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// jobsFixture is one person working for C, on 30,000,000 from January, and for C2, on 20,000,000 from
// March, under rules that settle the union fee of a second contract.
type jobsFixture struct {
	*payrollFixture
	c2, d2   int64
	one, two int64
}

func severalJobs(t *testing.T) *jobsFixture {
	f := &jobsFixture{payrollFixture: newPayrollFixture(t)}
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		for i, e := range b.Elements {
			if e.ID != vn.UnionFee {
				continue
			}
			b.Elements[i].Who = slices.Clone(e.Who)
			for j := range e.Who {
				b.Elements[i].Who[j].Unsettled = nil
			}
		}
	}))
	f.c2, f.d2 = f.second()
	f.one = f.hired("L1", "2026-01-01", f.a, nil)
	in := employee("L2", f.d2)
	in.HireDate, in.BesideID = "2026-03-02", &f.one
	f.two = must(t)(f.hrm.CreateEmployee(f.pay, in))
	return f
}

// labour posts a full-time labour contract, without an end when end is empty.
func (f *jobsFixture) labour(emp, salary int64, start, end string) int64 {
	f.t.Helper()
	kind := f.kind(fmt.Sprintf("HĐLĐ %d %s", emp, start), "employment", end != "")
	in := hrm.ContractFields{ContractTypeID: kind, StartDate: start, PartTime: new(false), Terms: hrm.ContractTerms{Salary: salary, Lines: []hrm.ContractLine{}}}
	if end != "" {
		in.EndDate = &end
	}
	id := must(f.t)(f.hrm.CreateContract(f.pay, hrm.NewContract{EmployeeID: emp, ContractFields: in}))
	f.post(record.Ref{Type: "hrm.contract", ID: id}, 1)
	return id
}

// both posts the usual contracts of the two jobs.
func (f *jobsFixture) both() {
	f.t.Helper()
	f.labour(f.one, 30_000_000, "2026-01-01", "")
	f.labour(f.two, 20_000_000, "2026-03-02", "")
}

// works enters the days worked in a month at each legal entity.
func (f *jobsFixture) works(month string, one, two []string) {
	f.t.Helper()
	f.timesheet(f.a, month, map[int64][]string{f.one: one})
	f.timesheet(f.d2, month, map[int64][]string{f.two: two})
}

func (f *jobsFixture) paid(entity int64, month string) int64 {
	f.t.Helper()
	return f.paidBy(entity, month, lastDay(month), "completed")
}

// insurance is what a line pays of each fund, and what the employer does without the union fee.
func (f *jobsFixture) insurance(payroll, emp int64) string {
	f.t.Helper()
	l := f.line(payroll, emp)
	return fmt.Sprintf("%s %d+%d", marks(l.Coverage), l.SocialInsurance+l.HealthInsurance+l.UnemploymentIns, l.EmployerSocial+l.EmployerHealth+l.EmployerUnemploy)
}

const (
	insuredAt30, insuredAt20 = "+ + + + + 3150000+6450000", "+ + + + + 2100000+4300000"
	insuredAway              = "e + e e + 0+100000"
)

// The first job insures them, the second pays for work accidents only, and each legal entity comes to
// the same whichever closes first.
func TestSeveralJobsInsuredOnce(t *testing.T) {
	t.Parallel()
	for _, first := range []string{"the first job", "the second job"} {
		t.Run(first+" closes first", func(t *testing.T) {
			t.Parallel()
			f := severalJobs(t)
			f.both()
			f.works("2026-08", full("2026-08"), full("2026-08"))
			f.check(f.state(f.two, "personal_deduction_place", fmt.Sprint(f.c), "2026-08"))
			f.check(f.state(f.two, "dependent_deduction_place", fmt.Sprint(f.c), "2026-08"))
			order := []int64{f.c, f.c2}
			if first == "the second job" {
				slices.Reverse(order)
			}
			ids := map[int64]int64{}
			for _, entity := range order {
				ids[entity] = f.paid(entity, "2026-08")
				f.check(f.send(ids[entity]))
			}
			wantTaxed(t, "insured by the first", f.insurance(ids[f.c], f.one), insuredAt30)
			wantTaxed(t, "insured elsewhere", f.insurance(ids[f.c2], f.two), insuredAway)
			wantTaxed(t, "tax at the first", f.taxed(ids[f.c], f.one), "15500000 0 11350000 635000")
			wantTaxed(t, "tax at the second", f.taxed(ids[f.c2], f.two), "0 0 20000000 1500000")
			only := func(entity int64, month string, roles ...string) string {
				ctx := f.pay
				if roles != nil {
					ctx = f.ctxFor(roles[0], roles...)
				}
				a, err := f.hrm.AccidentOnly(ctx, entity, month)
				if err != nil {
					return err.Error()
				}
				out := fmt.Sprintf("withheld %v", a.Withheld)
				for _, p := range a.Employees {
					out += " " + p.Code
				}
				return out
			}
			wantTaxed(t, "for accidents only at the second", only(f.c2, "2026-08"), "withheld false L2")
			wantTaxed(t, "at the first", only(f.c, "2026-08"), "withheld false")
			wantTaxed(t, "to who may not read statements", only(f.c2, "2026-08", "payroll@*"), "withheld true")
			wantTaxed(t, "a month without a payroll", only(f.c2, "2026-09"), "withheld false")
			if got := only(f.c2, "2026-08", "hr@*"); !strings.Contains(got, "forbidden") {
				t.Errorf("without the right to see pay: %s", got)
			}
			if in := f.facts(f.pay, f.two).Insured; in == nil || in.By != "first" || in.Here || deref(in.Since) != "2026-01-01" || deref(in.LegalEntityName) != "C" {
				t.Errorf("told of %+v", in)
			}
		})
	}
}

// Which contract came first, and who is under one that insures at all.
func TestSeveralJobsInsurer(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		set       func(f *jobsFixture)
		one, two  string
		waits     string // what the payroll of the second job waits for
		statement string // of insurance_place, once it waited
		then      string
	}{
		"a probation contract insures nobody": {set: func(f *jobsFixture) {
			f.under(f.one, f.kind("Thử việc", "probation", true), "2026-07-01", "2026-08-31")
			f.labour(f.two, 20_000_000, "2026-03-02", "")
		}, two: "+ + + + +"},
		"services insure nobody": {set: func(f *jobsFixture) {
			f.under(f.one, f.kind("Dịch vụ", "service", true), "2026-01-01", "2026-12-31")
			f.labour(f.two, 20_000_000, "2026-03-02", "")
		}, one: "- - - - -", two: "+ + + + +"},
		"on the same day": {set: func(f *jobsFixture) {
			f.labour(f.one, 30_000_000, "2026-03-02", "")
			f.labour(f.two, 20_000_000, "2026-03-02", "")
		}, one: "? + ? ? ?", two: "? + ? ? ?", waits: "place", statement: "two", then: "+ + + + +"},
		"renewed after the other started": {set: func(f *jobsFixture) {
			f.labour(f.one, 30_000_000, "2026-01-01", "2026-04-30")
			f.labour(f.one, 30_000_000, "2026-08-01", "")
			f.labour(f.two, 20_000_000, "2026-03-02", "")
		}, one: "e + e e +", two: "+ + + + +"},
		"the first stated an employer that is not here": {set: func(f *jobsFixture) {
			f.both()
			f.check(f.state(f.one, "insured_elsewhere", "1", "2026-08"))
		}, one: "? + ? ? ?", two: "? + ? ? ?", waits: "place", statement: "external", then: "e + e e +"},
		"the second stated what is so": {set: func(f *jobsFixture) {
			f.both()
			f.check(f.state(f.two, "insured_elsewhere", "1", "2026-08"))
		}, one: "+ + + + +", two: "e + e e +"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := severalJobs(t)
			c.set(f)
			f.works("2026-08", full("2026-08"), full("2026-08"))
			a, b := f.paid(f.c, "2026-08"), f.paid(f.c2, "2026-08")
			if c.one != "" { // probation has its own questions about tax
				wantTaxed(t, "the first job", f.coverage(a, f.one), c.one)
			}
			wantTaxed(t, "the second job", f.coverage(b, f.two), c.two)
			waits := strings.Split(f.opens(b), ", ")
			if got := slices.Contains(waits, "fact insurance_place few") || slices.Contains(waits, "fact insurance_place 1"); got != (c.waits != "") {
				t.Errorf("waits for %v", waits)
			}
			if c.statement == "" {
				return
			}
			place := c.statement
			if place == "two" {
				place = fmt.Sprint(f.c2)
			}
			f.check(f.state(f.one, "insurance_place", place, "2026-08"))
			if !f.payrollDoc(b).SourcesChanged {
				t.Error("stated, and the payroll of the other job is up to date")
			}
			f.recompute(b, "completed")
			wantTaxed(t, "once stated", f.coverage(b, f.two), c.then)
			if strings.Contains(f.opens(b), "insurance_place") {
				t.Errorf("still waits for %s", f.opens(b))
			}
		})
	}
}

// They leave the first job in June: it insures them for June, the second one from July.
func TestSeveralJobsFirstEnds(t *testing.T) {
	t.Parallel()
	f := severalJobs(t)
	f.both()
	f.works("2026-06", workdays("2026-06-01", "2026-06-19"), full("2026-06"))
	f.timesheet(f.d2, "2026-07", map[int64][]string{f.two: full("2026-07")})
	f.terminate(f.one, "2026-06-19", "mutual_agreement", 0)
	june, july := f.paid(f.c2, "2026-06"), f.paid(f.c2, "2026-07")
	wantTaxed(t, "June", f.insurance(june, f.two), insuredAway)
	wantTaxed(t, "July", f.insurance(july, f.two), insuredAt20)
	wantTaxed(t, "June at the first", f.coverage(f.paid(f.c, "2026-06"), f.one), "+ + + + +")
}

// Moving from one legal entity to the other in a month is no two jobs at once.
func TestMoveIsNoSecondJob(t *testing.T) {
	t.Parallel()
	f := severalJobs(t)
	f.labour(f.one, 30_000_000, "2026-01-01", "")
	f.exec(`UPDATE hrm.employees SET hire_date = '2026-05-06' WHERE id = $1`, f.two)
	f.terminate(f.one, "2026-05-05", "mutual_agreement", 0)
	f.labour(f.two, 20_000_000, "2026-05-06", "")
	f.works("2026-05", nil, workdays("2026-05-06", "2026-05-29"))
	if got := f.coverage(f.paid(f.c2, "2026-05"), f.two); got != "+ + + + +" {
		t.Errorf("after moving: %s", got)
	}
}

// The first job skips a month for unpaid absence: whether the second insures it is not ours to say.
func TestSeveralJobsFirstSkipsMonth(t *testing.T) {
	t.Parallel()
	f := severalJobs(t)
	f.both()
	f.works("2026-08", nil, full("2026-08"))
	b := f.paid(f.c2, "2026-08")
	wantTaxed(t, "before the first is computed", f.coverage(b, f.two), "e + e e +")
	a := f.paid(f.c, "2026-08")
	wantTaxed(t, "the first", f.coverage(a, f.one), "0 0 0 0 0")
	if !f.payrollDoc(b).SourcesChanged {
		t.Error("the first job skips the month, and the second is up to date")
	}
	f.recompute(b, "completed")
	wantTaxed(t, "the second", f.coverage(b, f.two), "? + ? ? ?")
	// Said long before, a place says nothing of this month; said for it, it does.
	f.check(f.state(f.one, "insurance_place", fmt.Sprint(f.c), "2026-08"))
	f.recompute(b, "completed")
	wantTaxed(t, "told to leave it", f.coverage(b, f.two), "e + e e +")
	f.check(f.state(f.two, "insurance_place", fmt.Sprint(f.c2), "2026-08"))
	f.recompute(b, "completed")
	wantTaxed(t, "told to pay", f.insurance(b, f.two), insuredAt20)
}

// A closed payroll that insured them has the month, whatever is stated after.
func TestSeveralJobsClosedInsures(t *testing.T) {
	t.Parallel()
	f := severalJobs(t)
	f.both()
	f.works("2026-08", full("2026-08"), full("2026-08"))
	f.check(f.state(f.one, "personal_deduction_place", fmt.Sprint(f.c), "2026-08"))
	f.check(f.state(f.one, "dependent_deduction_place", fmt.Sprint(f.c), "2026-08"))
	f.check(f.send(f.paid(f.c, "2026-08")))
	f.check(f.state(f.two, "insurance_place", fmt.Sprint(f.c2), "2026-08"))
	wantTaxed(t, "the second", f.insurance(f.paid(f.c2, "2026-08"), f.two), insuredAway)
}

// What is of the person counts for both jobs, wherever it is written; who may not read the other
// profile is not told by whom, nor what it notes.
func TestSeveralJobsShareStatements(t *testing.T) {
	t.Parallel()
	f := severalJobs(t)
	f.both()
	f.works("2026-08", full("2026-08"), full("2026-08"))
	b := f.paid(f.c2, "2026-08")
	f.check(f.hrm.StateEmployeeFact(f.pay, f.one, hrm.EmployeeFactInput{Key: "vn.pension", Value: "receiving", FromMonth: "2026-08", Note: "QĐ 12"}))
	if !f.payrollDoc(b).SourcesChanged {
		t.Error("a pension stated at the first job leaves the second up to date")
	}
	f.recompute(b, "completed")
	wantTaxed(t, "the second", f.coverage(b, f.two), "- - a - -")
	pension := func(all hrm.EmployeeFacts) hrm.EmployeeFact {
		return all.Facts[slices.IndexFunc(all.Facts, func(x hrm.EmployeeFact) bool { return x.Key == "vn.pension" })]
	}
	if p := pension(f.facts(f.pay, f.two)); said(p) != "receiving 2026-08-01" || deref(p.Statements[0].Note) != "QĐ 12" {
		t.Errorf("read at the second: %+v", p)
	}
	atC2 := f.ctxFor("at_c2")
	user, _ := platform.ActorFrom(atC2)
	for _, role := range []string{"hr", "sensitive_viewer"} {
		must(t)(f.iam.GrantRole(f.admin, user, "hrm", role, &f.d2))
	}
	theirs := f.facts(atC2, f.two)
	if p := pension(theirs); said(p) != "receiving 2026-08-01" || p.Statements[0].Note != nil || p.Statements[0].CreatedBy != "" {
		t.Errorf("read by who may not see the first: %+v", p)
	}
	if in := theirs.Insured; in == nil || in.Here || in.LegalEntityName != nil || in.Since != nil {
		t.Errorf("told of the first job: %+v", in)
	}
	// Stated again, it replaces the one written on the other profile.
	wantErr(t, f.hrm.StateEmployeeFact(f.pay, f.two, hrm.EmployeeFactInput{Key: "vn.pension", Value: "none", FromMonth: "2026-08"}), "employee_fact_changed")
	f.check(f.state(f.two, "vn.pension", "none", "2026-08"))
	f.recompute(b, "completed")
	wantTaxed(t, "stated again", f.coverage(b, f.two), "e + e e +")
}

// Who has yet to say where their deductions are taken is asked, though the other legal entity has not
// computed anything: the one that pays first is not the one that has them.
func TestSeveralJobsDeductionAsked(t *testing.T) {
	t.Parallel()
	f := severalJobs(t)
	f.both()
	f.works("2026-08", full("2026-08"), full("2026-08"))
	b := f.paid(f.c2, "2026-08")
	wantTaxed(t, "the second alone", f.placed(b, f.two), "elsewhere suggested, elsewhere suggested")
	wantErr(t, f.send(b), "assumptions_unconfirmed")
	a := f.paid(f.c, "2026-08")
	wantTaxed(t, "the first", f.placed(a, f.one), "here suggested, here suggested")
	f.check(f.state(f.one, "personal_deduction_place", fmt.Sprint(f.c2), "2026-08"))
	f.recompute(b, "completed")
	f.check(f.send(b))
	f.recompute(a, "completed")
	wantTaxed(t, "said to be the second", f.taxed(a, f.one), "0 0 26850000 2185000")
	f.check(f.send(a))
}

// Both legal entities close the month at the same moment: neither waits for the other forever, and
// the person is insured and has their deduction once.
func TestSeveralJobsClosedAtOnce(t *testing.T) {
	t.Parallel()
	f := severalJobs(t)
	f.both()
	f.works("2026-08", full("2026-08"), full("2026-08"))
	for _, key := range []string{"personal_deduction_place", "dependent_deduction_place"} {
		f.check(f.state(f.two, key, fmt.Sprint(f.c), "2026-08"))
	}
	ids := []int64{f.paid(f.c, "2026-08"), f.paid(f.c2, "2026-08")}
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Go(func() { errs[i] = f.send(id) })
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("payroll %d: %v", i, err)
		}
	}
	wantTaxed(t, "insured by the first", f.insurance(ids[0], f.one), insuredAt30)
	wantTaxed(t, "insured elsewhere", f.insurance(ids[1], f.two), insuredAway)
	wantTaxed(t, "deducted at the second", f.taxed(ids[1], f.two), "0 0 20000000 1500000")
}

// Once the first job is over, what was stated while it ran is looked at again: an employer outside goes
// on insuring them, and that "another job" did, which was the one that ended, is asked anew.
func TestSeveralJobsStatedBeforeEnd(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		key, value, june, july, waits string
	}{
		"an employer outside": {"insurance_place", "external", "e + e e +", "e + e e +", ""},
		"another job":         {"insured_elsewhere", "1", "e + e e +", "? + ? ? ?", "fact insured_elsewhere 1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := severalJobs(t)
			f.both()
			f.works("2026-06", workdays("2026-06-01", "2026-06-19"), full("2026-06"))
			f.timesheet(f.d2, "2026-07", map[int64][]string{f.two: full("2026-07")})
			f.check(f.state(f.two, c.key, c.value, "2026-04"))
			f.terminate(f.one, "2026-06-19", "mutual_agreement", 0)
			wantTaxed(t, "June", f.coverage(f.paid(f.c2, "2026-06"), f.two), c.june)
			july := f.paid(f.c2, "2026-07")
			wantTaxed(t, "July", f.coverage(july, f.two), c.july)
			if got := f.opens(july); c.waits == "" && strings.Contains(got, "insur") || c.waits != "" && !strings.Contains(got, c.waits) {
				t.Errorf("waits for %s", got)
			}
			f.check(f.state(f.two, "insured_elsewhere", "0", "2026-07"))
			if c.key == "insurance_place" {
				f.check(f.state(f.two, "insurance_place", fmt.Sprint(f.c2), "2026-07"))
			}
			f.recompute(july, "completed")
			wantTaxed(t, "July, stated again", f.insurance(july, f.two), insuredAt20)
		})
	}
}

// An employer outside insures them, and the job here that would not anyway does not hide it.
func TestOutsideInsurerWithServices(t *testing.T) {
	t.Parallel()
	f := severalJobs(t)
	f.under(f.one, f.kind("Dịch vụ", "service", true), "2026-01-01", "2026-12-31")
	f.labour(f.two, 20_000_000, "2026-03-02", "")
	f.works("2026-08", full("2026-08"), full("2026-08"))
	f.check(f.state(f.two, "insurance_place", "external", "2026-08"))
	wantTaxed(t, "the labour contract", f.coverage(f.paid(f.c2, "2026-08"), f.two), "e + e e +")
}

// The second legal entity closes first, leaving insurance to the first, which then turns out not to
// insure the month: the first one is not sent before someone says who does.
func TestSeveralJobsNobodyInsures(t *testing.T) {
	t.Parallel()
	for name, drafted := range map[string]bool{"computed after": false, "computed before": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := severalJobs(t)
			f.both()
			for _, key := range []string{"personal_deduction_place", "dependent_deduction_place"} {
				f.check(f.state(f.two, key, fmt.Sprint(f.c2), "2026-08"))
			}
			f.works("2026-08", nil, full("2026-08"))
			b := f.paid(f.c2, "2026-08")
			var a int64
			if drafted {
				a = f.paid(f.c, "2026-08")
				f.exec(`UPDATE hrm.payrolls SET computed_at = NULL WHERE id = $1`, a) // as if not yet
			}
			f.check(f.send(b))
			if drafted {
				f.exec(`UPDATE hrm.payrolls SET computed_at = now() WHERE id = $1`, a)
				if !f.payrollDoc(a).SourcesChanged {
					t.Error("the other closed without insuring them, and this one is up to date")
				}
				f.recompute(a, "completed")
			} else {
				a = f.paid(f.c, "2026-08")
			}
			if got := f.opens(a); !strings.Contains(got, "fact insurance_place few") {
				t.Errorf("waits for %s", got)
			}
			wantErr(t, f.send(a), "assumptions_unconfirmed")
			f.check(f.state(f.one, "insurance_place", fmt.Sprint(f.c), "2026-08"))
			f.recompute(a, "completed")
			f.check(f.send(a))
		})
	}
}
