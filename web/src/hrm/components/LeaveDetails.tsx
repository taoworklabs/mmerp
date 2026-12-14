import { FieldList, Group, Panel, Stack, Text } from '@mmerp/ui'
import { IconCalendarEvent, IconUsers } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Leave, type LeaveListItem } from '@/shared/api/hrm'
import { useInvalidateRecord } from '@/shared/area'
import { defineFields, FieldEditProvider, FieldGroups, kinds, type FieldGroup } from '@/shared/detail'
import { DocumentStatus } from '@/shared/document'
import { formatDate, formatDecimal } from '@/shared/i18n'
import { icon } from '@/shared/ui/theme'
import { useLeaveTypes } from '../hooks/useLeave'
import { leaveDocType } from '../keys'
import { EmployeeLink } from './EmployeeLink'
import { leavePeriodKind, type LeavePeriod } from './leavePeriod'

// halves turns a day count in half-day steps ("2.5") into whole halves, so sums stay exact.
const halves = (s: string) => Math.round(Number(s) * 2)

// The draft as its page edits it: the kind, the period (dates and half days, edited together), the reason.
type LeaveEdit = { leave_type_id: number; period: LeavePeriod; reason: string | null }

const f = defineFields<LeaveEdit>()

const editModel = (l: Leave): LeaveEdit => ({
  leave_type_id: l.leave_type_id,
  period: { start_date: l.start_date, end_date: l.end_date, start_half: !!l.start_half, end_half: !!l.end_half },
  reason: l.reason ?? null,
})

// LeaveDetails is a leave request's values, each edited in place while it is a draft the user may
// edit; a change saves the whole draft at the version shown, and the server counts the days again.
// The balance is of the request's own kind: what it deducts from, or that it deducts nothing.
export function LeaveDetails({ leave: l, deducts }: { leave: Leave; deducts: boolean | undefined }) {
  const { t } = useTranslation()
  const invalidate = useInvalidateRecord()
  const types = useLeaveTypes()
  const access = l.allowed_actions.includes('edit') ? 'editable' : 'readonly'
  const model = editModel(l)
  const refresh = () => invalidate(leaveDocType, l.id)
  let balance: string | undefined
  if (deducts === false) balance = t('hrm.leave.no_deduct')
  else if (deducts && l.balance !== null && l.balance !== undefined) {
    const left = formatDecimal(l.balance)
    // Once approved the days are already off the balance; until then, show what approving leaves.
    const waiting = l.status === 'draft' || l.status === 'pending_approval'
    // The API always returns days on a request; the field is optional only as an input.
    const after = formatDecimal(String((halves(l.balance) - halves(l.days ?? '0')) / 2))
    balance = waiting ? t('hrm.leave.balance_after', { left, after }) : t('hrm.leave.balance_left', { left })
  }

  async function save(patch: Partial<LeaveEdit>) {
    const v = { ...model, ...patch }
    // Without days the server counts them from the calendar.
    const body = { version: l.version, leave_type_id: v.leave_type_id, ...v.period, reason: v.reason }
    await unwrap(api.PUT('/hrm/leaves/{id}', { params: { path: { id: l.id } }, body }))
    await refresh()
  }

  // Inactive kinds stay readable on requests that already use them.
  const choices = (types.data ?? []).filter((x) => x.active || x.id === l.leave_type_id).map((x) => ({ value: x.id, label: x.name }))
  const groups: FieldGroup<LeaveEdit>[] = [
    {
      key: 'leave',
      title: t('hrm.leave.section'),
      icon: IconCalendarEvent,
      column: 'start',
      fields: [
        f.field('leave_type_id', kinds.selectId(choices), { label: t('hrm.leave.type'), access, required: true, display: () => l.leave_type_name }),
        f.field('period', leavePeriodKind({ employee: l.employee_id }), { label: t('hrm.leave.period'), access, required: true }),
        f.derived('days', { label: t('hrm.leave.days'), value: t('hrm.leave.days_value', { days: formatDecimal(l.days) }) }),
        ...(balance ? [f.derived('balance', { label: t('hrm.leave.balance'), value: balance })] : []),
        f.field('reason', kinds.textarea({ maxLength: 1000 }), { label: t('hrm.leave.reason'), access, hint: t('hrm.leave.reason_hint'), wide: true }),
      ],
    },
  ]
  return (
    <FieldEditProvider model={model} save={save} reload={refresh}>
      <FieldGroups groups={groups} />
    </FieldEditProvider>
  )
}

// LeaveImpact is who else is away from the department over the same days, and who takes the work over.
export function LeaveImpact({ overlapping }: { overlapping: LeaveListItem[] | undefined }) {
  const { t } = useTranslation()
  return (
    <Panel title={t('hrm.leave.impact')} icon={<IconUsers {...icon.text} aria-hidden />}>
      <FieldList
        stacked
        rows={[
          // A list of people and dates: the whole width of the card.
          [
            t('hrm.leave.overlapping'),
            overlapping === undefined ? (
              '—'
            ) : overlapping.length === 0 ? (
              t('hrm.leave.overlapping_none')
            ) : (
              <Stack gap="xxs">
                {overlapping.map((x) => (
                  <Group key={x.id} gap="xs" wrap={false}>
                    <EmployeeLink id={x.employee_id}>{x.employee_name}</EmployeeLink>
                    <Text size="sm" tone="dimmed">
                      {`${formatDate(x.start_date)} – ${formatDate(x.end_date)}`}
                    </Text>
                    <DocumentStatus docType={leaveDocType} status={x.status} />
                  </Group>
                ))}
              </Stack>
            ),
            'wide',
          ],
          [t('hrm.leave.handover'), '—'],
        ]}
      />
    </Panel>
  )
}
