package hrm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

const pitClassAAD = "hrm.pit_line_classes.data"

// pitClassChoice is a confirmed class as stored.
type pitClassChoice struct {
	Class string   `json:"class"`
	Signs []string `json:"signs"`
	Note  string   `json:"note"`
}

// lineKey is one employee's line of one payroll.
type lineKey struct{ payroll, employee int64 }

// lineClass is the class the tax returns have a line under. How its tax was computed is another
// matter, and stays as it was.
type lineClass struct {
	Class string
	// Told: the rules it was computed by said so. Otherwise it is inferred, or confirmed.
	Told bool
	// Signs say why a class that was not told may not be the progressive one.
	Signs     []string
	Confirmed *pitClassChoice
	By, At    string // who confirmed it, and when
}

// open tells that someone has to confirm the class: nobody did, or for other signs than there are.
func (c lineClass) open() bool {
	if c.Confirmed == nil {
		return len(c.Signs) > 0
	}
	return !slices.Equal(c.Confirmed.Signs, c.Signs)
}

type pitClasses map[lineKey]lineClass

// readPITClasses finds the class of every line. For those whose rules told none it looks at what
// the contract and the statements say of the pay date, a last day still to come aside, since not
// everyone who reads the signs may know of it; read is whose statements it opened. Without signs it
// opens none and tells only what was told or confirmed.
func (s *Service) readPITClasses(ctx context.Context, entity int64, months []reportMonth, signs bool) (out pitClasses, read []int64, err error) {
	out = pitClasses{}
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return nil, nil, err
	}
	payrolls := make([]int64, len(months))
	for i, m := range months {
		payrolls[i] = m.ID
	}
	confirmed, err := store.PITLineClasses.Run(ctx, payrolls)
	if err != nil {
		return nil, nil, err
	}
	for _, m := range months {
		var untold []int64
		for id, l := range m.Lines {
			if d := l.of(vn.IncomeTax); d != nil && vn.TaxClassOf(d.Why) != "" {
				class := vn.TaxClassOf(d.Why)
				if class != vn.Progressive && class != vn.Flat && class != vn.NonResident {
					return nil, nil, fmt.Errorf("hrm: the tax returns have no place for class %q", class)
				}
				out[lineKey{m.ID, id}] = lineClass{Class: class, Told: true}
				continue
			}
			if !signs {
				out[lineKey{m.ID, id}] = lineClass{Class: vn.Progressive}
				continue
			}
			untold = append(untold, id)
		}
		if len(untold) == 0 {
			continue
		}
		slices.Sort(untold)
		period := pay.Period{Start: m.Start.Format(time.DateOnly), End: m.Start.AddDate(0, 1, -1).Format(time.DateOnly), PayDate: m.Paid.Format(time.DateOnly)}
		days, err := payDaysOf(ctx, entity, untold, period, *platform.DatePtr(today))
		if err != nil {
			return nil, nil, err
		}
		said, err := saidOnPayDate(ctx, days, period.PayDate)
		if err != nil {
			return nil, nil, err
		}
		for _, id := range untold {
			d := days[id]
			if said[d.Profile] != nil {
				read = append(read, d.Profile)
			}
			out[lineKey{m.ID, id}] = lineClass{Class: vn.Progressive, Signs: pitSigns(d, said[d.Profile])}
		}
	}
	for _, r := range confirmed {
		k := lineKey{r.PayrollID, r.EmployeeID}
		c, ok := out[k]
		if !ok || c.Told {
			continue
		}
		raw, err := platform.Decrypt(ctx, pitClassAAD, r.Data)
		if err != nil {
			return nil, nil, err
		}
		c.Confirmed = &pitClassChoice{}
		if err := json.Unmarshal(raw, c.Confirmed); err != nil {
			return nil, nil, err
		}
		c.Class, c.By, c.At = c.Confirmed.Class, r.CreatedBy, *platform.Instant(r.CreatedAt)
		out[k] = c
	}
	slices.Sort(read)
	return out, slices.Compact(read), nil
}

// saidOnPayDate is what the profiles the payments go by stated of their residence by then.
func saidOnPayDate(ctx context.Context, days map[int64]payDay, day string) (map[int64]map[string]string, error) {
	var of []int64
	for _, d := range days {
		of = append(of, d.Profile)
	}
	rows, err := store.PayrollFacts.Run(ctx, store.PayrollFactsParams{Ids: of, OnDate: platform.NullDate(&day)})
	if err != nil {
		return nil, err
	}
	out := map[int64]map[string]string{}
	for _, r := range rows {
		if r.Key != vn.Residence && r.Key != vn.Nationality {
			continue
		}
		v, err := openFact(ctx, r.Data)
		if err != nil {
			return nil, err
		}
		if out[r.EmployeeID] == nil {
			out[r.EmployeeID] = map[string]string{}
		}
		out[r.EmployeeID][r.Key] = v.Value
	}
	return out, nil
}

