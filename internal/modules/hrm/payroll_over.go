package hrm

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// OverWithheld is what was withheld from an employee beyond what the payments of the window owe.
type OverWithheld struct {
	EmployeeID   int64  `json:"employee_id"`
	EmployeeCode string `json:"employee_code"`
	EmployeeName string `json:"employee_name"`
	Element      string `json:"element"`
	Name         string `json:"name"`
	Amount       int64  `json:"amount"`
	// Null while nobody chose: the payroll is not sent before.
	Way  *string `json:"way" enum:"refund,carry_forward,annual_reconciliation"`
	Note *string `json:"note"`

	from string // of the window it was withheld in
}

// UnaddedPay is an employee whose earlier payment of the window was computed by rules that kept
// nothing to add up.
type UnaddedPay struct {
	EmployeeID   int64    `json:"employee_id"`
	EmployeeCode string   `json:"employee_code"`
	EmployeeName string   `json:"employee_name"`
	Payrolls     []string `json:"payrolls" nullable:"false" doc:"Their numbers"`
}

type OverWithheldChoice struct {
	Version    int32  `json:"version"`
	EmployeeID int64  `json:"employee_id"`
	Element    string `json:"element" maxLength:"100"`
	Way        string `json:"way" enum:"refund,carry_forward,annual_reconciliation" doc:"refund: handed back with this pay; carry_forward: used up by later payments of the window; annual_reconciliation: set aside for the settlement of the year"`
	Note       string `json:"note" minLength:"1" maxLength:"500" doc:"What the choice rests on"`
}

// overChoice is a choice as stored.
type overChoice struct {
	pay.Chosen
	Note string `json:"note"`
}

func overChoices(ctx context.Context, payroll int64) (map[int64]map[string]overChoice, error) {
	rows, err := store.OverWithheldChoices.Run(ctx, payroll)
	out := map[int64]map[string]overChoice{}
	for _, r := range rows {
		raw, err := platform.Decrypt(ctx, overAAD, r.Data)
		if err != nil {
			return nil, err
		}
		var c overChoice
		if err := json.Unmarshal(raw, &c); err != nil {
			return nil, err
		}
		if out[r.EmployeeID] == nil {
			out[r.EmployeeID] = map[string]overChoice{}
		}
		out[r.EmployeeID][r.Element] = c
	}
	return out, err
}

// tellEarlier gives the inputs what the other payrolls of the same people say, and returns that by
// line, none when the rules go payment by payment, with the last day they add up to.
func (s *Service) tellEarlier(ctx context.Context, b payrollBasis, payroll int64, in []vn.PayInput) ([]entry, pgtype.Date, error) {
	ids := make([]int64, len(b.Employees))
	for i, e := range b.Employees {
		ids[i] = e.ID
	}
	l, err := readLedger(ctx, b.policy, b.LegalEntity, payroll, b.period(), ids)
	if err != nil || l == nil {
		return nil, pgtype.Date{}, err
	}
	chosen, err := overChoices(ctx, payroll)
	if err != nil {
		return nil, pgtype.Date{}, err
	}
	out := make([]entry, len(in))
	for i, id := range ids {
		if out[i], err = l.entry(ctx, id); err != nil {
			return nil, pgtype.Date{}, err
		}
		ways := map[string]pay.Chosen{}
		for element, c := range chosen[id] {
			ways[element] = c.Chosen
		}
		out[i].tell(b.policy, &in[i], ways)
	}
	return out, l.addsUpTo(), s.auditLedger(ctx, l)
}

