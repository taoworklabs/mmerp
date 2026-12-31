import { Anchor, Panel, RecordLink, Skeleton, Stack, Text } from '@mmerp/ui'
import { useQueries, useQuery, type QueryKey } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api as coreApi, unwrap as coreUnwrap } from '@/shared/api/core'
import { api, unwrap, type ContractListItem } from '@/shared/api/hrm'
import { can, useMe } from '@/shared/auth/me'
import { documentKeys } from '@/shared/document'
import { formatDate, formatMonthShort, formatNumber, today } from '@/shared/i18n'
import { PersonAvatar } from '@/shared/ui/avatar'
import { CountList, CountRow } from '@/shared/ui/CountList'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { DashboardPage, SeeAll } from '@/shared/ui/page'
import { Section } from '@/shared/ui/Section'
import { LoadFailed } from '@/shared/ui/states'
import { valueColumn } from '@/shared/value'
import { hrmKeys } from '../keys'
import { daysBetween } from '../me/days'
import { toDecide } from '../policy'
import { employee, employeeOf } from '../values'

// How many contracts, and people away, show before "see all".
const shown = 5
// A contract this close to its end stands out.
const urgentDays = 7

// OverviewPage: what waits for HR first, beside it last month's closing and who is away today.
// Nothing the user has no permission for is fetched or shown.
export function OverviewPage() {
  const { t } = useTranslation()
  const me = useMe()
  const closes = can(me, 'hrm.timesheet.view') || can(me, 'hrm.payroll.view')
  const leaves = can(me, 'hrm.leave.view')
  return (
    <DashboardPage
      title={t('hrm.overview.title')}
      description={can(me, 'hrm.employee.view') && <Headcount />}
      side={
        (closes || leaves) && (
          <>
            {closes && <MonthClose />}
            {leaves && <AwayToday />}
          </>
        )
      }
    >
      <Waiting />
      {can(me, 'hrm.contract.view') && <ExpiringContracts />}
    </DashboardPage>
  )
}

function Headcount() {
  const { t } = useTranslation()
  const { data, isError, refetch } = useQuery({
    queryKey: [...hrmKeys.employees.lists(), 'overview'],
    queryFn: () => unwrap(api.GET('/hrm/employees', { params: { query: { status: 'active', page_size: 20 } } })),
  })
  if (isError) return <LoadFailed onRetry={() => void refetch()} />
  if (!data) return <Skeleton width={160} height={20} />
  return <Anchor render={<Link to="/hrm/employees?status=active" />}>{t('hrm.overview.active_employees', { total: formatNumber(data.total) })}</Anchor>
}

type Count = { label: string; permission: string; to: string; key: QueryKey; total: (day: string) => Promise<number> }

// Each counts the list it opens with the same filter, so the number matches the list and follows its scope.
const counts: Count[] = [
  {
    label: 'hrm.overview.pending_leaves',
    permission: 'hrm.leave.view',
    to: '/hrm/leaves?status=pending_approval',
    key: [...hrmKeys.leaves.lists(), 'overview'],
    total: async () => (await unwrap(api.GET('/hrm/leaves', { params: { query: { status: ['pending_approval'], page_size: 20 } } }))).total,
  },
  {
    label: 'hrm.overview.pending_overtimes',
    permission: 'hrm.overtime.view',
    to: '/hrm/overtimes?status=pending_approval',
    key: [...hrmKeys.overtimes.lists(), 'overview'],
    total: async () => (await unwrap(api.GET('/hrm/overtimes', { params: { query: { status: 'pending_approval', page_size: 20 } } }))).total,
  },
  {
    label: 'hrm.overview.pending_contracts',
    permission: 'hrm.contract.view',
    to: '/hrm/contracts?status=pending_approval',
    key: [...hrmKeys.contracts.all(), 'overview', 'pending'],
    total: async () => (await unwrap(api.GET('/hrm/contracts', { params: { query: { status: 'pending_approval', page_size: 20 } } }))).total,
  },
  {
    label: 'hrm.overview.unpaid_leavers',
    permission: 'hrm.termination.view',
    to: '/hrm/terminations?unpaid=1',
    key: [...hrmKeys.terminations.all(), 'overview', 'unpaid'],
    total: async () => (await unwrap(api.GET('/hrm/terminations', { params: { query: { unpaid: true, page_size: 20 } } }))).total,
  },
  {
    label: 'hrm.overview.pending_policy',
    permission: 'hrm.policy.approve',
    to: '/hrm/policy',
    key: [...hrmKeys.policy.all(), 'overview'],
    total: async (day) => toDecide(await unwrap(api.GET('/hrm/policy')), day),
  },
]

