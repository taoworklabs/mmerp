package hrm

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/taoworklabs/mmerp/internal/platform"
)

type shiftTypesOutput struct{ Body []ShiftType }

type shiftTypeInput struct{ Body ShiftTypeInput }

type updateShiftTypeInput struct {
	ID   int64 `path:"id"`
	Body ShiftTypeInput
}

func registerShiftHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "list-shift-types", Method: http.MethodGet, Path: "/hrm/shift-types"},
		func(ctx context.Context, _ *struct{}) (*shiftTypesOutput, error) {
			ts, err := s.ShiftTypes(ctx)
			return &shiftTypesOutput{Body: ts}, err
		})
	huma.Register(api, huma.Operation{OperationID: "create-shift-type", Method: http.MethodPost, Path: "/hrm/shift-types", DefaultStatus: http.StatusCreated},
		func(ctx context.Context, in *shiftTypeInput) (*platform.CreatedOutput, error) {
			return platform.Created(s.SaveShiftType(ctx, 0, in.Body))
		})
	huma.Register(api, huma.Operation{OperationID: "update-shift-type", Method: http.MethodPut, Path: "/hrm/shift-types/{id}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *updateShiftTypeInput) (*struct{}, error) {
			_, err := s.SaveShiftType(ctx, in.ID, in.Body)
			return nil, err
		})
}

type shiftDaysInput struct {
	Body struct {
		Days []ShiftDay `json:"days" minItems:"1" maxItems:"5000" nullable:"false"`
	}
}

type defaultShiftInput struct{ Body DefaultShift }

func registerShiftDayHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "set-shift-days", Method: http.MethodPut, Path: "/hrm/shift-days",
		Description: "Sets the shift of single days, or drops them back to the employee's default.", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *shiftDaysInput) (*struct{}, error) {
			return nil, s.SetShiftDays(ctx, in.Body.Days)
		})
	huma.Register(api, huma.Operation{OperationID: "set-default-shift", Method: http.MethodPut, Path: "/hrm/employees/shift",
		Description: "Gives employees one default shift, or none.", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *defaultShiftInput) (*struct{}, error) {
			return nil, s.SetDefaultShift(ctx, in.Body.EmployeeIDs, in.Body.ShiftTypeID)
		})
}
