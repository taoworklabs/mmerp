import { useQuery } from '@tanstack/react-query'
import { api, unwrap } from '@/shared/api/hrm'
import { hrmKeys } from '../keys'

export function useJobTitles() {
  return useQuery({ queryKey: hrmKeys.jobTitles(), queryFn: async () => (await unwrap(api.GET('/hrm/job-titles'))) ?? [] })
}
