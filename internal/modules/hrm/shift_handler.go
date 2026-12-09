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

type employeeAttendanceInput struct {
	ID   int64 `path:"id"`
	Body EmployeeAttendance
}

func registerShiftDayHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "set-employee-attendance", Method: http.MethodPut, Path: "/hrm/employees/{id}/attendance",
		Description: "Sets an employee's default shift and attendance code; null clears one.", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *employeeAttendanceInput) (*struct{}, error) {
			return nil, s.SetEmployeeAttendance(ctx, in.ID, in.Body)
		})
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

type punchNetworksInput struct {
	LegalEntityID int64 `query:"legal_entity_id" required:"true"`
}

type punchNetworksOutput struct {
	Body struct {
		Networks []string `json:"networks" nullable:"false"`
	}
}

type savePunchNetworksInput struct {
	LegalEntityID int64 `query:"legal_entity_id" required:"true"`
	Body          struct {
		Networks []string `json:"networks" maxItems:"100" nullable:"false" doc:"CIDR networks or single addresses; empty: clock-ins from anywhere"`
	}
}

func registerPunchNetworkHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "get-punch-networks", Method: http.MethodGet, Path: "/hrm/punch-networks",
		Description: "The networks a legal entity's web clock-ins must come from; empty: anywhere."},
		func(ctx context.Context, in *punchNetworksInput) (*punchNetworksOutput, error) {
			out := &punchNetworksOutput{}
			n, err := s.PunchNetworks(ctx, in.LegalEntityID)
			out.Body.Networks = n
			if out.Body.Networks == nil {
				out.Body.Networks = []string{}
			}
			return out, err
		})
	huma.Register(api, huma.Operation{OperationID: "save-punch-networks", Method: http.MethodPut, Path: "/hrm/punch-networks", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *savePunchNetworksInput) (*struct{}, error) {
			return nil, s.SavePunchNetworks(ctx, in.LegalEntityID, in.Body.Networks)
		})
}
