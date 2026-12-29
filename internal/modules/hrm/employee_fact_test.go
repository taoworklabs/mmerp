package hrm_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

func (f *payrollFixture) facts(ctx context.Context, emp int64) hrm.EmployeeFacts {
	f.t.Helper()
	v, err := f.hrm.EmployeeFacts(ctx, emp)
	f.check(err)
	return v
}

func (f *payrollFixture) fact(emp int64, key string) hrm.EmployeeFact {
	f.t.Helper()
	all := f.facts(f.pay, emp).Facts
	i := slices.IndexFunc(all, func(x hrm.EmployeeFact) bool { return x.Key == key })
	if i < 0 {
		f.t.Fatalf("no %s among %+v", key, all)
	}
	return all[i]
}

// state records a fact as someone who just read it.
func (f *payrollFixture) state(emp int64, key, value, month string) error {
	f.t.Helper()
	return f.hrm.StateEmployeeFact(f.pay, emp, hrm.EmployeeFactInput{Key: key, Value: value, FromMonth: month, Replaces: f.fact(emp, key).Last})
}

func said(x hrm.EmployeeFact) string {
	var out []string
	for _, s := range x.Statements {
		v := s.Value + " " + s.From
		if s.Outdated {
			v += " outdated"
		}
		out = append(out, v)
	}
	return strings.Join(out, ", ")
}

