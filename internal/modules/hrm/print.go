package hrm

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"

	"github.com/taoworklabs/mmerp/internal/core/printing"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

func (s *Service) registerPrints() {
	s.d.Printing.Register(printing.Template{Code: contractType, Name: "hrm.print.contract.name", DocType: contractType,
		Blocks: []printing.Block{
			{Key: "clauses", Label: "hrm.print.contract.block.clauses", Default: "hrm.print.contract.block.clauses.default",
				Placeholders: []string{"employee_name", "employer_name"}},
			{Key: "footer", Label: "hrm.print.contract.block.footer", Default: "hrm.print.contract.block.footer.default"},
		},
		Data: s.contractPrint, Layouts: []printing.Layout{contractLayout1, signed(contractLayout1)}})
	s.d.Printing.Register(printing.Template{Code: "hrm.payslip", Name: "hrm.print.payslip.name", DocType: payrollType,
		Data: s.payslips, Owner: s.payslipOwner, Layouts: []printing.Layout{payslipLayout1, payslipLayout2}})
	s.registerTerminationPrint()
	s.registerTransferPrint()
}

// signed adds to a layout the place where the employee and the company sign.
func signed(layout printing.Layout) printing.Layout {
	return func(p *printing.Page, raw json.RawMessage) error {
		if err := layout(p, raw); err != nil {
			return err
		}
		p.Signatures(p.T("hrm.print.signature.employee", nil), p.T("hrm.print.signature.employer", nil))
		return nil
	}
}

// payslipOwner is the actor's profiles with a line on the payroll.
func (s *Service) payslipOwner(ctx context.Context, payrollID int64) ([]int64, error) {
	ids, err := myProfiles(ctx)
	if errors.Is(err, ErrNotAnEmployee) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return store.PayrollEmployeesAmong.Run(ctx, store.PayrollEmployeesAmongParams{PayrollID: payrollID, Ids: ids})
}

// contractPrint is what a contract's print shows; frozen as is once the contract is posted.
type contractPrint struct {
	Number       string               `json:"number"`
	ParentNumber *string              `json:"parent_number"`
	Employer     printing.LegalEntity `json:"employer"`
	EmployeeCode string               `json:"employee_code"`
	EmployeeName string               `json:"employee_name"`
	DateOfBirth  *string              `json:"date_of_birth"`
	Address      *string              `json:"address"`
	Kind         string               `json:"kind"`
	StartDate    string               `json:"start_date"`
	EndDate      *string              `json:"end_date"`
	Terms        ContractTerms        `json:"terms"`
}

// contractPrint reads a contract as printed, salary included: printing checked the
// actor may see it.
func (s *Service) contractPrint(ctx context.Context, id int64) ([]printing.Part, error) {
	r, err := store.GetContract.Run(ctx, id)
	if err != nil {
		return nil, err
	}
	d, err := s.d.Record.Get(ctx, record.Ref{Type: contractType, ID: id})
	if err != nil {
		return nil, err
	}
	e, err := store.GetEmployee.Run(ctx, r.EmployeeID)
	if err != nil {
		return nil, err
	}
	employer, err := s.d.Printing.LegalEntity(ctx, d.LegalEntityID)
	if err != nil {
		return nil, err
	}
	terms, err := openTerms(ctx, r.Terms)
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(contractPrint{
		Number: d.Number, ParentNumber: platform.TextPtr(r.ParentNumber),
		Employer:     employer,
		EmployeeCode: e.Code, EmployeeName: e.FullName, DateOfBirth: platform.DatePtr(e.DateOfBirth), Address: platform.TextPtr(e.Address),
		Kind: r.ContractTypeName, StartDate: *platform.DatePtr(r.StartDate), EndDate: platform.DatePtr(r.EndDate), Terms: terms,
	})
	return []printing.Part{{Data: b}}, err
}

