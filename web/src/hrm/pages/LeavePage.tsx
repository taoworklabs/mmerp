import { useQuery } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { api, unwrap, type Leave } from '@/shared/api/hrm'
import { DocumentScreen } from '@/shared/document'
import { formatDecimal } from '@/shared/i18n'
import { EmployeeLink } from '../components/EmployeeLink'
import { LeaveForm } from '../components/LeaveForm'
import { LeaveImpact } from '../components/LeaveImpact'
import { loaded } from '@/shared/ui/loaded'
import { useLeave, useLeaveTypes, useOverlappingLeaves } from '../hooks/useLeave'
import { hrmKeys, leaveDocType } from '../keys'
import { useRequestPaths } from '../requestPaths'

export function LeavePage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const paths = useRequestPaths('leave')
  const leave = useLeave(id)
  const types = useLeaveTypes()
  const employeeId = leave.data?.employee_id
  // For the department; a user who may see the request but not the profile goes without.
  const employee = useQuery({
    queryKey: hrmKeys.employees.detail(employeeId ?? 0),
    queryFn: () => unwrap(api.GET('/hrm/employees/{id}', { params: { path: { id: employeeId! } } })),
    enabled: !!employeeId,
    retry: false,
  })
  const overlapping = useOverlappingLeaves(leave.data, employee.data?.org_unit_id)

  const state = loaded(leave, t, { to: paths.list, label: t('hrm.leaves.back') })
  if (!state.ok) return state.fallback
  const l = state.data
  const deducts = types.data?.find((x) => x.id === l.leave_type_id)?.deducts_balance
  const balance = balanceFact(t, l, deducts)
  return (
    <DocumentScreen
      docType={leaveDocType}
      doc={l}
      list={{ label: t('hrm.leaves.title'), to: paths.list }}
      subtitle={[
        <EmployeeLink key="employee" id={l.employee_id}>
          {l.employee_name}
        </EmployeeLink>,
        employee.data?.org_unit_name,
        l.leave_type_name,
      ]}
      subject={l.employee_name}
      facts={
        balance
          ? [
              {
                label: t('hrm.leave.balance'),
                ...balance,
                // Only for who may open the employee's profile.
                to: employee.data ? `/hrm/employees/${l.employee_id}?tab=balances` : undefined,
              },
            ]
          : []
      }
      aside={[{ key: 'impact', title: t('hrm.leave.impact'), content: <LeaveImpact overlapping={overlapping.data} /> }]}
      attachments
    >
      {/* Keyed by version: a reload after a conflict starts from the saved data. */}
      <LeaveForm key={`${l.id}-${l.version}`} doc={l} />
    </DocumentScreen>
  )
}

// halves turns a day count in half-day steps ("2.5") into whole halves, so sums stay exact.
const halves = (s: string) => Math.round(Number(s) * 2)

// balanceFact is the balance of the request's own kind: what approving leaves of it while the
// request waits, what is left once approved; none for a kind that deducts nothing. Below zero it
// is a warning: approving takes more than is left.
function balanceFact(t: TFunction, l: Leave, deducts: boolean | undefined): { value: string; tone?: 'warning' } | undefined {
  if (!deducts || l.balance === null || l.balance === undefined) return undefined
  const waiting = l.status === 'draft' || l.status === 'pending_approval'
  // The API always returns days on a request; the field is optional only as an input.
  const rest = halves(l.balance) - (waiting ? halves(l.days ?? '0') : 0)
  const left = formatDecimal(l.balance)
  const after = formatDecimal(String(rest / 2))
  return {
    value: waiting ? t('hrm.leave.balance_after', { left, after }) : t('hrm.leave.balance_left', { left }),
    tone: rest < 0 ? 'warning' : undefined,
  }
}
