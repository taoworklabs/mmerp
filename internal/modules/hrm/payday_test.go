package hrm_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// taxedByPayDay is the bundle with an income tax that asks everything it may of the pay date. Its
// rates are made up: they only tell the rules apart.
func taxedByPayDay(t *testing.T) pay.Bundle {
	return before(t, func(b *pay.Bundle) {
		b.Facts = append(slices.Clone(b.Facts), pay.Fact{ID: "mixed_relationships", Trial: "0"})
		i := slices.IndexFunc(b.Elements, func(e pay.Element) bool { return e.ID == "vn.pit" })
		rule := func(id, rate string, when ...pay.Condition) pay.Rule {
			return pay.Rule{ID: id, When: when, Coverage: pay.Covered, Method: "rate_share", Args: json.RawMessage(`{"employee": "` + rate + `"}`)}
		}
		is := func(fact string, in ...string) pay.Condition { return pay.Condition{Fact: fact, In: in} }
		short := pay.Condition{Fact: "shortest_months", Op: "<", Value: "3"}
		b.Elements[i].Who = append([]pay.Rule{
			rule("non_resident", "0.2", is("vn.tax_residence", "non_resident")),
			rule("committed", "0", is("contract_standing", "ended", "lapsed"), is("vn.tax_commitment", "given")),
			rule("left", "0.1", is("contract_standing", "ended", "lapsed")),
			rule("mixed", "0.1", pay.Condition{Fact: "mixed_relationships", Op: "=", Value: "1"}),
			rule("probation", "0.1", is("relationship", "probation", "service")),
			rule("short", "0.1", is("contract_term", "fixed"), pay.Condition{Fact: "contract_months", Op: "<", Value: "3"}),
			rule("shortest", "0.1", short),
			rule("part", "0.1", is("vn.tax_withhold_small", "yes"), pay.Condition{Fact: "part_time", Op: "=", Value: "1"}),
		}, b.Elements[i].Who...)
	})
}

type statedLine struct {
	Input struct {
		OnPayDate *struct {
			Facts      map[string]decimal.Decimal
			Choices    map[string]string
			Lapsed     []string
			Statements map[string]int64
		} `json:"stated_on_pay_date"`
	}
	Why []struct {
		Element string
		Why     struct{ Rule string }
	}
}

func (f *payrollFixture) statedLine(payroll, emp int64) (l statedLine) {
	f.t.Helper()
	var data []byte
	f.check(f.system.QueryRow(f.admin, `SELECT data FROM hrm.payroll_lines WHERE payroll_id = $1 AND employee_id = $2`, payroll, emp).Scan(&data))
	raw, err := platform.Decrypt(f.admin, "hrm.payroll_lines.data", data)
	f.check(err)
	f.check(json.Unmarshal(raw, &l))
	return l
}

func (l statedLine) taxRule() string {
	for _, w := range l.Why {
		if w.Element == "vn.pit" {
			return w.Why.Rule
		}
	}
	return ""
}

// onPayDate is what a line was told of the contract on the pay date, and the tax rule it came to.
func (f *payrollFixture) onPayDate(payroll, emp int64) string {
	f.t.Helper()
	l := f.statedLine(payroll, emp)
	s := l.Input.OnPayDate
	if s == nil {
		return "nothing"
	}
	n := func(id string) string {
		if v, ok := s.Facts[id]; ok {
			return v.String()
		}
		return "?"
	}
	return fmt.Sprintf("%s %s %s/%s shortest %s mixed %s part %s: %s", s.Choices["contract_standing"], s.Choices["relationship"], s.Choices["contract_term"],
		n("contract_months"), n("shortest_months"), n("mixed_relationships"), n("part_time"), l.taxRule())
}

func (f *payrollFixture) kind(name, category string, fixed bool) int64 {
	f.t.Helper()
	return must(f.t)(f.hrm.SaveContractType(f.hr, 0, hrm.ContractTypeInput{Name: name, FixedTerm: fixed, Active: true, Category: category}))
}

