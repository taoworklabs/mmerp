import { useMatch, useSearchParams } from 'react-router'
import { useSelfJobs } from './useLeave'

// useJobsToFileFor is whom a new request may be for: in the personal space, or without the right to
// file for others, one of the user's own jobs when they have several.
export function useJobsToFileFor() {
  const personal = useMatch('/me/*') != null
  const jobs = useSelfJobs().data ?? []
  const asked = Number(useSearchParams()[0].get('job'))
  return (others: boolean) =>
    jobs.length > 1 && (personal || !others) ? { chooseEmployee: false, jobs, job: jobs.find((j) => j.employee_id === asked)?.employee_id } : { chooseEmployee: others }
}
