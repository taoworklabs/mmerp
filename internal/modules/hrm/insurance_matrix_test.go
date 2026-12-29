package hrm_test

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

// What an insurance fund makes of someone.
const (
	paid      = "+" // contributions are paid
	outside   = "-" // the law leaves them out
	other     = "e" // their other employer pays
	agency    = "a" // the social insurance agency pays
	skipped   = "0" // not this month
	onTrial   = "?" // paid in the amounts, and the law does not say so
	schemesOf = "si oa hi ui union"
)

type job struct {
	kind       string // of the contract: employment, probation, service
	start, end string // no end: open-ended
	salary     int64  // 20,000,000 when 0
	partTime   *bool
}

// insuranceCase is someone in June 2026 and what each fund makes of them, in the order of schemesOf.
type insuranceCase struct {
	code, what string
	jobs       []job // a year's labour contract from 1 June when nil
	facts      map[string]string
	days       []string // the whole month when nil
	want       string
	inLieu     bool // the employer may owe them what it does not pay in
}

func foreigner(more ...string) map[string]string {
	out := map[string]string{"vn.nationality": "foreign", "vn.foreign_case": "none"}
	for i := 0; i < len(more); i += 2 {
		out[more[i]] = more[i+1]
	}
	return out
}

const (
	june, juneEnd, yearEnd = "2026-06-01", "2026-06-30", "2027-05-31"
	pensioner, elsewhere   = "vn.pension", "insured_elsewhere"
)