// under posts a contract of a kind, without an end when end is empty.
func (f *payrollFixture) under(emp, kind int64, start, end string) int64 {
	f.t.Helper()
	in := hrm.ContractFields{ContractTypeID: kind, StartDate: start, PartTime: new(false), Terms: hrm.ContractTerms{Salary: 22_000_000, Lines: []hrm.ContractLine{}}}
	if end != "" {
		in.EndDate = &end
	}
	id := must(f.t)(f.hrm.CreateContract(f.pay, hrm.NewContract{EmployeeID: emp, ContractFields: in}))
	f.post(record.Ref{Type: "hrm.contract", ID: id}, 1)
	return id
}

func (f *payrollFixture) hired(code, date string, unit int64, previous *int64) int64 {
	f.t.Helper()
	e := employee(code, unit)
	e.HireDate, e.PreviousID = date, previous
	return must(f.t)(f.hrm.CreateEmployee(f.pay, e))
}

// The April payroll is paid on 5 May: what goes by the pay date sees each contract as it is then.
func TestContractOnPayDate(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.hrm.Ship(taxedByPayDay(t))
	probation, service, open := f.kind("Thử việc", "probation", true), f.kind("Dịch vụ", "service", true), f.kind("Không thời hạn", "employment", false)
	other := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{Kind: "company", Name: "C2"}))
	elsewhere := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{Kind: "department", Name: "D2", ParentID: &other}))
	worked := map[int64][]string{}
	staff := func(code string, kind int64, start, end, workedTo string) int64 {
		id := f.hired(code, start, f.a, nil)
		f.under(id, kind, start, end)
		worked[id] = workdays(max(start, "2026-04-01"), workedTo, "2026-04-27", "2026-04-30")
		return id
	}
	const year = "2026-12-31"
	want := map[string]string{}
	ids := map[string]int64{}
	add := func(code string, id int64, says string) { ids[code], want[code] = id, says }

	add("STAYS", staff("STAYS", f.fixed, "2026-01-01", year, "2026-04-30"), "in_force employment fixed/12 shortest 12 mixed 0 part 0: resident")
	left := staff("LEFT", f.fixed, "2026-01-01", year, "2026-04-15")
	f.terminate(left, "2026-04-15", "mutual_agreement", 0)
	add("LEFT", left, "ended employment fixed/12 shortest 12 mixed 0 part 0: left")
	last := staff("LAST", f.fixed, "2026-01-01", year, "2026-04-30")
	f.terminate(last, "2026-05-05", "mutual_agreement", 0)
	add("LAST", last, "last_day employment fixed/12 shortest 12 mixed 0 part 0: resident")
	later := staff("LATER", f.fixed, "2026-01-01", year, "2026-04-30")
	f.terminate(later, "2026-05-06", "mutual_agreement", 0)
	add("LATER", later, "in_force employment fixed/12 shortest 12 mixed 0 part 0: resident")
	before := staff("BEFORE", f.fixed, "2026-01-01", year, "2026-04-30")
	f.terminate(before, "2026-05-04", "mutual_agreement", 0)
	add("BEFORE", before, "ended employment fixed/12 shortest 12 mixed 0 part 0: left")
	add("LAPSED", staff("LAPSED", f.fixed, "2026-01-01", "2026-04-20", "2026-04-30"), "lapsed employment fixed/3 shortest 3 mixed 0 part 0: left")

	serves := staff("SERVES", f.fixed, "2026-01-01", "2026-04-30", "2026-04-30")
	f.under(serves, service, "2026-05-01", year)
	add("SERVES", serves, "in_force service fixed/8 shortest 8 mixed 1 part 0: mixed")
	tried := staff("TRIED", probation, "2026-04-01", "2026-04-30", "2026-04-30")
	f.under(tried, open, "2026-05-01", "")
	add("TRIED", tried, "in_force employment indefinite/? shortest 1200 mixed 1 part 0: mixed")
	add("TRIAL", staff("TRIAL", probation, "2026-04-01", "2026-05-31", "2026-04-30"), "in_force probation fixed/2 shortest 2 mixed 0 part 0: probation")
	longer := staff("LONGER", f.fixed, "2026-04-01", "2026-04-30", "2026-04-30")
	f.under(longer, f.fixed, "2026-05-01", year)
	add("LONGER", longer, "in_force employment fixed/8 shortest 1 mixed 0 part 0: shortest")
	// Signed for after the pay date: not in force yet.
	soon := staff("SOON", f.fixed, "2026-01-01", "2026-04-30", "2026-04-30")
	f.under(soon, service, "2026-05-06", year)
	add("SOON", soon, "lapsed employment fixed/4 shortest 4 mixed 0 part 0: left")

	fewer := staff("FEWER", f.fixed, "2026-01-01", year, "2026-04-30")
	var parent int64
	f.check(f.system.QueryRow(f.admin, `SELECT id FROM hrm.contracts WHERE employee_id = $1`, fewer).Scan(&parent))
	app := must(t)(f.hrm.CreateContract(f.pay, hrm.NewContract{EmployeeID: fewer, ParentID: &parent, ContractFields: hrm.ContractFields{StartDate: "2026-05-01", PartTime: new(true),
		Terms: hrm.ContractTerms{Salary: 11_000_000, Lines: []hrm.ContractLine{}}}}))
	f.post(record.Ref{Type: "hrm.contract", ID: app}, 1)
	add("FEWER", fewer, "in_force employment fixed/12 shortest 12 mixed 0 part 1: resident")

	add("NEW", staff("NEW", service, "2026-04-13", year, "2026-04-30"), "in_force service fixed/8 shortest 8 mixed 0 part 0: probation")

	// Their contract ran out before the last day, which is the pay date.
	over := staff("OVER", f.fixed, "2026-01-01", "2026-04-20", "2026-04-30")
	f.terminate(over, "2026-05-05", "mutual_agreement", 0)
	add("OVER", over, "lapsed employment fixed/3 shortest 3 mixed 0 part 0: left")
	// Hired before the contract that starts in the period.
	signs := f.hired("SIGNS", "2026-04-01", f.a, nil)
	f.under(signs, service, "2026-04-20", year)
	worked[signs] = workdays("2026-04-20", "2026-04-30", "2026-04-27", "2026-04-30")
	add("SIGNS", signs, "in_force service fixed/8 shortest 8 mixed 0 part 0: probation")

	// Hired again: by the pay date, after it, and by another legal entity.
	for code, r := range map[string]struct {
		on   string
		unit int64
		says string
		from string // of the contract, when not that day
	}{
		"BACK":  {"2026-05-04", f.a, "in_force service fixed/7 shortest 7 mixed 1 part 0: mixed", ""},
		"AFTER": {"2026-05-06", f.a, "ended employment fixed/12 shortest 12 mixed 0 part 0: left", "2026-05-05"},
		"AWAY":  {"2026-05-04", elsewhere, "ended employment fixed/12 shortest 12 mixed 0 part 0: left", ""},
	} {
		id := staff(code, f.fixed, "2026-01-01", year, "2026-04-15")
		f.terminate(id, "2026-04-15", "mutual_agreement", 0)
		again := f.hired(code+"2", r.on, r.unit, &id)
		f.under(again, service, cmp.Or(r.from, r.on), year)
		add(code, id, r.says)
	}

	f.timesheet(f.a, "2026-04", worked)
	id := f.paidOn("2026-04", "2026-05-05")
	for code, emp := range ids {
		if got := f.onPayDate(id, emp); got != want[code] {
			t.Errorf("%s: %s\nwant %s", code, got, want[code])
		}
	}
	// 10% of what is left of 22,000,000 after 10.5% and 15,500,000.
	if a, b := f.line(id, serves).IncomeTax, f.line(id, ids["STAYS"]).IncomeTax; a != 2*b || a == 0 {
		t.Errorf("tax %d, and %d at the lowest bracket", a, b)
	}

	// The same payroll paid on 30 April: nothing of May is there yet.
	f.setPayDate(id, "2026-04-30")
	for code, says := range map[string]string{
		"BEFORE": "in_force employment fixed/12 shortest 12 mixed 0 part 0: resident",
		"SERVES": "in_force employment fixed/4 shortest 4 mixed 0 part 0: resident",
		"TRIED":  "in_force probation fixed/1 shortest 1 mixed 0 part 0: probation",
		"FEWER":  "in_force employment fixed/12 shortest 12 mixed 0 part 0: resident",
		"BACK":   "ended employment fixed/12 shortest 12 mixed 0 part 0: left",
	} {
		if got := f.onPayDate(id, ids[code]); got != says {
			t.Errorf("paid in April, %s: %s\nwant %s", code, got, says)
		}
	}
	// Paid before their first day, someone goes by the contract that starts it.
	f.setPayDate(id, "2026-04-10")
	for _, code := range []string{"NEW", "SIGNS"} {
		if got := f.onPayDate(id, ids[code]); got != want[code] {
			t.Errorf("%s, paid before they came: %s", code, got)
		}
	}
}

