package hrm

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/dataio"
	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// pitFrom is the first period of the Thông tư 89/2026 forms.
var pitFrom = time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)

// pitAmounts sums taxable pay of one tax class. Deductions are what the payrolls took off to
// withhold on account, not what a year gives (annualDeduction).
type pitAmounts struct {
	TNCT, Exempt, Insurance, Deductions, Assessable, Tax int64
	// InsuranceOff is how much of Insurance the calculation took off before the tax.
	InsuranceOff       int64
	Dependents         int // deducted on the last payroll
	DependentDeduction int64
}

func (a *pitAmounts) add(b pitAmounts) {
	a.TNCT, a.Exempt, a.Insurance, a.Deductions = a.TNCT+b.TNCT, a.Exempt+b.Exempt, a.Insurance+b.Insurance, a.Deductions+b.Deductions
	a.Assessable, a.Tax, a.InsuranceOff, a.DependentDeduction = a.Assessable+b.Assessable, a.Tax+b.Tax, a.InsuranceOff+b.InsuranceOff, a.DependentDeduction+b.DependentDeduction
}

// pitAmountsOf reads one line; taxable income (TNCT) is what was paid less the tax-free part.
func pitAmountsOf(l payrollLine) pitAmounts {
	a := l.Result.Amounts
	base := func(code string) int64 { return a.Of(code, pay.TaxBaseItem) }
	out := pitAmounts{TNCT: a.Gross - base(vn.Exempt), Exempt: base(vn.Exempt), Insurance: a.Sum(pay.ContributionItem),
		Deductions: base(vn.PersonalDeduction) + base(vn.DependentDeduction), DependentDeduction: base(vn.DependentDeduction),
		Assessable: base(vn.Taxable), Tax: a.Of(vn.IncomeTax, pay.TaxItem)}
	if d := l.of(vn.IncomeTax); d == nil || d.Coverage == pay.Covered {
		out.InsuranceOff = min(out.Insurance, max(0, out.TNCT-out.Deductions-out.Assessable))
	}
	return out
}

// pitPerson is what one person was paid, by tax class.
type pitPerson struct {
	Of     map[string]*pitAmounts
	Latest string // the class of their latest pay
	Labour bool   // under a labour contract at some time of the report's period
}

// of is what they were paid under a class, zero when nothing.
func (p *pitPerson) of(class string) pitAmounts {
	if a := p.Of[class]; a != nil {
		return *a
	}
	return pitAmounts{}
}

// sumPIT adds up each employee's pay over the payrolls, recognised when it was paid, line by line
// under its own class. person names what a person's profiles count under, itself for those not in it.
func sumPIT(months []reportMonth, classes pitClasses, person map[int64]int64) map[int64]*pitPerson {
	out := map[int64]*pitPerson{}
	for _, m := range months {
		now := map[*pitAmounts]bool{} // those this payroll added to
		for _, profile := range slices.Sorted(maps.Keys(m.Lines)) {
			id := cmp.Or(person[profile], profile)
			p := out[id]
			if p == nil {
				p = &pitPerson{Of: map[string]*pitAmounts{}}
				out[id] = p
			}
			p.Latest = classes[lineKey{m.ID, profile}].Class
			a := p.Of[p.Latest]
			if a == nil {
				a = &pitAmounts{}
				p.Of[p.Latest] = a
			}
			a.add(pitAmountsOf(m.Lines[profile]))
			// Of two profiles on one payroll, one deducts them.
			n := 0
			if _, deducts := m.Lines[profile].Input.Deducts(); deducts {
				n = m.Lines[profile].Input.Dependents
			}
			if now[a] {
				n = max(n, a.Dependents)
			}
			a.Dependents, now[a] = n, true
		}
	}
	return out
}