func insuranceCases() []insuranceCase {
	probation := []job{{kind: "probation", start: june, end: "2026-07-31"}}
	few := workdays(june, "2026-06-05") // 17 of 22 days unpaid
	return []insuranceCase{
		{code: "M01", what: "labour contract", want: "+ + + + +"},
		{code: "M02", what: "labour contract over both caps", jobs: []job{{kind: "employment", start: june, end: yearEnd, salary: 120_000_000}}, want: "+ + + + +"},
		{code: "M03", what: "open-ended labour contract", jobs: []job{{kind: "employment", start: june}}, want: "+ + + + +"},
		{code: "M04", what: "probation contract of its own", jobs: probation, want: "- - ? - -", inLieu: true},
		// Its probation is a clause of the labour contract: insured from the first day.
		{code: "M05", what: "probation within a labour contract", jobs: []job{{kind: "employment", start: june, end: "2027-07-31", salary: 17_000_000}}, want: "+ + + + +"},
		{code: "M06", what: "contract for services", jobs: []job{{kind: "service", start: june, end: yearEnd}}, want: "- - - - -"},
		{code: "M07", what: "labour contract under a month", jobs: []job{{kind: "employment", start: june, end: "2026-06-19"}}, days: workdays(june, "2026-06-19"), want: "- - - - -", inLieu: true},
		{code: "M08", what: "labour contract of exactly a month", jobs: []job{{kind: "employment", start: june, end: juneEnd}}, want: "+ + + + +"},
		{code: "M09", what: "drawing a pension", facts: map[string]string{pensioner: "receiving"}, want: "- - a - -", inLieu: true},
		{code: "M10", what: "entitled to a pension, not drawing it", facts: map[string]string{pensioner: "eligible"}, want: "+ + + - +", inLieu: true},
		{code: "M11", what: "drawing another monthly allowance", facts: map[string]string{pensioner: "other"}, want: "? ? + ? ?"},
		{code: "M12", what: "foreigner for 12 months", facts: foreigner(), want: "+ + + - +", inLieu: true},
		{code: "M13", what: "foreigner for 11 months", jobs: []job{{kind: "employment", start: june, end: "2027-04-30"}}, facts: foreigner(), want: "- - - - -", inLieu: true},
		{code: "M14", what: "foreigner with no end", jobs: []job{{kind: "employment", start: june}}, facts: foreigner(), want: "? ? ? - ?", inLieu: true},
		{code: "M15", what: "foreigner transferred within the enterprise", facts: foreigner("vn.foreign_case", "transferred"), want: "- - - - -", inLieu: true},
		{code: "M16", what: "insured elsewhere", facts: map[string]string{elsewhere: "1"}, want: "e + e e ?"},
		{code: "M17", what: "part time below the floor", jobs: []job{{kind: "employment", start: june, end: yearEnd, salary: 2_339_999, partTime: new(true)}}, want: "- - - - -", inLieu: true},
		{code: "M18", what: "part time at the floor", jobs: []job{{kind: "employment", start: june, end: yearEnd, salary: 2_340_000, partTime: new(true)}}, want: "+ + + + +"},
		{code: "M19", what: "absent 14 days or more", days: few, want: "0 0 0 0 0"},
		{code: "M20", what: "absent 13 days", days: workdays(june, "2026-06-11"), want: "+ + + + +"},

		{code: "N01", what: "probation contract, drawing a pension", jobs: probation, facts: map[string]string{pensioner: "receiving"}, want: "- - a - -", inLieu: true},
		{code: "N02", what: "probation contract, insured elsewhere", jobs: probation, facts: map[string]string{elsewhere: "1"}, want: "- - e - -", inLieu: true},
		{code: "N03", what: "probation contract, absent", jobs: probation, days: few, want: "- - 0 - -", inLieu: true},
		{code: "N04", what: "foreigner on a probation contract", jobs: probation, facts: foreigner(), want: "- - - - -", inLieu: true},
		{code: "N05", what: "drawing a pension, insured elsewhere", facts: map[string]string{pensioner: "receiving", elsewhere: "1"}, want: "- - a - -", inLieu: true},
		{code: "N06", what: "foreigner, insured elsewhere", facts: foreigner(elsewhere, "1"), want: "e + e - ?", inLieu: true},
		{code: "N07", what: "insured elsewhere, absent", facts: map[string]string{elsewhere: "1"}, days: few, want: "e 0 e e 0"},
		{code: "N08", what: "contract for services, foreigner, drawing a pension, insured elsewhere", jobs: []job{{kind: "service", start: june, end: yearEnd}},
			facts: foreigner(elsewhere, "1", pensioner, "receiving"), want: "- - - - -"},
		{code: "N09", what: "foreigner, part time below the floor", jobs: []job{{kind: "employment", start: june, end: yearEnd, salary: 2_000_000, partTime: new(true)}}, facts: foreigner(), want: "- - - - -", inLieu: true},
		// Nothing is paid whichever case it is: it need not be stated.
		{code: "N11", what: "foreigner of an unstated case, absent", facts: map[string]string{"vn.nationality": "foreign"}, days: few, want: "0 0 0 - 0", inLieu: true},
		{code: "N10", what: "entitled to a pension, insured elsewhere", facts: map[string]string{pensioner: "eligible", elsewhere: "1"}, want: "e + e - ?", inLieu: true},

		{code: "P01", what: "from probation to a labour contract, 10 days in", want: "+ + + + +",
			jobs: []job{{kind: "probation", start: june, end: "2026-06-14"}, {kind: "employment", start: "2026-06-15", end: yearEnd}}},
		{code: "P02", what: "from probation to a labour contract, 15 days in", want: "? ? ? ? ?",
			jobs: []job{{kind: "probation", start: june, end: "2026-06-21"}, {kind: "employment", start: "2026-06-22", end: yearEnd}}},
		{code: "P03", what: "from a labour contract to one for services", want: "+ + + + +",
			jobs: []job{{kind: "employment", start: "2026-05-04", end: "2026-06-21"}, {kind: "service", start: "2026-06-22", end: yearEnd}}},
		{code: "P04", what: "two weeks more after a labour contract, 14 days in", want: "+ + + + +",
			jobs: []job{{kind: "employment", start: "2026-05-04", end: "2026-06-18"}, {kind: "employment", start: "2026-06-19", end: "2026-07-02"}}},
		{code: "P05", what: "three weeks more after a labour contract, 8 days in", want: "? ? ? ? ?",
			jobs: []job{{kind: "employment", start: "2026-05-04", end: "2026-06-10"}, {kind: "employment", start: "2026-06-11", end: juneEnd}}},
		{code: "P06", what: "a labour contract after one under a month, 15 days in", want: "? ? ? ? ?",
			jobs: []job{{kind: "employment", start: june, end: "2026-06-21"}, {kind: "employment", start: "2026-06-22", end: yearEnd}}},
		{code: "P07", what: "a labour contract renewed for longer, 15 days in", want: "+ + + + +",
			jobs: []job{{kind: "employment", start: "2026-05-04", end: "2026-06-21"}, {kind: "employment", start: "2026-06-22", end: yearEnd}}},
		{code: "P08", what: "foreigner renewed for 6 months, 8 days in", facts: foreigner(), want: "? ? ? - ?", inLieu: true,
			jobs: []job{{kind: "employment", start: "2025-06-11", end: "2026-06-10"}, {kind: "employment", start: "2026-06-11", end: "2026-12-10"}}},
	}
}

