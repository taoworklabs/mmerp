import { Navigate, Route, Routes } from 'react-router'
import { useCan } from '@/shared/auth/me'
import { ApprovalRules } from '@/shared/document'
import { ForbiddenPage, NotFoundPage } from '@/shared/ui/states'
import { ContractPage } from './pages/ContractPage'
import { ContractsPage } from './pages/ContractsPage'
import { ContractTypesPage } from './pages/ContractTypesPage'
import { EmployeePage } from './pages/EmployeePage'
import { EmployeesPage } from './pages/EmployeesPage'
import { JobTitlesPage } from './pages/JobTitlesPage'
import { LeavePage } from './pages/LeavePage'
import { LeavesPage } from './pages/LeavesPage'
import { LeaveTypesPage } from './pages/LeaveTypesPage'
import { NewEmployeePage } from './pages/NewEmployeePage'
import { NewContractPage } from './pages/NewContractPage'
import { NewLeavePage } from './pages/NewLeavePage'
import { NewOvertimePage } from './pages/NewOvertimePage'
import { NewTerminationPage } from './pages/NewTerminationPage'
import { NewTransferPage } from './pages/NewTransferPage'
import { OverviewPage } from './pages/OverviewPage'
import { OrgStructurePage } from './pages/OrgStructurePage'
import { OvertimePage } from './pages/OvertimePage'
import { OvertimesPage } from './pages/OvertimesPage'
import { TerminationPage } from './pages/TerminationPage'
import { TerminationsPage } from './pages/TerminationsPage'
import { TransferPage } from './pages/TransferPage'
import { TransfersPage } from './pages/TransfersPage'
import { TimesheetPage } from './pages/TimesheetPage'
import { TimesheetsPage } from './pages/TimesheetsPage'
import { PayComponentsPage } from './pages/PayComponentsPage'
import { PolicyPage } from './pages/PolicyPage'
import { PolicyValuePage } from './pages/PolicyValuePage'
import { PayrollOpeningPage } from './pages/PayrollOpeningPage'
import { PayrollOpeningsPage } from './pages/PayrollOpeningsPage'
import { PayrollPage } from './pages/PayrollPage'
import { PayrollsPage } from './pages/PayrollsPage'
import { PITAuthorisationsPage } from './pages/PITAuthorisationsPage'
import { PITClassesPage } from './pages/PITClassesPage'
import { ReportsPage } from './pages/ReportsPage'
import { PayCalendarPage } from './pages/PayCalendarPage'
import { WorkCalendarPage } from './pages/WorkCalendarPage'
import { AttendancePage } from './pages/AttendancePage'
import { ShiftTypesPage } from './pages/ShiftTypesPage'

