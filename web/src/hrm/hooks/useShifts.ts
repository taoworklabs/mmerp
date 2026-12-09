import { useQuery } from '@tanstack/react-query'
import { api, unwrap } from '@/shared/api/hrm'
import { hrmKeys } from '../keys'

export function useShiftTypes() {
  return useQuery({ queryKey: hrmKeys.shiftTypes(), queryFn: async () => (await unwrap(api.GET('/hrm/shift-types'))) ?? [] })
}

// useAttendance: a unit's month of shifts and punches; idle until both are chosen.
export function useAttendance(orgUnit: number | undefined, month: string) {
  return useQuery({
    queryKey: hrmKeys.attendance.month(orgUnit ?? 0, month),
    queryFn: () => unwrap(api.GET('/hrm/attendance', { params: { query: { org_unit_id: orgUnit!, month } } })),
    enabled: !!orgUnit && !!month,
  })
}