// pitSigns are what says that pay may not be of the progressive class, sorted; none decides it.
func pitSigns(d payDay, said map[string]string) []string {
	out := []string{}
	add := func(when bool, sign string) {
		if when {
			out = append(out, sign)
		}
	}
	add(d.Standing == "ended", "after_leaving")
	add(d.Standing == "last_day", "last_day")
	add(d.Standing == "lapsed" || d.Contract == 0 && d.Standing != "ended", "no_contract")
	add(d.Contract != 0 && d.Category == "service", "service")
	add(d.Contract != 0 && d.Category != "service" && d.Months < vn.ShortContractMonths, "short_contract")
	add(d.Contract != 0 && d.Category == "", "undeclared")
	add(d.Mixed != nil && *d.Mixed || d.Months >= vn.ShortContractMonths && d.Shortest < vn.ShortContractMonths, "mixed")
	add(said[vn.Residence] == "non_resident", "non_resident")
	add(said[vn.Nationality] == "foreign" && said[vn.Residence] != "non_resident" && said[vn.Residence] != "resident", "residence_unknown")
	slices.Sort(out)
	return out
}

// auditFacts records whose statements were opened.
func (s *Service) auditFacts(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		for _, id := range ids {
			if err := s.d.Audit.RecordFor(ctx, "hrm.employee_facts_viewed", audit.Ref{Type: employeeType, ID: id}, nil); err != nil {
				return err
			}
		}
		return nil
	})
}

// reportClasses are the classes of a report's lines; it refuses while one is still to confirm, so
// that no return says of someone what nobody looked at.
func (s *Service) reportClasses(ctx context.Context, b reportBasis, emps []store.ReportEmployeesRow) (pitClasses, error) {
	classes, read, err := s.readPITClasses(ctx, b.Entity.ID, b.Months, true)
	if err != nil {
		return nil, err
	}
	if err := s.auditFacts(ctx, read); err != nil {
		return nil, err
	}
	var codes []string
	for _, e := range emps {
		if slices.ContainsFunc(b.Months, func(m reportMonth) bool { return classes[lineKey{m.ID, e.ID}].open() }) {
			codes = append(codes, e.Code)
		}
	}
	if codes != nil {
		return nil, naming(ErrPITClassOpen, codes)
	}
	return classes, nil
}

// PITClasses lists the lines of the payrolls a legal entity paid in a year whose class for the tax
// returns someone has to confirm, or did.
type PITClasses struct {
	Lines []PITClassLine `json:"lines" nullable:"false"`
	// Lines whose rules told no class and that nothing speaks against: taken as progressive.
	Inferred       int      `json:"inferred" doc:"Lines computed by rules that told no class, with nothing against the progressive one, which the returns take them for"`
	AllowedActions []string `json:"allowed_actions" nullable:"false" doc:"edit: may confirm"`
}

type PITClassLine struct {
	PayrollID     int64    `json:"payroll_id"`
	PayrollNumber string   `json:"payroll_number"`
	PayDate       string   `json:"pay_date" format:"date"`
	EmployeeID    int64    `json:"employee_id"`
	Code          string   `json:"code"`
	FullName      string   `json:"full_name"`
	Income        int64    `json:"income" doc:"Taxable income before deductions"`
	Tax           int64    `json:"tax" doc:"Tax withheld; confirming a class does not change it"`
	Signs         []string `json:"signs" nullable:"false" enum:"after_leaving,last_day,no_contract,service,short_contract,undeclared,mixed,non_resident,residence_unknown" doc:"Why it may not be of the progressive class"`
	Open          bool     `json:"open" doc:"To confirm before a tax return can be made: nobody did, or the signs changed since"`
	Class         *string  `json:"class" enum:"progressive,flat,non_resident" doc:"As last confirmed"`
	Note          *string  `json:"note"`
	ConfirmedBy   *string  `json:"confirmed_by"`
	ConfirmedAt   *string  `json:"confirmed_at" format:"date-time"`
}

// PITClassesInput confirms one class for several lines, on the signs its author saw.
type PITClassesInput struct {
	Class string        `json:"class" enum:"progressive,flat,non_resident" doc:"progressive: by the schedule; flat: at 10% whole (Decree 253/2026, Article 50.2); non_resident"`
	Note  string        `json:"note" minLength:"1" maxLength:"500" doc:"What it rests on"`
	Lines []PITClassKey `json:"lines" nullable:"false" minItems:"1" maxItems:"50000"`
}

type PITClassKey struct {
	PayrollID  int64    `json:"payroll_id"`
	EmployeeID int64    `json:"employee_id"`
	Signs      []string `json:"signs" nullable:"false" doc:"As its author saw them"`
	Was        *string  `json:"was" enum:"progressive,flat,non_resident" doc:"The class its author saw confirmed, null for none"`
}

