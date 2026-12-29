import { useQuery } from '@tanstack/react-query'
import { api, unwrap } from '@/shared/api/hrm'
import { hrmKeys } from '../keys'

// useOpening reads a legal entity's figures from before mmerp. With the salary permission the read is
// audited, so it is not refetched on focus.
export function useOpening(id: number) {
  return useQuery({
    queryKey: hrmKeys.openings.detail(id),
    queryFn: () => unwrap(api.GET('/hrm/payroll-openings/{id}', { params: { path: { id } } })),
    refetchOnWindowFocus: false,
  })
}