// contractLayout1 prints a contract or appendix: employer, employee, term and pay.
func contractLayout1(p *printing.Page, raw json.RawMessage) error {
	var c contractPrint
	if err := json.Unmarshal(raw, &c); err != nil {
		return err
	}
	t := func(k string) string { return p.T("hrm.print.contract."+k, nil) }
	or := func(s *string, f func(string) string) string {
		if s == nil {
			return ""
		}
		return f(*s)
	}
	same := func(s string) string { return s }
	if c.ParentNumber == nil {
		p.Title(t("title"))
	} else {
		p.Title(t("appendix_title"))
	}
	p.Center(p.T("hrm.print.contract.number", map[string]any{"number": c.Number}))
	if c.ParentNumber != nil {
		p.Center(p.T("hrm.print.contract.parent", map[string]any{"number": *c.ParentNumber}))
	}
	p.LegalEntity(t("employer"), t("employer_name"), c.Employer)
	p.Heading(t("employee"))
	p.Field(t("employee_name"), c.EmployeeName)
	p.Field(t("employee_code"), c.EmployeeCode)
	p.Field(t("date_of_birth"), or(c.DateOfBirth, p.Date))
	p.Field(t("address"), or(c.Address, same))
	p.Heading(t("term"))
	p.Field(t("kind"), c.Kind)
	p.Field(t("start_date"), p.Date(c.StartDate))
	end := t("no_end_date")
	if c.EndDate != nil {
		end = p.Date(*c.EndDate)
	}
	p.Field(t("end_date"), end)
	p.Heading(t("pay"))
	cols := []printing.Column{{Title: t("item"), Share: 0.5}, {Title: t("line_kind"), Share: 0.25}, {Title: t("amount"), Share: 0.25, Right: true}}
	rows := [][]string{{t("salary"), "", p.Money(c.Terms.Salary)}}
	total := c.Terms.Salary
	for _, l := range c.Terms.Lines {
		rows = append(rows, []string{l.Name, t("line_kind." + l.Kind), p.Money(l.Amount)})
		total += l.Amount
	}
	rows = append(rows, []string{t("total"), "", p.Money(total)})
	p.Table(cols, rows, true)
	p.Text(t("currency"))
	p.Heading(t("clauses"))
	p.Block("clauses", map[string]string{"employee_name": c.EmployeeName, "employer_name": c.Employer.Name})
	p.Gap()
	p.Block("footer", nil)
	return nil
}

// payslipPrint is what one employee's payslip shows; frozen as is once the payroll is posted.
type payslipPrint struct {
	payslipHeader
	Amounts pay.Amounts `json:"amounts"`
	// Names of the contributions and taxes by code and language: a frozen payslip prints in
	// the language of its first print.
	Names map[string]map[string]string `json:"names"`
	// Contributions not paid here, so a zero says why.
	Coverage []payslipCoverage `json:"coverage,omitempty"`
	// Amounts that something not settled yet may still move.
	Trial bool `json:"trial,omitempty"`
	// Withheld beyond what is due and kept for the settlement of the year, by element: no part of
	// what this payment withholds.
	SetAside map[string]int64 `json:"set_aside,omitempty"`
}

type payslipHeader struct {
	Number string `json:"number"`
	// Only of a separate payroll.
	Kind        string `json:"kind,omitempty"`
	PeriodStart string `json:"period_start"`
	// Empty on a payslip frozen before there were pay dates.
	PayDate       string                   `json:"pay_date,omitempty"`
	Employer      printing.LegalEntity     `json:"employer"`
	EmployeeCode  string                   `json:"employee_code"`
	EmployeeName  string                   `json:"employee_name"`
	OrgUnit       string                   `json:"org_unit"`
	StandardDays  int                      `json:"standard_days"`
	PaidDays      string                   `json:"paid_days"`
	OvertimeHours string                   `json:"overtime_hours"`
	Adjustments   []PayrollAdjustmentInput `json:"adjustments"`
}

// payslipPrintV1 is a payslip frozen before items.
type payslipPrintV1 struct {
	payslipHeader
	Amounts vn.AmountsV1 `json:"amounts"`
}

