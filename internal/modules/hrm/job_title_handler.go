package hrm

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/taoworklabs/mmerp/internal/platform"
)

type jobTitlesOutput struct{ Body []JobTitle }

type jobTitleInput struct{ Body JobTitleInput }

type updateJobTitleInput struct {
	ID   int64 `path:"id"`
	Body JobTitleInput
}

func registerJobTitleHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "list-job-titles", Method: http.MethodGet, Path: "/hrm/job-titles"},
		func(ctx context.Context, _ *struct{}) (*jobTitlesOutput, error) {
			ts, err := s.JobTitles(ctx)
			return &jobTitlesOutput{Body: ts}, err
		})
	huma.Register(api, huma.Operation{OperationID: "create-job-title", Method: http.MethodPost, Path: "/hrm/job-titles", DefaultStatus: http.StatusCreated},
		func(ctx context.Context, in *jobTitleInput) (*platform.CreatedOutput, error) {
			return platform.Created(s.SaveJobTitle(ctx, 0, in.Body))
		})
	huma.Register(api, huma.Operation{OperationID: "update-job-title", Method: http.MethodPut, Path: "/hrm/job-titles/{id}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *updateJobTitleInput) (*struct{}, error) {
			_, err := s.SaveJobTitle(ctx, in.ID, in.Body)
			return nil, err
		})
}
