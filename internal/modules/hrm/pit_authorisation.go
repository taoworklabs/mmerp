package hrm

import (
	"cmp"
	"context"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// Whether someone may have the legal entity finalise their year, as far as mmerp can tell.
const (
	pitEligible    = "eligible"
	pitReview      = "review"      // what is known does not settle it: HR confirms with a note
	pitIneligible  = "ineligible"  // the law says no
	pitUnsupported = "unsupported" // the law may say yes, mmerp cannot work the year out
)

// arrival is why a foreigner's authorisation needs review: residency is not known here.
const arrival = "arrival"

// PITAuthorisations lists everyone on a posted payroll of the legal entity in the year, who of
// them authorised it to finalise their PIT, and whether they may on the day it does: finalisedOn,
// or the day recorded when nil. Without either nobody is judged.
func (s *Service) PITAuthorisations(ctx context.Context, legalEntity int64, year int, finalisedOn *string) (PITAuthorisations, error) {
	out := PITAuthorisations{People: []PITAuthorisationPerson{}, AllowedActions: []string{}}
	if err := s.checkLegalEntity(ctx, legalEntity); err != nil {
		return out, err
	}
	if err := s.require(ctx, PermSalaryView, legalEntity); err != nil {
		return out, err
	}
	on, _, err := pitFinalisedOn(ctx, legalEntity, year)
	if err != nil {
		return out, err
	}
	if on.Valid {
		out.RecordedOn = new(on.Time.Format(time.DateOnly))
	}
	if finalisedOn != nil {
		if on, err = finalisationDay(year, *finalisedOn); err != nil {
			return out, err
		}
	}
	var rules annualRules
	if on.Valid {
		out.FinalisedOn = new(on.Time.Format(time.DateOnly))
		if rules, err = s.pitRules(ctx, year); err != nil {
			return out, err
		}
	}
	people, err := s.pitJudged(ctx, legalEntity, year, on, rules)
	if err != nil {
		return out, err
	}
	for _, r := range people {
		p := PITAuthorisationPerson{EmployeeID: r.ID, Code: r.Code, FullName: r.FullName, MonthsPaid: int(r.MonthsPaid),
			December: r.December, Authorised: r.Authorised, Elsewhere: r.Elsewhere, Reasons: []string{}}
		if on.Valid {
			p.Eligibility, p.Reasons = eligibility(r)
		}
		if r.Authorised {
			p.Unsettled = unsettled(r) != ""
			if r.OtherIncome.Valid {
				p.OtherIncome = &r.OtherIncome.String
			}
			if r.ArrivedMonth.Valid {
				p.ArrivedMonth = new(int(r.ArrivedMonth.Int32))
			}
			if r.ReviewNote.Valid {
				p.ReviewNote = &r.ReviewNote.String
			}
		}
		out.People = append(out.People, p)
	}
	if ok, err := s.allowed(ctx, PermPayrollEdit, legalEntity); err != nil {
		return out, err
	} else if ok && platform.ProductGate(ctx, "hrm", platform.ClassWrite) == nil {
		out.AllowedActions = append(out.AllowedActions, "edit")
	}
	return out, nil
}

func (s *Service) pitRules(ctx context.Context, year int) (annualRules, error) {
	policy, err := s.readPolicy(ctx)
	if err != nil {
		return annualRules{}, err
	}
	return policy.annual(year)
}

// finalisationDay reads the day a year is finalised on, which comes after it.
func finalisationDay(year int, v string) (pgtype.Date, error) {
	t, err := time.Parse(time.DateOnly, v)
	if err != nil || t.Year() <= year {
		return pgtype.Date{}, &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_request", Params: map[string]any{"fields": []string{"finalised_on"}}}
	}
	return pgDate(t), nil
}

// pitFinalisedOn is the day recorded for the legal entity's year, and whether anyone authorised
// it; no day when an authorisation is from before it was asked.
func pitFinalisedOn(ctx context.Context, legalEntity int64, year int) (on pgtype.Date, authorised bool, err error) {
	days, err := store.PITFinalisedOn.Run(ctx, store.PITFinalisedOnParams{LegalEntityID: legalEntity, Year: int32(year)})
	if err != nil || len(days) == 0 {
		return on, false, err
	}
	return days[0], true, nil
}

// pitPersonRow is a person with what their pay of the year says of authorising.
type pitPersonRow struct {
	store.PITPeopleRow
	// Taxed is empty when all of it went by the schedule.
	Taxed string
}

const (
	// flatIncome: part of the pay had 10% withheld, so it may stay out of the finalisation.
	flatIncome = "flat_income"
	// notProgressive: part of it was a non-resident's, or had less than 10% withheld, or none went
	// by the schedule. One word for all, since who reads it may not see what a person stated.
	notProgressive = "not_progressive"
)

// pitJudged reads the people with the pay they are judged by; none of it while there is no day.
func (s *Service) pitJudged(ctx context.Context, legalEntity int64, year int, on pgtype.Date, rules annualRules) ([]pitPersonRow, error) {
	if !on.Valid {
		return s.pitPeople(ctx, legalEntity, year, on, rules, nil, nil)
	}
	months, err := s.yearPaid(ctx, legalEntity, year)
	if err != nil {
		return nil, err
	}
	// A line still to confirm counts as progressive here; the reports refuse it before anything else.
	classes, read, err := s.readPITClasses(ctx, legalEntity, months, false)
	if err != nil {
		return nil, err
	}
	if err := s.auditFacts(ctx, read); err != nil {
		return nil, err
	}
	return s.pitPeople(ctx, legalEntity, year, on, rules, months, classes)
}

// howTaxed reads it from the lines of a person's profiles.
func howTaxed(months []reportMonth, classes pitClasses, profiles []int64) string {
	out, progressive, any := "", false, false
	for _, m := range months {
		for _, id := range profiles {
			l, ok := m.Lines[id]
			if !ok {
				continue
			}
			any = true
			a := pitAmountsOf(l)
			switch class := classes[lineKey{m.ID, id}].Class; {
			case class == vn.Progressive:
				progressive = true
			case class == vn.Flat && vn.WithheldFlat(a.TNCT, a.Tax):
				out = cmp.Or(out, flatIncome)
			default:
				out = notProgressive
			}
		}
	}
	if any && !progressive {
		return notProgressive
	}
	return out
}

// pitPeople reads the people as the actor may know them: whose last day is still to come and not
// theirs to see is still employed, until it has passed.
func (s *Service) pitPeople(ctx context.Context, legalEntity int64, year int, on pgtype.Date, rules annualRules, months []reportMonth, classes pitClasses) ([]pitPersonRow, error) {
	if !on.Valid { // nobody is judged by it
		on = pgDate(time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC))
	}
	l, err := s.leaving(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := store.PITPeople.Run(ctx, store.PITPeopleParams{LegalEntityID: legalEntity, Year: int32(year), FinalisedOn: on,
		ContractMonths: int32(rules.contractMonths.IntPart()), Today: l.today, AllUnits: l.sc.All, Units: l.sc.Units})
	out := make([]pitPersonRow, len(rows))
	for i, r := range rows {
		out[i] = pitPersonRow{PITPeopleRow: r, Taxed: howTaxed(months, classes, r.Profiles)}
	}
	return out, err
}

// eligibility tells whether a person may authorise the legal entity on the day it finalises, and
// why not. What they were paid outside mmerp is theirs to declare.
func eligibility(r pitPersonRow) (string, []string) {
	switch {
	case !r.Employed:
		return pitIneligible, []string{"left"}
	case r.PaidElsewhere:
		return pitUnsupported, []string{"other_legal_entity"}
	case r.Moved:
		return pitUnsupported, []string{"moved"}
	case r.Contracted && !r.LongInYear && !r.LongNow:
		return pitIneligible, []string{"short_contract"}
	case r.Taxed == notProgressive:
		return pitUnsupported, []string{notProgressive}
	}
	reasons := []string{}
	if !r.LongInYear {
		reasons = append(reasons, "contract_in_year")
	}
	if !r.LongNow {
		reasons = append(reasons, "contract_now")
	}
	if r.Taxed != "" {
		reasons = append(reasons, r.Taxed)
	}
	if len(reasons) > 0 {
		return pitReview, reasons
	}
	return pitEligible, reasons
}

// unsettled is what keeps a recorded authorisation from being finalised as things now stand:
// a status of eligibility, empty when nothing does.
func unsettled(r pitPersonRow) string {
	if !r.FinalisedOn.Valid {
		return pitReview
	}
	status, reasons := eligibility(r)
	if status == pitIneligible || status == pitUnsupported {
		return status
	}
	if r.ArrivedMonth.Valid {
		reasons = append(reasons, arrival)
	}
	for _, reason := range reasons {
		if !slices.Contains(r.ReviewReasons, reason) {
			return pitReview
		}
	}
	return ""
}

// refusals gathers, by status, the codes of who may not be finalised.
type refusals map[string][]string

func (r *refusals) add(code, status string) {
	if status == "" {
		return
	}
	if *r == nil {
		*r = refusals{}
	}
	(*r)[status] = append((*r)[status], code)
}

// err names those of one kind: what cannot be put right by a confirmation first.
func (r refusals) err() error {
	for _, k := range []struct {
		status string
		err    *platform.Error
	}{{pitIneligible, ErrPITIneligible}, {pitUnsupported, ErrPITUnsupported}, {pitReview, ErrPITReview}} {
		if codes := r[k.status]; codes != nil {
			return naming(k.err, codes)
		}
	}
	return nil
}

func naming(e *platform.Error, codes []string) error {
	return &platform.Error{Status: e.Status, Code: e.Code, Params: map[string]any{"employees": strings.Join(codes, ", ")}}
}

// SavePITAuthorisations replaces who authorised the legal entity for the year. Each must have
// been paid by it in the year, may authorise it on the day it finalises, or be confirmed with a
// note when that is not settled, and has not authorised another legal entity.
func (s *Service) SavePITAuthorisations(ctx context.Context, legalEntity int64, year int, in PITAuthorisationsInput) error {
	return platform.InTx(ctx, func(ctx context.Context) error {
		if err := s.checkLegalEntity(ctx, legalEntity); err != nil {
			return err
		}
		if err := s.require(ctx, PermPayrollEdit, legalEntity); err != nil {
			return err
		}
		on, err := finalisationDay(year, in.FinalisedOn)
		if err != nil {
			return err
		}
		asked := make([]int64, len(in.Authorised))
		for i, a := range in.Authorised {
			asked[i] = a.EmployeeID
		}
		// Two legal entities may record two profiles of one person at once.
		if err := store.LockPersonProfiles.Run(ctx, asked); err != nil {
			return err
		}
		var rules annualRules
		if len(asked) > 0 {
			if rules, err = s.pitRules(ctx, year); err != nil {
				return err
			}
		}
		people, err := s.pitJudged(ctx, legalEntity, year, on, rules)
		if err != nil {
			return err
		}
		// By person: whichever of their profiles is named, one authorisation is kept.
		taken := map[int64]pitPersonRow{}
		var elsewhere []string
		var refused refusals
		for _, a := range in.Authorised {
			i := slices.IndexFunc(people, func(r pitPersonRow) bool { return slices.Contains(r.Profiles, a.EmployeeID) })
			if i < 0 {
				return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_request", Params: map[string]any{"fields": []string{"authorised"}}}
			}
			r := people[i]
			if _, again := taken[r.ID]; again {
				continue
			}
			status, reasons := eligibility(r)
			r.OtherIncome, r.ArrivedMonth, r.ReviewNote = pgtype.Text{String: a.OtherIncome, Valid: true}, pgtype.Int4{}, pgtype.Text{}
			if a.ArrivedMonth != nil {
				r.ArrivedMonth = pgtype.Int4{Int32: int32(*a.ArrivedMonth), Valid: true}
				reasons = append(reasons, arrival)
			}
			note := ""
			if a.ReviewNote != nil {
				note = strings.TrimSpace(*a.ReviewNote)
			}
			r.ReviewReasons = reasons
			switch {
			case r.Elsewhere:
				elsewhere = append(elsewhere, r.Code)
			case status == pitIneligible || status == pitUnsupported:
				refused.add(r.Code, status)
			case len(reasons) > 0 && note == "":
				refused.add(r.Code, pitReview)
			case len(reasons) > 0:
				r.ReviewNote = pgtype.Text{String: note, Valid: true}
			}
			taken[r.ID] = r
		}
		if elsewhere != nil {
			return naming(ErrPITAuthorisedElsewhere, elsewhere)
		}
		if err := refused.err(); err != nil {
			return err
		}
		if err := store.DeletePITAuthorisations.Run(ctx, store.DeletePITAuthorisationsParams{LegalEntityID: legalEntity, Year: int32(year)}); err != nil {
			return err
		}
		rows := store.InsertPITAuthorisationsParams{Year: int32(year), LegalEntityID: legalEntity, FinalisedOn: on,
			EmployeeIds: slices.Sorted(maps.Keys(taken)), OtherIncomes: []string{}, ArrivedMonths: []int32{}, ReviewReasons: []string{}, ReviewNotes: []string{}}
		arrived, reviewed := map[int64]int32{}, map[int64][]string{}
		for _, id := range rows.EmployeeIds {
			r := taken[id]
			rows.OtherIncomes = append(rows.OtherIncomes, r.OtherIncome.String)
			rows.ArrivedMonths = append(rows.ArrivedMonths, r.ArrivedMonth.Int32)
			rows.ReviewReasons = append(rows.ReviewReasons, strings.Join(r.ReviewReasons, ","))
			rows.ReviewNotes = append(rows.ReviewNotes, r.ReviewNote.String)
			if r.ArrivedMonth.Valid {
				arrived[id] = r.ArrivedMonth.Int32
			}
			if len(r.ReviewReasons) > 0 {
				reviewed[id] = r.ReviewReasons
			}
		}
		if err := store.InsertPITAuthorisations.Run(ctx, rows); err != nil {
			return err
		}
		added, removed := []int64{}, []int64{}
		for _, r := range people {
			if _, now := taken[r.ID]; now && !r.Authorised {
				added = append(added, r.ID)
			} else if !now && r.Authorised {
				removed = append(removed, r.ID)
			}
		}
		return s.d.Audit.Record(ctx, "hrm.pit_authorisations_changed", map[string]any{
			"legal_entity_id": legalEntity, "year": year, "finalised_on": in.FinalisedOn, "added": added, "removed": removed,
			"arrived_month": arrived, "reviewed": reviewed})
	})
}

// PITAuthorisations is a legal entity's year: allowed_actions has edit.
type PITAuthorisations struct {
	FinalisedOn    *string                  `json:"finalised_on" format:"date" doc:"The day eligibility is judged on; none when it was neither asked for nor recorded"`
	RecordedOn     *string                  `json:"recorded_on" format:"date" doc:"The day of finalisation recorded with the authorisations"`
	People         []PITAuthorisationPerson `json:"people" nullable:"false"`
	AllowedActions []string                 `json:"allowed_actions" nullable:"false"`
}

// PITAuthorisationPerson is one person, whatever profiles the legal entity paid them on.
type PITAuthorisationPerson struct {
	EmployeeID   int64    `json:"employee_id" doc:"Their newest profile it paid"`
	Code         string   `json:"code"`
	FullName     string   `json:"full_name"`
	MonthsPaid   int      `json:"months_paid" doc:"Months of the year it paid them in"`
	December     bool     `json:"december" doc:"On the posted payroll of December"`
	Authorised   bool     `json:"authorised"`
	Elsewhere    bool     `json:"elsewhere" doc:"Authorised another legal entity for the year"`
	Eligibility  string   `json:"eligibility,omitempty" enum:"eligible,review,ineligible,unsupported" doc:"On the day it finalises; ineligible by law, unsupported by mmerp"`
	Reasons      []string `json:"reasons" nullable:"false" enum:"left,short_contract,other_legal_entity,moved,not_progressive,contract_in_year,contract_now,flat_income" doc:"Why not eligible"`
	Unsettled    bool     `json:"unsettled" doc:"Recorded, but the yearly reports refuse it as things now stand"`
	OtherIncome  *string  `json:"other_income" enum:"none,withheld_10" doc:"What they declared from elsewhere; none before it was asked"`
	ArrivedMonth *int     `json:"arrived_month" doc:"Month a foreigner first came to Vietnam, when in the year"`
	ReviewNote   *string  `json:"review_note"`
}

// PITAuthorisationsInput is everyone who authorised it, and the day it finalises the year.
type PITAuthorisationsInput struct {
	FinalisedOn string             `json:"finalised_on" format:"date" doc:"After the year"`
	Authorised  []PITAuthorisation `json:"authorised" nullable:"false" maxItems:"10000"`
}

// PITAuthorisation is one person's, to record.
type PITAuthorisation struct {
	EmployeeID   int64   `json:"employee_id"`
	OtherIncome  string  `json:"other_income" enum:"none,withheld_10" doc:"As they declared: none, or only income with 10% withheld averaging no more than the law lets go unfinalised"`
	ArrivedMonth *int    `json:"arrived_month,omitempty" nullable:"true" minimum:"2" maximum:"12" doc:"Month a foreigner first came to Vietnam, when in the year"`
	ReviewNote   *string `json:"review_note,omitempty" nullable:"true" maxLength:"500" doc:"What HR checked; required when eligibility is review, or with arrived_month"`
}
