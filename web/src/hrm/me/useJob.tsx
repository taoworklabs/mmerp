import { IconBriefcase } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'
import { FilterChip } from '@/shared/ui/form'
import { jobOptions } from '../components/JobField'
import { useSelfJobs } from '../hooks/useLeave'

// useJob is which of the user's jobs a page of the personal space shows, kept on the URL, and the
// chooser, for who has several. Without a choice it is the first.
export function useJob(): { job: number | undefined; chooser: ReactNode } {
  const { t } = useTranslation()
  const [params, setParams] = useSearchParams()
  const jobs = useSelfJobs().data ?? []
  const asked = Number(params.get('job'))
  const job = jobs.some((j) => j.employee_id === asked) ? asked : undefined
  const choose = (v: string | null) => {
    const next = new URLSearchParams(params)
    if (v) next.set('job', v)
    setParams(next, { replace: true })
  }
  return {
    job,
    chooser: jobs.length > 1 && (
      <FilterChip label={t('hrm.me.job')} icon={IconBriefcase} data={jobOptions(jobs)} value={String(job ?? jobs[0]!.employee_id)} onChange={choose} clearable={false} />
    ),
  }
}
