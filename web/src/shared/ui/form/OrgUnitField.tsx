import { Combobox, Group } from '@mmerp/ui'
import { IconSitemap } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import type * as React from 'react'
import { useController, useFormContext } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type OrgUnit } from '@/shared/api/core'
import { OrgUnitIcon, OrgUnitName } from '../OrgUnitName'
import { ReadValue, useDocumentForms } from './DocumentForms'
import { FilterChip } from './FilterChip'
import { fieldId } from './Form'
import { useClearing, useNothingFound, type Option } from './fields'

// Without a permission it lists the whole tree (administrators only).
type Scope = { product?: string; permission?: string }

// orgUnitOptions orders the tree depth-first; depth drives the indent in lists.
export function orgUnitOptions(units: OrgUnit[]): (Option & { depth: number })[] {
  const ids = new Set(units.map((u) => u.id))
  const children = new Map<number | null, OrgUnit[]>()
  for (const u of units) {
    // A unit whose parent is out of scope is shown as a root.
    const parent = u.parent_id !== null && ids.has(u.parent_id) ? u.parent_id : null
    children.set(parent, [...(children.get(parent) ?? []), u])
  }
  const out: (Option & { depth: number })[] = []
  const walk = (parent: number | null, depth: number) => {
    for (const u of children.get(parent) ?? []) {
      out.push({ value: String(u.id), label: u.name, depth })
      walk(u.id, depth + 1)
    }
  }
  walk(null, 0)
  return out
}

// The indent shows only in the dropdown, never in the chosen value.
function useTreeSelect(units: OrgUnit[]) {
  const options = orgUnitOptions(units)
  const byId = new Map(units.map((u) => [String(u.id), u]))
  const byValue = new Map(options.map((o) => [o.value, { depth: o.depth, unit: byId.get(o.value) }]))
  return {
    data: options.map(({ value, label }) => ({ value, label })),
    unitOf: (value: string | null) => (value ? byId.get(value) : undefined),
    renderOption: (option: Option) => {
      const row = byValue.get(option.value)
      return row?.unit ? <OrgUnitName unit={row.unit} depth={row.depth} iconSize={20} /> : option.label
    },
  }
}

// orgUnitKeys: every org-unit list, whole or scoped, sits under all(); invalidate that after a tree write.
export const orgUnitKeys = {
  all: () => ['core', 'org-units'] as const,
  list: (scope: Scope) => ['core', 'org-units', scope] as const,
}

export function useOrgUnits({ product, permission }: Scope) {
  return useQuery({
    queryKey: orgUnitKeys.list({ product, permission }),
    queryFn: async () => (await unwrap(api.GET('/org-units', { params: { query: { product, permission } } }))) ?? [],
  })
}

type FilterProps = Scope & { label: string; value: string | null; onChange: (v: string | null) => void }

// OrgUnitFilter is the org-unit chip of a list's filter bar: the tree, limited to the units where
// the user has the permission, with a search.
export function OrgUnitFilter({ product, permission, label, value, onChange }: FilterProps) {
  const { data = [] } = useOrgUnits({ product, permission })
  const tree = useTreeSelect(data)
  return (
    <FilterChip
      label={label}
      icon={IconSitemap}
      data={tree.data}
      value={value}
      onChange={onChange}
      searchable
      renderOption={tree.renderOption}
    />
  )
}

type SelectProps = Scope & {
  id?: string
  label: string
  required?: boolean
  clearable?: boolean
  readOnly?: boolean
  autoFocus?: boolean
  error?: string
  value: string | null
  onChange: (value: string | null) => void
  onBlur?: () => void
  ref?: React.Ref<HTMLInputElement>
}

// OrgUnitSelect is the tree, limited to the units where the user has the permission, as a plain
// input: the form's OrgUnitField and a record's field editor both use it.
export function OrgUnitSelect({ product, permission, label, required, clearable, readOnly, error, ...input }: SelectProps) {
  const { data = [] } = useOrgUnits({ product, permission })
  const tree = useTreeSelect(data)
  const chosen = tree.unitOf(input.value)
  const clearing = useClearing(clearable, label)
  const nothingFound = useNothingFound(tree.data)
  return (
    <Combobox
      {...input}
      data={tree.data}
      renderOption={tree.renderOption}
      // The chosen unit keeps the kind icon it has in the list.
      leftSection={chosen && <OrgUnitIcon kind={chosen.kind} size={20} />}
      label={label}
      required={required && !readOnly}
      error={error}
      nothingFound={nothingFound}
      {...clearing}
      readOnly={readOnly}
    />
  )
}

// OrgUnitValue is a read-only unit on a document's page: its kind icon and name as text.
function OrgUnitValue({ id, label, error, product, permission, value }: Scope & { id: string; label: string; error?: string; value: string | null }) {
  const { data = [] } = useOrgUnits({ product, permission })
  const unit = useTreeSelect(data).unitOf(value)
  return (
    <ReadValue id={id} label={label} error={error}>
      {unit && (
        <Group gap="xs" wrap={false} render={<span />}>
          <OrgUnitIcon kind={unit.kind} size={20} />
          {unit.name}
        </Group>
      )}
    </ReadValue>
  )
}

// OrgUnitField is OrgUnitSelect in a form.
export function OrgUnitField({
  name,
  label,
  required,
  product,
  permission,
  clearable,
  readOnly,
  error,
}: Scope & { name: string; label: string; required?: boolean; clearable?: boolean; readOnly?: boolean; error?: string }) {
  const { t } = useTranslation()
  const { control } = useFormContext()
  const { field, fieldState } = useController({ name, control, rules: { required: required ? t('shared.form.required') : false } })
  const onDocument = useDocumentForms()
  if (readOnly && onDocument) return <OrgUnitValue id={fieldId(name)} label={label} error={fieldState.error?.message ?? error} product={product} permission={permission} value={field.value ?? null} />
  return (
    <OrgUnitSelect
      id={fieldId(name)}
      ref={field.ref}
      label={label}
      product={product}
      permission={permission}
      required={required}
      clearable={clearable}
      readOnly={readOnly}
      error={fieldState.error?.message ?? error}
      value={field.value ?? null}
      onChange={field.onChange}
      onBlur={field.onBlur}
    />
  )
}
