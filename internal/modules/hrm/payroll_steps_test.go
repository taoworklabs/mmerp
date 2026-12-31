package hrm_test

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/core/setting"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// explained checks, once a test is over, that every payroll it computed can be explained to the đồng:
// whatever cases tests come to have, the steps have to follow. Of a payroll the last three hired are checked,
// or as many as the test asks for.
func (f *payrollFixture) explained() {
	if f.t.Failed() || f.opaque {
		return
	}
	ctx := context.WithoutCancel(f.pay)
	rows, err := f.system.Query(context.WithoutCancel(f.admin), `SELECT id, employee_id, rounding FROM (
		SELECT p.id, l.employee_id, coalesce(p.policy->>'rounding', '') AS rounding, row_number() OVER (PARTITION BY p.id ORDER BY l.employee_id DESC) AS n
		FROM hrm.payrolls p JOIN hrm.payroll_lines l ON l.payroll_id = p.id WHERE p.computed_at IS NOT NULL) x WHERE n <= $1 ORDER BY 1, 2`, cmp.Or(f.explains, 3))
	if err != nil {
		f.t.Errorf("payrolls to explain: %v", err)
		return
	}
	type line struct {
		payroll, employee int64
		rounding          string
	}
	var all []line
	for rows.Next() {
		var l line
		if err := rows.Scan(&l.payroll, &l.employee, &l.rounding); err != nil {
			f.t.Error(err)
		}
		all = append(all, l)
	}
	rows.Close()
	for _, l := range all {
		p, err := f.hrm.PayrollSteps(ctx, l.payroll, l.employee)
		if e, ok := errors.AsType[*platform.Error](err); ok && (e.Code == "not_found" || e.Code == "forbidden") {
			continue // the test took the payroll away from them
		}
		if err != nil {
			f.t.Errorf("payroll %d, employee %d: %v", l.payroll, l.employee, err)
			continue
		}
		if !p.Known {
			f.t.Errorf("payroll %d does not explain employee %s", l.payroll, p.EmployeeCode)
			continue
		}
		for _, bad := range wrongSteps(p, l.rounding == "total") {
			f.t.Errorf("payroll %d, %s: %s", l.payroll, p.EmployeeCode, bad)
		}
	}
}

