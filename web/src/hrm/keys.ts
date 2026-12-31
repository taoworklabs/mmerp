// The leave request's record type, as registered by the backend.
export const leaveDocType = 'hrm.leave_request'
export const overtimeDocType = 'hrm.overtime_request'
export const contractDocType = 'hrm.contract'
export const timesheetDocType = 'hrm.timesheet'
export const payrollDocType = 'hrm.payroll'
export const openingDocType = 'hrm.payroll_opening'
export const employeeDocType = 'hrm.employee'
export const terminationDocType = 'hrm.termination'
export const transferDocType = 'hrm.transfer'

// Query keys of the hrm area; every parameter that changes a result is part of its key.
export type EmployeeQuery = { q: string; status: string; org_unit_id: string; job_title_id: string; manager_id: string; sort: string; page: number; pageSize: number }
export type LeaveQuery = { q: string; status: string; orgUnit: string; month: string; sort: string; page: number; pageSize: number }
export type OvertimeQuery = LeaveQuery
export type TimesheetQuery = { month: string; org_unit_id: string; status: string; sort: string; page: number; pageSize: number }
export type PayrollQuery = { month: string; legal_entity_id: string; status: string; kind: string; page: number; pageSize: number }
export type TerminationQuery = { q: string; status: string; org_unit_id: string; sort: string; page: number; pageSize: number }
export type TransferQuery = TerminationQuery
export type ContractQuery = { q: string; status: string; contract_type_id: string; org_unit_id: string; expiring: string; sort: string; page: number; pageSize: number }

