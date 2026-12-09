package tax

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type ratesOutput struct{ Body RateList }

type rateInput struct{ Body Rate }

type updateRateInput struct {
	Code string `path:"code"`
	Body RateDates
}

func registerHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "list-vat-rates", Method: http.MethodGet, Path: "/vat-rates",
		Summary:     "List VAT rates",
		Description: "Every VAT rate with the dates a document line may use it, highest rate first. Lines and items carry the code."},
		func(ctx context.Context, _ *struct{}) (*ratesOutput, error) {
			l, err := s.Rates(ctx)
			return &ratesOutput{Body: l}, err
		})
	huma.Register(api, huma.Operation{OperationID: "create-vat-rate", Method: http.MethodPost, Path: "/vat-rates", DefaultStatus: http.StatusNoContent,
		Summary:     "Add a VAT rate",
		Description: "Adds a rate that lines may then use within its dates. Needs tax.manage tenant-wide. Errors: vat_rate_taken, invalid_vat_rate, vat_rate_dates."},
		func(ctx context.Context, in *rateInput) (*struct{}, error) {
			return nil, s.CreateRate(ctx, in.Body)
		})
	huma.Register(api, huma.Operation{OperationID: "update-vat-rate", Method: http.MethodPut, Path: "/vat-rates/{code}", DefaultStatus: http.StatusNoContent,
		Summary:     "Change a VAT rate's dates",
		Description: "Sets the dates a line may use the rate; documents already saved keep their amounts. Needs tax.manage tenant-wide. Errors: vat_rate_dates."},
		func(ctx context.Context, in *updateRateInput) (*struct{}, error) {
			return nil, s.UpdateRate(ctx, in.Code, in.Body)
		})
}
