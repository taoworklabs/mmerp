package hrm

import (
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// Period is a payroll period, as listed in payroll_period_closed.
type Period struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type NewPayroll struct {
	RequestID     string `json:"request_id,omitempty" format:"uuid" doc:"Generated once per form: sending it again returns the first document"`
	LegalEntityID int64  `json:"legal_entity_id"`
	Kind          string `json:"kind,omitempty" enum:"monthly,separate,leaving" doc:"monthly, when left out: the pay of a period, one closed for each; separate: only what is entered on it, any number of them, closing no period; leaving: all that one person who left is owed for their last month, closing it for them alone"`
	EmployeeID    int64  `json:"employee_id,omitempty" doc:"Of a leaving payment: who it pays. Its legal entity and period are then theirs"`
	Month         string `json:"month,omitempty" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" doc:"The payroll period, YYYY-MM. Of a monthly payroll only: a separate one is of the month it is paid in"`
	PayDate       string `json:"pay_date,omitempty" format:"date" doc:"The day the pay is handed over, from the first day of the period: income tax is recognised and reported by it. Left out of a monthly payroll, the pay calendar gives it"`
}

// PayDateUpdate moves the pay date of a draft.
type PayDateUpdate struct {
	Version int32  `json:"version"`
	PayDate string `json:"pay_date" format:"date" doc:"As at creation"`
}

// OtherPayroll is another payroll of the legal entity.
type OtherPayroll struct {
	ID          int64  `json:"id"`
	Number      string `json:"number"`
	PeriodStart string `json:"period_start" format:"date"`
}

// PayrollJob is a payroll and the job computing it.
type PayrollJob struct {
	ID    int64 `json:"id"`
	JobID int64 `json:"job_id" doc:"0 for a separate payroll, which has nothing to compute yet, and when a retried request returns the payroll created the first time"`
}

// PayColumn is an item the lines and totals of a payroll have, in the order to show them.
type PayColumn struct {
	Code  string        `json:"code"`
	Class pay.ItemClass `json:"class" enum:"earning,contribution_base,contribution,tax_base,tax,employer"`
	Name  *string       `json:"name" doc:"A contribution's or tax's name in the actor's language; null for an item the app names itself"`
}

// PayrollTotal sums the amounts of a department's employees.
type PayrollTotal struct {
	OrgUnitID   int64  `json:"org_unit_id"`
	OrgUnitName string `json:"org_unit_name"`
	Employees   int    `json:"employees"`
	pay.Amounts
}

// PayrollLine is one employee's pay. Days and hours are decimal strings.
type PayrollLine struct {
	EmployeeID    int64  `json:"employee_id"`
	EmployeeCode  string `json:"employee_code"`
	EmployeeName  string `json:"employee_name"`
	OrgUnitID     int64  `json:"org_unit_id"`
	StandardDays  int    `json:"standard_days"`
	PaidDays      string `json:"paid_days"`
	OvertimeHours string `json:"overtime_hours"`
	// overtime_month_limit, overtime_year_limit, work_on_leave_day, deducted_at_previous,
	// deducted_elsewhere, insurance_in_lieu, meal_above_exempt.
	Warnings []string `json:"warnings" nullable:"false"`
	// Contributions not simply paid: not due, paid elsewhere, skipped this month, or only assumed.
	Coverage []LineCoverage `json:"coverage" nullable:"false"`
	pay.Amounts
}

// PayrollAdjustmentInput is back pay (positive) or a recovery (negative) of a closed period.
type PayrollAdjustmentInput struct {
	EmployeeID   int64  `json:"employee_id"`
	Amount       int64  `json:"amount" doc:"Đồng; positive pays back, negative recovers; not 0"`
	SourcePeriod string `json:"source_period" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" doc:"The closed period it corrects, YYYY-MM"`
	Reason       string `json:"reason" minLength:"1" maxLength:"1000"`
}

type PayrollAdjustment struct {
	EmployeeCode string `json:"employee_code"`
	EmployeeName string `json:"employee_name"`
	PayrollAdjustmentInput
}

// PayrollAdjustments replaces every adjustment of a draft.
type PayrollAdjustments struct {
	Version int32                    `json:"version"`
	Items   []PayrollAdjustmentInput `json:"items" nullable:"false" maxItems:"1000"`
}

// LeavingEmployee is someone on a separate payroll whose last month is not closed: its monthly
// payroll pays their allowance and unused leave.
type LeavingEmployee struct {
	EmployeeID   int64  `json:"employee_id"`
	EmployeeCode string `json:"employee_code"`
	EmployeeName string `json:"employee_name"`
	LastDay      string `json:"last_day" format:"date"`
}

// SettledEmployee is someone a leaving payment has paid for the period of a monthly payroll.
type SettledEmployee struct {
	Employee  PersonRef `json:"employee"`
	LastDay   string    `json:"last_day" format:"date"`
	PayrollID int64     `json:"payroll_id"`
	Number    string    `json:"number"`
	PayDate   string    `json:"pay_date" format:"date"`
	OtherRate bool      `json:"other_rate" doc:"Computed before the month's people were known, by another rate of the employer's than the month came to"`
}

type Payroll struct {
	ID              int64  `json:"id"`
	Number          string `json:"number"`
	Status          string `json:"status" enum:"draft,pending_approval,posted,cancelled"`
	Kind            string `json:"kind" enum:"monthly,separate,leaving"`
	Version         int32  `json:"version"`
	LegalEntityID   int64  `json:"legal_entity_id"`
	LegalEntityName string `json:"legal_entity_name"`
	PeriodStart     string `json:"period_start" format:"date"`
	PeriodEnd       string `json:"period_end" format:"date"`
	PayDate         string `json:"pay_date" format:"date"`
	// What the pay calendar says now, of a monthly payroll not posted; null when it says nothing.
	CalendarDate *string `json:"calendar_date" format:"date"`
	// Null until the first computation is done.
	ComputedAt *string `json:"computed_at" format:"date-time"`
	// The sources changed since the computation: compute again before sending.
	SourcesChanged bool `json:"sources_changed"`
	// Statutory changes not decided yet that would change this payroll: a draft is not sent
	// before each is approved, rejected or deferred.
	PolicyUpdates []WaitingUpdate `json:"policy_updates" nullable:"false"`
	// What someone must settle about the legal entity before it is sent; until then the amounts
	// assume the ordinary value.
	OpenQuestions []OpenQuestion `json:"open_questions" nullable:"false"`
	// What the amounts only assume, until it is posted: it is not sent while there is any.
	OpenItems []OpenItem `json:"open_items" nullable:"false"`
	// What the legal entity is by the rules the payroll turns on; null when it turns on none.
	LegalEntity *EntityStanding `json:"legal_entity"`
	// Other periods paid in the same month, until this payroll is posted: each takes the
	// month's personal and dependent deductions, so too little tax may be withheld.
	PaidSameMonth []OtherPayroll `json:"paid_same_month" nullable:"false"`
	// The items of the totals and lines, in the order to show them.
	Columns []PayColumn    `json:"columns" nullable:"false"`
	Totals  []PayrollTotal `json:"totals" nullable:"false"`
	// Each employee's pay, the adjustments and the entries; null without hrm.salary.view, each read
	// audited. The totals then leave out what the income and the tax are made of.
	Lines       []PayrollLine       `json:"lines"`
	Adjustments []PayrollAdjustment `json:"adjustments"`
	Entries     []PayrollEntry      `json:"entries"`
	// Who had more withheld than is due, and whose earlier payments could not be added up; null
	// without hrm.salary.view.
	OverWithheld []OverWithheld `json:"over_withheld"`
	Unadded      []UnaddedPay   `json:"unadded"`
	// Who a closed payroll was computed for on facts that have changed since; null without
	// hrm.salary.view.
	PaidOnOtherFacts []PaidOnOtherFacts `json:"paid_on_other_facts"`
	// Who on a separate payroll not closed yet has left, or is to, in a month not closed; null without
	// hrm.salary.view. A last day still to come only with hrm.termination.view.
	Leaving []LeavingEmployee `json:"leaving"`
	// Whom a leaving payment is of; null on other payrolls, and while their last day is still to come
	// without hrm.termination.view.
	Employee *PersonRef `json:"employee"`
	// The legal entity's first payroll here, sent only once someone stated what it paid before it used
	// mmerp in the year, or that it paid nothing.
	OpeningMissing bool `json:"opening_missing"`
	// The codes of who is also employed on a profile with the same national ID not joined to theirs:
	// it is not sent before they are. Empty without hrm.salary.view.
	NotJoined []string `json:"not_joined" nullable:"false"`
	// Who is not on a monthly payroll as they were paid when they left, the same way.
	Settled []SettledEmployee `json:"settled" nullable:"false"`
	// edit, delete, submit, withdraw, cancel, compute, adjust, export.
	AllowedActions []string `json:"allowed_actions" nullable:"false"`
}

type PayrollListItem struct {
	ID              int64  `json:"id"`
	Number          string `json:"number"`
	Status          string `json:"status" enum:"draft,pending_approval,posted,cancelled"`
	Kind            string `json:"kind" enum:"monthly,separate,leaving"`
	LegalEntityID   int64  `json:"legal_entity_id"`
	LegalEntityName string `json:"legal_entity_name"`
	// Whom a leaving payment is of, as on the payroll.
	Employee    *PersonRef `json:"employee"`
	PeriodStart string     `json:"period_start" format:"date"`
	PeriodEnd   string     `json:"period_end" format:"date"`
	PayDate     string     `json:"pay_date" format:"date"`
	ComputedAt  *string    `json:"computed_at" format:"date-time"`
}

type PayrollList struct {
	Items []PayrollListItem `json:"items" nullable:"false"`
	Total int64             `json:"total"`
}

type PayrollFilter struct {
	LegalEntityID int64  `query:"legal_entity_id"`
	Month         string `query:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$"`
	Status        string `query:"status" enum:"draft,pending_approval,posted,cancelled"`
	Kind          string `query:"kind" enum:"monthly,separate,leaving"`
	platform.Paging
}

// PayrollParams names the payroll of a payroll export.
type PayrollParams struct {
	PayrollID int64 `json:"payroll_id"`
}

// EntriesParams names the payroll an import of entries replaces, at the version its reader saw.
type EntriesParams struct {
	PayrollParams
	Version int32 `json:"version"`
}
