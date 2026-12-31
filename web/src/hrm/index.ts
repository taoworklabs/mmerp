import { IconUsersGroup, IconLayoutDashboard, IconCalendarCog, IconCalendarDollar, IconCash, IconCalendarEvent, IconCategory, IconScale, IconSitemap, IconClockHour4, IconFileCertificate, IconFileText, IconGitBranch, IconId, IconTable, IconArrowsExchange, IconUserOff, IconUsers, IconReportAnalytics, IconFingerprint, IconClockCog, IconGift, IconTransferIn } from '@tabler/icons-react'
import type { AreaManifest } from '@/shared/area'
import { useCan } from '@/shared/auth/me'
import { leaveRecord, overtimeRecord } from './records'
import { contractDocType, employeeDocType, hrmKeys, leaveDocType, openingDocType, overtimeDocType, payrollDocType, terminationDocType, timesheetDocType, transferDocType } from './keys'

export { hrmMe } from './me'

export const hrm: AreaManifest = {
  product: 'hrm',
  label: 'hrm.nav.group',
  basePath: '/hrm',
  routes: () => import('./routes'),
  nav: [
    { label: 'hrm.nav.overview', path: 'overview', icon: IconLayoutDashboard },
    { label: 'hrm.nav.employees', path: 'employees', icon: IconUsers, permission: 'hrm.employee.view', group: 'hrm.nav.group_people' },
    // Every signed-in user may read the tree.
    { label: 'hrm.nav.org', path: 'org', icon: IconSitemap, group: 'hrm.nav.group_people' },
    { label: 'hrm.nav.contracts', path: 'contracts', icon: IconFileText, permission: 'hrm.contract.view', group: 'hrm.nav.group_people' },
    { label: 'hrm.nav.transfers', path: 'transfers', icon: IconArrowsExchange, permission: 'hrm.transfer.view', group: 'hrm.nav.group_people' },
    { label: 'hrm.nav.terminations', path: 'terminations', icon: IconUserOff, permission: 'hrm.termination.view', group: 'hrm.nav.group_people' },
    { label: 'hrm.nav.timesheets', path: 'timesheets', icon: IconTable, permission: 'hrm.timesheet.view', group: 'hrm.nav.group_time' },
    { label: 'hrm.nav.attendance', path: 'attendance', icon: IconFingerprint, permission: 'hrm.timesheet.view', group: 'hrm.nav.group_time' },
    // Everyone files their own leave; the list shows what each user may see.
    { label: 'hrm.nav.leaves', path: 'leaves', icon: IconCalendarEvent, group: 'hrm.nav.group_time' },
    { label: 'hrm.nav.overtimes', path: 'overtimes', icon: IconClockHour4, group: 'hrm.nav.group_time' },
    { label: 'hrm.nav.payrolls', path: 'payrolls', icon: IconCash, permission: 'hrm.payroll.view', group: 'hrm.nav.group_pay' },
    { label: 'hrm.nav.openings', path: 'payroll-openings', icon: IconTransferIn, permission: 'hrm.payroll.view', group: 'hrm.nav.group_pay' },
    // Reports also need the sensitive permission, which a permission list (any of) cannot say.
    { label: 'hrm.nav.reports', path: 'reports', icon: IconReportAnalytics, permission: 'hrm.salary.view', useShown: () => useCan('hrm.employee.sensitive'), group: 'hrm.nav.group_reports' },
    { label: 'hrm.nav.job_titles', path: 'job-titles', icon: IconId, permission: 'hrm.job_title.manage', group: 'hrm.nav.group_config' },
    { label: 'hrm.nav.contract_types', path: 'contract-types', icon: IconFileCertificate, permission: 'hrm.contract_type.manage', group: 'hrm.nav.group_config' },
    { label: 'hrm.nav.pay_components', path: 'pay-components', icon: IconGift, permission: 'hrm.pay_component.manage', group: 'hrm.nav.group_config' },
    { label: 'hrm.nav.leave_types', path: 'leave-types', icon: IconCategory, permission: 'hrm.leave_type.manage', group: 'hrm.nav.group_config' },
    { label: 'hrm.nav.shift_types', path: 'shift-types', icon: IconClockCog, permission: 'hrm.shift.manage', group: 'hrm.nav.group_config' },
    { label: 'hrm.nav.work_calendar', path: 'work-calendar', icon: IconCalendarCog, permission: 'hrm.calendar.manage', group: 'hrm.nav.group_config' },
    { label: 'hrm.nav.pay_calendar', path: 'pay-calendar', icon: IconCalendarDollar, permission: 'hrm.payroll.view', group: 'hrm.nav.group_config' },
    { label: 'hrm.nav.policy', path: 'policy', icon: IconScale, permission: ['hrm.policy.edit', 'hrm.policy.approve'], group: 'hrm.nav.group_config' },
    { label: 'hrm.nav.approval_rules', path: 'approval-rules', icon: IconGitBranch, permission: ['hrm.approval.manage', 'core.approval.manage'], group: 'hrm.nav.group_config' },
  ],
  collapsibleGroups: ['hrm.nav.group_config'],
  homeIcon: IconUsersGroup,
  i18n: {
    meta: { vi: () => import('./i18n/vi/meta.json'), en: () => import('./i18n/en/meta.json') },
    main: { vi: () => import('./i18n/vi/main.json'), en: () => import('./i18n/en/main.json') },
  },
  recordTypes: {
    [employeeDocType]: {
      path: (id) => `employees/${id}`,
      // Names show in pickers and on other records' lines, so every employee query.
      invalidate: () => [hrmKeys.employees.all()],
    },
    [leaveDocType]: { ...leaveRecord, path: (id) => `leaves/${id}` },
    [overtimeDocType]: { ...overtimeRecord, path: (id) => `overtimes/${id}` },
    [contractDocType]: {
      path: (id) => `contracts/${id}`,
      preview: () => import('./components/ContractPreview'),
      // Contracts are listed per employee, and the employee page shows its current one; the
      // employee is not known from the id alone.
      invalidate: () => [hrmKeys.contracts.all(), hrmKeys.employees.all()],
    },
    [transferDocType]: {
      path: (id) => `transfers/${id}`,
      preview: () => import('./components/TransferPreview'),
      // Posting one moves the employee, who shows on lists and other profiles.
      invalidate: () => [hrmKeys.transfers.all(), hrmKeys.employees.all()],
    },
    [terminationDocType]: {
      path: (id) => `terminations/${id}`,
      preview: () => import('./components/TerminationPreview'),
      // Posting one sets the employee's termination date and the profile links to it.
      invalidate: () => [hrmKeys.terminations.all(), hrmKeys.employees.all()],
    },
    [timesheetDocType]: {
      path: (id) => `timesheets/${id}`,
      preview: () => import('./components/TimesheetPreview'),
      // A termination tells what the last month is on.
      invalidate: (id) => [hrmKeys.timesheets.detail(id), hrmKeys.timesheets.lists(), hrmKeys.terminations.all()],
    },
    [openingDocType]: {
      path: (id) => `payroll-openings/${id}`,
      preview: () => import('./components/OpeningPreview'),
      // Payrolls say whether their legal entity has one.
      invalidate: () => [hrmKeys.openings.all(), hrmKeys.payrolls.all()],
    },
    [payrollDocType]: {
      path: (id) => `payrolls/${id}`,
      preview: () => import('./components/PayrollPreview'),
      invalidate: (id) => [hrmKeys.payrolls.detail(id), hrmKeys.payrolls.lists(), hrmKeys.payCalendars(), hrmKeys.terminations.all()],
    },
  },
}
