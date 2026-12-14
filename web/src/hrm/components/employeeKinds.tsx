import { defineKind, type EditorProps } from '@/shared/detail'
import { OrgUnitSelect } from '@/shared/ui/form'
import { EmployeeSelect } from './EmployeeField'

type Id = number | null | undefined

function OrgUnitEditor({ id, label, value, onChange, error, required, options }: EditorProps<Id>) {
  return (
    <OrgUnitSelect
      id={id}
      label={label}
      required={required}
      error={error}
      autoFocus
      product={options.product as string}
      permission={options.permission as string}
      value={value === null || value === undefined ? null : String(value)}
      onChange={(v) => onChange(v ? Number(v) : null)}
    />
  )
}

function EmployeeEditor({ id, label, value, onChange, error, required, options }: EditorProps<Id>) {
  return (
    <EmployeeSelect
      id={id}
      label={label}
      required={required}
      error={error}
      autoFocus
      current={options.current as { id: number; code: string; name: string } | undefined}
      managerOf={options.managerOf as number | undefined}
      value={value ?? null}
      onChange={onChange}
    />
  )
}

// orgUnitKind edits a unit among those where the user holds permission; the page shows its name.
export const orgUnitKind = <V extends Id>(o: { product: string; permission: string }) =>
  defineKind<V>({ display: (v) => String(v), Editor: OrgUnitEditor as never, options: o, width: 420 })

// employeeKind picks an employee by code or name; current is the stored one, shown before a search.
export const employeeKind = <V extends Id>(o: { current?: { id: number; code: string; name: string }; managerOf?: number }) =>
  defineKind<V>({ display: (v) => String(v), Editor: EmployeeEditor as never, options: o, width: 420 })