// payslips reads one payslip per employee of a computed payroll, by department then code:
// printing checked the actor may see each person's pay.
func (s *Service) payslips(ctx context.Context, id int64) ([]printing.Part, error) {
	p, err := store.GetPayroll.Run(ctx, id)
	if err != nil {
		return nil, err
	}
	if !p.ComputedAt.Valid {
		return nil, ErrPayrollNotComputed
	}
	d, err := s.d.Record.Get(ctx, record.Ref{Type: payrollType, ID: id})
	if err != nil {
		return nil, err
	}
	employer, err := s.d.Printing.LegalEntity(ctx, p.LegalEntityID)
	if err != nil {
		return nil, err
	}
	lines, _, read, err := s.readLines(ctx, id)
	if err != nil {
		return nil, err
	}
	why, err := s.reasonsOf(ctx, p.Policy)
	if err != nil {
		return nil, err
	}
	adjustments, err := s.adjustments(ctx, id)
	if err != nil {
		return nil, err
	}
	totals, err := payrollTotals(ctx, lines)
	if err != nil {
		return nil, err
	}
	units := map[int64]string{}
	for _, t := range totals {
		units[t.OrgUnitID] = t.OrgUnitName
	}
	names, err := elementNames(p.Policy)
	if err != nil {
		return nil, err
	}
	// Said on every slip or on none: on one alone it could tell what its employee stated.
	trial := slices.ContainsFunc(read, func(l payrollLine) bool { return len(l.open()) > 0 })
	parts := make([]printing.Part, 0, len(lines))
	for _, t := range totals {
		for i, l := range lines {
			if l.OrgUnitID != t.OrgUnitID {
				continue
			}
			slip := payslipPrint{Names: withEntryNames(names, read[i]), Coverage: why.forPayslip(read[i]), Trial: trial, Amounts: l.Amounts, payslipHeader: payslipHeader{Number: d.Number, PeriodStart: *platform.DatePtr(p.PeriodStart), PayDate: *platform.DatePtr(p.PayDate), Employer: employer,
				EmployeeCode: l.EmployeeCode, EmployeeName: l.EmployeeName, OrgUnit: units[l.OrgUnitID], StandardDays: l.StandardDays,
				PaidDays: l.PaidDays, OvertimeHours: l.OvertimeHours, Adjustments: []PayrollAdjustmentInput{}}}
			if p.Kind != payrollMonthly {
				slip.Kind = p.Kind
			}
			for _, r := range read[i].Running {
				if n := r.Kept.Employee.SetAside; n > 0 {
					if slip.SetAside == nil {
						slip.SetAside = map[string]int64{}
					}
					slip.SetAside[r.Kept.Element] += n
				}
			}
			for _, a := range adjustments {
				if a.EmployeeID == l.EmployeeID {
					slip.Adjustments = append(slip.Adjustments, a.PayrollAdjustmentInput)
				}
			}
			b, err := json.Marshal(slip)
			if err != nil {
				return nil, err
			}
			parts = append(parts, printing.Part{Key: l.EmployeeID, Data: b})
		}
	}
	return parts, nil
}

// payslipHead prints whose pay it is and the attendance; it returns the payslip's own words.
func payslipHead(p *printing.Page, s payslipHeader) func(string) string {
	t := func(k string) string { return p.T("hrm.print.payslip."+k, nil) }
	separate := s.Kind == payrollSeparate
	if separate {
		p.Title(t("title_separate"))
		p.Center(p.T("hrm.print.payslip.payroll_separate", map[string]any{"number": s.Number}))
	} else {
		title, payroll := t("title"), "hrm.print.payslip.payroll"
		if s.Kind == payrollLeaving {
			title, payroll = t("title_leaving"), "hrm.print.payslip.payroll_leaving"
		}
		p.Title(title)
		p.Center(p.T("hrm.print.payslip.period", map[string]any{"month": p.Month(s.PeriodStart)}))
		p.Center(p.T(payroll, map[string]any{"number": s.Number}))
	}
	p.Gap()
	p.Field(t("employer"), s.Employer.Name)
	p.Field(t("employee_name"), s.EmployeeName)
	p.Field(t("employee_code"), s.EmployeeCode)
	p.Field(t("org_unit"), s.OrgUnit)
	if s.PayDate != "" {
		p.Field(t("pay_date"), p.Date(s.PayDate))
	}
	if separate {
		return t
	}
	p.Field(t("paid_days"), p.T("hrm.print.payslip.days_of", map[string]any{"paid": p.Decimal(s.PaidDays), "standard": s.StandardDays}))
	p.Field(t("overtime_hours"), p.Decimal(s.OvertimeHours))
	return t
}

// payslipFoot prints the adjustments by period, then the net pay.
func payslipFoot(p *printing.Page, s payslipHeader, net int64, t func(string) string) {
	if len(s.Adjustments) > 0 {
		p.Heading(t("adjustments"))
		for _, adj := range s.Adjustments {
			p.Field(p.Month(adj.SourcePeriod+"-01"), p.Money(adj.Amount)+" · "+adj.Reason)
		}
	}
	p.Table([]printing.Column{{Share: 0.7}, {Share: 0.3, Right: true}}, [][]string{{t("net"), p.Money(net)}}, true)
	p.Text(t("currency"))
}

func payslipTable(t func(string) string) []printing.Column {
	return []printing.Column{{Title: t("item"), Share: 0.7}, {Title: t("amount"), Share: 0.3, Right: true}}
}

