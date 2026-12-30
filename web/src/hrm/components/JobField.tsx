import { useTranslation } from 'react-i18next'
import type { MyJob } from '@/shared/api/hrm'
import { SelectField } from '@/shared/ui/form'

export const jobOptions = (jobs: MyJob[]) => jobs.map((j) => ({ value: String(j.employee_id), label: `${j.legal_entity_name} · ${j.code}` }))

// JobField asks which of the user's own jobs a request is for.
export function JobField({ jobs }: { jobs: MyJob[] }) {
  const { t } = useTranslation()
  return <SelectField name="employee_id" label={t('hrm.me.job')} required data={jobOptions(jobs)} />
}