// overWithheldOf lists what the lines hold beyond the amount due, as someone chose or has yet to.
func overWithheldOf(ctx context.Context, payroll int64, why reasons, rows []store.PayrollLinesRow, read []payrollLine) ([]OverWithheld, error) {
	out := []OverWithheld{}
	chosen, err := overChoices(ctx, payroll)
	if err != nil {
		return nil, err
	}
	for i, l := range read {
		for _, r := range l.Running {
			c, ok := chosen[rows[i].EmployeeID][r.Kept.Element]
			over := r.Employee.Carried + r.Kept.Employee.Returned + r.Kept.Employee.SetAside +
				r.Employer.Carried + r.Kept.Employer.Returned + r.Kept.Employer.SetAside
			// One made for another amount is no choice of this one.
			ok = ok && c.Amount == over && c.From == r.Kept.From
			if over == 0 || !ok && !r.Review {
				continue
			}
			e, _ := why.rule(r.Kept.Element, "")
			v := OverWithheld{EmployeeID: rows[i].EmployeeID, EmployeeCode: rows[i].Code, EmployeeName: rows[i].FullName, Element: r.Kept.Element, Name: nameIn(e.Names, why.locale), Amount: over, from: r.Kept.From}
			if ok {
				v.Way, v.Note = new(string(c.Way)), &c.Note
			}
			out = append(out, v)
		}
	}
	return out, nil
}

func unaddedOf(rows []store.PayrollLinesRow, read []payrollLine) []UnaddedPay {
	out := []UnaddedPay{}
	for i, l := range read {
		var numbers []string
		for _, n := range l.Unadded {
			numbers = append(numbers, n...)
		}
		if len(numbers) > 0 {
			slices.Sort(numbers)
			out = append(out, UnaddedPay{EmployeeID: rows[i].EmployeeID, EmployeeCode: rows[i].Code, EmployeeName: rows[i].FullName, Payrolls: slices.Compact(numbers)})
		}
	}
	return out
}

// SettleOverWithheld records what becomes of what was withheld beyond the amount due, on a draft at
// the version the actor saw, and queues a new computation.
func (s *Service) SettleOverWithheld(ctx context.Context, id int64, in OverWithheldChoice) (int64, error) {
	var job int64
	err := platform.InTx(ctx, func(ctx context.Context) error {
		ref := record.Ref{Type: payrollType, ID: id}
		if _, err := s.d.Record.Read(ctx, ref); err != nil {
			return err
		}
		p, err := store.GetPayroll.Run(ctx, id)
		if err != nil {
			return err
		}
		version, err := s.d.Record.Touch(ctx, ref, in.Version)
		if err != nil {
			return err
		}
		if err := s.require(ctx, PermSalaryView, p.LegalEntityID); err != nil {
			return err
		}
		_, rows, read, err := s.readLines(ctx, id)
		if err != nil {
			return err
		}
		why, err := s.reasonsOf(ctx, p.Policy)
		if err != nil {
			return err
		}
		all, err := overWithheldOf(ctx, id, why, rows, read)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(all, func(o OverWithheld) bool { return o.EmployeeID == in.EmployeeID && o.Element == in.Element })
		c := overChoice{Note: strings.TrimSpace(in.Note)}
		if i < 0 || c.Note == "" {
			return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_request", Params: map[string]any{"fields": []string{map[bool]string{true: "employee_id", false: "note"}[i < 0]}}}
		}
		c.Chosen = pay.Chosen{Way: pay.OverWithheld(in.Way), Amount: all[i].Amount, From: all[i].from}
		raw, err := json.Marshal(c)
		if err != nil {
			return err
		}
		actor, _ := platform.ActorFrom(ctx)
		if err := store.SaveOverWithheldChoice.Run(ctx, store.SaveOverWithheldChoiceParams{PayrollID: id, EmployeeID: in.EmployeeID, Element: in.Element,
			Data: platform.Encrypt(ctx, overAAD, raw), CreatedBy: actor}); err != nil {
			return err
		}
		if err := store.ClearPayrollComputed.Run(ctx, id); err != nil {
			return err
		}
		if err := s.d.Audit.RecordChanges(ctx, "hrm.payroll_over_withheld_settled", audit.Ref(ref), []audit.Change{
			{Field: "over_withheld", Old: all[i], New: map[string]any{"employee_id": in.EmployeeID, "element": in.Element, "amount": c.Amount, "way": c.Way, "note": c.Note}, Sensitive: true},
		}); err != nil {
			return err
		}
		job, err = platform.Enqueue(ctx, payrollComputeArgs{ID: id, Version: version})
		return err
	})
	return job, err
}