// payslipLayout1 prints a payslip whose first print was before items.
func payslipLayout1(p *printing.Page, raw json.RawMessage) error {
	var s payslipPrintV1
	if err := json.Unmarshal(raw, &s); err != nil {
		return err
	}
	a := s.Amounts
	t := payslipHead(p, s.payslipHeader)
	row := func(k string, v int64) []string { return []string{t(k), p.Money(v)} }
	p.Heading(t("income"))
	income := [][]string{row("earned", a.Earned), row("overtime", a.Overtime), row("unused_leave", a.UnusedLeave),
		row("adjustment", a.Adjustment), row("gross", a.Gross)}
	if a.Severance != 0 {
		income = slices.Insert(income, 4, row("severance", a.Severance))
	}
	p.Table(payslipTable(t), income, true)
	p.Heading(t("deductions"))
	p.Table(payslipTable(t), [][]string{row("social_insurance", a.SocialInsurance), row("health_insurance", a.HealthInsurance),
		row("unemployment_insurance", a.UnemploymentIns), row("income_tax", a.IncomeTax),
		row("total_deductions", a.SocialInsurance+a.HealthInsurance+a.UnemploymentIns+a.IncomeTax)}, true)
	p.Heading(t("tax"))
	p.Field(t("insurance_base"), p.Money(a.InsuranceBase))
	p.Field(t("exempt"), p.Money(a.Exempt))
	p.Field(t("personal_deduction"), p.Money(a.PersonalDeduction))
	p.Field(t("dependent_deduction"), p.Money(a.DependentDeduction))
	p.Field(t("taxable"), p.Money(a.Taxable))
	payslipFoot(p, s.payslipHeader, a.Net, t)
	return nil
}

// payslipLayout2 prints a payslip item by item: earnings, what is withheld, what the
// contributions and the tax were worked out on, net pay.
func payslipLayout2(p *printing.Page, raw json.RawMessage) error {
	s, err := readPayslip(raw)
	if err != nil {
		return err
	}
	t := payslipHead(p, s.payslipHeader)
	name := func(code string) string {
		if n := s.Names[code]; n != nil {
			return nameIn(n, p.Locale())
		}
		return t(code)
	}
	of := func(classes ...pay.ItemClass) [][]string {
		var rows [][]string
		for _, c := range classes {
			for _, i := range s.Amounts.Items {
				// The allowance on leaving shows only to who gets one.
				if i.Class == c && (i.Code != vn.SeverancePay || i.Amount != 0) {
					rows = append(rows, []string{name(i.Code), p.Money(i.Amount)})
				}
			}
		}
		return rows
	}
	p.Heading(t("income"))
	p.Table(payslipTable(t), append(of(pay.EarningItem), []string{t("gross"), p.Money(s.Amounts.Gross)}), true)
	p.Heading(t("deductions"))
	p.Table(payslipTable(t), append(of(pay.ContributionItem, pay.TaxItem), []string{t("total_deductions"), p.Money(s.Amounts.Gross - s.Amounts.Net)}), true)
	p.Heading(t("tax"))
	for _, r := range of(pay.ContributionBaseItem, pay.TaxBaseItem) {
		p.Field(r[0], r[1])
	}
	if len(s.Coverage) > 0 {
		p.Heading(t("coverage"))
		for _, c := range s.Coverage {
			v := t("coverage." + c.Coverage)
			if c.Reason != nil {
				v += " · " + nameIn(c.Reason, p.Locale())
			}
			p.Field(name(c.Element), v)
		}
	}
	for _, code := range slices.Sorted(maps.Keys(s.SetAside)) {
		p.Text(p.T("hrm.print.payslip.set_aside", map[string]any{"name": name(code), "amount": p.Money(s.SetAside[code])}))
	}
	if s.Trial {
		p.Text(t("trial"))
	}
	payslipFoot(p, s.payslipHeader, s.Amounts.Net, t)
	return nil
}

// readPayslip reads a payslip's print data; one frozen before items and never printed takes
// the current layout too.
func readPayslip(raw json.RawMessage) (payslipPrint, error) {
	var s payslipPrint
	if err := json.Unmarshal(raw, &s); err != nil || s.Amounts.Items != nil {
		return s, err
	}
	var old payslipPrintV1
	if err := json.Unmarshal(raw, &old); err != nil {
		return s, err
	}
	names, err := elementNames(nil)
	return payslipPrint{payslipHeader: old.payslipHeader, Amounts: old.Amounts.Amounts(), Names: names}, err
}