// pitClassBasis reads a year's lines and their classes, for who may see all of it.
func (s *Service) pitClassBasis(ctx context.Context, entity int64, year int) ([]reportMonth, []store.ReportEmployeesRow, pitClasses, error) {
	if err := s.checkLegalEntity(ctx, entity); err != nil {
		return nil, nil, nil, err
	}
	if err := s.require(ctx, PermSalaryView, entity); err != nil {
		return nil, nil, nil, err
	}
	months, err := yearPaid(ctx, entity, year)
	if err != nil {
		return nil, nil, nil, err
	}
	emps, err := reportEmployees(ctx, reportBasis{Months: months}.employeeIDs())
	if err != nil {
		return nil, nil, nil, err
	}
	if err := s.requireReportSensitive(ctx, emps); err != nil {
		return nil, nil, nil, err
	}
	classes, read, err := s.readPITClasses(ctx, entity, months, true)
	if err != nil {
		return nil, nil, nil, err
	}
	return months, emps, classes, s.auditFacts(ctx, read)
}

func (s *Service) PITClasses(ctx context.Context, entity int64, year int) (PITClasses, error) {
	out := PITClasses{Lines: []PITClassLine{}, AllowedActions: []string{}}
	months, emps, classes, err := s.pitClassBasis(ctx, entity, year)
	if err != nil {
		return out, err
	}
	for _, e := range emps {
		for _, m := range months {
			l, ok := m.Lines[e.ID]
			if !ok {
				continue
			}
			c := classes[lineKey{m.ID, e.ID}]
			if c.Told {
				continue
			}
			if c.Confirmed == nil && !c.open() {
				out.Inferred++
				continue
			}
			a := pitAmountsOf(l)
			line := PITClassLine{PayrollID: m.ID, PayrollNumber: m.Number, PayDate: m.Paid.Format(time.DateOnly), EmployeeID: e.ID, Code: e.Code, FullName: e.FullName,
				Income: a.TNCT, Tax: a.Tax, Signs: c.Signs, Open: c.open()}
			if c.Confirmed != nil {
				line.Class, line.Note, line.ConfirmedBy, line.ConfirmedAt = &c.Class, &c.Confirmed.Note, &c.By, &c.At
			}
			out.Lines = append(out.Lines, line)
		}
	}
	if len(out.Lines) > 0 {
		if err := platform.InTx(ctx, func(ctx context.Context) error {
			for _, m := range months {
				if err := s.d.Audit.RecordFor(ctx, "hrm.payroll_lines_viewed", audit.Ref{Type: payrollType, ID: m.ID}, nil); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return out, err
		}
	}
	if ok, err := s.allowed(ctx, PermPayrollEdit, entity); err != nil {
		return out, err
	} else if ok && platform.ProductGate(ctx, "hrm", platform.ClassWrite) == nil {
		out.AllowedActions = append(out.AllowedActions, "edit")
	}
	return out, nil
}

// ConfirmPITClasses records the class of lines whose rules told none.
func (s *Service) ConfirmPITClasses(ctx context.Context, entity int64, year int, in PITClassesInput) error {
	invalid := func(field string) error {
		return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_request", Params: map[string]any{"fields": []string{field}}}
	}
	note := strings.TrimSpace(in.Note)
	if note == "" {
		return invalid("note")
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		_, _, classes, err := s.pitClassBasis(ctx, entity, year)
		if err != nil {
			return err
		}
		if err := s.require(ctx, PermPayrollEdit, entity); err != nil {
			return err
		}
		actor, _ := platform.ActorFrom(ctx)
		for _, k := range in.Lines {
			c, ok := classes[lineKey{k.PayrollID, k.EmployeeID}]
			if !ok || c.Told || c.Confirmed == nil && len(c.Signs) == 0 {
				return invalid("lines")
			}
			was := ""
			if c.Confirmed != nil {
				was = c.Class
			}
			if deref(k.Was) != was || !slices.Equal(c.Signs, slices.Sorted(slices.Values(k.Signs))) {
				return ErrPITClassChanged
			}
			choice := pitClassChoice{Class: in.Class, Signs: c.Signs, Note: note}
			raw, err := json.Marshal(choice)
			if err != nil {
				return err
			}
			if err := store.SavePITLineClass.Run(ctx, store.SavePITLineClassParams{PayrollID: k.PayrollID, EmployeeID: k.EmployeeID,
				Data: platform.Encrypt(ctx, pitClassAAD, raw), CreatedBy: actor}); err != nil {
				return err
			}
			if err := s.d.Audit.RecordChanges(ctx, "hrm.pit_class_confirmed", audit.Ref{Type: payrollType, ID: k.PayrollID}, []audit.Change{
				{Field: "tax_class", Old: c.Confirmed, New: map[string]any{"employee_id": k.EmployeeID, "class": in.Class, "signs": c.Signs, "note": note}, Sensitive: true},
			}); err != nil {
				return err
			}
		}
		return nil
	})
}
