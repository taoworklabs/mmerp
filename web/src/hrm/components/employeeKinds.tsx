import { defineKind, type EditorProps } from '@/shared/detail'
import { EmployeeSelect } from './EmployeeField'

type Id = number | null | undefined

function EmployeeEditor({ id, label, value, onChange, error, required, options, autoFocus }: EditorProps<Id>) {
  return (
    <EmployeeSelect
      id={id}
      label={label}
      required={required}
      error={error}
      autoFocus={autoFocus}
      current={options.current as { id: number; code: string; name: string } | undefined}
      managerOf={options.managerOf as number | undefined}
      value={value ?? null}
      onChange={onChange}
    />
  )
}

// employeeKind picks an employee by code or name; current is the stored one, shown before a search.
export const employeeKind = <V extends Id>(o: { current?: { id: number; code: string; name: string }; managerOf?: number }) =>
  defineKind<V>({ display: (v) => String(v), Editor: EmployeeEditor as never, options: o, width: 420 })
