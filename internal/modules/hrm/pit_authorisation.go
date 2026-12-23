package hrm

import (
	"context"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// PITAuthorisations lists everyone on a posted payroll of the legal entity in the year, and
// who of them authorised it to finalise their PIT.
func (s *Service) PITAuthorisations(ctx context.Context, legalEntity int64, year int) (PITAuthorisations, error) {
	out := PITAuthorisations{People: []PITAuthorisationPerson{}, AllowedActions: []string{}}
	if err := s.checkLegalEntity(ctx, legalEntity); err != nil {
		return out, err
	}
	if err := s.require(ctx, PermSalaryView, legalEntity); err != nil {
		return out, err
	}
	people, err := pitPeople(ctx, legalEntity, year)
	if err != nil {
		return out, err
	}
	for _, r := range people {
		p := PITAuthorisationPerson{EmployeeID: r.ID, Code: r.Code, FullName: r.FullName, MonthsPaid: int(r.MonthsPaid),
			December: r.December, Authorised: r.Authorised, Elsewhere: r.Elsewhere, Ineligible: ineligible(r)}
		if r.PresentMonths > 0 {
			p.PresentMonths = new(int(r.PresentMonths))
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

func pitPeople(ctx context.Context, legalEntity int64, year int) ([]store.PITPeopleRow, error) {
	return store.PITPeople.Run(ctx, store.PITPeopleParams{LegalEntityID: legalEntity, Year: int32(year)})
}

// ineligible is why the law, or what mmerp can add up, keeps a person from having the legal
// entity finalise their year; empty when nothing known does. Pay from outside mmerp is not known.
func ineligible(r store.PITPeopleRow) string {
	switch {
	case r.PaidElsewhere:
		return "other_income"
	case r.HasLeft:
		return "left"
	case r.ShortContract:
		return "short_contract"
	}
	return ""
}

func errPITIneligible(codes []string) error {
	return &platform.Error{Status: ErrPITIneligible.Status, Code: ErrPITIneligible.Code, Params: map[string]any{"employees": strings.Join(codes, ", ")}}
}

// SavePITAuthorisations replaces who authorised the legal entity for the year. Each must have
// been paid by it in the year, may authorise it, and has not authorised another legal entity.
func (s *Service) SavePITAuthorisations(ctx context.Context, legalEntity int64, year int, in []PITAuthorisation) error {
	return platform.InTx(ctx, func(ctx context.Context) error {
		if err := s.checkLegalEntity(ctx, legalEntity); err != nil {
			return err
		}
		if err := s.require(ctx, PermPayrollEdit, legalEntity); err != nil {
			return err
		}
		asked := make([]int64, len(in))
		for i, a := range in {
			asked[i] = a.EmployeeID
		}
		// Two legal entities may record two profiles of one person at once.
		if err := store.LockPersonProfiles.Run(ctx, asked); err != nil {
			return err
		}
		people, err := pitPeople(ctx, legalEntity, year)
		if err != nil {
			return err
		}
		// By person: whichever of their profiles is named, one authorisation is kept.
		months := map[int64]int32{}
		var elsewhere, barred []string
		for _, a := range in {
			i := slices.IndexFunc(people, func(r store.PITPeopleRow) bool { return slices.Contains(r.Profiles, a.EmployeeID) })
			if i < 0 {
				return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_request", Params: map[string]any{"fields": []string{"authorised"}}}
			}
			r := people[i]
			if _, again := months[r.ID]; again {
				continue
			}
			months[r.ID] = 0
			if a.PresentMonths != nil {
				months[r.ID] = int32(*a.PresentMonths)
			}
			if r.Elsewhere {
				elsewhere = append(elsewhere, r.Code)
			} else if ineligible(r) != "" {
				barred = append(barred, r.Code)
			}
		}
		if elsewhere != nil {
			return &platform.Error{Status: ErrPITAuthorisedElsewhere.Status, Code: ErrPITAuthorisedElsewhere.Code,
				Params: map[string]any{"employees": strings.Join(elsewhere, ", ")}}
		}
		if barred != nil {
			return errPITIneligible(barred)
		}
		if err := store.DeletePITAuthorisations.Run(ctx, store.DeletePITAuthorisationsParams{LegalEntityID: legalEntity, Year: int32(year)}); err != nil {
			return err
		}
		ids := slices.Sorted(maps.Keys(months))
		present := make([]int32, len(ids))
		partYear := map[int64]int32{}
		for i, id := range ids {
			if present[i] = months[id]; present[i] > 0 {
				partYear[id] = present[i]
			}
		}
		if err := store.InsertPITAuthorisations.Run(ctx, store.InsertPITAuthorisationsParams{EmployeeIds: ids, Year: int32(year), LegalEntityID: legalEntity, PresentMonths: present}); err != nil {
			return err
		}
		added, removed := []int64{}, []int64{}
		for _, r := range people {
			if _, now := months[r.ID]; now && !r.Authorised {
				added = append(added, r.ID)
			} else if !now && r.Authorised {
				removed = append(removed, r.ID)
			}
		}
		return s.d.Audit.Record(ctx, "hrm.pit_authorisations_changed", map[string]any{
			"legal_entity_id": legalEntity, "year": year, "added": added, "removed": removed, "present_months": partYear})
	})
}

// PITAuthorisations is a legal entity's year: allowed_actions has edit.
type PITAuthorisations struct {
	People         []PITAuthorisationPerson `json:"people" nullable:"false"`
	AllowedActions []string                 `json:"allowed_actions" nullable:"false"`
}

// PITAuthorisationPerson is one person, whatever profiles the legal entity paid them on.
type PITAuthorisationPerson struct {
	EmployeeID    int64  `json:"employee_id" doc:"Their newest profile it paid"`
	Code          string `json:"code"`
	FullName      string `json:"full_name"`
	MonthsPaid    int    `json:"months_paid" doc:"Months of the year it paid them in"`
	December      bool   `json:"december" doc:"On the posted payroll of December"`
	Authorised    bool   `json:"authorised"`
	Elsewhere     bool   `json:"elsewhere" doc:"Authorised another legal entity for the year"`
	PresentMonths *int   `json:"present_months" doc:"Months a foreigner was in Vietnam, when not the whole year"`
	Ineligible    string `json:"ineligible,omitempty" enum:"other_income,left,short_contract" doc:"Why they may not authorise it, when something known prevents it"`
}

// PITAuthorisation is one person's, to record.
type PITAuthorisation struct {
	EmployeeID    int64 `json:"employee_id"`
	PresentMonths *int  `json:"present_months,omitempty" nullable:"true" minimum:"1" maximum:"11" doc:"Months a foreigner was in Vietnam; none for the whole year"`
}