// withLabour marks who was under a labour contract with the legal entity in the months from first,
// and had not left before them; so was whom it paid by the schedule before it used mmerp, whose contract
// may not be here.
func withLabour(ctx context.Context, entity int64, first time.Time, months int, paid []reportMonth, emps []store.ReportEmployeesRow, person map[int64]int64, people map[int64]*pitPerson) error {
	ids := make([]int64, len(emps))
	for i, e := range emps {
		ids[i] = e.ID
	}
	contracts, err := contractsOf(ctx, entity, ids, first, first.AddDate(0, months, -1).Format(time.DateOnly))
	if err != nil {
		return err
	}
	for _, e := range emps {
		if e.TerminationDate.Valid && e.TerminationDate.Time.Before(first) {
			continue
		}
		if slices.ContainsFunc(contracts[e.ID], func(c payContract) bool { return c.Original && labour(&c) }) {
			people[cmp.Or(person[e.ID], e.ID)].Labour = true
		}
	}
	for _, m := range paid {
		for id := range m.Lines {
			if m.Class == vn.Progressive {
				people[cmp.Or(person[id], id)].Labour = true
			}
		}
	}
	return nil
}

// withholding is the part of 05/KK and of section I of 05/QTT the two forms share, by code of
// 05/KK. Amounts go by the class of each line; a person is counted once, as resident or not by
// their latest pay.
func withholding(people map[int64]*pitPerson) map[string]int64 {
	v := map[string]int64{"[15]": int64(len(people))}
	for _, p := range people {
		taxed := int64(0)
		for class, a := range p.Of {
			income, due, base, tax := "[21]", "[30]", "[33]", "[43]"
			if class == vn.NonResident {
				income, due, base, tax = "[22]", "[31]", "[34]", "[44]"
			}
			v["[24]"] += a.Exempt
			v[income] += a.TNCT
			v[base] += a.Assessable
			v[tax] += a.Tax
			if a.Tax > 0 {
				v[due] += a.TNCT
			}
			taxed += a.Tax
		}
		resident := p.Latest != vn.NonResident
		if resident && p.Labour {
			v["[16]"]++
		}
		switch {
		case taxed > 0 && resident:
			v["[18]"]++
		case taxed > 0:
			v["[19]"]++
		}
	}
	for total, of := range map[string][2]string{"[17]": {"[18]", "[19]"}, "[20]": {"[21]", "[22]"}, "[29]": {"[30]", "[31]"}, "[32]": {"[33]", "[34]"}, "[42]": {"[43]", "[44]"}} {
		v[total] = v[of[0]] + v[of[1]]
	}
	v["[28]"], v["[35]"] = v["[24]"], v["[42]"]
	return v
}

// indicatorRows writes the header fields, then one row per indicator; a code without a value is 0.
func indicatorRows(entity iam.OrgUnit, period string, layout []indicator, values map[string]int64) [][]any {
	name, tax, address := entityHeader(entity)
	rows := [][]any{
		{"", "Kỳ tính thuế", "[01]", period},
		{"", "Tên người nộp thuế", "[04]", name},
		{"", "Mã số thuế", "[05]", tax},
		{"", "Địa chỉ", "[06]", address},
	}
	for _, in := range layout {
		var v any = values[in.Code]
		if in.Code == "" {
			v = "" // a section title
		}
		rows = append(rows, []any{in.STT, in.Label, in.Code, v})
	}
	return rows
}

var indicatorHeader = []string{"STT", "Chỉ tiêu", "Mã", "Giá trị"}

// pitBasis reads the payrolls paid in the months and checks the actor may see every employee
// they add up and that the class of each line is known.
func (s *Service) pitBasis(ctx context.Context, entity int64, first time.Time, months int) (reportBasis, map[int64]*pitPerson, error) {
	b, err := s.paidBasis(ctx, entity, first, months)
	if err != nil {
		return b, nil, err
	}
	emps, err := reportEmployees(ctx, b.employeeIDs())
	if err != nil {
		return b, nil, err
	}
	if err := s.requireReportSensitive(ctx, emps); err != nil {
		return b, nil, err
	}
	classes, err := s.reportClasses(ctx, b, emps)
	if err != nil {
		return b, nil, err
	}
	rows, err := store.PeopleOf.Run(ctx, b.employeeIDs())
	if err != nil {
		return b, nil, err
	}
	person := map[int64]int64{}
	for _, r := range rows {
		person[r.Profile] = r.Person
	}
	people := sumPIT(b.Months, classes, person)
	return b, people, withLabour(ctx, entity, first, months, b.Months, emps, person, people)
}

