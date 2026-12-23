import { IconCalendarEvent } from '@tabler/icons-react'
import type { TFunction } from 'i18next'
import type { EmployeeListItem } from '@/shared/api/hrm'
import { formatDate } from '@/shared/i18n'
import type { StateData } from '@/shared/ui/value'
import { defineEntity, defineState } from '@/shared/value'
import { EmployeeLink } from './components/EmployeeLink'

type EmployeeState = EmployeeListItem['status']

export const employee = defineEntity({ identity: 'name-first', nature: 'person', link: EmployeeLink })

export const employeeState = defineState<EmployeeState>({
  active: { label: 'hrm.employee.status.active', tone: 'success' },
  terminated: { label: 'hrm.employee.status.terminated', tone: 'neutral' },
})

// employeeStateOf warns of who is about to leave. The API sends the last day of someone still here
// only to who may know of it, so its being there is the permission.
export function employeeStateOf(t: TFunction, e: Pick<EmployeeListItem, 'status' | 'termination_date'>): StateData<EmployeeState> {
  if (e.status !== 'active' || !e.termination_date) return { state: e.status }
  return { state: e.status, notice: { severity: 'warning', icon: IconCalendarEvent, text: t('hrm.employee.status.leaving', { date: formatDate(e.termination_date) }) } }
}