export default function HrmRoutes() {
  const canView = useCan('hrm.employee.view')
  const canTypes = useCan('hrm.leave_type.manage')
  const canContractTypes = useCan('hrm.contract_type.manage')
  const canPayComponents = useCan('hrm.pay_component.manage')
  const canJobTitles = useCan('hrm.job_title.manage')
  const canContracts = useCan('hrm.contract.view')
  const canTerminations = useCan('hrm.termination.view')
  const canTransfers = useCan('hrm.transfer.view')
  const canTimesheets = useCan('hrm.timesheet.view')
  const canCalendar = useCan('hrm.calendar.manage')
  const canShifts = useCan('hrm.shift.manage')
  const canPayrolls = useCan('hrm.payroll.view')
  const canPolicy = useCan(['hrm.policy.edit', 'hrm.policy.approve'])
  const canRules = useCan(['hrm.approval.manage', 'core.approval.manage'])
  // Reports hold per-person amounts and identifiers: both permissions.
  const canSalary = useCan('hrm.salary.view')
  const canSensitive = useCan('hrm.employee.sensitive')
  return (
    <Routes>
      <Route path="employees" element={canView ? <EmployeesPage /> : <ForbiddenPage />} />
      <Route path="employees/new" element={canView ? <NewEmployeePage /> : <ForbiddenPage />} />
      <Route path="employees/:id" element={canView ? <EmployeePage /> : <ForbiddenPage />} />
      <Route index element={<Navigate to="overview" replace />} />
      <Route path="overview" element={<OverviewPage />} />
      <Route path="org" element={<OrgStructurePage />} />
      <Route path="leaves" element={<LeavesPage />} />
      <Route path="leaves/new" element={<NewLeavePage />} />
      <Route path="leaves/:id" element={<LeavePage />} />
      <Route path="leave-types" element={canTypes ? <LeaveTypesPage /> : <ForbiddenPage />} />
      <Route path="overtimes" element={<OvertimesPage />} />
      <Route path="overtimes/new" element={<NewOvertimePage />} />
      <Route path="overtimes/:id" element={<OvertimePage />} />
      {/* The API decides per contract; a contract outside the user's reach answers 404. */}
      <Route path="contracts" element={canContracts ? <ContractsPage /> : <ForbiddenPage />} />
      <Route path="contracts/new" element={<NewContractPage />} />
      <Route path="contracts/:id" element={<ContractPage />} />
      <Route path="transfers" element={canTransfers ? <TransfersPage /> : <ForbiddenPage />} />
      <Route path="transfers/new" element={<NewTransferPage />} />
      <Route path="transfers/:id" element={<TransferPage />} />
      <Route path="terminations" element={canTerminations ? <TerminationsPage /> : <ForbiddenPage />} />
      <Route path="terminations/new" element={<NewTerminationPage />} />
      <Route path="terminations/:id" element={<TerminationPage />} />
      <Route path="job-titles" element={canJobTitles ? <JobTitlesPage /> : <ForbiddenPage />} />
      <Route path="contract-types" element={canContractTypes ? <ContractTypesPage /> : <ForbiddenPage />} />
      <Route path="pay-components" element={canPayComponents ? <PayComponentsPage /> : <ForbiddenPage />} />
      <Route path="timesheets" element={canTimesheets ? <TimesheetsPage /> : <ForbiddenPage />} />
      <Route path="timesheets/:id" element={canTimesheets ? <TimesheetPage /> : <ForbiddenPage />} />
      <Route path="attendance" element={canTimesheets ? <AttendancePage /> : <ForbiddenPage />} />
      <Route path="shift-types" element={canShifts ? <ShiftTypesPage /> : <ForbiddenPage />} />
      <Route path="payrolls" element={canPayrolls ? <PayrollsPage /> : <ForbiddenPage />} />
      <Route path="payrolls/:id" element={canPayrolls ? <PayrollPage /> : <ForbiddenPage />} />
      <Route path="payroll-openings" element={canPayrolls ? <PayrollOpeningsPage /> : <ForbiddenPage />} />
      <Route path="payroll-openings/:id" element={canPayrolls ? <PayrollOpeningPage /> : <ForbiddenPage />} />
      <Route path="reports" element={canSalary && canSensitive ? <ReportsPage /> : <ForbiddenPage />} />
      <Route path="reports/pit-authorisations" element={canSalary ? <PITAuthorisationsPage /> : <ForbiddenPage />} />
      <Route path="reports/pit-classes" element={canSalary && canSensitive ? <PITClassesPage /> : <ForbiddenPage />} />
      <Route path="work-calendar" element={canCalendar ? <WorkCalendarPage /> : <ForbiddenPage />} />
      <Route path="pay-calendar" element={canPayrolls ? <PayCalendarPage /> : <ForbiddenPage />} />
      <Route path="policy" element={canPolicy ? <PolicyPage /> : <ForbiddenPage />} />
      <Route path="policy/:key" element={canPolicy ? <PolicyValuePage /> : <ForbiddenPage />} />
      <Route path="legal-params" element={<Navigate to="/hrm/policy" replace />} />
      <Route path="approval-rules/*" element={canRules ? <ApprovalRules product="hrm" basePath="/hrm/approval-rules" /> : <ForbiddenPage />} />
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  )
}