// exportPIT05KK is the quarterly PIT return of a legal entity.
func (s *Service) exportPIT05KK(ctx context.Context, params json.RawMessage) (dataio.Sheet, error) {
	p, err := parseReportParams(params)
	if err != nil {
		return dataio.Sheet{}, err
	}
	year, q, err := parseQuarter(p.Quarter)
	if err != nil {
		return dataio.Sheet{}, err
	}
	first := time.Date(year, time.Month(3*q-2), 1, 0, 0, 0, 0, time.UTC)
	if first.Before(pitFrom) {
		return dataio.Sheet{}, ErrReportFormNotSupported
	}
	b, people, err := s.pitBasis(ctx, p.LegalEntityID, first, 3)
	if err != nil {
		return dataio.Sheet{}, err
	}
	period := "Quý " + strconv.Itoa(q) + " năm " + strconv.Itoa(year)
	rows := indicatorRows(b.Entity, period, layout05KK_TT89_2026, withholding(people))
	name := fmt.Sprintf("05-KK-TNCN %s Q%d-%d", b.Entity.Name, q, year)
	return reportSheet(name, indicatorHeader, rows, nil, p.LegalEntityID, b.employeeIDs())
}

// waivedUpTo is the most tax still due that is forgiven to someone the company finalises for.
const waivedUpTo = 50_000

// yearBrackets turns the monthly schedule into the yearly one.
func yearBrackets(b []pay.Bracket) []pay.Bracket {
	out := make([]pay.Bracket, len(b))
	twelve := decimal.NewFromInt(12)
	for i, x := range b {
		out[i] = pay.Bracket{Rate: x.Rate}
		if x.Upper != nil {
			u := x.Upper.Mul(twelve)
			out[i].Upper = &u
		}
	}
	return out
}

// annualDeduction is the family deduction a year gives someone, however many times they were paid.
type annualDeduction struct {
	Amount     int64
	Dependents []deductedDependent
}

// deductedDependent is a dependant with the months (YYYY-MM) of the year they are deducted in.
type deductedDependent struct {
	DependentInput
	months []string
}

// annualRules are the values a year is settled by, those in force on its last day.
type annualRules struct {
	brackets                    []pay.Bracket
	personal, dependent, months decimal.Decimal
	contractMonths              decimal.Decimal // the shortest contract who authorises may have
}

func (r policyRules) annual(year int) (annualRules, error) {
	var out annualRules
	end := fmt.Sprintf("%d-12-31", year)
	for _, p := range []struct {
		key  string
		into *decimal.Decimal
	}{{"pit_brackets", nil}, {"personal_deduction", &out.personal}, {"dependent_deduction", &out.dependent}, {"personal_deduction_months", &out.months},
		{"pit_authorisation_contract_months", &out.contractMonths}} {
		key := p.key
		v := r.valueAt(key, end)
		if v == nil && r.update != nil && slices.ContainsFunc(r.update.Params, func(p pay.Param) bool { return vn.LegalKey(p.ID, p.Jurisdiction) == key }) {
			return out, &platform.Error{Status: ErrReportPolicyWaiting.Status, Code: ErrReportPolicyWaiting.Code, Params: map[string]any{"revision": r.update.Revision}}
		}
		if v == nil {
			return out, legalParamMissing(key, end)
		}
		if p.into == nil {
			out.brackets = v.Brackets
			continue
		}
		var err error
		if *p.into, err = decimal.NewFromString(v.Value); err != nil {
			return out, err
		}
	}
	return out, nil
}

