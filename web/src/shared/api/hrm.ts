// The HRM API as the hrm area sees it.
import type { components, operations } from './schema.gen'

import { productClient } from './client'

export { unwrap } from './client'
export const api = productClient<'/hrm/'>()
export { ApiError } from './error'

export type Employee = components['schemas']['Employee']
// The profile's values, as sent by an edit (with its version) and by a create (with a code).
export type EmployeeInput = Omit<components['schemas']['EmployeeUpdate'], 'version'>
export type EmployeePatch = Omit<components['schemas']['EmployeePatch'], 'version'>
export type EmployeeListItem = components['schemas']['EmployeeListItem']
export type JobTitle = components['schemas']['JobTitle']
export type JobTitleInput = components['schemas']['JobTitleInput']
export type WorkHistoryItem = components['schemas']['WorkHistoryItem']
export type MyJob = components['schemas']['MyJob']
export type Dependent = components['schemas']['Dependent']
export type JobInsured = components['schemas']['JobInsured']
export type EmployeeFact = components['schemas']['EmployeeFact']
export type DependentInput = components['schemas']['DependentInput']
export type EmployeeSort = NonNullable<NonNullable<operations['list-employees']['parameters']['query']>['sort']>
export type Leave = components['schemas']['Leave']
export type LeaveListItem = components['schemas']['LeaveListItem']
export type NewLeave = components['schemas']['NewLeave']
export type LeaveType = components['schemas']['LeaveType']
export type LeaveTypeInput = components['schemas']['LeaveTypeInput']
export type LeaveBalance = components['schemas']['LeaveBalance']
export type LeaveSort = NonNullable<NonNullable<operations['list-leaves']['parameters']['query']>['sort']>
export type TimesheetSort = NonNullable<NonNullable<operations['list-timesheets']['parameters']['query']>['sort']>
export type Overtime = components['schemas']['Overtime']
export type OvertimeHours = components['schemas']['OvertimeHours']
export type OvertimeListItem = components['schemas']['OvertimeListItem']
export type OvertimeSort = NonNullable<NonNullable<operations['list-overtimes']['parameters']['query']>['sort']>
export type Contract = components['schemas']['Contract']
export type ContractListItem = components['schemas']['ContractListItem']
export type ContractSort = NonNullable<NonNullable<operations['list-contracts']['parameters']['query']>['sort']>
// The editable fields of a contract, as both create and update send them.
export type ContractFields = Omit<components['schemas']['NewContract'], '$schema' | 'employee_id' | 'parent_id'>
export type ContractTerms = components['schemas']['ContractTerms']
export type ContractType = components['schemas']['ContractType']
export type ContractTypeInput = components['schemas']['ContractTypeInput']
export type Termination = components['schemas']['Termination']
export type TerminationListItem = components['schemas']['TerminationListItem']
export type TerminationSort = NonNullable<NonNullable<operations['list-terminations']['parameters']['query']>['sort']>
export type TerminationFields = Omit<components['schemas']['NewTermination'], '$schema' | 'employee_id' | 'request_id'>
export type TerminationReason = Termination['reason']
export type Transfer = components['schemas']['EmployeeTransfer']
export type TransferListItem = components['schemas']['EmployeeTransferListItem']
export type TransferSort = NonNullable<NonNullable<operations['list-employee-transfers']['parameters']['query']>['sort']>
export type TransferFields = Omit<components['schemas']['NewEmployeeTransfer'], '$schema' | 'employee_id' | 'request_id'>
export type PayrollOpening = components['schemas']['Opening']
export type PayrollOpeningListItem = components['schemas']['OpeningListItem']
export type Timesheet = components['schemas']['Timesheet']
export type TimesheetListItem = components['schemas']['TimesheetListItem']
export type WorkCalendar = components['schemas']['WorkCalendar']
export type PayPeriod = components['schemas']['PayPeriod']
export type PayDayRule = components['schemas']['PayDayRule']
export type WorkWeek = components['schemas']['WorkWeek']
export type Holiday = components['schemas']['Holiday']
export type PITAuthorisationPerson = components['schemas']['PITAuthorisationPerson']
export type Policy = components['schemas']['Policy']
export type PolicyValue = components['schemas']['PolicyValue']
export type PolicyContent = components['schemas']['PolicyContent']
export type PolicyChange = components['schemas']['PolicyChange']
export type PolicyUpdate = components['schemas']['PolicyUpdate']
export type LegalEntityQuestion = components['schemas']['LegalEntityQuestion']
export type LegalEntityAnswer = components['schemas']['LegalEntityAnswer']
export type LegalEntityMonths = components['schemas']['LegalEntityMonths']
export type LegalEntityMonth = components['schemas']['LegalEntityMonth']
export type LegalEntityAnswers = components['schemas']['LegalEntityAnswers']
export type EntityImpact = components['schemas']['EntityImpact']
export type ImpactMonth = components['schemas']['ImpactMonth']
export type ImpactPerson = components['schemas']['ImpactPerson']
export type ImpactProblem = components['schemas']['ImpactProblem']
export type PolicyDiff = components['schemas']['PolicyDiff']
export type NewPolicyChange = components['schemas']['NewPolicyChange']
export type Payroll = components['schemas']['Payroll']
export type PayrollListItem = components['schemas']['PayrollListItem']
export type PaySteps = components['schemas']['PaySteps']
export type PayrollLine = components['schemas']['PayrollLine']
export type OpenItem = components['schemas']['OpenItem']
export type PITClassLine = components['schemas']['PITClassLine']
export type OverWithheld = components['schemas']['OverWithheld']
export type OverWithheldChoice = components['schemas']['OverWithheldChoice']
export type LineCoverage = components['schemas']['LineCoverage']
export type PayrollTotal = components['schemas']['PayrollTotal']
export type PayItem = components['schemas']['PayItem']
export type PayComponent = components['schemas']['PayComponent']
export type PayColumn = components['schemas']['PayColumn']
export type PayrollAdjustmentInput = components['schemas']['PayrollAdjustmentInput']
export type ShiftType = components['schemas']['ShiftType']
export type ShiftTypeInput = components['schemas']['ShiftTypeInput']
export type Attendance = components['schemas']['Attendance']
export type AttendanceDay = components['schemas']['AttendanceDay']
export type Punch = components['schemas']['Punch']
