package partner

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/taoworklabs/mmerp/internal/platform"
)

type partnersOutput struct{ Body PartnerList }

type partnerOutput struct{ Body Partner }

type rolesOutput struct{ Body PartnerRoleList }

type partnerInput struct{ Body NewPartner }

type updatePartnerInput struct {
	ID   int64 `path:"id"`
	Body PartnerFields
}

type patchPartnerInput struct {
	ID      int64 `path:"id"`
	RawBody []byte
	Body    PartnerPatch
}

func registerHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "list-partners", Method: http.MethodGet, Path: "/partners"},
		func(ctx context.Context, in *PartnerFilter) (*partnersOutput, error) {
			l, err := s.List(ctx, *in)
			return &partnersOutput{Body: l}, err
		})
	huma.Register(api, huma.Operation{OperationID: "get-partner", Method: http.MethodGet, Path: "/partners/{id}"},
		func(ctx context.Context, in *platform.IDInput) (*partnerOutput, error) {
			p, err := s.Get(ctx, in.ID)
			return &partnerOutput{Body: p}, err
		})
	huma.Register(api, huma.Operation{OperationID: "list-partner-roles", Method: http.MethodGet, Path: "/partners/{id}/roles",
		Summary:     "List a partner's roles",
		Description: "The customers and suppliers made over the partner that the caller may view, by type then code."},
		func(ctx context.Context, in *platform.IDInput) (*rolesOutput, error) {
			l, err := s.Roles(ctx, in.ID)
			return &rolesOutput{Body: l}, err
		})
	huma.Register(api, huma.Operation{OperationID: "create-partner", Method: http.MethodPost, Path: "/partners", DefaultStatus: http.StatusCreated},
		func(ctx context.Context, in *partnerInput) (*platform.CreatedOutput, error) {
			return platform.Created(s.Create(ctx, in.Body.Code, in.Body.PartnerFields))
		})
	huma.Register(api, huma.Operation{OperationID: "update-partner", Method: http.MethodPut, Path: "/partners/{id}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *updatePartnerInput) (*struct{}, error) {
			return nil, s.Edit(ctx, in.ID, in.Body)
		})
	huma.Register(api, huma.Operation{OperationID: "patch-partner", Method: http.MethodPatch, Path: "/partners/{id}",
		Summary: "Change some of a partner's identity",
		Description: "Changes the fields sent and returns the partner as saved; a field left out is unchanged, null clears it. " +
			"null for name is invalid_request; a version other than the stored one is version_conflict."},
		func(ctx context.Context, in *patchPartnerInput) (*partnerOutput, error) {
			sent, err := platform.Present(in.RawBody, "name")
			if err != nil {
				return nil, err
			}
			p, err := s.Patch(ctx, in.ID, in.Body, sent)
			return &partnerOutput{Body: p}, err
		})
}