// Someone whose last contract ended before the period is paid an adjustment: it is still pay after
// leaving, and one never under a contract here is told apart from nobody.
func TestLongGoneOnPayDate(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	f.hrm.Ship(taxedByPayDay(t))
	gone := f.hired("GONE", "2026-01-05", f.a, nil)
	f.under(gone, f.fixed, "2026-01-05", "2026-02-04")
	f.terminate(gone, "2026-02-04", "mutual_agreement", 0)
	// Back under another kind of contract: April had no work under the first.
	back := f.leaving("BACK", "2026-01-05", "2026-01-05", 20_000_000, 0)
	f.terminate(back, "2026-01-31", "mutual_agreement", 0)
	f.under(f.hired("BACK2", "2026-04-28", f.b, &back), f.kind("Dịch vụ", "service", true), "2026-04-28", "2026-12-31")
	f.timesheet(f.b, "2026-04", map[int64][]string{})
	bare := f.hired("BARE", "2026-01-05", f.a, nil)
	id := f.payroll("2026-04")
	job := must(t)(f.hrm.SavePayrollAdjustments(f.pay, id, hrm.PayrollAdjustments{Version: f.payrollDoc(id).Version, Items: []hrm.PayrollAdjustmentInput{
		{EmployeeID: gone, Amount: 500_000, SourcePeriod: "2026-01", Reason: "Trả thiếu"}, {EmployeeID: back, Amount: 500_000, SourcePeriod: "2026-01", Reason: "Trả thiếu"}, {EmployeeID: bare, Amount: 500_000, SourcePeriod: "2026-03", Reason: "Trả thiếu"}}}))
	f.wantJob(job, "completed")
	for emp, want := range map[int64]string{
		gone: "ended employment fixed/1 shortest 1 mixed 0 part 0: left",
		back: "in_force service fixed/8 shortest 8 mixed 0 part 0: probation",
		bare: "lapsed employment indefinite/? shortest 1200 mixed 0 part 0: left",
	} {
		if got := f.onPayDate(id, emp); got != want {
			t.Errorf("%s\nwant %s", got, want)
		}
	}
}