// deduction is what the year gives: the person's own for the whole year, or from the month a
// foreigner first arrived in it (0: they did not), and each dependant's for the months declared.
func (r annualRules) deduction(arrived int32, dependents []deductedDependent) annualDeduction {
	months := r.months
	if arrived > 0 {
		months = months.Sub(decimal.NewFromInt32(arrived - 1))
	}
	sum := r.personal.Mul(months)
	for _, d := range dependents {
		sum = sum.Add(r.dependent.Mul(decimal.NewFromInt(int64(len(d.months)))))
	}
	return annualDeduction{Amount: platform.Round(sum), Dependents: dependents}
}

// finalised is one person's year: the tax due on the year's income against what was withheld.
type finalised struct {
	Deduction             annualDeduction
	PartYear              bool // a foreigner who first arrived in the year
	Used, Assessable, Due int64
	Over, Under           int64
	Waived                bool
}

// finalise settles a year with the deduction it gives; no more of it is used than there is income.
func finalise(p pitAmounts, d annualDeduction, monthly []pay.Bracket) finalised {
	income := max(0, p.TNCT-p.Insurance)
	f := finalised{Deduction: d, Used: min(d.Amount, income)}
	f.Assessable = income - f.Used
	f.Due = platform.Round(pay.Progressive(yearBrackets(monthly), decimal.NewFromInt(f.Assessable)))
	f.Over, f.Under = max(0, p.Tax-f.Due), max(0, f.Due-p.Tax)
	f.Waived = f.Under > 0 && f.Under <= waivedUpTo
	return f
}

// pitYear is the posted payrolls paid in a year, each person's sums under the newest profile
// paid, who the company finalises for (who authorised it for the year and was paid in it) and
// their result under the rules in force on 31/12.
type pitYear struct {
	reportBasis
	year       int
	emps       []store.ReportEmployeesRow // one a person
	profiles   map[int64][]int64          // of each of them, those paid
	people     map[int64]*pitPerson
	classes    pitClasses
	authorised map[int64]finalised
	dependents map[int64][]DependentInput
}

func (s *Service) pitYear(ctx context.Context, params json.RawMessage) (pitYear, error) {
	p, err := parseReportParams(params)
	if err != nil {
		return pitYear{}, err
	}
	if p.Year < pitFrom.Year() {
		return pitYear{}, ErrReportFormNotSupported
	}
	y := pitYear{year: p.Year, profiles: map[int64][]int64{}, authorised: map[int64]finalised{}, dependents: map[int64][]DependentInput{}}
	if y.reportBasis, err = s.paidBasis(ctx, p.LegalEntityID, time.Date(p.Year, 1, 1, 0, 0, 0, 0, time.UTC), 12); err != nil {
		return y, err
	}
	emps, err := reportEmployees(ctx, y.employeeIDs())
	if err != nil {
		return y, err
	}
	if err := s.requireReportSensitive(ctx, emps); err != nil {
		return y, err
	}
	if y.classes, err = s.reportClasses(ctx, y.reportBasis, emps); err != nil {
		return y, err
	}
	on, authorised, err := pitFinalisedOn(ctx, p.LegalEntityID, p.Year)
	if err != nil {
		return y, err
	}
	// Only who authorised is settled by the year's rules.
	var rules annualRules
	if authorised {
		policy, err := s.readPolicy(ctx)
		if err != nil {
			return y, err
		}
		if rules, err = policy.annual(p.Year); err != nil {
			return y, err
		}
	}
	rows, err := s.pitPeople(ctx, p.LegalEntityID, p.Year, on, rules, y.Months, y.classes)
	if err != nil {
		return y, err
	}
	person := map[int64]int64{}
	var refused refusals
	for _, r := range rows {
		y.profiles[r.ID] = r.Profiles
		for _, id := range r.Profiles {
			person[id] = r.ID
		}
		if r.Authorised {
			refused.add(r.Code, unsettled(r))
		}
	}
	// What bars them may have happened, or been entered, since it was recorded.
	if err := refused.err(); err != nil {
		return y, err
	}
	for _, e := range emps {
		if cmp.Or(person[e.ID], e.ID) == e.ID {
			y.emps = append(y.emps, e)
		}
	}
	y.people = sumPIT(y.Months, y.classes, person)
	if err := withLabour(ctx, p.LegalEntityID, time.Date(p.Year, 1, 1, 0, 0, 0, 0, time.UTC), 12, y.Months, emps, person, y.people); err != nil {
		return y, err
	}
	deps, err := store.PayrollDependents.Run(ctx, slices.Sorted(maps.Keys(y.profiles)))
	if err != nil {
		return y, err
	}
	for _, d := range deps {
		in, err := openDependent(ctx, d.Data)
		if err != nil {
			return y, err
		}
		y.dependents[d.EmployeeID] = append(y.dependents[d.EmployeeID], in)
	}
	var all []string
	for m := range 12 {
		all = append(all, fmt.Sprintf("%d-%02d", p.Year, m+1))
	}
	for _, r := range rows {
		if sums := y.people[r.ID]; r.Authorised && sums != nil {
			f := finalise(sums.of(vn.Progressive), rules.deduction(r.ArrivedMonth.Int32, deductedDependents(y.dependents[r.ID], all)), rules.brackets)
			f.PartYear = r.ArrivedMonth.Valid
			y.authorised[r.ID] = f
		}
	}
	return y, nil
}

