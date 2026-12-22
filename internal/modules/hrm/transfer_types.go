package hrm

import (
	"net/http"

	"github.com/taoworklabs/mmerp/internal/platform"
)

const transferType = "hrm.transfer"

// Transfers by the org unit the employee was in when they were drafted.
const (
	PermTransferView = "hrm.transfer.view"
	PermTransferEdit = "hrm.transfer.edit"
)

var (
	// Only a transfer changes an existing employee's org unit, job title or manager.
	ErrPlaceViaTransfer = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "place_via_transfer"}
	// An employee has at most one transfer not yet posted; params name it.
	ErrTransferExists     = &platform.Error{Status: http.StatusConflict, Code: "transfer_exists"}
	ErrTransferUnchanged  = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "transfer_unchanged"}
	ErrTransferBeforeHire = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "transfer_before_hire"}
	// On or before the employee's last move; params name its date.
	ErrTransferBeforeLast       = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "transfer_before_last"}
	ErrTransferAfterTermination = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "transfer_after_termination"}
	ErrTransferLegalEntity      = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "transfer_legal_entity"}
	// Only the employee's last move can be cancelled.
	ErrTransferNotLast = &platform.Error{Status: http.StatusConflict, Code: "transfer_not_last"}
	// The hire date would pass the employee's first move.
	ErrHireAfterTransfer = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "hire_after_transfer"}
)

// EmployeeTransferFields are the editable fields of a transfer: the whole new place, changed or not.
type EmployeeTransferFields struct {
	EffectiveDate string  `json:"effective_date" format:"date" doc:"First day in the new place; the hire date corrects the place the employee was hired into"`
	OrgUnitID     int64   `json:"org_unit_id"`
	JobTitleID    *int64  `json:"job_title_id"`
	ManagerID     *int64  `json:"manager_id"`
	Reason        *string `json:"reason" maxLength:"1000"`
}

type NewEmployeeTransfer struct {
	RequestID  string `json:"request_id,omitempty" format:"uuid" doc:"Generated once per form: sending it again returns the first document"`
	EmployeeID int64  `json:"employee_id"`
	EmployeeTransferFields
}

type EmployeeTransferUpdate struct {
	Version int32 `json:"version"`
	EmployeeTransferFields
}

// WorkPlace names an org unit, a job title and a manager.
type WorkPlace struct {
	OrgUnitName  string  `json:"org_unit_name"`
	JobTitleName *string `json:"job_title_name"`
	ManagerCode  *string `json:"manager_code"`
	ManagerName  *string `json:"manager_name"`
}

type EmployeeTransfer struct {
	ID           int64  `json:"id"`
	Number       string `json:"number"`
	Status       string `json:"status" enum:"draft,pending_approval,posted,cancelled"`
	Version      int32  `json:"version"`
	EmployeeID   int64  `json:"employee_id"`
	EmployeeCode string `json:"employee_code"`
	EmployeeName string `json:"employee_name"`
	EmployeeTransferFields
	Next     WorkPlace `json:"next"`
	Previous WorkPlace `json:"previous" doc:"The place replaced"`
	// edit, delete, submit, withdraw, cancel.
	AllowedActions []string `json:"allowed_actions" nullable:"false"`
}

type EmployeeTransferListItem struct {
	ID                   int64   `json:"id"`
	Number               string  `json:"number"`
	Status               string  `json:"status" enum:"draft,pending_approval,posted,cancelled"`
	EmployeeID           int64   `json:"employee_id"`
	EmployeeCode         string  `json:"employee_code"`
	EmployeeName         string  `json:"employee_name"`
	EffectiveDate        string  `json:"effective_date" format:"date"`
	OrgUnitName          string  `json:"org_unit_name"`
	JobTitleName         *string `json:"job_title_name"`
	PreviousOrgUnitName  string  `json:"previous_org_unit_name"`
	PreviousJobTitleName *string `json:"previous_job_title_name"`
}

type EmployeeTransferList struct {
	Items []EmployeeTransferListItem `json:"items" nullable:"false"`
	Total int64                      `json:"total"`
}

type EmployeeTransferFilter struct {
	Q          string `query:"q" maxLength:"100" doc:"Number, or the employee's code or name"`
	Status     string `query:"status" enum:"draft,pending_approval,posted,cancelled"`
	OrgUnitID  int64  `query:"org_unit_id" doc:"The unit the employee was in when it was drafted"`
	EmployeeID int64  `query:"employee_id"`
	Sort       string `query:"sort" enum:"date,-date,number,-number" default:"-date"`
	platform.Paging
}

// EmployeeTransferRef is the transfer of an employee not yet posted, on their profile.
type EmployeeTransferRef struct {
	ID     int64  `json:"id"`
	Number string `json:"number"`
}
