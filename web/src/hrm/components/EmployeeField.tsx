import { IconUserStar } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { api, unwrap } from '@/shared/api/hrm'
import { RemoteFilter, RemoteSelect, RemoteSelectField } from '@/shared/ui/form'
import { idFilter, type FilterBar } from '@/shared/url/listParams'
import { hrmKeys } from '../keys'
import { employee } from '../values'

type Who = {
  // Also offer employees who have left, e.g. to recover an overpayment.
  withTerminated?: boolean
  // Picking this employee's manager: leave out the employee and everyone under them.
  managerOf?: number
}

// employeeSearch finds employees by code or name among those the user can see.
function employeeSearch({ withTerminated, managerOf }: Who) {
  return {
    queryKey: (q: string) => [...hrmKeys.employees.picker(q), !!withTerminated, managerOf ?? 0],
    search: async (q: string) => {
      const page = await unwrap(
        api.GET('/hrm/employees', { params: { query: { q: q || undefined, page_size: 20, status: withTerminated ? undefined : 'active', manager_of: managerOf } } }),
      )
      return page.items.map((e) => ({ id: e.id, code: e.code, name: e.full_name }))
    },
  }
}

// EmployeeField picks an employee in a form.
export function EmployeeField({
  name,
  label,
  current,
  readOnly,
  required,
  bare,
  ...who
}: Who & {
  name: string
  label: string
  current?: { id: number; code: string; name: string }
  readOnly?: boolean
  required?: boolean
  bare?: boolean
}) {
  return (
    <RemoteSelectField
      name={name}
      label={label}
      current={current}
      readOnly={readOnly}
      required={required}
      bare={bare}
      read={current && employee.as('reference').render(current, 'detail')}
      {...employeeSearch(who)}
    />
  )
}

// EmployeeSelect picks an employee outside a form (a field's editor on the employee's page).
export function EmployeeSelect({
  current,
  ...props
}: Who & {
  id?: string
  label: string
  current?: { id: number; code: string; name: string }
  required?: boolean
  error?: string
  autoFocus?: boolean
  value: number | null
  onChange: (value: number | null) => void
}) {
  const { withTerminated, managerOf, ...input } = props
  return <RemoteSelect {...input} current={current} {...employeeSearch({ withTerminated, managerOf })} />
}

// ManagerFilter keeps a list to one manager's direct reports. The manager may come from the URL
// alone, so their name is read; one who has left can still have reports.
export function ManagerFilter(bound: ReturnType<FilterBar['bind']>) {
  const { t } = useTranslation()
  const id = idFilter(bound.value)
  const manager = useQuery({
    queryKey: hrmKeys.employees.detail(id ?? 0),
    queryFn: () => unwrap(api.GET('/hrm/employees/{id}', { params: { path: { id: id! } } })),
    enabled: id !== undefined,
  }).data
  return (
    <RemoteFilter
      label={t('hrm.employee.manager')}
      icon={IconUserStar}
      current={manager && { id: manager.id, code: manager.code, name: manager.full_name }}
      {...bound}
      {...employeeSearch({ withTerminated: true })}
    />
  )
}
