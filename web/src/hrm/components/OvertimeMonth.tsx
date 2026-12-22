import { FieldList, Skeleton, Stack } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import type { Overtime } from '@/shared/api/hrm'
import { previewRows, type PreviewRow } from '@/shared/document'
import { formatDecimal } from '@/shared/i18n'
import { Notice } from '@/shared/ui/Notice'
import { LoadFailed } from '@/shared/ui/states'
import { useOvertimeHours } from '../hooks/useOvertime'

// OvertimeMonth is the employee's overtime around a request against the tax-free limits, for who
// decides it: a section of its aside. No figure is said until known, never "0" while loading or failed.
export function OvertimeMonth({ doc }: { doc: Pick<Overtime, 'id' | 'date'> }) {
  const { t } = useTranslation()
  const { data, isError, refetch } = useOvertimeHours(doc.id)
  if (isError) return <LoadFailed onRetry={() => void refetch()} />
  if (!data) return <Skeleton height={80} />
  const { month, year, month_waiting: waiting } = data
  const hours = (h: string) => t('hrm.overtime.hours_value', { hours: formatDecimal(h) })
  const yearHours = year.with_request ?? year.approved
  const rows: PreviewRow[] = [
    [t('hrm.overtime.hours_approved'), hours(month.approved)],
    month.with_request !== null && [t('hrm.overtime.hours_with'), hours(month.with_request)],
    waiting !== '0' && [t('hrm.overtime.hours_waiting'), hours(waiting)],
    month.limit !== null && [t('hrm.overtime.hours_limit'), hours(month.limit)],
    [
      t(year.with_request === null ? 'hrm.overtime.hours_year' : 'hrm.overtime.hours_year_with', { year: doc.date.slice(0, 4) }),
      year.limit === null ? hours(yearHours) : t('hrm.overtime.hours_of', { hours: formatDecimal(yearHours), limit: formatDecimal(year.limit) }),
    ],
  ]
  return (
    <Stack gap="sm">
      <FieldList rows={previewRows(rows)} />
      {month.over && <Notice tone="warning">{t('hrm.overtime.hours_over_month')}</Notice>}
      {year.over && <Notice tone="warning">{t('hrm.overtime.hours_over_year')}</Notice>}
    </Stack>
  )
}
