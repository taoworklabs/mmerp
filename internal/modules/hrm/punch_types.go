package hrm

import (
	"net/http"
	"time"

	"github.com/taoworklabs/mmerp/internal/platform"
)

// Punch is one clock-in or clock-out.
type Punch struct {
	ID         int64     `json:"id"`
	EmployeeID int64     `json:"employee_id"`
	At         time.Time `json:"at"`
	Source     string    `json:"source" enum:"web,manual,import" doc:"web: the employee's own; manual: entered by HR; import: from a time clock's file"`
	IP         *string   `json:"ip"`
	UserAgent  *string   `json:"user_agent"`
}

type NewPunch struct {
	EmployeeID int64     `json:"employee_id"`
	At         time.Time `json:"at"`
}

type AttendanceFilter struct {
	OrgUnitID int64  `query:"org_unit_id" required:"true"`
	Month     string `query:"month" required:"true" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$"`
}

// AttendanceDay is what one employee's shift and punches give on one day.
type AttendanceDay struct {
	EmployeeID int64  `json:"employee_id"`
	Date       string `json:"date" format:"date"`
	// The day's shift; null: none, and the day gives nothing.
	ShiftTypeID *int64 `json:"shift_type_id"`
	// The shift is the day's own (a shift day), not the employee's default.
	Own bool `json:"own"`
	// The day's punches, those its shift claims and those no shift claims, by local date.
	Punches []Punch `json:"punches" nullable:"false"`
	// Days worked the shift and punches give: "", "0.5" or "1". The fill also leaves out days
	// off, holidays and days outside employment.
	Days    string `json:"days" enum:",0.5,1"`
	Late    bool   `json:"late"`
	Early   bool   `json:"early"`
	Missing bool   `json:"missing" doc:"A single punch: the clock-in or clock-out is missing"`
}

// Attendance is a unit's month: its employees now, day by day.
type Attendance struct {
	Employees  []TimesheetEmployee `json:"employees" nullable:"false"`
	ShiftTypes []ShiftType         `json:"shift_types" nullable:"false"`
	OffDays    []string            `json:"off_days" nullable:"false"`
	Days       []AttendanceDay     `json:"days" nullable:"false"`
	// edit (punches and day shifts), import (punches).
	AllowedActions []string `json:"allowed_actions" nullable:"false"`
}

var (
	ErrPunchExists            = &platform.Error{Status: http.StatusConflict, Code: "punch_exists"}
	ErrPunchNetworkNotAllowed = &platform.Error{Status: http.StatusForbidden, Code: "punch_network_not_allowed"}
	ErrEmployeeTerminated     = &platform.Error{Status: http.StatusForbidden, Code: "employee_terminated"}
)