// Hired again by the pay date, someone's statements are those of the profile whose contract counts,
// also under rules that ask nothing of the contract.
func TestStatementsOfWhoIsBack(t *testing.T) {
	t.Parallel()
	for _, contract := range []bool{true, false} {
		t.Run(fmt.Sprint(contract), func(t *testing.T) {
			f := payrollAprilFixture(t)
			b := taxedByPayDay(t)
			if i := slices.IndexFunc(b.Elements, func(e pay.Element) bool { return e.ID == "vn.pit" }); !contract {
				who := b.Elements[i].Who
				b.Elements[i].Who = []pay.Rule{who[0], who[len(who)-1]}
			}
			f.hrm.Ship(b)
			f.check(f.state(f.emp, "vn.tax_residence", "resident", "2026-04"))
			f.terminate(f.emp, "2026-04-15", "mutual_agreement", 0)
			again := f.hired("E2", "2026-05-04", f.a, &f.emp)
			f.under(again, f.fixed, "2026-05-04", "2026-12-31")
			id := f.paidOn("2026-04", "2026-05-05")
			if got := f.statedLine(id, f.emp).taxRule(); got != "resident" {
				t.Errorf("as they said before leaving: %s", got)
			}
			f.check(f.state(again, "vn.tax_residence", "non_resident", "2026-05"))
			if !f.payrollDoc(id).SourcesChanged {
				t.Error("what they said since left the payroll as it was")
			}
			seen := func() (n int) {
				f.check(f.system.QueryRow(f.admin, `SELECT count(*) FROM audit.log WHERE action = 'hrm.employee_facts_viewed' AND doc_id = $1`, again).Scan(&n))
				return n
			}
			views := seen()
			f.check(f.payrollJob(id))
			if got := f.statedLine(id, f.emp).taxRule(); got != "non_resident" {
				t.Errorf("as they say now: %s", got)
			}
			if got := seen(); got != views+1 {
				t.Errorf("%d reads of the new profile recorded, then %d", views, got)
			}
		})
	}
}

