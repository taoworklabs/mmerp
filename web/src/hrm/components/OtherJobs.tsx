import { Anchor, RecordLink, Stack, Text } from '@mmerp/ui'
import { IconBriefcase } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import type { Employee } from '@/shared/api/hrm'
import { formatDate } from '@/shared/i18n'
import { icon } from '@/shared/ui/theme'

// OtherJobs are the jobs the person has, or had, at other legal entities at the same time; those the
// reader may not open are only counted.
export function OtherJobs({ employee: e }: { employee: Employee }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      {e.jobs.map((j) => (
        <RecordLink
          key={j.id}
          leading={<IconBriefcase {...icon.text} aria-hidden />}
          title={<Anchor render={<Link to={`/hrm/employees/${j.id}`} />}>{j.code}</Anchor>}
          meta={`${j.legal_entity_name} · ${
            j.termination_date
              ? t('hrm.employee.job_until', { from: formatDate(j.hire_date), to: formatDate(j.termination_date) })
              : t('hrm.employee.job_since', { from: formatDate(j.hire_date) })
          }`}
        />
      ))}
      {e.hidden_jobs > 0 && (
        <Text size="sm" tone="dimmed">
          {t('hrm.employee.hidden_jobs', { count: e.hidden_jobs })}
        </Text>
      )}
    </Stack>
  )
}