// wrongSteps works every step out as it reads, and lists those that do not come to the amounts kept. Rounded
// in total, a share of the rounding differences is in each.
func wrongSteps(p hrm.PaySteps, total bool) (out []string) {
	off := int64(0)
	if total {
		off = 1
	}
	want := func(what string, got, want, within int64) {
		if d := got - want; d > within || d < -within {
			out = append(out, fmt.Sprintf("%s comes to %d, kept %d", what, got, want))
		}
	}
	num := decimal.RequireFromString
	std := decimal.NewFromInt(int64(max(p.StandardDays, 1)))
	var earned, overtime, others int64
	for _, s := range p.Segments {
		monthly := s.Salary
		for _, l := range s.Lines {
			monthly += l.Amount
		}
		want("a segment's month", monthly, s.Monthly, 0)
		want("a segment", platform.Round(decimal.NewFromInt(monthly).Mul(num(s.PaidDays)).Div(std)), s.Amount, 0)
		earned += s.Amount
	}
	raw := decimal.Zero
	for _, o := range p.Overtime {
		n := decimal.NewFromInt(o.Monthly).Mul(num(o.Hours)).Mul(num(o.Rate)).Div(std).Div(num(p.HoursPerDay))
		want("overtime", platform.Round(n), o.Amount, 0)
		raw = raw.Add(n)
	}
	overtime = platform.Round(raw)
	for _, o := range p.Others {
		others += o.Amount
		switch {
		case o.Days != "":
			want("the leave", platform.Round(decimal.NewFromInt(o.Salary).Mul(num(o.Days)).Div(decimal.NewFromInt(int64(o.StandardDays)))), o.Amount, off)
		case o.Kind == "severance":
			want("the severance", platform.Round(num(o.Years).Mul(num(o.Average)).Div(decimal.NewFromInt(2))), o.Amount, off)
		case o.Kind == "job_loss":
			want("the job-loss allowance", platform.Round(decimal.Max(num(o.Years), decimal.NewFromInt(2)).Mul(num(o.Average))), o.Amount, off)
		}
	}
	of := p.Amounts.Of
	want("the days", earned, of("earned", pay.EarningItem), off*int64(len(p.Segments)))
	want("the overtime", overtime, of("overtime", pay.EarningItem), off)
	gross := of("earned", pay.EarningItem) + of("overtime", pay.EarningItem) + others
	want("the gross", gross, p.Amounts.Gross, 0)
	var paid int64
	for _, s := range p.Funds {
		paid += s.Employee
		for side, x := range map[string]struct {
			rate *string
			n    int64
		}{"employee": {s.EmployeeRate, s.Employee}, "employer": {s.EmployerRate, s.Employer}} {
			if x.rate != nil {
				want(s.Element+" of the "+side, platform.Round(decimal.NewFromInt(s.PaidOn).Mul(num(*x.rate))), x.n, off)
			} else {
				want(s.Element+" without a rate, of the "+side, 0, x.n, 0)
			}
		}
		if s.Cap != nil && (*s.Cap != s.PaidOn || s.Salary <= *s.Cap) || s.Cap == nil && s.Salary != s.PaidOn {
			out = append(out, fmt.Sprintf("%s is due on %d, paid on %d", s.Element, s.Salary, s.PaidOn))
		}
	}
	t := p.Tax
	if t == nil {
		return append(out, "nothing said of the tax")
	}
	income := p.Amounts.Gross
	for _, x := range t.Exempt {
		income -= x.Amount
	}
	want("the income to tax", income, t.Income, 0)
	want("what is withheld", t.Amount, of(t.Element, pay.TaxItem), 0)
	want("the net", p.Amounts.Gross-paid-t.Amount, p.Amounts.Net, 0)
	left, held := t.Income-t.Insurance, int64(0)
	if e := t.Earlier; e != nil {
		left, held = left+e.Income-e.Insurance, e.Withheld
	}
	for _, d := range t.Deductions {
		left -= d.Amount
	}
	if t.Coverage == nil || t.Coverage.Coverage == "covered" {
		want("what is taxed", max(left, 0), t.Base, 0)
		due := decimal.Zero
		for _, s := range t.Slices {
			want("a slice", platform.Round(decimal.NewFromInt(s.On).Mul(num(s.Rate))), s.Amount, 0)
			due = due.Add(decimal.NewFromInt(s.On).Mul(num(s.Rate)))
		}
		if t.Rate != nil {
			due = decimal.NewFromInt(t.Base).Mul(num(*t.Rate))
		}
		want("the tax due", platform.Round(due), t.Due, off)
	}
	want("the tax of this payment", t.Due+t.Carried+t.SetAside-held, t.Amount, 0)
	if c := p.Changes; c != nil {
		n := int64(0)
		for _, x := range c.Items {
			n += x.Amount
		}
		want("the changes", n, c.Net, 0)
	}
	return out
}