// A contract nobody said the nature of keeps what the pay date turns on open too.
func TestUndeclaredContractOnPayDate(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	f.hrm.Ship(taxedByPayDay(t))
	f.exec(`UPDATE hrm.contract_types SET category = NULL WHERE id = $1`, f.fixed)
	// Known by the pay date, not for the work of the period.
	then := f.hired("THEN", "2026-04-01", f.b, nil)
	f.under(then, f.fixed, "2026-04-01", "2026-04-30")
	f.under(then, f.kind("Dịch vụ", "service", true), "2026-05-01", "2026-12-31")
	f.timesheet(f.b, "2026-04", map[int64][]string{then: workdays("2026-04-01", "2026-04-30", "2026-04-27", "2026-04-30")})
	id := f.paidOn("2026-04", "2026-05-05")
	if got := f.onPayDate(id, then); got != "in_force  fixed/8 shortest 8 mixed ? part 0: resident" {
		t.Error(got)
	}
	if got := f.onPayDate(id, f.emp); got != "in_force  fixed/12 shortest 12 mixed ? part ?: resident" {
		t.Error(got)
	}
	if got := f.opens(id); got != "fact mixed_relationships 2, fact relationship 2" {
		t.Errorf("waits for %q", got)
	}
	wantErr(t, f.send(id), "assumptions_unconfirmed")
}

// A computed payroll knows when something of the pay date moved, though the period did not; and not
// under rules that ask nothing of it.
func TestPayDateMovesPayroll(t *testing.T) {
	t.Parallel()
	for _, asks := range []bool{true, false} {
		t.Run(fmt.Sprint(asks), func(t *testing.T) {
			f := payrollAprilFixture(t)
			if asks {
				f.hrm.Ship(taxedByPayDay(t))
			}
			short := f.hired("S", "2026-01-05", f.b, nil)
			f.under(short, f.fixed, "2026-01-05", "2026-04-30")
			f.timesheet(f.b, "2026-04", map[int64][]string{short: full("2026-04")})
			id := f.paidOn("2026-04", "2026-05-05")
			moved := func(what string, want bool) {
				t.Helper()
				if got := f.payrollDoc(id).SourcesChanged; got != want {
					t.Errorf("%s: changed %v", what, got)
				}
				f.check(f.payrollJob(id))
			}
			f.under(short, f.fixed, "2026-05-01", "2026-12-31")
			moved("a contract from May", asks)
			f.check(f.state(f.emp, "vn.tax_commitment", "given", "2026-05"))
			moved("a statement from May", asks)
			f.check(f.state(f.emp, "vn.tax_commitment", "none", "2026-04"))
			moved("one from April that May's replaces", false)
			f.terminate(f.emp, "2026-05-04", "mutual_agreement", 0)
			moved("leaving in May", true) // the last day has always been read
			if got := f.onPayDate(id, f.emp) == "nothing"; got == asks {
				t.Errorf("told of the pay date: %v", !got)
			}
			// Neither the date before nor the day after counts.
			f.check(f.state(short, "vn.tax_commitment", "given", "2026-06"))
			if f.payrollDoc(id).SourcesChanged {
				t.Error("a statement from June moves a payroll paid in May")
			}
			f.check(f.send(id))
		})
	}
}

