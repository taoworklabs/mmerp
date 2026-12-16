import { useState } from 'react'
import { api, unwrap, type Employee } from '@/shared/api/hrm'
import { useInvalidateRecord } from '@/shared/area'
import { employeeDocType } from '../keys'
import { editModel, useEmployeeGroups, type EmployeeEdit } from './employeeFields'

// useEmployeeFields is the adapter of the employee's page: the values it shows, who may edit which,
// and how they are saved. A profile field goes by PATCH, the attendance fields by their own PUT,
// each on the version shown, then the employee and its activity are refreshed.
export function useEmployeeFields(e: Employee) {
  const invalidate = useInvalidateRecord()
  // "Hiện tất cả": every sensitive value with one, each an audited read of its own.
  const [all, setAll] = useState(false)
  const can = (a: string) => e.allowed_actions.includes(a)
  const canSensitive = can('view_sensitive')
  const refresh = () => invalidate(employeeDocType, e.id)

  async function save(patch: Partial<EmployeeEdit>) {
    if ('shift_type_id' in patch || 'attendance_code' in patch) {
      const body = {
        shift_type_id: 'shift_type_id' in patch ? (patch.shift_type_id ?? null) : (e.shift_type_id ?? null),
        attendance_code: 'attendance_code' in patch ? (patch.attendance_code ?? null) : (e.attendance_code ?? null),
        version: e.version,
      }
      await unwrap(api.PUT('/hrm/employees/{id}/attendance', { params: { path: { id: e.id } }, body }))
    } else {
      await unwrap(api.PATCH('/hrm/employees/{id}', { params: { path: { id: e.id } }, body: { ...patch, version: e.version } }))
    }
    // A saved value is masked again, like after any change.
    setAll(false)
    await refresh()
  }

  const groups = useEmployeeGroups(e, {
    edit: can('edit') ? 'editable' : 'readonly',
    attendance: can('edit_attendance') ? 'editable' : 'readonly',
    // Without the right to see them, the papers are left out rather than shown as forbidden.
    sensitive: !canSensitive ? 'hidden' : can('edit') ? 'editable' : 'readonly',
    canSensitive,
    all,
    setAll,
    refresh,
  })
  return { model: editModel(e), save, reload: refresh, groups }
}