export const hrmKeys = {
  employees: {
    all: () => ['hrm', 'employees'] as const,
    actions: () => ['hrm', 'employees', 'actions'] as const,
    lists: () => ['hrm', 'employees', 'list'] as const,
    list: (q: EmployeeQuery) => ['hrm', 'employees', 'list', q] as const,
    picker: (q: string) => ['hrm', 'employees', 'picker', q] as const,
    detail: (id: number) => ['hrm', 'employees', id] as const,
    workHistory: (id: number) => ['hrm', 'employees', id, 'work-history'] as const,
    dependents: (id: number) => ['hrm', 'employees', id, 'dependents'] as const,
    facts: (id: number) => ['hrm', 'employees', id, 'facts'] as const,
    sameNationalID: (id: number) => ['hrm', 'employees', id, 'same-national-id'] as const,
    match: (id: number, other: number) => ['hrm', 'employees', id, 'match', other] as const,
  },
  leaves: {
    actions: () => ['hrm', 'leaves', 'actions'] as const,
    lists: () => ['hrm', 'leaves', 'list'] as const,
    list: (q: LeaveQuery) => ['hrm', 'leaves', 'list', q] as const,
    detail: (id: number) => ['hrm', 'leaves', 'detail', id] as const,
    // Under lists, so whatever refreshes the lists refreshes it too.
    overlapping: (id: number) => ['hrm', 'leaves', 'list', 'overlapping', id] as const,
    workingDays: (start: string | null, end: string | null, employee?: number) => ['hrm', 'leaves', 'working-days', start, end, employee ?? null] as const,
  },
  balances: {
    all: () => ['hrm', 'balances'] as const,
    employee: (id: number) => ['hrm', 'balances', id] as const,
  },
  overtimes: {
    actions: () => ['hrm', 'overtimes', 'actions'] as const,
    lists: () => ['hrm', 'overtimes', 'list'] as const,
    list: (q: OvertimeQuery) => ['hrm', 'overtimes', 'list', q] as const,
    detail: (id: number) => ['hrm', 'overtimes', 'detail', id] as const,
    // Under lists: any request of the employee changes it.
    hours: (id: number) => ['hrm', 'overtimes', 'list', 'hours', id] as const,
  },
  contracts: {
    all: () => ['hrm', 'contracts'] as const,
    list: (q: ContractQuery) => ['hrm', 'contracts', 'list', q] as const,
    employee: (id: number) => ['hrm', 'contracts', 'employee', id] as const,
    detail: (id: number) => ['hrm', 'contracts', 'detail', id] as const,
  },
  transfers: {
    all: () => ['hrm', 'transfers'] as const,
    list: (q: TransferQuery) => ['hrm', 'transfers', 'list', q] as const,
    detail: (id: number) => ['hrm', 'transfers', 'detail', id] as const,
  },
  terminations: {
    all: () => ['hrm', 'terminations'] as const,
    list: (q: TerminationQuery) => ['hrm', 'terminations', 'list', q] as const,
    detail: (id: number) => ['hrm', 'terminations', 'detail', id] as const,
  },
  timesheets: {
    actions: () => ['hrm', 'timesheets', 'actions'] as const,
    lists: () => ['hrm', 'timesheets', 'list'] as const,
    list: (q: TimesheetQuery) => ['hrm', 'timesheets', 'list', q] as const,
    detail: (id: number) => ['hrm', 'timesheets', 'detail', id] as const,
  },
  payrolls: {
    all: () => ['hrm', 'payrolls'] as const,
    actions: () => ['hrm', 'payrolls', 'actions'] as const,
    steps: (id: number, employee: number) => ['hrm', 'payrolls', 'detail', id, 'steps', employee] as const,
    lists: () => ['hrm', 'payrolls', 'list'] as const,
    list: (q: PayrollQuery) => ['hrm', 'payrolls', 'list', q] as const,
    detail: (id: number) => ['hrm', 'payrolls', 'detail', id] as const,
  },
  openings: {
    all: () => ['hrm', 'payroll-openings'] as const,
    list: (q: { legal_entity_id: string; status: string; page: number; pageSize: number }) => ['hrm', 'payroll-openings', 'list', q] as const,
    detail: (id: number) => ['hrm', 'payroll-openings', 'detail', id] as const,
  },
  shiftTypes: () => ['hrm', 'shift-types'] as const,
  punchNetworks: (entity: number) => ['hrm', 'punch-networks', entity] as const,
  // Punches and day shifts change it; whatever edits them refreshes all of it.
  attendance: {
    all: () => ['hrm', 'attendance'] as const,
    month: (orgUnit: number, month: string) => ['hrm', 'attendance', orgUnit, month] as const,
  },
  me: {
    days: (month: string, job?: number) => [...['hrm', 'me', 'days', month], ...(job === undefined ? [] : [job])],
    profile: (job?: number) => ['hrm', 'me', 'profile', job ?? null] as const,
    payslips: () => ['hrm', 'me', 'payslips'] as const,
    payslip: (id: number, employee?: number) => ['hrm', 'me', 'payslips', id, employee] as const,
    payslipSteps: (id: number, employee?: number) => ['hrm', 'me', 'payslips', id, employee, 'steps'] as const,
    // Under the lists' keys, so whatever refreshes the lists refreshes these.
    leaves: (employee: number) => ['hrm', 'leaves', 'list', 'mine', employee] as const,
    overtimes: (employee: number) => ['hrm', 'overtimes', 'list', 'mine', employee] as const,
  },
  leaveTypes: () => ['hrm', 'leave-types'] as const,
  accidentOnly: (legalEntity: number, month: string) => ['hrm', 'accident-only', legalEntity, month] as const,
  calendar: (legalEntity: number, year: number) => ['hrm', 'calendar', legalEntity, year] as const,
  calendars: () => ['hrm', 'calendar'] as const,
  // Under calendars(): a holiday moves pay days. Payrolls refresh them all.
  payCalendars: () => ['hrm', 'calendar', 'pay'] as const,
  payCalendar: (legalEntity: number, year: number) => ['hrm', 'calendar', 'pay', legalEntity, year] as const,
  payDate: (legalEntity: number, month: string) => ['hrm', 'calendar', 'pay', 'date', legalEntity, month] as const,
  // day is the finalisation day judged on; left out it matches every one.
  pitAuthorisations: (legalEntity: number, year: number, day?: string) => [...['hrm', 'pit-authorisations', legalEntity, year], ...(day === undefined ? [] : [day])],
  pitClasses: (legalEntity: number, year: number) => ['hrm', 'pit-classes', legalEntity, year] as const,
  policy: {
    all: () => ['hrm', 'policy'] as const,
    current: () => ['hrm', 'policy', 'current'] as const,
    questions: () => ['hrm', 'policy', 'questions'] as const,
    // of is the digest of the waiting bundle, or the id of a waiting change.
    impact: (of: string | number) => ['hrm', 'policy', 'impact', of] as const,
    impactPeople: (of: string | number, legalEntity: number, month: string) => ['hrm', 'policy', 'impact', of, legalEntity, month] as const,
    history: (key: string) => ['hrm', 'policy', 'history', key] as const,
  },
  jobTitles: () => ['hrm', 'job-titles'] as const,
  contractTypes: () => ['hrm', 'contract-types'] as const,
  payComponents: () => ['hrm', 'pay-components'] as const,
}
