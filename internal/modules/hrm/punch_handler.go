package hrm

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/taoworklabs/mmerp/internal/platform"
)

type newPunchInput struct{ Body NewPunch }

type punchOutput struct{ Body Punch }

type attendanceOutput struct{ Body Attendance }

func registerPunchHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "create-punch", Method: http.MethodPost, Path: "/hrm/punches",
		Description: "Records a clock-in or clock-out HR enters for an employee.", DefaultStatus: http.StatusCreated},
		func(ctx context.Context, in *newPunchInput) (*platform.CreatedOutput, error) {
			return platform.Created(s.AddPunch(ctx, in.Body.EmployeeID, in.Body.At))
		})
	huma.Register(api, huma.Operation{OperationID: "delete-punch", Method: http.MethodDelete, Path: "/hrm/punches/{id}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *platform.IDInput) (*struct{}, error) {
			return nil, s.DeletePunch(ctx, in.ID)
		})
	huma.Register(api, huma.Operation{OperationID: "check-in", Method: http.MethodPost, Path: "/hrm/me/punches",
		Description: "Records the actor's own clock-in or clock-out now.", DefaultStatus: http.StatusCreated},
		func(ctx context.Context, in *myJobInput) (*punchOutput, error) {
			p, err := s.CheckIn(ctx, in.EmployeeID)
			return &punchOutput{Body: p}, err
		})
	huma.Register(api, huma.Operation{OperationID: "get-attendance", Method: http.MethodGet, Path: "/hrm/attendance",
		Description: "A unit's month: each current employee's shift, punches and the days they make."},
		func(ctx context.Context, in *AttendanceFilter) (*attendanceOutput, error) {
			a, err := s.Attendance(ctx, *in)
			return &attendanceOutput{Body: a}, err
		})
}