const approvalTypes = ['hrm.leave_request', 'hrm.overtime_request']

// Waiting lists what waits for a decision, first what waits for this user's; a zero is left out.
// "Nothing waits" is said only once every count is known.
function Waiting() {
  const { t } = useTranslation()
  const me = useMe()
  const inbox = useQuery({
    queryKey: documentKeys.inbox(),
    queryFn: () => coreUnwrap(coreApi.GET('/approvals/inbox')),
    select: (d) => d.items.filter((i) => approvalTypes.includes(i.doc_type)).length,
  })
  const own = counts.filter((c) => can(me, c.permission))
  const totals = useQueries({ queries: own.map((c) => ({ queryKey: c.key, queryFn: () => c.total(today(me.timezone)) })) })
  const rows = [{ label: 'hrm.overview.attention_approvals', to: '/hrm/inbox', query: inbox }, ...own.map((c, i) => ({ label: c.label, to: c.to, query: totals[i]! }))].filter(
    (r) => r.query.data !== 0,
  )
  return (
    <Section title={t('hrm.overview.attention')}>
      {rows.length === 0 ? (
        <Text tone="dimmed">{t('hrm.overview.attention_none')}</Text>
      ) : (
        <CountList label={t('hrm.overview.attention')}>
          {rows.map(({ label, to, query }) => (
            <CountRow
              key={label}
              label={t(label)}
              value={query.data === undefined ? undefined : formatNumber(query.data)}
              to={to}
              onRetry={query.isError ? () => void query.refetch() : undefined}
            />
          ))}
        </CountList>
      )}
    </Section>
  )
}

// ExpiringContracts: the contracts ending first, by name, the rest in the list.
function ExpiringContracts() {
  const { t } = useTranslation()
  const now = today(useMe().timezone)
  const { data, isError, refetch } = useQuery({
    queryKey: [...hrmKeys.contracts.all(), 'overview', 'expiring'],
    queryFn: () => unwrap(api.GET('/hrm/contracts', { params: { query: { expiring: true, sort: 'end_date', page_size: 20 } } })),
  })
  const columns: Column<ContractListItem>[] = [
    valueColumn(employee.as('reference'), { key: 'employee', header: t('hrm.contract.employee'), role: 'title', value: employeeOf }),
    { key: 'kind', header: t('hrm.contract.kind'), role: 'meta', render: (c) => c.contract_type_name },
    { key: 'end_date', header: t('hrm.contract.end_date'), role: 'meta', kind: 'date', render: (c) => formatDate(c.end_date) },
    {
      key: 'left',
      header: t('hrm.overview.time_left'),
      role: 'status',
      render: (c) => {
        const days = c.end_date ? daysBetween(now, c.end_date) : 0
        return (
          <Text render={<span />} size="inherit" tone={days <= urgentDays ? 'warning' : undefined}>
            {days > 0 ? t('hrm.overview.days_left', { count: days }) : t('hrm.overview.ends_today')}
          </Text>
        )
      },
    },
  ]
  return (
    <Section
      title={data?.total ? t('hrm.overview.expiring_contracts_count', { total: formatNumber(data.total) }) : t('hrm.overview.expiring_contracts')}
      actions={!!data && data.total > shown && <SeeAll to="/hrm/contracts?expiring=1&sort=end_date" />}
    >
      {isError ? (
        <LoadFailed onRetry={() => void refetch()} />
      ) : !data ? (
        <Skeleton height={160} />
      ) : data.total === 0 ? (
        <Text tone="dimmed">{t('hrm.overview.expiring_none')}</Text>
      ) : (
        <DataTable label={t('hrm.overview.expiring_contracts')} columns={columns} rows={data.items.slice(0, shown)} rowKey={(c) => c.id} href={(c) => `/hrm/contracts/${c.id}`} />
      )}
    </Section>
  )
}