// exportPIT05_1BK lists what every employee was paid in the year under the progressive schedule,
// with the result of the finalisation for those the company finalises for, then the totals.
func (s *Service) exportPIT05_1BK(ctx context.Context, params json.RawMessage) (dataio.Sheet, error) {
	y, err := s.pitYear(ctx, params)
	if err != nil {
		return dataio.Sheet{}, err
	}
	people, err := s.reportPeople(ctx, y.paidUnder(vn.Progressive), "tax_code", "national_id")
	if err != nil {
		return dataio.Sheet{}, err
	}
	rows := make([][]any, 0, len(people)+1)
	total := make([]any, len(layout05_1BK_TT89_2026))
	for i := range total {
		total[i] = ""
	}
	total[1] = "Tổng"
	add := func(col int, v int64) {
		n, _ := total[col].(int64)
		total[col] = n + v
	}
	for i, e := range people {
		p := y.people[e.ID].of(vn.Progressive)
		row := make([]any, len(layout05_1BK_TT89_2026))
		for j := range row {
			row[j] = ""
		}
		row[0], row[1], row[2] = int64(i+1), e.FullName, e.TaxCode
		if e.TaxCode == "" {
			row[3] = e.NationalID
		}
		f, authorised := y.authorised[e.ID]
		if !authorised {
			f = finalise(p, annualDeduction{Amount: p.Deductions}, nil)
		}
		dependents := p.Dependents
		if authorised {
			dependents = len(f.Deduction.Dependents)
		}
		amounts := map[int]int64{6: p.TNCT, 7: 0, 8: 0, 9: int64(dependents), 10: f.Deduction.Amount, 11: 0, 12: p.Insurance, 13: 0, 14: f.Assessable, 15: p.Tax}
		if authorised {
			row[4] = "x"
			if f.PartYear {
				row[5] = "x"
			}
			amounts[16], amounts[17], amounts[18] = f.Due, f.Over, f.Under
			if f.Waived {
				row[19] = "x"
			}
		}
		for col, v := range amounts {
			row[col] = v
			add(col, v)
		}
		rows = append(rows, row)
	}
	rows = append(rows, total)
	name := fmt.Sprintf("05-1BK-QTT-TNCN %s %d", y.Entity.Name, y.year)
	return reportSheet(name, layout05_1BK_TT89_2026, rows, []int{2, 3}, y.Entity.ID, y.employeeIDs())
}

// paidUnder is who was paid something under one of the classes.
func (y pitYear) paidUnder(classes ...string) []store.ReportEmployeesRow {
	return slices.DeleteFunc(slices.Clone(y.emps), func(e store.ReportEmployeesRow) bool {
		return !slices.ContainsFunc(classes, func(c string) bool { return y.people[e.ID].Of[c] != nil })
	})
}

