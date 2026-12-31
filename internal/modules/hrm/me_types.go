package hrm

import "github.com/taoworklabs/mmerp/internal/modules/hrm/pay"

// MyProfile is the actor's own employee record: ordinary fields only, nothing sensitive.
type MyProfile struct {
	EmployeeID      int64   `json:"employee_id"`
	Code            string  `json:"code"`
	FullName        string  `json:"full_name"`
	DateOfBirth     *string `json:"date_of_birth" format:"date"`
	Gender          *string `json:"gender" enum:"male,female,other"`
	Phone           *string `json:"phone"`
	Email           *string `json:"email"`
	Address         *string `json:"address"`
	OrgUnitName     string  `json:"org_unit_name"`
	ManagerName     *string `json:"manager_name"`
	HireDate        string  `json:"hire_date" format:"date"`
	TerminationDate *string `json:"termination_date" format:"date"`
	// The posted contract in force today, without its terms.
	Contract *MyContract `json:"contract"`
	Jobs     []MyJob     `json:"jobs" nullable:"false" doc:"The jobs to choose from; empty for who has one"`
}

// MyJob is one of the jobs the actor has with several legal entities.
type MyJob struct {
	EmployeeID      int64  `json:"employee_id"`
	Code            string `json:"code"`
	OrgUnitName     string `json:"org_unit_name"`
	LegalEntityName string `json:"legal_entity_name"`
}

type MyContract struct {
	TypeName  string  `json:"type_name"`
	StartDate string  `json:"start_date" format:"date"`
	EndDate   *string `json:"end_date" format:"date"`
}

// MyDays is the actor's month, day by day.
type MyDays struct {
	Month        string  `json:"month"`
	StandardDays int     `json:"standard_days"`
	Days         []MyDay `json:"days" nullable:"false"`
	// check_in.
	AllowedActions []string `json:"allowed_actions" nullable:"false"`
}

type MyDay struct {
	Date string `json:"date" format:"date"`
	Kind string `json:"kind" enum:"work,rest,holiday"`
	// Days worked on the month's timesheet, "1" or "0.5"; null when none.
	Worked *string `json:"worked"`
	// The timesheet holding Worked is posted.
	WorkedClosed bool `json:"worked_closed"`
	// Posted leave placed on the day, as the payroll places it.
	Leave *MyDayLeave `json:"leave"`
	// Posted overtime hours, day and night shift together.
	OvertimeHours *string `json:"overtime_hours"`
	// Clock-ins and clock-outs of the day, in the tenant time zone.
	Punches []Punch `json:"punches" nullable:"false"`
}

type MyDayLeave struct {
	TypeName string `json:"type_name"`
	Days     string `json:"days"`
	Paid     bool   `json:"paid"`
}

type MyPayslipSummary struct {
	PayrollID   int64  `json:"payroll_id"`
	EmployeeID  int64  `json:"employee_id" doc:"The actor's profile it pays, perhaps one they had before"`
	Employer    string `json:"employer_name" doc:"The legal entity that paid"`
	Kind        string `json:"kind" enum:"monthly,separate,leaving"`
	PeriodStart string `json:"period_start" format:"date"`
	PayDate     string `json:"pay_date" format:"date"`
	Net         int64  `json:"net"`
}

// MyPayslip is the actor's part of a posted payroll, as its print shows it.
type MyPayslip struct {
	PayrollID     int64                    `json:"payroll_id"`
	EmployeeID    int64                    `json:"employee_id"`
	Employer      string                   `json:"employer_name" doc:"The legal entity that paid"`
	Number        string                   `json:"number"`
	Kind          string                   `json:"kind" enum:"monthly,separate,leaving"`
	PeriodStart   string                   `json:"period_start" format:"date"`
	PayDate       string                   `json:"pay_date" format:"date"`
	StandardDays  int                      `json:"standard_days"`
	PaidDays      string                   `json:"paid_days"`
	OvertimeHours string                   `json:"overtime_hours"`
	Amounts       pay.Amounts              `json:"amounts"`
	Columns       []PayColumn              `json:"columns" nullable:"false" doc:"The items of amounts, in the order to show them"`
	Coverage      []LineCoverage           `json:"coverage" nullable:"false" doc:"Contributions not simply paid, and why"`
	Adjustments   []PayrollAdjustmentInput `json:"adjustments" nullable:"false"`
}