// What an employee states is kept as it was made, from a month still open on.
func TestEmployeeFacts(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	all := f.facts(f.pay, f.emp)
	var keys []string
	for _, x := range all.Facts {
		keys = append(keys, fmt.Sprintf("%s %s %s/%s", x.Key, x.Kind, deref(x.Unstated), deref(x.Trial)))
	}
	if want := []string{"insured_elsewhere flag 0/", "vn.nationality choice vietnamese/", "vn.foreign_case choice /none", "vn.pension choice none/",
		"vn.tax_residence choice unconfirmed/", "vn.tax_commitment choice none/", "vn.tax_withhold_small choice no/", "vn.progressive_paid flag /0", "personal_deduction_place choice /", "dependent_deduction_place choice /"}; !slices.Equal(keys, want) {
		t.Errorf("asked %q", keys)
	}
	if n := f.fact(f.emp, "vn.nationality"); deref(n.Name) != "Quốc tịch" || n.Options[1] != (hrm.FactOption{ID: "foreign", Name: "Nước ngoài"}) || f.fact(f.emp, "insured_elsewhere").Name != nil {
		t.Errorf("nationality %+v", n)
	}

	f.check(f.state(f.emp, "vn.nationality", "foreign", all.OpenFrom))
	f.check(f.state(f.emp, "vn.nationality", "vietnamese", "2026-09"))
	f.check(f.state(f.emp, "vn.nationality", "foreign", "2026-09")) // for the same month: the later one holds
	if got, want := said(f.fact(f.emp, "vn.nationality")), "foreign 2026-09-01, vietnamese 2026-09-01, foreign "+all.OpenFrom+"-01"; got != want {
		t.Errorf("nationality %q, want %q", got, want)
	}
	old := f.fact(f.emp, "vn.pension").Last
	f.check(f.state(f.emp, "vn.pension", "eligible", "2026-06"))
	wantErr(t, f.hrm.StateEmployeeFact(f.pay, f.emp, hrm.EmployeeFactInput{Key: "vn.pension", Value: "none", FromMonth: "2026-06", Replaces: old}), "employee_fact_changed")
	for name, in := range map[string]hrm.EmployeeFactInput{
		"none of its options": {Key: "vn.pension", Value: "maybe", FromMonth: "2026-06"},
		"neither yes nor no":  {Key: "insured_elsewhere", Value: "2", FromMonth: "2026-06"},
		"before they came":    {Key: "insured_elsewhere", Value: "1", FromMonth: "2020-01"},
	} {
		if err := f.hrm.StateEmployeeFact(f.pay, f.emp, in); errCode(err) != "invalid_request" {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Told by the contract or of the legal entity, not theirs to state.
	for _, key := range []string{"part_time", "relationship", "oa_case", "nothing"} {
		wantErr(t, f.hrm.StateEmployeeFact(f.pay, f.emp, hrm.EmployeeFactInput{Key: key, Value: "1", FromMonth: "2026-06"}), "not_found")
	}

	// It moves the payrolls it counts for, and a closed one keeps its month.
	f.check(f.state(f.emp, "vn.nationality", "vietnamese", all.OpenFrom))
	before := f.payroll("2026-04")
	f.check(f.state(f.emp, "vn.pension", "eligible", all.OpenFrom))
	if !f.payrollDoc(before).SourcesChanged {
		t.Error("a statement a fund turns on left the payroll as it was")
	}
	pays := f.lines(before)[0].Net
	f.check(f.payrollJob(before))
	// No unemployment insurance: 1% of 22,000,000 less, taxed at 5%.
	if got := f.lines(before)[0].Net; got != pays+209_000 {
		t.Errorf("net %d, was %d", got, pays)
	}
	f.check(f.send(before))
	if open := f.facts(f.pay, f.emp).OpenFrom; open != "2026-05" {
		t.Errorf("open from %s", open)
	}
	wantErr(t, f.state(f.emp, "insured_elsewhere", "0", "2026-04"), "invalid_request")
	f.check(f.state(f.emp, "insured_elsewhere", "0", "2026-05"))
}

// All of it is sensitive: stored encrypted, read with the permission, every read on record.
func TestEmployeeFactsAreSensitive(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	f.check(f.hrm.StateEmployeeFact(f.pay, f.emp, hrm.EmployeeFactInput{Key: "vn.pension", Value: "receiving", FromMonth: "2026-06", Note: "QD 77/HT"}))
	var stored, audited string
	f.check(f.system.QueryRow(f.admin, `SELECT string_agg(encode(data, 'escape'), ' ') FROM hrm.employee_facts`).Scan(&stored))
	f.check(f.system.QueryRow(f.admin, `SELECT string_agg(data::text, ' ') FROM audit.log WHERE action = 'hrm.employee_fact_stated'`).Scan(&audited))
	for where, s := range map[string]string{"the table": stored, "the audit log": audited} {
		// The whole note: a short piece of it turns up by chance in the ciphertext.
		if s == "" || strings.Contains(s, "receiving") || strings.Contains(s, "QD 77/HT") {
			t.Errorf("%s holds %q", where, s)
		}
	}
	views := f.auditCount("hrm.employee_facts_viewed")
	f.facts(f.pay, f.emp)
	if n := f.auditCount("hrm.employee_facts_viewed"); n != views+1 {
		t.Errorf("%d reads recorded, then %d", views, n)
	}
	for name, ctx := range map[string]context.Context{"hr without sensitive": f.ctxFor("plain", "hr@*"), "sensitive elsewhere": f.ctxFor("other", "hr@*", "sensitive_viewer@B")} {
		if _, err := f.hrm.EmployeeFacts(ctx, f.emp); errCode(err) != "forbidden" {
			t.Errorf("%s reads: %v", name, err)
		}
		if err := f.hrm.StateEmployeeFact(ctx, f.emp, hrm.EmployeeFactInput{Key: "vn.pension", Value: "none", FromMonth: "2026-06"}); errCode(err) != "forbidden" {
			t.Errorf("%s states: %v", name, err)
		}
	}
	reader := f.ctxFor("reader", "viewer@*", "sensitive_viewer@*")
	// That something was stated is news too: the profile's history tells only who may read it.
	for name, c := range map[string]struct {
		ctx  context.Context
		sees bool
	}{"viewer": {f.ctxFor("viewer", "viewer@*"), false}, "sensitive viewer": {reader, true}} {
		h, err := f.rec.History(c.ctx, record.Ref{Type: "hrm.employee", ID: f.emp})
		f.check(err)
		for _, action := range []string{"hrm.employee_fact_stated", "hrm.employee_facts_viewed"} {
			if got := slices.ContainsFunc(h, func(e record.HistoryEntry) bool { return e.Action == action }); got != c.sees {
				t.Errorf("%s sees %s: %v", name, action, got)
			}
		}
	}
	if v, err := f.hrm.EmployeeFacts(reader, f.emp); err != nil || len(v.Facts) != 10 {
		t.Errorf("who may read: %v", err)
	}
	wantErr(t, f.hrm.StateEmployeeFact(reader, f.emp, hrm.EmployeeFactInput{Key: "vn.pension", Value: "none", FromMonth: "2026-06"}), "forbidden")
}

// Someone's statement is under way when another, read from the same page, comes in: the second
// waits and is refused.
func TestEmployeeFactWhileAnotherIsStated(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	in := hrm.EmployeeFactInput{Key: "vn.pension", Value: "eligible", FromMonth: "2026-06", Replaces: f.fact(f.emp, "vn.pension").Last}
	second := make(chan error, 1)
	f.check(platform.InTx(f.pay, func(ctx context.Context) error {
		if err := f.hrm.StateEmployeeFact(ctx, f.emp, in); err != nil {
			return err
		}
		go func() { second <- f.hrm.StateEmployeeFact(f.pay, f.emp, in) }()
		select {
		case err := <-second:
			return fmt.Errorf("the second did not wait: %v", err)
		case <-time.After(500 * time.Millisecond):
			return nil
		}
	}))
	wantErr(t, <-second, "employee_fact_changed")
	if n := len(f.fact(f.emp, "vn.pension").Statements); n != 1 {
		t.Errorf("%d statements", n)
	}
}

// A statement made for a year says when it ends, and that it has; any other does not end.
func TestEmployeeFactThatEnds(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.exec(`UPDATE hrm.employees SET hire_date = '2025-01-01' WHERE id = $1`, f.emp)
	f.check(f.state(f.emp, "vn.tax_commitment", "given", "2025-03"))
	f.check(f.state(f.emp, "vn.tax_residence", "resident", "2025-03"))
	got := f.fact(f.emp, "vn.tax_commitment")
	if s := got.Statements[0]; deref(got.Lasts) != "year" || s.From != "2025-03-01" || deref(s.Until) != "2025-12-31" || !s.Expired {
		t.Errorf("of 2025: %+v", got)
	}
	f.check(f.state(f.emp, "vn.tax_commitment", "given", "2099-12"))
	if s := f.fact(f.emp, "vn.tax_commitment").Statements; len(s) != 2 || deref(s[0].Until) != "2099-12-31" || s[0].Expired || !s[1].Expired {
		t.Errorf("made again: %+v", s)
	}
	home := f.fact(f.emp, "vn.tax_residence")
	if s := home.Statements[0]; home.Lasts != nil || s.Until != nil || s.Expired {
		t.Errorf("residence: %+v", home)
	}
}

// Under a new bundle a statement stands while it still says something of what is asked; those of
// the bundle waiting can be made already.
func TestEmployeeFactUnderANewBundle(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	f.payroll("2026-04") // records the bundle in force
	f.check(f.state(f.emp, "vn.pension", "eligible", "2026-06"))
	f.check(f.state(f.emp, "vn.nationality", "foreign", "2026-06"))
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		b.Facts = slices.Clone(b.Facts)
		for i, x := range b.Facts {
			if x.ID == "vn.pension" {
				b.Facts[i].Revision++
			}
		}
		b.Facts = append(b.Facts, pay.Fact{ID: "vn.years", Names: map[string]string{"vi": "Số năm", "en": "Years"}, Kind: pay.NumberFact, Owner: pay.OfPerson})
	}))
	if got := said(f.fact(f.emp, "vn.pension")); got != "eligible 2026-06-01 outdated" {
		t.Errorf("pension %q", got)
	}
	if got := said(f.fact(f.emp, "vn.nationality")); got != "foreign 2026-06-01" {
		t.Errorf("nationality %q", got)
	}
	f.check(f.state(f.emp, "vn.pension", "eligible", "2026-06"))
	f.check(f.state(f.emp, "vn.years", "12.5", "2026-06"))
	if got := said(f.fact(f.emp, "vn.pension")); got != "eligible 2026-06-01, eligible 2026-06-01 outdated" {
		t.Errorf("pension stated again %q", got)
	}
}