// A commitment made for a year is read on the pay date: December paid in January needs the next one.
func TestCommitmentEndsWithItsYear(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.hrm.Ship(taxedByPayDay(t))
	f.under(f.emp, f.fixed, "2026-01-05", "2026-12-20")
	f.terminate(f.emp, "2026-12-20", "mutual_agreement", 0)
	f.timesheet(f.a, "2026-12", map[int64][]string{f.emp: workdays("2026-12-01", "2026-12-20")})
	f.check(f.state(f.emp, "vn.tax_commitment", "given", "2026-11"))
	f.check(f.state(f.emp, "vn.pension", "eligible", "2026-11")) // read by the period: one opening for both
	views := f.auditCount("hrm.employee_facts_viewed")
	id := f.paidOn("2026-12", "2026-12-31")
	if n := f.auditCount("hrm.employee_facts_viewed"); n != views+1 {
		t.Errorf("%d reads recorded, then %d", views, n)
	}
	l := f.statedLine(id, f.emp)
	if made := f.fact(f.emp, "vn.tax_commitment").Last; l.taxRule() != "committed" || made == nil || l.Input.OnPayDate.Statements["vn.tax_commitment"] != *made {
		t.Errorf("paid in its year: %s, from %v", l.taxRule(), l.Input.OnPayDate.Statements)
	}
	f.setPayDate(id, "2027-01-05")
	if l := f.statedLine(id, f.emp); l.taxRule() != "left" || len(l.Input.OnPayDate.Statements) != 0 {
		t.Errorf("paid the year after: %s, from %v", l.taxRule(), l.Input.OnPayDate.Statements)
	}
	f.check(f.state(f.emp, "vn.tax_commitment", "given", "2027-01"))
	f.check(f.payrollJob(id))
	if got := f.statedLine(id, f.emp).taxRule(); got != "committed" {
		t.Errorf("committed again: %s", got)
	}
	f.check(f.state(f.emp, "vn.tax_commitment", "none", "2027-01"))
	f.check(f.payrollJob(id))
	if got := f.statedLine(id, f.emp).taxRule(); got != "left" {
		t.Errorf("taken back: %s", got)
	}
}

// Whoever decides on rules that ask the pay date sees what they do to a payroll closed before there
// were any, with contracts as they were on its own pay date and statements as of each month's.
func TestPayDatePreview(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	f.hrm.Ship(releasedBundle(t, "2026-12.7"))
	other := f.hired("O", "2026-01-05", f.b, nil)
	f.under(other, f.fixed, "2026-01-05", "2026-12-31")
	f.timesheet(f.b, "2026-04", map[int64][]string{other: workdays("2026-04-01", "2026-04-30", "2026-04-27", "2026-04-30")})
	id := f.paidOn("2026-04", "2026-05-05")
	f.terminate(f.emp, "2026-05-04", "mutual_agreement", 0)
	f.check(f.payrollJob(id))
	tax := f.line(id, f.emp).IncomeTax
	f.check(f.send(id))
	f.check(f.state(f.emp, "vn.tax_commitment", "given", "2026-06"))
	f.terminate(other, "2026-05-06", "mutual_agreement", 0)
	b := taxedByPayDay(t)
	b.Params = append(b.Params, pay.Param{ID: "vn.hi_employer", Kind: pay.Rate, From: "2026-09-01", Value: "0.03"})
	f.hrm.Ship(b)
	// Twice the tax in April's own month, and none from September, by when E committed.
	want := fmt.Sprintf("2026-04 from 2026-01-01 1/2 net %d cost 0; 2026-09 from 2026-09-01 1/2 net %d cost 0", -tax, tax)
	if got := f.impact(f.pay, 0, f.c); got != want || tax == 0 {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
