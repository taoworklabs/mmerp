package hrm

import (
	"net/http"

	"github.com/taoworklabs/mmerp/internal/platform"
)

// ReportParams name a report's legal entity and period: month YYYY-MM, quarter YYYY-Qn or year.
type ReportParams struct {
	LegalEntityID int64  `json:"legal_entity_id"`
	Month         string `json:"month,omitempty"`
	Quarter       string `json:"quarter,omitempty"`
	Year          int    `json:"year,omitempty"`
}

var (
	// A month the report covers has no posted payroll; params: months, as MM/YYYY.
	ErrReportPayrollMissing = &platform.Error{Status: http.StatusConflict, Code: "report_payroll_missing"}
	// The period predates the form version mmerp produces.
	ErrReportFormNotSupported = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "report_form_not_supported"}
	// An employee authorised another legal entity for the year; params: employees, their codes.
	ErrPITAuthorisedElsewhere = &platform.Error{Status: http.StatusConflict, Code: "pit_authorised_elsewhere"}
	// The law keeps an employee from having the legal entity finalise their year; params: employees, their codes.
	ErrPITIneligible = &platform.Error{Status: http.StatusConflict, Code: "pit_authorisation_ineligible"}
	// The law may allow it, mmerp cannot work their year out; params: employees, their codes.
	ErrPITUnsupported = &platform.Error{Status: http.StatusConflict, Code: "pit_authorisation_unsupported"}
	// What is known does not settle whether they may, and nobody confirmed it; params: employees, their codes.
	ErrPITReview = &platform.Error{Status: http.StatusConflict, Code: "pit_authorisation_review"}
	// A line may not be of the progressive class, and nobody confirmed which; params: employees, their codes.
	ErrPITClassOpen = &platform.Error{Status: http.StatusConflict, Code: "pit_class_unconfirmed"}
	// What a line's class was confirmed on has changed since it was read.
	ErrPITClassChanged = &platform.Error{Status: http.StatusConflict, Code: "pit_class_changed"}
	// The rules in force do not say what a year gives, a waiting update does; params: revision.
	ErrReportPolicyWaiting = &platform.Error{Status: http.StatusConflict, Code: "report_policy_waiting"}
)
