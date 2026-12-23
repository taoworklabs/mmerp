import { useQuery, useQueryClient } from '@tanstack/react-query'
import { api, unwrap } from '@/shared/api/hrm'
import { hrmKeys } from '../keys'

export function usePolicy() {
  return useQuery({ queryKey: hrmKeys.policy.current(), queryFn: () => unwrap(api.GET('/hrm/policy')) })
}

// usePolicyChanged refreshes the policy and the payrolls, which say what they wait for.
export function usePolicyChanged() {
  const qc = useQueryClient()
  return () => Promise.all([qc.invalidateQueries({ queryKey: hrmKeys.policy.all() }), qc.invalidateQueries({ queryKey: hrmKeys.payrolls.all() })])
}
