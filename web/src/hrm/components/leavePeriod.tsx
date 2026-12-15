import { Stack, Text } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import { CheckboxEditor, DateEditor, defineKind, type EditorProps } from '@/shared/detail'
import { formatDate } from '@/shared/i18n'
import { useLeaveWorkingDays } from '../hooks/useLeave'
import { leaveDays } from '../leaveDays'

// LeavePeriod is the days a leave request takes, edited together: the half days depend on whether
// the range is one day, and the day count on all four.
export type LeavePeriod = { start_date: string; end_date: string; start_half: boolean; end_half: boolean }

function PeriodEditor({ id, value, onChange, error, options, autoFocus }: EditorProps<LeavePeriod>) {
  const { t } = useTranslation()
  const p = value
  const oneDay = !!p.start_date && p.start_date === p.end_date
  const working = useLeaveWorkingDays(p.start_date || null, p.end_date || null, options.employee as number)
  const days = working.data ? leaveDays(working.data.working_days, p.start_half, !oneDay && p.end_half) : null
  const set = (patch: Partial<LeavePeriod>) => onChange({ ...p, ...patch })
  return (
    <Stack gap="sm">
      <DateEditor id={id} label={t('hrm.leave.start_date')} value={p.start_date} onChange={(v) => set({ start_date: v ?? '' })} required options={{}} autoFocus={autoFocus} />
      <DateEditor id={`${id}-end`} label={t('hrm.leave.end_date')} value={p.end_date} onChange={(v) => set({ end_date: v ?? '' })} required error={error} options={{}} />
      <CheckboxEditor
        id={`${id}-start-half`}
        label={oneDay ? t('hrm.leave.half_day') : t('hrm.leave.start_half')}
        value={p.start_half}
        onChange={(v) => set({ start_half: v })}
        options={{}}
      />
      {/* Shown even for one day, only off: appearing as the dates change would move Lưu under the pointer. */}
      <CheckboxEditor
        id={`${id}-end-half`}
        label={t('hrm.leave.end_half')}
        value={!oneDay && p.end_half}
        onChange={(v) => set({ end_half: v })}
        disabled={oneDay}
        options={{}}
      />
      <Text size="sm" tone="dimmed">
        {[
          t('hrm.leave.days_hint'),
          working.data && t('hrm.leave.working_days', { days: working.data.working_days }),
          days && t('hrm.leave.days_value', { days }),
        ]
          .filter(Boolean)
          .join(' ')}
      </Text>
    </Stack>
  )
}

// leavePeriodKind reads the period as its dates and its half days; employee is whose calendar
// counts the working days.
export const leavePeriodKind = (o: { employee: number }) =>
  defineKind<LeavePeriod>({
    display: (p) => {
      const range = p.start_date === p.end_date ? formatDate(p.start_date) : `${formatDate(p.start_date)} – ${formatDate(p.end_date)}`
      return range
    },
    Editor: PeriodEditor,
    options: o,
    // A one-day leave has one half day at most.
    normalize: (p) => (p.start_date === p.end_date ? { ...p, end_half: false } : p),
    check: (p, t) => (!p.start_date || !p.end_date ? t('shared.form.required') : null),
    width: 400,
  })
