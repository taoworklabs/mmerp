package hrm

import "github.com/taoworklabs/mmerp/internal/platform"

// EmployeeFields are the plain fields of an employee record an edit may change; the code
// is set once, at creation. Nullable fields must be sent as null to clear them.
type EmployeeFields struct {
	FullName        string  `json:"full_name" minLength:"1" maxLength:"200"`
	DateOfBirth     *string `json:"date_of_birth" format:"date"`
	Gender          *string `json:"gender" enum:"male,female,other"`
	Phone           *string `json:"phone" maxLength:"50"`
	Email           *string `json:"email" maxLength:"200"`
	Address         *string `json:"address" maxLength:"500"`
	OrgUnitID       int64   `json:"org_unit_id"`
	JobTitleID      *int64  `json:"job_title_id"`
	ManagerID       *int64  `json:"manager_id"`
	UserLogin       *string `json:"user_login" maxLength:"200" doc:"Login of the linked account"`
	HireDate        string  `json:"hire_date" format:"date"`
	TerminationDate *string `json:"termination_date" format:"date" doc:"Last day employed; one still to come reads null without hrm.termination.view at the unit"`
	// Ordinary personal data; the ID and account numbers themselves are sensitive.
	NationalIDIssuedOn  *string `json:"national_id_issued_on" format:"date"`
	NationalIDIssuedBy  *string `json:"national_id_issued_by" maxLength:"200"`
	NationalIDExpiresOn *string `json:"national_id_expires_on" format:"date"`
	BankName            *string `json:"bank_name" maxLength:"200"`
	EmergencyName       *string `json:"emergency_name" maxLength:"200"`
	EmergencyRelation   *string `json:"emergency_relation" maxLength:"100"`
	EmergencyPhone      *string `json:"emergency_phone" maxLength:"50"`
}

// SensitiveValues sets sensitive fields: an omitted field is unchanged, "" clears it.
type SensitiveValues struct {
	NationalID        *string `json:"national_id,omitempty" maxLength:"50"`
	SocialInsuranceNo *string `json:"social_insurance_no,omitempty" maxLength:"50"`
	TaxCode           *string `json:"tax_code,omitempty" maxLength:"50"`
	BankAccount       *string `json:"bank_account,omitempty" maxLength:"200"`
}

type EmployeeInput struct {
	EmployeeFields
	// Needs hrm.employee.sensitive at the employee's org unit.
	Sensitive *SensitiveValues `json:"sensitive,omitempty"`
}

// SensitivePresence tells which sensitive fields hold a value; values are read one at a time.
type SensitivePresence struct {
	NationalID        bool `json:"national_id"`
	SocialInsuranceNo bool `json:"social_insurance_no"`
	TaxCode           bool `json:"tax_code"`
	BankAccount       bool `json:"bank_account"`
}

// SensitiveTails holds the last four digits of each sensitive value with at least eight, for an
// actor who may read the value; null otherwise. Reading them is not an audited read.
type SensitiveTails struct {
	NationalID        *string `json:"national_id"`
	SocialInsuranceNo *string `json:"social_insurance_no"`
	TaxCode           *string `json:"tax_code"`
	BankAccount       *string `json:"bank_account"`
}

// EmployeeUpdate is an edit of the profile, made on the employee as read at Version.
type EmployeeUpdate struct {
	EmployeeInput
	Version int32 `json:"version" doc:"The employee's version the edit was made on; another is version_conflict"`
}

// EmployeePatch changes some fields of an employee, made on the employee as read at Version. A
// field left out is unchanged; null clears one that may be empty. The termination date is set by a
// termination, the org unit, job title and manager by a transfer and the attendance fields by PUT /hrm/employees/{id}/attendance, so none is here.
type EmployeePatch struct {
	Version             int32            `json:"version" doc:"The employee's version the edit was made on; another is version_conflict"`
	FullName            *string          `json:"full_name,omitempty" minLength:"1" maxLength:"200" nullable:"false"`
	DateOfBirth         *string          `json:"date_of_birth,omitempty" nullable:"true" format:"date"`
	Gender              *string          `json:"gender,omitempty" nullable:"true" enum:"male,female,other"`
	Phone               *string          `json:"phone,omitempty" nullable:"true" maxLength:"50"`
	Email               *string          `json:"email,omitempty" nullable:"true" maxLength:"200"`
	Address             *string          `json:"address,omitempty" nullable:"true" maxLength:"500"`
	UserLogin           *string          `json:"user_login,omitempty" nullable:"true" maxLength:"200" doc:"Login of the linked account"`
	HireDate            *string          `json:"hire_date,omitempty" format:"date" nullable:"false"`
	NationalIDIssuedOn  *string          `json:"national_id_issued_on,omitempty" nullable:"true" format:"date"`
	NationalIDIssuedBy  *string          `json:"national_id_issued_by,omitempty" nullable:"true" maxLength:"200"`
	NationalIDExpiresOn *string          `json:"national_id_expires_on,omitempty" nullable:"true" format:"date"`
	BankName            *string          `json:"bank_name,omitempty" nullable:"true" maxLength:"200"`
	EmergencyName       *string          `json:"emergency_name,omitempty" nullable:"true" maxLength:"200"`
	EmergencyRelation   *string          `json:"emergency_relation,omitempty" nullable:"true" maxLength:"100"`
	EmergencyPhone      *string          `json:"emergency_phone,omitempty" nullable:"true" maxLength:"50"`
	Sensitive           *SensitiveValues `json:"sensitive,omitempty"`
}

