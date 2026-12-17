import { Skeleton } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import { ApiError, type Employee } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import type { Fact, Facts } from '@/shared/detail'
import { currentYear, formatDecimal, today } from '@/shared/i18n'
import { MissingValue } from '@/shared/ui/MissingValue'
import { LoadFailed } from '@/shared/ui/states'
import { useLeaveBalances } from '../hooks/useEmployeeRecords'
import { tenure } from '../tenure'

const loading = <Skeleton height="1lh" width="6em" />

// useTenureText is how long the employee has served, to their last day once they have left.
export function useTenureText(e: Employee): string {
  const { t } = useTranslation()
  const now = today(useMe().timezone)
  const served = tenure(e.hire_date, e.termination_date && e.termination_date < now ? e.termination_date : now)
  if (served.years + served.months === 0) return t('hrm.employee.tenure_new')
  return [served.years && t('hrm.employee.tenure_years', { count: served.years }), served.months && t('hrm.employee.tenure_months', { count: served.months })]
    .filter(Boolean)
    .join(' ')
}

// useEmployeeFacts is the employee's key facts under the page title, what their situation is: tenure
// and this year's leave, below zero a warning, opening the leave tab. An empty fact links to where it
// is filled in for who may, and says "not filled in" to the rest; a fact the user may not read is
// left out. The contract in force is in the profile's relations.
export function useEmployeeFacts(e: Employee): Facts {
  const { t } = useTranslation()
  const me = useMe()
  const balances = useLeaveBalances(e)
  const can = (a: string) => e.allowed_actions.includes(a)
  const year = currentYear(me.timezone)
  const served = useTenureText(e)
  const facts: Fact[] = [{ label: t('hrm.employee.tenure'), value: served }]
  // Without the right to see the balances the API answers 404: the fact is left out.
  if (!(balances.error instanceof ApiError && balances.error.status === 404)) {
    const left = balances.data?.find((b) => b.year === year)
    const label = t('hrm.employee.leave_left', { year })
    facts.push(
      left
        ? { label, value: t('hrm.leave.balance_left', { left: formatDecimal(left.days) }), tone: Number(left.days) < 0 ? 'warning' : undefined, to: '?tab=balances' }
        : {
            label,
            value: balances.isPending ? (
              loading
            ) : balances.isError ? (
              <LoadFailed onRetry={() => void balances.refetch()} />
            ) : (
              <MissingValue label={label} to={can('adjust_leave_balance') ? '?tab=balances' : undefined} />
            ),
          },
    )
  }
  return facts as Facts
}
