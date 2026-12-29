import { useNavigate } from 'react-router'
import { api, unwrap } from '@/shared/api/hrm'
import { useInvalidateRecord } from '@/shared/area'
import { timesheetDocType } from '../keys'

// useOwnTimesheet creates a timesheet of one person for a month and opens it. Its unit is theirs.
export function useOwnTimesheet() {
  const navigate = useNavigate()
  const invalidate = useInvalidateRecord()
  return async (employee: number, month: string) => {
    const { id } = await unwrap(api.POST('/hrm/timesheets', { body: { employee_id: employee, org_unit_id: 0, month } }))
    await invalidate(timesheetDocType, id)
    navigate(`/hrm/timesheets/${id}`)
  }
}