// Back on another profile, someone keeps what is theirs and not what was of the job.
func TestRehireKeepsFactsOfThePerson(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	f.check(f.state(f.emp, "vn.nationality", "foreign", "2026-05"))
	f.check(f.state(f.emp, "vn.nationality", "vietnamese", "2026-05"))
	f.check(f.state(f.emp, "vn.foreign_case", "treaty", "2026-05"))
	f.check(f.state(f.emp, "insured_elsewhere", "1", "2026-05"))
	f.check(f.state(f.emp, "vn.tax_residence", "resident", "2026-05"))
	f.check(f.state(f.emp, "vn.tax_commitment", "given", "2026-05"))
	f.terminate(f.emp, "2026-06-30", "mutual_agreement", 0)
	again := employee("E2", f.a)
	again.HireDate, again.PreviousID = "2026-08-01", &f.emp
	id := must(t)(f.hrm.CreateEmployee(f.pay, again))
	for key, want := range map[string]string{"vn.nationality": "vietnamese 2026-05-01, foreign 2026-05-01", "vn.foreign_case": "", "insured_elsewhere": "", "vn.pension": "",
		"vn.tax_residence": "resident 2026-05-01", "vn.tax_commitment": ""} {
		if got := said(f.fact(id, key)); got != want {
			t.Errorf("%s: %q, want %q", key, got, want)
		}
	}
}