// exportPIT05_2BK lists what was paid in the year to be taxed at a rate on the whole: to
// non-residents, and to residents at 10%, those nothing was withheld from included. Who was paid
// under both has a row for each.
func (s *Service) exportPIT05_2BK(ctx context.Context, params json.RawMessage) (dataio.Sheet, error) {
	y, err := s.pitYear(ctx, params)
	if err != nil {
		return dataio.Sheet{}, err
	}
	// The form asks the ID of everyone, with a tax code or not: it is read before one is known.
	people, err := s.reportPeople(ctx, y.paidUnder(vn.Flat, vn.NonResident), "national_id", "tax_code")
	if err != nil {
		return dataio.Sheet{}, err
	}
	var rows [][]any
	total := make([]any, len(layout05_2BK_TT89_2026))
	for i := range total {
		total[i] = ""
		if i >= 5 {
			total[i] = int64(0)
		}
	}
	total[1] = "Tổng"
	for _, e := range people {
		for _, class := range []string{vn.Flat, vn.NonResident} {
			a := y.people[e.ID].Of[class]
			if a == nil {
				continue
			}
			row := []any{int64(len(rows) + 1), e.FullName, e.TaxCode, e.NationalID, "",
				a.TNCT, int64(0), int64(0), int64(0), a.InsuranceOff, int64(0), int64(0), int64(0), int64(0), a.Tax, int64(0)}
			if class == vn.NonResident {
				row[4] = "x"
			}
			for i := 5; i < len(row); i++ {
				total[i] = total[i].(int64) + row[i].(int64)
			}
			rows = append(rows, row)
		}
	}
	rows = append(rows, total)
	name := fmt.Sprintf("05-2BK-QTT-TNCN %s %d", y.Entity.Name, y.year)
	return reportSheet(name, layout05_2BK_TT89_2026, rows, []int{2, 3}, y.Entity.ID, y.employeeIDs())
}

// exportPIT05QTT is the year's finalisation return: what was withheld, then what the
// finalisation for the authorising employees comes to.
func (s *Service) exportPIT05QTT(ctx context.Context, params json.RawMessage) (dataio.Sheet, error) {
	y, err := s.pitYear(ctx, params)
	if err != nil {
		return dataio.Sheet{}, err
	}
	w := withholding(y.people)
	v := map[string]int64{"[15]": w["[15]"], "[16]": w["[16]"], "[17]": w["[17]"], "[18]": w["[18]"],
		"[19]": w["[19]"],
		"[22]": w["[20]"], "[23]": w["[21]"], "[24]": w["[22]"], "[30]": w["[29]"], "[31]": w["[30]"], "[32]": w["[31]"], "[33]": w["[42]"], "[34]": w["[43]"], "[35]": w["[44]"]}
	for id, p := range y.people {
		if f, ok := y.authorised[id]; ok && len(f.Deduction.Dependents) > 0 || !ok && p.of(vn.Progressive).DependentDeduction > 0 {
			v["[21]"]++
		}
	}
	for id, f := range y.authorised {
		v["[37]"]++
		v["[38]"] += y.people[id].of(vn.Progressive).Tax
		v["[40]"] += f.Due
		if f.Waived {
			v["[41]"] += f.Under
		}
	}
	net := v["[40]"] - v["[38]"] - v["[41]"]
	v["[44]"], v["[45]"] = max(0, net), max(0, -net)
	rows := indicatorRows(y.Entity, "Năm "+strconv.Itoa(y.year), layout05QTT_TT89_2026, v)
	name := fmt.Sprintf("05-QTT-TNCN %s %d", y.Entity.Name, y.year)
	return reportSheet(name, indicatorHeader, rows, nil, y.Entity.ID, y.employeeIDs())
}

// deductedDependents are the dependants deducted in any of months (YYYY-MM, sorted), each with
// those they are: by the payroll's own rule, from a set first month to the last, if any.
func deductedDependents(all []DependentInput, months []string) []deductedDependent {
	var out []deductedDependent
	for _, d := range all {
		in := slices.DeleteFunc(slices.Clone(months), func(m string) bool {
			return d.DeductionFrom == nil || m < *d.DeductionFrom || d.DeductionTo != nil && m > *d.DeductionTo
		})
		if len(in) > 0 {
			out = append(out, deductedDependent{d, in})
		}
	}
	return out
}