// expect works the case out by the law's rates, apart from the bundle and the engine.
func (c insuranceCase) expect() (out struct {
	employee, employer                   map[string]int64
	insured, gross, tax, net, cost, open int64
}) {
	salary, days := int64(20_000_000), int64(22)
	for _, j := range c.jobs {
		salary = cmp.Or(j.salary, salary)
	}
	if c.days != nil {
		days = int64(len(c.days))
	}
	out.gross = (2*salary*days + 22) / 44
	out.employee, out.employer = map[string]int64{}, map[string]int64{}
	marks := strings.Fields(c.want)
	base := min(salary, 20*2_340_000)
	// Per 10,000; unemployment insurance is capped by the minimum wage, region I.
	for i, s := range []struct {
		id                       string
		base, employee, employer int64
	}{{vn.SocialInsurance, base, 800, 1700}, {vn.AccidentInsurance, base, 0, 50}, {vn.HealthInsurance, base, 150, 300},
		{vn.UnemploymentInsurance, min(salary, 20*5_310_000), 100, 100}, {vn.UnionFee, base, 0, 200}} {
		if marks[i] == onTrial {
			out.open++
		} else if marks[i] != paid {
			continue
		}
		if i == 0 {
			out.insured = salary
		}
		out.employee[s.id], out.employer[s.id] = (s.base*s.employee+5000)/10_000, (s.base*s.employer+5000)/10_000
	}
	out.net, out.cost = out.gross, out.gross
	for _, n := range out.employee {
		out.net -= n
	}
	for _, n := range out.employer {
		out.cost += n
	}
	taxable, before := out.net-15_500_000, int64(0)
	for _, step := range [][2]int64{{10_000_000, 5}, {30_000_000, 10}, {60_000_000, 20}, {100_000_000, 30}, {1 << 50, 35}} {
		if part := min(taxable, step[0]) - before; part > 0 {
			out.tax += part * step[1]
		}
		before = step[0]
	}
	out.tax = (out.tax + 50) / 100
	out.net -= out.tax
	return out
}

// matrixFixture has everyone of the matrix at work in June: those the law settles in C, the rest in C2.
type matrixFixture struct {
	*factFixture
	settled, open  []insuranceCase
	ids            map[string]int64
	first, waiting int64 // the payrolls
}

func boolCmp(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

func (c insuranceCase) unsettled() bool { return strings.Contains(c.want, onTrial) }

func newMatrixFixture(t *testing.T) *matrixFixture {
	f := &matrixFixture{factFixture: newFactFixture(t), ids: map[string]int64{}}
	kinds := map[string]int64{}
	kindOf := func(j job) int64 {
		key := fmt.Sprint(j.kind, j.end != "")
		if kinds[key] == 0 {
			kinds[key] = must(t)(f.hrm.SaveContractType(f.hr, 0, hrm.ContractTypeInput{Name: "Loại " + key, FixedTerm: j.end != "", Active: true, Category: j.kind}))
		}
		return kinds[key]
	}
	f.contract(f.emp, sample{salary: 22_000_000}, "2026-01-01", "2026-12-31")
	worked := map[int64]map[int64][]string{f.a: {f.emp: full("2026-06")}, f.d2: {}}
	cases := insuranceCases()
	inMay := func(c insuranceCase) bool { return c.jobs != nil && c.jobs[0].start < june }
	slices.SortStableFunc(cases, func(a, b insuranceCase) int { return boolCmp(inMay(b), inMay(a)) })
	may := false
	for _, c := range cases {
		if !may && !inMay(c) {
			f.close(f.c, "2026-05", map[int64]map[int64][]string{f.a: {f.emp: full("2026-05")}}) // whoever joined in May was away
			may = true
		}
		unit := f.a
		if c.unsettled() {
			unit = f.d2
			f.open = append(f.open, c)
		} else {
			f.settled = append(f.settled, c)
		}
		jobs := c.jobs
		if jobs == nil {
			jobs = []job{{kind: "employment", start: june, end: yearEnd}}
		}
		e := employee(c.code, unit)
		e.HireDate = min(jobs[0].start, june)
		id := must(t)(f.hrm.CreateEmployee(f.pay, e))
		f.ids[c.code] = id
		for _, j := range jobs {
			var end *string
			if j.end != "" {
				end = &j.end
			}
			k := must(t)(f.hrm.CreateContract(f.pay, hrm.NewContract{EmployeeID: id, ContractFields: hrm.ContractFields{ContractTypeID: kindOf(j), StartDate: j.start, EndDate: end,
				PartTime: j.partTime, Terms: hrm.ContractTerms{Salary: cmp.Or(j.salary, 20_000_000), Lines: []hrm.ContractLine{}}}}))
			f.post(record.Ref{Type: "hrm.contract", ID: k}, 1)
		}
		for _, key := range slices.Sorted(maps.Keys(c.facts)) {
			f.check(f.state(id, key, c.facts[key], "2026-06"))
		}
		if worked[unit][id] = c.days; c.days == nil {
			worked[unit][id] = full("2026-06")
		}
	}
	f.timesheet(f.a, "2026-06", worked[f.a])
	f.timesheet(f.d2, "2026-06", worked[f.d2])
	for entity, into := range map[int64]*int64{f.c: &f.first, f.c2: &f.waiting} {
		p, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{LegalEntityID: entity, Month: "2026-06", PayDate: juneEnd})
		f.check(err)
		f.wantJob(p.JobID, "completed")
		*into = p.ID
	}
	return f
}

