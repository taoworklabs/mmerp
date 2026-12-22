package hrm

import (
	"context"
	"encoding/json"

	"github.com/taoworklabs/mmerp/internal/core/printing"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

func (s *Service) registerTransferPrint() {
	s.d.Printing.Register(printing.Template{Code: transferType, Name: "hrm.print.transfer.name", DocType: transferType,
		Blocks: []printing.Block{
			{Key: "grounds", Label: "hrm.print.transfer.block.grounds", Default: "hrm.print.transfer.block.grounds.default"},
			{Key: "articles", Label: "hrm.print.transfer.block.articles", Default: "hrm.print.transfer.block.articles.default",
				Placeholders: []string{"employee_name", "effective_date", "org_unit"}},
			{Key: "footer", Label: "hrm.print.transfer.block.footer", Default: "hrm.print.transfer.block.footer.default"},
		},
		Data: s.transferPrint, Layouts: []printing.Layout{transferLayout1, signed(transferLayout1)}})
}

// transferPrint is what a transfer's decision shows; frozen as is once posted.
type transferPrint struct {
	Number        string               `json:"number"`
	Employer      printing.LegalEntity `json:"employer"`
	EmployeeCode  string               `json:"employee_code"`
	EmployeeName  string               `json:"employee_name"`
	DateOfBirth   *string              `json:"date_of_birth"`
	EffectiveDate string               `json:"effective_date"`
	Previous      WorkPlace            `json:"previous"`
	Next          WorkPlace            `json:"next"`
	Reason        *string              `json:"reason"`
}

func (s *Service) transferPrint(ctx context.Context, id int64) ([]printing.Part, error) {
	r, err := store.GetTransfer.Run(ctx, id)
	if err != nil {
		return nil, err
	}
	d, err := s.d.Record.Get(ctx, record.Ref{Type: transferType, ID: id})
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
	previous, next := transferPlaces(r)
	raw, err := json.Marshal(transferPrint{
		Number: d.Number, Employer: employer, EmployeeCode: e.Code, EmployeeName: e.FullName, DateOfBirth: platform.DatePtr(e.DateOfBirth),
		EffectiveDate: d.Date, Previous: previous, Next: next, Reason: platform.TextPtr(r.Reason),
	})
	return []printing.Part{{Data: raw}}, err
}

// transferLayout1 prints the decision: employer, employee, date, the old and the new place, reason.
func transferLayout1(p *printing.Page, raw json.RawMessage) error {
	var x transferPrint
	if err := json.Unmarshal(raw, &x); err != nil {
		return err
	}
	t := func(k string) string { return p.T("hrm.print.transfer."+k, nil) }
	or := func(s *string) string {
		if s == nil {
			return "—"
		}
		return *s
	}
	p.Title(t("title"))
	p.Center(p.T("hrm.print.transfer.number", map[string]any{"number": x.Number}))
	p.LegalEntity(t("employer"), t("employer_name"), x.Employer)
	p.Heading(t("grounds"))
	p.Block("grounds", nil)
	p.Heading(t("employee"))
	p.Field(t("employee_name"), x.EmployeeName)
	p.Field(t("employee_code"), x.EmployeeCode)
	if x.DateOfBirth != nil {
		p.Field(t("date_of_birth"), p.Date(*x.DateOfBirth))
	}
	p.Field(t("effective_date"), p.Date(x.EffectiveDate))
	if x.Reason != nil {
		p.Field(t("reason"), *x.Reason)
	}
	// Fields wrap a long unit name; table cells do not.
	place := func(heading string, w WorkPlace) {
		p.Heading(t(heading))
		p.Field(t("org_unit"), w.OrgUnitName)
		p.Field(t("job_title"), or(w.JobTitleName))
		p.Field(t("manager"), or(w.ManagerName))
	}
	place("previous", x.Previous)
	place("next", x.Next)
	p.Heading(t("articles"))
	p.Block("articles", map[string]string{"employee_name": x.EmployeeName, "effective_date": p.Date(x.EffectiveDate), "org_unit": x.Next.OrgUnitName})
	p.Gap()
	p.Block("footer", nil)
	return nil
}
