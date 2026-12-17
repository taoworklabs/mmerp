import { FieldList, Group, Stack, Text } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import type { LeaveListItem } from '@/shared/api/hrm'
import { DocumentStatus } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { leaveDocType } from '../keys'
import { EmployeeLink } from './EmployeeLink'

// LeaveImpact is who else is away from the department over the same days, and who takes the work
// over: a section of the request's aside.
export function LeaveImpact({ overlapping }: { overlapping: LeaveListItem[] | undefined }) {
  const { t } = useTranslation()
  return (
    <FieldList
      stacked
      rows={[
        // A list of people and dates: the whole width of the section.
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
  )
}