// marks is what a line says each fund made of someone.
func marks(all []hrm.LineCoverage) string {
	out := []string{paid, paid, paid, paid, paid}
	for _, c := range all {
		i := slices.Index([]string{vn.SocialInsurance, vn.AccidentInsurance, vn.HealthInsurance, vn.UnemploymentInsurance, vn.UnionFee}, c.Element)
		if i < 0 {
			return "unknown " + c.Element
		}
		switch by := deref(c.By); {
		case c.Open:
			out[i] = onTrial
		case c.Coverage == "covered_elsewhere" && by == "cơ quan BHXH":
			out[i] = agency
		case c.Coverage == "covered_elsewhere" && by == "công ty khác":
			out[i] = other
		default:
			out[i] = map[string]string{"not_covered": outside, "suspended": skipped}[c.Coverage]
		}
	}
	return strings.Join(out, " ")
}

// Each fund decides on its own whom it takes in. Every case is checked fund by fund: who is in,
// what the employee and the employer pay, the net pay and the cost.
func TestInsuranceMatrix(t *testing.T) {
	t.Parallel()
	f := newMatrixFixture(t)
	check := func(payroll int64, c insuranceCase) {
		t.Run(c.code+" "+c.what, func(t *testing.T) {
			l, w := f.line(payroll, f.ids[c.code]), c.expect()
			if got := marks(l.Coverage); got != c.want {
				t.Errorf("%s: %s, want %s (%+v)", schemesOf, got, c.want, l.Coverage)
			}
			for _, id := range []string{vn.SocialInsurance, vn.AccidentInsurance, vn.HealthInsurance, vn.UnemploymentInsurance, vn.UnionFee} {
				own, employer := l.Of(id, pay.ContributionItem), l.Of(id, pay.EmployerItem)
				if own != w.employee[id] || employer != w.employer[id] {
					t.Errorf("%s: employee %d, employer %d, want %d and %d", id, own, employer, w.employee[id], w.employer[id])
				}
			}
			if l.InsuranceBase != w.insured || l.PayrollLine.Gross != w.gross || l.IncomeTax != w.tax || l.PayrollLine.Net != w.net || l.PayrollLine.Cost != w.cost {
				t.Errorf("insured %d, gross %d, tax %d, net %d, cost %d; want %d, %d, %d, %d, %d", l.InsuranceBase, l.PayrollLine.Gross, l.IncomeTax, l.PayrollLine.Net, l.PayrollLine.Cost,
					w.insured, w.gross, w.tax, w.net, w.cost)
			}
			if got := slices.Contains(l.Warnings, vn.InLieu); got != c.inLieu {
				t.Errorf("owed in lieu: %v, want %v", got, c.inLieu)
			}
			for _, x := range l.Coverage {
				if deref(x.Reason) == "" {
					t.Errorf("%s gives no reason", x.Element)
				}
			}
		})
	}
	for _, c := range f.settled {
		check(f.first, c)
	}
	for _, c := range f.open {
		check(f.waiting, c)
	}

	// What the law leaves open is computed to be seen, never to be paid.
	wantErr(t, f.send(f.waiting), "policy_unsettled")
	items := map[string][]string{}
	for _, i := range f.payrollDoc(f.waiting).OpenItems {
		if i.Kind != "law" || i.Note == nil || i.Case == nil || i.Employees == nil || *i.Employees != len(i.People) {
			t.Errorf("open item %+v", i)
		}
		element, _, _ := strings.Cut(i.Key, "/")
		for _, p := range i.People {
			items[p.Code] = append(items[p.Code], element)
		}
	}
	for _, c := range f.open {
		if got := len(items[c.code]); int64(got) != c.expect().open {
			t.Errorf("%s waits for %v", c.code, items[c.code])
		}
	}
	f.check(f.send(f.first))
	t.Run("payslip", f.payslips)
	t.Run("D02-LT", f.d02)
}

