package hrm

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/taoworklabs/mmerp/internal/platform"
)

type openingsOutput struct{ Body OpeningList }

type openingOutput struct{ Body Opening }

type newOpeningInput struct{ Body NewOpening }

type updateOpeningInput struct {
	ID   int64 `path:"id"`
	Body OpeningUpdate
}

func registerOpeningHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "list-payroll-openings", Method: http.MethodGet, Path: "/hrm/payroll-openings"},
		func(ctx context.Context, in *OpeningFilter) (*openingsOutput, error) {
			l, err := s.Openings(ctx, *in)
			return &openingsOutput{Body: l}, err
		})
	huma.Register(api, huma.Operation{OperationID: "create-payroll-opening", Method: http.MethodPost, Path: "/hrm/payroll-openings", DefaultStatus: http.StatusCreated,
		Description: "Starts a legal entity's figures from before mmerp. Its pay and people come from Excel (hrm.payroll_opening_pays, hrm.payroll_opening_people)."},
		func(ctx context.Context, in *newOpeningInput) (*platform.CreatedOutput, error) {
			return platform.Created(s.CreateOpening(ctx, in.Body))
		})
	huma.Register(api, huma.Operation{OperationID: "get-payroll-opening", Method: http.MethodGet, Path: "/hrm/payroll-openings/{id}"},
		func(ctx context.Context, in *platform.IDInput) (*openingOutput, error) {
			o, err := s.Opening(ctx, in.ID)
			return &openingOutput{Body: o}, err
		})
	huma.Register(api, huma.Operation{OperationID: "update-payroll-opening", Method: http.MethodPut, Path: "/hrm/payroll-openings/{id}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *updateOpeningInput) (*struct{}, error) {
			return nil, s.UpdateOpening(ctx, in.ID, in.Body)
		})
}
