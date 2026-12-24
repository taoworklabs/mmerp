import { Group, Skeleton, Stack, Text } from '@mmerp/ui'
import type { UseQueryResult } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type { Employee, LeaveListItem } from '@/shared/api/hrm'
import { DocumentStatus } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { LoadFailed } from '@/shared/ui/states'
import { leaveDocType } from '../keys'
import { employee as person, employeeOf } from '../values'

type Props = {
  // Whose department it is about.
  employee: UseQueryResult<Employee>
  overlapping: UseQueryResult<LeaveListItem[]>
}

// ColleaguesAway is who else is away from the department over a request's days: a section of its
// aside, for who may see the department. "No one" is said only once known, never while loading or failed.
export function ColleaguesAway({ employee, overlapping }: Props) {
  const { t } = useTranslation()
  const failed = [employee, overlapping].find((q) => q.isError)
  if (failed) return <LoadFailed onRetry={() => void failed.refetch()} />
  if (!overlapping.data) return <Skeleton height={20} />
  if (overlapping.data.length === 0) return <Text>{t('hrm.leave.overlapping_none')}</Text>
  return (
    <Stack gap="xs">
      {overlapping.data.map((x) => (
        <Group key={x.id} gap="xs">
          {person.as('reference').render({ id: x.employee_id, ...employeeOf(x) }, 'detail')}
          <Text size="sm" tone="dimmed">
            {`${formatDate(x.start_date)} – ${formatDate(x.end_date)}`}
          </Text>
          <DocumentStatus docType={leaveDocType} status={x.status} brief />
        </Group>
      ))}
    </Stack>
  )
}
