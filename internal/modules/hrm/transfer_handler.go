package hrm

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/taoworklabs/mmerp/internal/platform"
)

type transfersOutput struct{ Body EmployeeTransferList }

type transferOutput struct{ Body EmployeeTransfer }

type newTransferInput struct{ Body NewEmployeeTransfer }

type updateTransferInput struct {
	ID   int64 `path:"id"`
	Body EmployeeTransferUpdate
}

func registerTransferHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "list-employee-transfers", Method: http.MethodGet, Path: "/hrm/transfers"},
		func(ctx context.Context, in *EmployeeTransferFilter) (*transfersOutput, error) {
			l, err := s.Transfers(ctx, *in)
			return &transfersOutput{Body: l}, err
		})
	huma.Register(api, huma.Operation{OperationID: "create-employee-transfer", Method: http.MethodPost, Path: "/hrm/transfers", DefaultStatus: http.StatusCreated},
		func(ctx context.Context, in *newTransferInput) (*platform.CreatedOutput, error) {
			return platform.Created(s.CreateTransfer(ctx, in.Body))
		})
	huma.Register(api, huma.Operation{OperationID: "get-employee-transfer", Method: http.MethodGet, Path: "/hrm/transfers/{id}"},
		func(ctx context.Context, in *platform.IDInput) (*transferOutput, error) {
			t, err := s.Transfer(ctx, in.ID)
			return &transferOutput{Body: t}, err
		})
	huma.Register(api, huma.Operation{OperationID: "update-employee-transfer", Method: http.MethodPut, Path: "/hrm/transfers/{id}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *updateTransferInput) (*struct{}, error) {
			return nil, s.UpdateTransfer(ctx, in.ID, in.Body)
		})
}