// steps are what HR reads of a line, as they are sent.
func (f *payrollFixture) steps(ctx context.Context, payroll, emp int64) hrm.PaySteps {
	f.t.Helper()
	p, err := f.hrm.PayrollSteps(ctx, payroll, emp)
	f.check(err)
	return p
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// The example of the design: each step reads as it is worked out, and against July only what changed is told.
func TestPaySteps(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.contract(f.emp, sample{salary: 28_000_000, allowance: 2_000_000}, "2026-01-01", "2027-12-31")
	july := full("2026-07")
	f.timesheet(f.a, "2026-07", map[int64][]string{f.emp: july[1:]})
	id := must(t)(f.hrm.CreateOvertime(f.hr, hrm.NewOvertime{EmployeeID: &f.emp, OvertimeFields: ot("2026-08-12", "weekday", "10", "0")}))
	f.post(record.Ref{Type: "hrm.overtime_request", ID: id}, 1)
	f.timesheet(f.a, "2026-08", map[int64][]string{f.emp: full("2026-08")})
	a := f.paidBy(f.c, "2026-07", "2026-07-31", "completed")
	f.check(f.send(a))
	b := f.paidBy(f.c, "2026-08", "2026-08-31", "completed")

	p := f.steps(f.pay, b, f.emp)
	if s := p.Segments; len(s) != 1 || s[0].Monthly != 30_000_000 || s[0].PaidDays != "21" || p.StandardDays != 21 || s[0].Amount != 30_000_000 || len(s[0].Lines) != 1 {
		t.Errorf("the days: %+v", s)
	}
	if o := p.Overtime; len(o) != 1 || o[0].Rate != "1.5" || o[0].Hours != "10" || o[0].ExemptHours != "10" || o[0].Amount != 2_678_571 || p.HoursPerDay != "8" {
		t.Errorf("the overtime: %+v", o)
	}
	if n := len(p.Funds); n != 5 || deref(p.Funds[0].EmployeeRate) != "0.08" || p.Funds[0].PaidOn != 30_000_000 || p.Funds[0].Cap != nil {
		t.Errorf("the funds: %s", asJSON(t, p.Funds))
	}
	x := p.Tax
	if x.Income != 30_000_000 || x.Insurance != 3_150_000 || x.Base != 11_350_000 || x.Amount != 635_000 || p.Amounts.Net != 28_893_571 || x.Earlier != nil || x.Reason != nil {
		t.Errorf("the tax: %s", asJSON(t, x))
	}
	if got := asJSON(t, x.Slices); got != `[{"rate":"0.05","on":10000000,"amount":500000},{"rate":"0.1","on":1350000,"amount":135000}]` {
		t.Errorf("the slices: %s", got)
	}
	if got := asJSON(t, x.Deductions); got != `[{"per":"personal_allowances","each":15500000,"amount":15500000}]` {
		t.Errorf("the deductions: %s", got)
	}
	if got := asJSON(t, x.Exempt); got != `[{"code":"overtime","name":null,"amount":2678571}]` {
		t.Errorf("exempt: %s", got)
	}
	if p.Changes == nil || p.Changes.Month != "2026-07" || p.Changes.PayrollID != a || p.Changes.Net != 3_852_484 {
		t.Fatalf("against July: %s", asJSON(t, p.Changes))
	}
	var got string
	for _, c := range p.Changes.Items {
		got += fmt.Sprintf("%s %+d", c.Code, c.Amount)
		for _, r := range c.Reasons {
			got += fmt.Sprintf(" %s %s→%s", r.What, r.Was, r.Now)
		}
		got += "\n"
	}
	if want := "earned +1304348 days 22/23→21/21\novertime +2678571 hours 0→10\nvn.pit -130435 taxed_on 10045652→11350000\n"; got != want {
		t.Errorf("what changed:\n%swant\n%s", got, want)
	}
	if n := f.steps(f.pay, a, f.emp); n.Changes != nil {
		t.Errorf("July against nothing: %+v", n.Changes)
	}
}

// The rules changed since a payroll closed do not change what it says of itself; one đồng off in what it
// kept, and it says nothing.
func TestPayStepsStand(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.contract(f.emp, sample{salary: 60_000_000}, "2026-01-01", "2027-12-31")
	f.timesheet(f.a, "2026-08", map[int64][]string{f.emp: full("2026-08")})
	id := f.paidBy(f.c, "2026-08", "2026-08-31", "completed")
	f.check(f.send(id))
	was := asJSON(t, f.steps(f.pay, id, f.emp))
	if !strings.Contains(was, `"cap":50600000,"paid_on":50600000`) {
		t.Errorf("does not tell of the cap: %s", was)
	}
	f.hrm.Ship(next(t, func(b *pay.Bundle) {
		set(b, "vn.si_employee", "0.09")
		set(b, "vn.personal_deduction", "20000000")
	}))
	f.check(f.hrm.DecidePolicyUpdate(f.approver(), hrm.PolicyUpdateDecision{Digest: f.policy(f.pay).Update.Digest, Decision: "approve"}))
	if now := asJSON(t, f.steps(f.pay, id, f.emp)); now != was {
		t.Errorf("explained by later rules:\n%s\nwas\n%s", now, was)
	}

	const aad = "hrm.payroll_lines.data"
	var data []byte
	f.check(f.system.QueryRow(f.admin, `SELECT data FROM hrm.payroll_lines WHERE payroll_id = $1`, id).Scan(&data))
	raw, err := platform.Decrypt(f.admin, aad, data)
	f.check(err)
	off := strings.Replace(string(raw), `"salary":60000000`, `"salary":60000001`, 1)
	if off == string(raw) {
		t.Fatalf("no salary in %s", raw)
	}
	f.exec(`UPDATE hrm.payroll_lines SET data = $2 WHERE payroll_id = $1`, id, platform.Encrypt(f.admin, aad, []byte(off)))
	f.opaque = true
	if p := f.steps(f.pay, id, f.emp); p.Known || len(p.Segments)+len(p.Funds) > 0 || p.Tax != nil || p.Amounts.Net == 0 {
		t.Errorf("explains what does not come to the amounts kept: %s", asJSON(t, p))
	}
}

// Two payments of a month: the tax of the second is that of both, less what the first withheld.
func TestPayStepsOfTwoPayments(t *testing.T) {
	t.Parallel()
	f := adding(t)
	april := f.paidBy(f.c, "2026-04", "2026-05-05", "completed")
	f.check(f.send(april))
	p := f.steps(f.pay, f.paidBy(f.c, "2026-05", "2026-05-29", "completed"), f.emp)
	x := p.Tax
	if x.Earlier == nil || *x.Earlier != (hrm.StepEarlier{Income: 30_000_000, Insurance: 3_150_000, Withheld: 635_000}) ||
		x.Base != 38_200_000 || x.Due != 4_140_000 || x.Amount != 3_505_000 || len(x.Slices) != 3 {
		t.Errorf("the tax of both: %s", asJSON(t, x))
	}
	if p.Changes == nil || !strings.Contains(asJSON(t, p.Changes), `{"what":"earlier","was":"0","now":"30000000"}`) {
		t.Errorf("against April: %s", asJSON(t, p.Changes))
	}
}

// The cap of July is another than that of June: whoever is above it is told so.
func TestPayStepsNameTheCap(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	f.contract(f.emp, sample{salary: 60_000_000}, "2026-01-01", "2027-12-31")
	for _, m := range []string{"2026-06", "2026-07"} {
		f.timesheet(f.a, m, map[int64][]string{f.emp: full(m)})
	}
	f.check(f.send(f.paidBy(f.c, "2026-06", "2026-06-30", "completed")))
	p := f.steps(f.pay, f.paidBy(f.c, "2026-07", "2026-07-31", "completed"), f.emp)
	if got := asJSON(t, p.Changes); !strings.Contains(got, `{"what":"cap","was":"46800000","now":"50600000"}`) {
		t.Errorf("against June: %s", got)
	}
}

// Who may read which steps: pay is for who may see pay, what rests on statements for who may see those, and
// an employee sees their own once closed, without what the employer pays.
func TestPayStepsReaders(t *testing.T) {
	t.Parallel()
	f := newPayrollFixture(t)
	other := f.hired("O", "2026-01-05", f.a, nil)
	f.contract(f.emp, sample{salary: 30_000_000}, "2026-01-01", "2027-12-31")
	f.contract(other, sample{salary: 30_000_000}, "2026-01-05", "2027-12-31")
	f.check(f.state(other, "vn.nationality", "foreign", "2026-08"))
	f.check(f.state(other, "vn.foreign_case", "treaty", "2026-08"))
	f.check(f.state(other, "vn.tax_residence", "non_resident", "2026-08"))
	f.timesheet(f.a, "2026-08", map[int64][]string{f.emp: full("2026-08"), other: full("2026-08")})
	id := f.paidBy(f.c, "2026-08", "2026-08-31", "completed")

	if x := f.steps(f.pay, id, other).Tax; deref(x.Rate) != "0.2" || x.Withheld || x.Reason == nil || x.Amount != 6_000_000 {
		t.Errorf("a non-resident: %s", asJSON(t, x))
	}
	plain := f.steps(f.ctxFor("plain", "payroll@*"), id, other)
	if x := plain.Tax; x.Rate != nil || !x.Withheld || x.Reason != nil || len(x.Basis) > 0 || x.Amount != 6_000_000 {
		t.Errorf("told to who may not read statements: %s", asJSON(t, x))
	}
	for _, s := range plain.Funds {
		if s.Coverage != nil && (s.Coverage.Coverage != "withheld" || s.Coverage.Reason != nil) {
			t.Errorf("%s says why: %s", s.Element, asJSON(t, s.Coverage))
		}
	}
	_, err := f.hrm.PayrollSteps(f.ctxFor("totals", "payroll_viewer@*"), id, other)
	wantErr(t, err, "forbidden")
	_, err = f.hrm.PayrollSteps(f.ctxFor("nobody"), id, other)
	wantErr(t, err, "not_found")
	_, err = f.hrm.PayrollSteps(f.pay, id, 999_999)
	wantErr(t, err, "not_found")

	_, err = f.hrm.MyPayslipSteps(f.e, id, 0)
	wantErr(t, err, "not_found") // a draft
	f.check(f.send(id))
	views := f.auditCount("hrm.own_payslip_viewed")
	mine, err := f.hrm.MyPayslipSteps(f.e, id, 0)
	f.check(err)
	got := asJSON(t, mine)
	if mine.EmployeeID != f.emp || !mine.Known || mine.Amounts.Cost != 0 || len(mine.Funds) != 3 || strings.Contains(got, `"class":"employer"`) || strings.Contains(got, `"of":"employer"`) || slices.ContainsFunc(mine.Funds, func(s hrm.StepFund) bool { return s.EmployerRate != nil || s.Employer != 0 }) || f.auditCount("hrm.own_payslip_viewed") != views+1 {
		t.Errorf("their own: %s", got)
	}
	_, err = f.hrm.MyPayslipSteps(f.e, id, other)
	wantErr(t, err, "not_found")
}

// Rounded in total, everyone's steps still come to their pay.
func TestPayStepsRoundedInTotal(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.explains = 10
	f.check(f.core.Setting.SetFor(f.admin, f.c, setting.Rounding, "total"))
	f.contract(f.emp, sample{salary: 22_345_678}, "2026-01-01", "2026-12-31")
	days := map[int64][]string{f.emp: full("2026-08")[3:]}
	for i, salary := range []int64{6_111_111, 31_999_999, 61_234_567} {
		days[f.hire(fmt.Sprintf("D%d", i), f.a, "2026-01-05", salary)] = full("2026-08")[i:]
	}
	f.close(f.c, "2026-08", map[int64]map[int64][]string{f.a: days})

	// From February 2027 the accident fund asks of the legal entity: whoever is outside it never asked, and
	// is told their steps all the same.
	probation := f.hired("P", "2027-03-01", f.a, nil)
	f.under(probation, f.kind("Thử việc", "probation", true), "2027-03-01", "2027-04-30")
	f.contract(f.emp, sample{salary: 22_345_678}, "2027-01-01", "2027-12-31")
	f.timesheet(f.a, "2027-03", map[int64][]string{f.emp: full("2027-03"), probation: full("2027-03")})
	id := f.paidBy(f.c, "2027-03", "2027-03-31", "completed")
	if p := f.steps(f.pay, id, probation); !p.Known || p.Rounding != "total" {
		t.Errorf("on probation beside someone insured: %s", asJSON(t, p))
	}
}

// Against the month before, only what made the difference is named: a raise within that month, not the
// days of two months worked in full.
func TestPayChangesNameTheCause(t *testing.T) {
	t.Parallel()
	f := newReportFixture(t)
	f.contract(f.emp, sample{salary: 20_000_000}, "2026-01-01", "2026-12-31")
	f.appendix(f.emp, "2026-07-16", 25_000_000)
	for _, m := range []string{"2026-07", "2026-08", "2026-09"} {
		f.close(f.c, m, map[int64]map[int64][]string{f.a: {f.emp: full(m)}})
	}
	rows, err := f.system.Query(f.admin, `SELECT id FROM hrm.payrolls ORDER BY period_start`)
	f.check(err)
	var ids []int64
	for rows.Next() {
		var id int64
		f.check(rows.Scan(&id))
		ids = append(ids, id)
	}
	rows.Close()
	raised := f.steps(f.pay, ids[1], f.emp).Changes
	if got := asJSON(t, raised.Items[0].Reasons); raised.Items[0].Code != "earned" || got != `[{"what":"monthly","was":"20000000;25000000","now":"25000000"}]` {
		t.Errorf("after the raise: %s", asJSON(t, raised))
	}
	if same := f.steps(f.pay, ids[2], f.emp).Changes; same == nil || len(same.Items) > 0 || same.Net != 0 {
		t.Errorf("two months alike: %s", asJSON(t, same))
	}
}

// Whose deduction another legal entity takes is told so, if one may read what they stated.
func TestPayStepsDeductedElsewhere(t *testing.T) {
	t.Parallel()
	f := severalJobs(t)
	f.both()
	f.works("2026-08", full("2026-08"), full("2026-08"))
	f.check(f.state(f.two, "personal_deduction_place", fmt.Sprint(f.c), "2026-08"))
	b := f.paid(f.c2, "2026-08")
	if x := f.steps(f.pay, b, f.two).Tax; !slices.Equal(x.Elsewhere, []string{"personal_allowances"}) || len(x.Deductions) > 0 {
		t.Errorf("at the second job: %s", asJSON(t, x))
	}
	if x := f.steps(f.ctxFor("plain", "payroll@*"), b, f.two).Tax; len(x.Elsewhere) > 0 {
		t.Errorf("told to who may not read statements: %v", x.Elsewhere)
	}
}
