package item

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/taoworklabs/mmerp/internal/platform"
)

type itemsOutput struct{ Body ItemList }

type itemInput struct{ Body NewItem }

type itemOutput struct{ Body ItemDetail }

type patchItemInput struct {
	ID      int64 `path:"id"`
	RawBody []byte
	Body    ItemPatch
}

type updateItemInput struct {
	ID   int64 `path:"id"`
	Body ItemFields
}

func registerHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "list-items", Method: http.MethodGet, Path: "/items"},
		func(ctx context.Context, in *ItemFilter) (*itemsOutput, error) {
			l, err := s.Items(ctx, *in)
			return &itemsOutput{Body: l}, err
		})
	huma.Register(api, huma.Operation{OperationID: "create-item", Method: http.MethodPost, Path: "/items", DefaultStatus: http.StatusCreated},
		func(ctx context.Context, in *itemInput) (*platform.CreatedOutput, error) {
			return platform.Created(s.CreateItem(ctx, in.Body))
		})
	huma.Register(api, huma.Operation{OperationID: "get-item", Method: http.MethodGet, Path: "/items/{id}"},
		func(ctx context.Context, in *platform.IDInput) (*itemOutput, error) {
			it, err := s.Item(ctx, in.ID)
			return &itemOutput{Body: it}, err
		})
	huma.Register(api, huma.Operation{OperationID: "patch-item", Method: http.MethodPatch, Path: "/items/{id}",
		Summary: "Change some of an item's fields",
		Description: "Changes the fields sent and returns the item as saved; a field left out is unchanged and none may be null. " +
			"A version other than the stored one is version_conflict."},
		func(ctx context.Context, in *patchItemInput) (*itemOutput, error) {
			if _, err := platform.Present(in.RawBody, patchKeys...); err != nil {
				return nil, err
			}
			it, err := s.PatchItem(ctx, in.ID, in.Body)
			return &itemOutput{Body: it}, err
		})
	huma.Register(api, huma.Operation{OperationID: "update-item", Method: http.MethodPut, Path: "/items/{id}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *updateItemInput) (*struct{}, error) {
			return nil, s.UpdateItem(ctx, in.ID, in.Body)
		})
}