// monthYear writes a YYYY-MM month as MM/YYYY.
func monthYear(m string) string { return m[5:] + "/" + m[:4] }

// isTaxCode tells a personal tax code (10 or 13 digits) from another ID number.
func isTaxCode(v string) bool {
	v = strings.ReplaceAll(v, "-", "")
	if len(v) != 10 && len(v) != 13 {
		return false
	}
	return strings.Trim(v, "0123456789") == ""
}

// exportPIT05_3BK lists the dependants deducted in the year of every person paid in it: over the
// months the year gives who the company finalises for, over those the payrolls did for the rest.
func (s *Service) exportPIT05_3BK(ctx context.Context, params json.RawMessage) (dataio.Sheet, error) {
	y, err := s.pitYear(ctx, params)
	if err != nil {
		return dataio.Sheet{}, err
	}
	deducted := map[int64][]deductedDependent{}
	var withDeps []store.ReportEmployeesRow
	for _, e := range y.emps {
		if f, ok := y.authorised[e.ID]; ok {
			deducted[e.ID] = f.Deduction.Dependents
		} else {
			var paid []string
			for _, m := range y.Months {
				for _, profile := range y.profiles[e.ID] {
					l, ok := m.Lines[profile]
					if _, deducts := l.Input.Deducts(); ok && deducts && y.classes[lineKey{m.ID, profile}].Class == vn.Progressive {
						paid = append(paid, m.Paid.Format("2006-01"))
					}
				}
			}
			deducted[e.ID] = deductedDependents(y.dependents[e.ID], slices.Compact(paid))
		}
		if len(deducted[e.ID]) > 0 {
			withDeps = append(withDeps, e)
		}
	}
	people, err := s.reportPeople(ctx, withDeps, "tax_code")
	if err != nil {
		return dataio.Sheet{}, err
	}
	var rows [][]any
	var pinned []int64
	for _, e := range people {
		pinned = append(pinned, y.profiles[e.ID]...)
		if err := platform.InTx(ctx, func(ctx context.Context) error {
			return s.d.Audit.RecordFor(ctx, "hrm.dependents_viewed", audit.Ref{Type: employeeType, ID: e.ID}, nil)
		}); err != nil {
			return dataio.Sheet{}, err
		}
		for _, d := range deducted[e.ID] {
			row := []any{int64(len(rows) + 1), e.FullName, e.TaxCode, d.FullName, "", "", "", "", relationships05_3BK[d.Relationship], monthYear(d.months[0]), monthYear(d.months[len(d.months)-1])}
			if d.DateOfBirth != nil {
				if t, err := time.Parse(time.DateOnly, *d.DateOfBirth); err == nil {
					row[4] = t.Format(dateLayout)
				}
			}
			id := ""
			if d.IDNumber != nil {
				id = *d.IDNumber
			}
			if isTaxCode(id) {
				row[5] = id
			} else if id != "" {
				row[6], row[7] = "Số ĐDCN", id
			}
			rows = append(rows, row)
		}
	}
	name := fmt.Sprintf("05-3BK-QTT-TNCN %s %d", y.Entity.Name, y.year)
	return reportSheet(name, layout05_3BK_TT89_2026, rows, []int{2, 5, 7}, y.Entity.ID, pinned)
}

var quarterParam = regexp.MustCompile(`^([0-9]{4})-Q([1-4])$`)

// parseQuarter reads a YYYY-Qn quarter.
func parseQuarter(v string) (year, q int, err error) {
	m := quarterParam.FindStringSubmatch(v)
	if m == nil {
		return 0, 0, dataio.ErrInvalidParams
	}
	year, _ = strconv.Atoi(m[1])
	q, _ = strconv.Atoi(m[2])
	return year, q, nil
}