// The payslip says of every fund it takes nothing for what became of it.
func (f *matrixFixture) payslips(t *testing.T) {
	var user *int64
	f.check(f.system.QueryRow(f.admin, `UPDATE hrm.employees e SET user_id = NULL FROM (SELECT id, user_id FROM hrm.employees WHERE id = $1) o WHERE e.id = o.id RETURNING o.user_id`, f.emp).Scan(&user))
	for _, c := range f.settled {
		f.exec(`UPDATE hrm.employees SET user_id = NULL WHERE user_id = $1`, user)
		f.exec(`UPDATE hrm.employees SET user_id = $1 WHERE id = $2`, user, f.ids[c.code])
		s, err := f.hrm.MyPayslip(f.e, f.first, f.ids[c.code])
		if err != nil {
			t.Fatalf("%s: %v", c.code, err)
		}
		if got, w := marks(s.Coverage), c.expect(); got != c.want || s.Amounts.Net != w.net {
			t.Errorf("%s: %s, net %d; want %s, %d", c.code, got, s.Amounts.Net, c.want, w.net)
		}
	}
	f.exec(`UPDATE hrm.employees SET user_id = NULL WHERE user_id = $1`, user)
	f.exec(`UPDATE hrm.employees SET user_id = $1 WHERE id = $2`, user, f.emp)
	f.printPayslip(f.pay, f.first, f.ids["N01"], "completed")
}

// The report to the social insurance agency has those who joined its fund in the month, no one else.
func (f *matrixFixture) d02(t *testing.T) {
	rows, _ := f.exportReport(f.rep, "hrm.report.d02lt", `{"legal_entity_id":`+itoa(f.c)+`,"month":"2026-06"}`)
	got := map[string]string{}
	for _, r := range rows[1:] {
		got[r[dName]] = r[dKind] + " " + r[dSal]
	}
	want := map[string]string{}
	for _, c := range f.settled {
		if strings.HasPrefix(c.want, paid) {
			want["Nhân viên "+c.code] = fmt.Sprint("Tăng lao động ", c.expect().insured)
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("listed\n%v, want\n%v", got, want)
	}
}

// blind is someone who runs payrolls and may not see what employees state.
func (f *matrixFixture) blind() context.Context { return f.ctxFor("blind", "payroll@*") }

// Who may not see what employees state learns nothing of it from a payroll: not from a fund's
// reason, nor from what is open, nor from a warning.
func TestInsuranceKeepsStatements(t *testing.T) {
	t.Parallel()
	f := newMatrixFixture(t)
	blind := f.blind()
	// Nor does the file, whoever made it.
	for _, r := range f.exportedPayroll(f.first) {
		if text := strings.Join(r, " "); strings.Contains(text, "lương hưu") || strings.Contains(text, "công ty khác") || strings.Contains(text, "cơ quan BHXH") {
			t.Errorf("the export tells: %s", text)
		}
	}
	for _, id := range []int64{f.first, f.waiting} {
		p, err := f.hrm.Payroll(blind, id)
		f.check(err)
		cases := map[int64]insuranceCase{}
		for _, c := range slices.Concat(f.settled, f.open) {
			cases[f.ids[c.code]] = c
		}
		for _, l := range p.Lines {
			c := cases[l.EmployeeID]
			for _, x := range l.Coverage {
				if x.Coverage == "withheld" && (x.Reason != nil || x.By != nil || x.Open) {
					t.Errorf("%s: %s tells %q", c.code, x.Element, deref(x.Reason))
				}
				if _, stated := c.facts[pensioner]; x.Coverage != "withheld" && stated && c.jobs == nil {
					t.Errorf("%s: %s is told: %q", c.code, x.Element, deref(x.Reason))
				}
			}
			if c.code == "M09" && slices.Contains(l.Warnings, vn.InLieu) {
				t.Error("the warning tells of a pension")
			}
			if c.code == "M04" && !slices.Contains(l.Warnings, vn.InLieu) {
				t.Error("the contract alone is why, and no warning")
			}
		}
		for _, i := range p.OpenItems {
			personal := i.Case == nil
			if personal && (i.People != nil || i.Note != nil || i.Employees != nil && *i.Employees < 3) {
				t.Errorf("open item tells %+v", i)
			}
			// The rules' names are no secret; which of them someone falls under is.
			for _, word := range []string{"pension", "elsewhere", "allowance", "foreign"} {
				if strings.Contains(i.Key, word) {
					t.Errorf("open item says %s", i.Key)
				}
			}
		}
	}
}