// How many pay days the overview names, the soonest first.
const payDaysShown = 5

// MonthClose: what last month still lacks; a part the user may not see comes as null.
function MonthClose() {
  const { t } = useTranslation()
  const { data, isError, refetch } = useQuery({ queryKey: [...hrmKeys.timesheets.lists(), 'month-close'], queryFn: () => unwrap(api.GET('/hrm/overview/month-close')) })
  const month = data?.period_start.slice(0, 7)
  const title = month ? t('hrm.overview.close', { month: formatMonthShort(month) }) : t('hrm.overview.close_last_month')
  const left = (n: number, key: string) => (n > 0 ? t(key, { count: n }) : t('hrm.overview.close_done'))
  return (
    <Panel plain title={title}>
      {isError ? (
        <LoadFailed onRetry={() => void refetch()} />
      ) : !data ? (
        <Skeleton height={80} />
      ) : (
        <CountList label={title}>
          {data.open_timesheet_units !== null && (
            <CountRow label={t('hrm.overview.close_timesheets')} value={left(data.open_timesheet_units, 'hrm.overview.close_units')} to={`/hrm/timesheets?month=${month}`} />
          )}
          {data.open_payroll_entities !== null && (
            <CountRow label={t('hrm.overview.close_payrolls')} value={left(data.open_payroll_entities, 'hrm.overview.close_entities')} to={`/hrm/payrolls?month=${month}`} />
          )}
          {data.pay_days?.slice(0, payDaysShown).map((p) => (
            <CountRow
              key={p.legal_entity_id}
              label={t('hrm.overview.pay_day', { name: p.legal_entity_name, month: formatMonthShort(p.month) })}
              value={
                <Text render={<span />} weight={600} tone={p.state === 'late' ? 'danger' : p.state === 'near' ? 'warning' : undefined}>
                  {t(`hrm.overview.pay_day.${p.state}`, { date: formatDate(p.pay_date) })}
                </Text>
              }
              to={`/hrm/payrolls?month=${p.month}&legal_entity_id=${p.legal_entity_id}`}
            />
          ))}
          {(data.pay_days?.length ?? 0) > payDaysShown && (
            <CountRow label={t('hrm.overview.pay_day_more')} value={formatNumber(data.pay_days!.length - payDaysShown)} to="/hrm/pay-calendar" />
          )}
        </CountList>
      )}
    </Panel>
  )
}

// AwayToday: who is on approved leave today. "No one" is said only once known.
function AwayToday() {
  const { t } = useTranslation()
  const day = today(useMe().timezone)
  const [all, setAll] = useState(false)
  const { data, isError, refetch } = useQuery({
    queryKey: [...hrmKeys.leaves.lists(), 'away', day],
    queryFn: () => unwrap(api.GET('/hrm/leaves', { params: { query: { status: ['posted'], from: day, to: day, page_size: 100 } } })),
  })
  const more = !!data && data.items.length > shown && !all
  return (
    <Panel
      plain
      title={data?.total ? t('hrm.overview.away_count', { total: formatNumber(data.total) }) : t('hrm.overview.away')}
      actions={
        more && (
          <Anchor render={<button />} type="button" size="sm" onClick={() => setAll(true)}>
            {t('shared.record.see_all')}
          </Anchor>
        )
      }
    >
      {isError ? (
        <LoadFailed onRetry={() => void refetch()} />
      ) : !data ? (
        <Skeleton height={80} />
      ) : data.total === 0 ? (
        <Text tone="dimmed">{t('hrm.overview.away_none')}</Text>
      ) : (
        <Stack gap="md" role="list" aria-label={t('hrm.overview.away')}>
          {(all ? data.items : data.items.slice(0, shown)).map((l) => (
            <div key={l.id} role="listitem">
              <RecordLink
                leading={<PersonAvatar name={l.employee_name} />}
                title={employee.as('reference').render({ id: l.employee_id, name: l.employee_name }, 'inline')}
                meta={l.leave_type_name}
                value={l.end_date === day ? undefined : t('hrm.overview.away_until', { date: formatDate(l.end_date) })}
              />
            </div>
          ))}
        </Stack>
      )}
    </Panel>
  )
}