type NewEmployee struct {
	Code string `json:"code,omitempty" maxLength:"50" doc:"Empty or absent: issued from the hrm.employee code series"`
	// The profile this one follows; needs edit and hrm.employee.sensitive at both units.
	PreviousID *int64 `json:"previous_id,omitempty" doc:"The profile the same person left: its sensitive values not sent here and its dependants are copied"`
	// The profile of a job the same person keeps; needs the same as previous_id.
	BesideID *int64 `json:"beside_id,omitempty" doc:"A profile of the same person, who keeps that job at another legal entity: copied from as with previous_id, one of the two only"`
	EmployeeInput
}

type Employee struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	// Bumped by every write of the employee; sent back with an edit.
	Version int32 `json:"version"`
	EmployeeFields
	// Set with PUT /hrm/employees/{id}/attendance, not with the profile.
	ShiftTypeID    *int64            `json:"shift_type_id" doc:"The default shift; without one, attendance gives no days worked"`
	AttendanceCode *string           `json:"attendance_code" doc:"The employee's ID on the time clock"`
	OrgUnitName    string            `json:"org_unit_name"`
	JobTitleName   *string           `json:"job_title_name"`
	ManagerCode    *string           `json:"manager_code"`
	ManagerName    *string           `json:"manager_name"`
	Status         string            `json:"status" enum:"active,terminated"`
	Sensitive      SensitivePresence `json:"sensitive"`
	SensitiveTail  SensitiveTails    `json:"sensitive_tail"`
	// The posted contract in force today; null without one or without hrm.contract.view.
	CurrentContract *CurrentContract `json:"current_contract"`
	// The termination that stands; null without one or without hrm.termination.view.
	Termination *TerminationRef `json:"termination"`
	// The transfer not yet posted; null without one or without hrm.transfer.view.
	Transfer *EmployeeTransferRef `json:"transfer"`
	// The same person's profile before and after this one; null without one or without the right to view it.
	Previous *EmployeeRef `json:"previous"`
	Next     *EmployeeRef `json:"next"`
	// The person's other jobs, those before and after this one left out.
	Jobs []EmployeeJob `json:"jobs" nullable:"false"`
	// How many more there are that the actor may not view; 0 without hrm.employee.sensitive.
	HiddenJobs int `json:"hidden_jobs"`
	// view, edit, view_sensitive, adjust_leave_balance, view_contracts, create_contract, create_termination,
	// create_transfer, edit_attendance, rehire, add_job, join_person, split_person.
	AllowedActions []string `json:"allowed_actions" nullable:"false"`
}

type CurrentContract struct {
	ID           int64   `json:"id"`
	Number       string  `json:"number"`
	ContractType string  `json:"contract_type"`
	StartDate    string  `json:"start_date"`
	EndDate      *string `json:"end_date"`
}

type EmployeeListItem struct {
	ID              int64   `json:"id"`
	Code            string  `json:"code"`
	FullName        string  `json:"full_name"`
	OrgUnitID       int64   `json:"org_unit_id"`
	OrgUnitName     string  `json:"org_unit_name"`
	JobTitleName    *string `json:"job_title_name"`
	Email           *string `json:"email"`
	Phone           *string `json:"phone"`
	HireDate        string  `json:"hire_date" format:"date"`
	TerminationDate *string `json:"termination_date" format:"date" doc:"Last day employed; one still to come reads null without hrm.termination.view at the unit"`
	Status          string  `json:"status" enum:"active,terminated"`
}

// JobTitle is what a position is called; one no longer in use stays on who has it.
type JobTitleInput struct {
	Name   string `json:"name" minLength:"1" maxLength:"200"`
	Active bool   `json:"active"`
}

type JobTitle struct {
	ID int64 `json:"id"`
	JobTitleInput
}

type EmployeeList struct {
	Items []EmployeeListItem `json:"items" nullable:"false"`
	Total int64              `json:"total"`
}

type EmployeeFilter struct {
	Q          string `query:"q" maxLength:"200" doc:"Part of the code, name, phone or email"`
	OrgUnitID  int64  `query:"org_unit_id"`
	JobTitleID int64  `query:"job_title_id"`
	ManagerID  int64  `query:"manager_id" doc:"Only who reports directly to this employee"`
	Status     string `query:"status" enum:"active,terminated"`
	ManagerOf  int64  `query:"manager_of" doc:"Only who may become this employee's direct manager: neither the employee nor anyone under them"`
	Sort       string `query:"sort" enum:"code,-code,full_name,-full_name,hire_date,-hire_date" default:"code"`
	platform.Paging
}

// EmployeeExportParams are the list filters an employee export keeps.
type EmployeeExportParams struct {
	OrgUnitID  int64  `json:"org_unit_id"`
	JobTitleID int64  `json:"job_title_id"`
	ManagerID  int64  `json:"manager_id"`
	Status     string `json:"status"`
	Q          string `json:"q"`
	// Needs hrm.employee.sensitive on every exported employee.
	IncludeSensitive bool `json:"include_sensitive"`
}

// EmployeeAttendance is how attendance knows an employee; null clears a field.
type EmployeeAttendance struct {
	ShiftTypeID    *int64  `json:"shift_type_id" doc:"The default shift; null for none"`
	AttendanceCode *string `json:"attendance_code" maxLength:"50" doc:"The employee's ID on the time clock, unique; null or empty for none"`
	Version        int32   `json:"version" doc:"The employee's version the edit was made on; another is version_conflict"`
}
