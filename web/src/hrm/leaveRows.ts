import type { TFunction } from 'i18next'
import type { Leave } from '@/shared/api/hrm'
import type { PreviewRow } from '@/shared/document'
import { formatDate, formatDecimal } from '@/shared/i18n'

type Period = Pick<Leave, 'start_date' | 'end_date' | 'days' | 'start_half' | 'end_half'>

// leavePeriod is when a request is away: its dates and day count on one line, and under it which
// day is only half taken.
export function leavePeriod(t: TFunction, l: Period): string {
  const oneDay = l.start_date === l.end_date
  const dates = oneDay ? formatDate(l.start_date) : `${formatDate(l.start_date)} – ${formatDate(l.end_date)}`
  const halves = [
    l.start_half && t(oneDay ? 'hrm.leave.half_day' : 'hrm.leave.start_half'),
    !oneDay && l.end_half && t('hrm.leave.end_half'),
  ].filter(Boolean)
  // The API always returns days on a request; the field is optional only as an input.
  const count = t('hrm.leave.day_count', { count: Number(l.days ?? 0), days: formatDecimal(l.days ?? '0') })
  return [`${dates} · ${count}`, halves.join(' · ')].filter(Boolean).join('\n')
}

// leaveRows is a request as read, on its page and in the approval inbox.
export const leaveRows = (t: TFunction, l: Leave): PreviewRow[] => [
  [t('hrm.leave.type'), l.leave_type_name],
  [t('hrm.leave.period'), leavePeriod(t, l)],
  l.reason && [t('hrm.leave.reason'), l.reason],
]
