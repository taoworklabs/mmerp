package hrm

import (
	"net/http"

	"github.com/taoworklabs/mmerp/internal/platform"
)

// ShiftTypeInput is a kind of shift. Times are HH:MM in the tenant time zone; an end not
// after the start ends the next day.
type ShiftTypeInput struct {
	Name      string `json:"name" minLength:"1" maxLength:"100"`
	StartTime string `json:"start_time" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	EndTime   string `json:"end_time" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" doc:"Not after the start: the shift ends the next day"`
	// The break lies inside the shift; absent with break_minutes 0 for none.
	BreakStart        *string `json:"break_start,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	BreakMinutes      int32   `json:"break_minutes" minimum:"0" maximum:"720"`
	LateGraceMinutes  int32   `json:"late_grace_minutes" minimum:"0" maximum:"240" doc:"Minutes after the start a clock-in still counts as on time"`
	EarlyGraceMinutes int32   `json:"early_grace_minutes" minimum:"0" maximum:"240" doc:"Minutes before the end a clock-out still counts as on time"`
	Active            bool    `json:"active"`
}

type ShiftType struct {
	ID int64 `json:"id"`
	ShiftTypeInput
}

// ErrShiftBreak: the break is not entirely inside the shift, or only one of its fields is set.
var ErrShiftBreak = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_shift_break"}

// ShiftDay sets one employee's shift on one date: a shift, no shift (null), or back to the
// default (Default true).
type ShiftDay struct {
	EmployeeID  int64  `json:"employee_id"`
	Date        string `json:"date" format:"date"`
	ShiftTypeID *int64 `json:"shift_type_id"`
	Default     bool   `json:"default,omitempty" doc:"Drops the day's own shift: the employee's default applies"`
}

type DefaultShift struct {
	EmployeeIDs []int64 `json:"employee_ids" minItems:"1" maxItems:"1000" nullable:"false"`
	ShiftTypeID *int64  `json:"shift_type_id" doc:"Null for no default shift"`
}
