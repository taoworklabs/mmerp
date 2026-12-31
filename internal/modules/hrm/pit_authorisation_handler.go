package hrm

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type pitAuthorisationsInput struct {
	LegalEntity int64  `path:"legal_entity"`
	Year        int    `path:"year" minimum:"2000" maximum:"2100"`
	FinalisedOn string `query:"finalised_on" format:"date" doc:"Judge eligibility on this day instead of the one recorded"`
}

type pitAuthorisationsOutput struct{ Body PITAuthorisations }

type savePITAuthorisationsInput struct {
	LegalEntity int64 `path:"legal_entity"`
	Year        int   `path:"year" minimum:"2000" maximum:"2100"`
	Body        PITAuthorisationsInput
}

type pitClassesInput struct {
	LegalEntity int64 `path:"legal_entity"`
	Year        int   `path:"year" minimum:"2000" maximum:"2100"`
}

type pitClassesOutput struct{ Body PITClasses }

type confirmPITClassesInput struct {
	LegalEntity int64 `path:"legal_entity"`
	Year        int   `path:"year" minimum:"2000" maximum:"2100"`
	Body        PITClassesInput
}

type accidentOnlyInput struct {
	LegalEntity int64  `path:"legal_entity"`
	Month       string `path:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" doc:"YYYY-MM"`
}

type accidentOnlyOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         AccidentOnly
}

func registerPITAuthorisationHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "get-accident-only", Method: http.MethodGet, Path: "/hrm/accident-only/{legal_entity}/{month}",
		Description: "Whom the legal entity insures against work accidents only in a posted month, another employer paying the rest. D02-LT does not list them. Needs hrm.salary.view at the legal entity."},
		func(ctx context.Context, in *accidentOnlyInput) (*accidentOnlyOutput, error) {
			a, err := s.AccidentOnly(ctx, in.LegalEntity, in.Month)
			return &accidentOnlyOutput{CacheControl: "no-store", Body: a}, err
		})
	huma.Register(api, huma.Operation{OperationID: "get-pit-classes", Method: http.MethodGet, Path: "/hrm/pit-classes/{legal_entity}/{year}",
		Description: "The payroll lines paid in the year whose class for the tax returns has to be confirmed, or was."},
		func(ctx context.Context, in *pitClassesInput) (*pitClassesOutput, error) {
			c, err := s.PITClasses(ctx, in.LegalEntity, in.Year)
			return &pitClassesOutput{Body: c}, err
		})
	huma.Register(api, huma.Operation{OperationID: "confirm-pit-classes", Method: http.MethodPut, Path: "/hrm/pit-classes/{legal_entity}/{year}", DefaultStatus: http.StatusNoContent,
		Description: "Confirms the class of payroll lines for the tax returns. No amount changes."},
		func(ctx context.Context, in *confirmPITClassesInput) (*struct{}, error) {
			return nil, s.ConfirmPITClasses(ctx, in.LegalEntity, in.Year, in.Body)
		})
	huma.Register(api, huma.Operation{OperationID: "get-pit-authorisations", Method: http.MethodGet, Path: "/hrm/pit-authorisations/{legal_entity}/{year}",
		Description: "Everyone on a posted payroll of the legal entity in the year, and who authorised it to finalise their PIT, and whether they may on the day it does; allowed_actions has edit."},
		func(ctx context.Context, in *pitAuthorisationsInput) (*pitAuthorisationsOutput, error) {
			var on *string
			if in.FinalisedOn != "" {
				on = &in.FinalisedOn
			}
			a, err := s.PITAuthorisations(ctx, in.LegalEntity, in.Year, on)
			return &pitAuthorisationsOutput{Body: a}, err
		})
	huma.Register(api, huma.Operation{OperationID: "save-pit-authorisations", Method: http.MethodPut, Path: "/hrm/pit-authorisations/{legal_entity}/{year}", DefaultStatus: http.StatusNoContent,
		Description: "Replaces who authorised the legal entity to finalise their PIT for the year."},
		func(ctx context.Context, in *savePITAuthorisationsInput) (*struct{}, error) {
			return nil, s.SavePITAuthorisations(ctx, in.LegalEntity, in.Year, in.Body)
		})
}
