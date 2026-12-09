package tax

import (
	"net/http"

	"github.com/taoworklabs/mmerp/internal/platform"
)

// PermManage edits the VAT rates, tenant-wide; reading them needs only a session.
const PermManage = "tax.manage"

var (
	// ErrRateTaken: a rate with this code exists.
	ErrRateTaken = &platform.Error{Status: http.StatusConflict, Code: "vat_rate_taken"}
	// ErrInvalidRate: a code that is neither none nor a percent from 0 to 99.99 written without trailing zeros.
	ErrInvalidRate = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_vat_rate"}
	// ErrRateDates: valid_to before valid_from.
	ErrRateDates = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "vat_rate_dates"}
)

// RateDates are what an edit may change; the code is the rate itself and never changes.
type RateDates struct {
	ValidFrom *string `json:"valid_from" format:"date" doc:"First day a line may use the rate; null: no start"`
	ValidTo   *string `json:"valid_to" format:"date" doc:"Last day a line may use the rate; null: no end"`
}

type Rate struct {
	Code string `json:"code" minLength:"1" maxLength:"5" doc:"The percent without trailing zeros (8, 10, 5.5), or none: not subject to VAT"`
	RateDates
}

type RateList struct {
	Rates []Rate `json:"rates"`
}
