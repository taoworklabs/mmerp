import { Anchor, Panel, Stack, Text } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { ApiError, type Employee } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import { ActivityFeed } from '@/shared/document'
import { currentYear, formatDate, formatDecimal } from '@/shared/i18n'
import { SeeAll } from '@/shared/ui/page'
import { ContentSkeleton, LoadFailed } from '@/shared/ui/states'
import { useLeaveBalances } from '../hooks/useEmployeeRecords'
import { employeeDocType } from '../keys'

// EmployeeDigest is the overview's right column: the contract in force, this year's leave and the
// latest comments and changes, each leading to its tab. A part the user may not read is left out.
export function EmployeeDigest({ employee: e }: { employee: Employee }) {
  const { t } = useTranslation()
  const me = useMe()
  const balances = useLeaveBalances(e)
  const year = currentYear(me.timezone)
  const current = e.current_contract
  const left = balances.data?.find((b) => b.year === year)
  // Without the right to see the balances the API answers 404.
  const canBalances = !(balances.error instanceof ApiError && balances.error.status === 404)
  return (
    <>
      {e.allowed_actions.includes('view_contracts') && (
        <Panel plain title={t('hrm.employee.current_contract')} actions={<SeeAll tab="contracts" />}>
          {current ? (
            <Stack gap="xxs">
              <Anchor render={<Link to={`/hrm/contracts/${current.id}`} />} weight={600}>
                {current.number}
              </Anchor>
              <Text size="sm" tone="dimmed">
                {t('hrm.employee.contract_since', { type: current.contract_type, date: formatDate(current.start_date) })} ·{' '}
                {current.end_date ? t('hrm.employee.contract_until', { date: formatDate(current.end_date) }) : t('hrm.employee.contract_open_ended')}
              </Text>
            </Stack>
          ) : (
            <Text size="sm" tone="dimmed">
              {t('hrm.employee.no_current_contract')}
            </Text>
          )}
        </Panel>
      )}
      {canBalances && (
        <Panel plain title={t('hrm.employee.leave_year', { year })} actions={<SeeAll tab="balances" />}>
          {balances.isPending ? (
            <ContentSkeleton />
          ) : balances.isError ? (
            <LoadFailed onRetry={() => void balances.refetch()} />
          ) : (
            <Text weight={600}>{left ? t('hrm.leave.balance_left', { left: formatDecimal(left.days) }) : <Text render={<span />} tone="dimmed" size="sm">{t('hrm.balance.empty')}</Text>}</Text>
          )}
        </Panel>
      )}
      <Panel plain title={t('shared.record.recent_activity')} actions={<SeeAll tab="activity" />}>
        <ActivityFeed docType={employeeDocType} id={e.id} recent={5} />
      </Panel>
    </>
  )
}
