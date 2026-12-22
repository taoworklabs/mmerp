import { useQuery } from '@tanstack/react-query'
import { api, unwrap } from '@/shared/api/hrm'
import { hrmKeys } from '../keys'

export function useTransfer(id: number) {
  return useQuery({
    queryKey: hrmKeys.transfers.detail(id),
    queryFn: () => unwrap(api.GET('/hrm/transfers/{id}', { params: { path: { id } } })),
  })
}

// useWorkHistory reads where an employee worked, the latest first.
export function useWorkHistory(employee: number) {
  return useQuery({
    queryKey: hrmKeys.employees.workHistory(employee),
    queryFn: async () => (await unwrap(api.GET('/hrm/employees/{id}/work-history', { params: { path: { id: employee } } }))) ?? [],
    enabled: employee > 0,
  })
}
