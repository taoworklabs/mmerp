import { Combobox, Text, useDebouncedValue } from '@mmerp/ui'
import type { Icon as TablerIcon } from '@tabler/icons-react'
import { keepPreviousData, useQuery, type QueryKey } from '@tanstack/react-query'
import { useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { FilterChip } from './FilterChip'
import { SelectField, useClearing, type Option } from './fields'

export type RemoteRow = { id: number; code: string; name: string }

// One label per record everywhere in the select; a label that changes makes Select rewrite
// its search text, which re-queries and flickers.
export const rowLabel = (r: RemoteRow) => (r.code ? `${r.code} · ${r.name}` : r.name)

// remoteOptions lists the found rows, with the kept ones (the chosen value) first when the
// search did not return them, so the field never loses the label of its value.
export function remoteOptions(rows: RemoteRow[], keep: (RemoteRow | undefined)[]): Option[] {
  const seen = new Set(rows.map((r) => r.id))
  const kept: RemoteRow[] = []
  for (const r of keep) {
    if (!r || seen.has(r.id)) continue
    seen.add(r.id)
    kept.push(r)
  }
  return [...kept, ...rows].map((r) => ({ value: String(r.id), label: rowLabel(r) }))
}

// RemoteSelectField picks a record searched on the server: a page of 20 per debounced search,
// labelled "code · name". `current` is the saved value, shown before any search.
export function RemoteSelectField<T extends RemoteRow>({
  name,
  label,
  queryKey,
  search,
  current,
  readOnly,
  required,
  bare,
  error,
  onPicked,
  meta,
  read,
}: {
  name: string
  label: string
  queryKey: (q: string) => QueryKey
  // Returns at most 20 rows matching q (all rows when q is empty).
  search: (q: string) => Promise<T[]>
  current?: RemoteRow
  readOnly?: boolean
  required?: boolean
  bare?: boolean
  error?: string
  // previous is the id held before this pick (a string, as the form holds it).
  onPicked?: (row: T, previous: string | null) => void
  // A line under the option's label that tells like records apart (the unit and price of an item).
  meta?: (row: T) => ReactNode
  // How `current` reads on a document no longer edited.
  read?: ReactNode
}) {
  const { t } = useTranslation()
  const [text, setText] = useState('')
  const [q] = useDebouncedValue(text, 300)
  // Every record picked in this form keeps its label, so undoing back to one still shows it.
  const [picked, setPicked] = useState<T[]>([])
  // The last results stay while the next search runs: an emptied list would drop the option
  // highlighted with the arrow keys before Enter picks it.
  const found = useQuery({ queryKey: queryKey(q), queryFn: () => search(q), enabled: !readOnly, placeholderData: keepPreviousData })
  const rows = found.data ?? []
  const options = remoteOptions(rows, [...picked, current])
  return (
    <SelectField
      name={name}
      label={label}
      data={options}
      clearable={!required}
      required={required}
      readOnly={readOnly}
      bare={bare}
      error={error}
      read={read}
      loading={found.isFetching}
      nothingFound={found.isError ? t('shared.form.search_failed') : t('shared.form.nothing_found')}
      renderOption={
        meta &&
        ((o) => {
          const row = rows.find((r) => String(r.id) === o.value)
          return (
            <div>
              <Text size="sm">{o.label}</Text>
              {row && (
                <Text size="xs" tone="dimmed">
                  {meta(row)}
                </Text>
              )}
            </div>
          )
        })
      }
      // Select puts the chosen option's label into the search box; that is not a search.
      onSearch={(s) => setText(options.some((o) => o.label === s) ? '' : s)}
      onChange={(v, previous) => {
        const row = rows.find((r) => String(r.id) === v)
        if (!row) return
        setPicked((p) => [row, ...p.filter((r) => r.id !== row.id)])
        onPicked?.(row, previous)
      }}
    />
  )
}

// RemoteSelect is RemoteSelectField as a plain input, for a record's field editor.
export function RemoteSelect<T extends RemoteRow>({
  id,
  label,
  queryKey,
  search,
  current,
  required,
  error,
  autoFocus,
  value,
  onChange,
}: {
  id?: string
  label: string
  queryKey: (q: string) => QueryKey
  search: (q: string) => Promise<T[]>
  current?: RemoteRow
  required?: boolean
  error?: string
  autoFocus?: boolean
  value: number | null
  onChange: (value: number | null) => void
}) {
  const { t } = useTranslation()
  const [text, setText] = useState('')
  const [q] = useDebouncedValue(text, 300)
  const [picked, setPicked] = useState<T>()
  const found = useQuery({ queryKey: queryKey(q), queryFn: () => search(q), placeholderData: keepPreviousData })
  const rows = found.data ?? []
  const options = remoteOptions(rows, [picked, current])
  const clearing = useClearing(!required, label)
  return (
    <Combobox
      id={id}
      label={label}
      required={required}
      error={error}
      autoFocus={autoFocus}
      data={options}
      value={value === null ? null : String(value)}
      nothingFound={found.isError ? t('shared.form.search_failed') : t('shared.form.nothing_found')}
      {...clearing}
      onSearchChange={(s) => setText(options.some((o) => o.label === s) ? '' : s)}
      onChange={(v) => {
        setPicked(rows.find((r) => String(r.id) === v))
        onChange(v ? Number(v) : null)
      }}
    />
  )
}

// RemoteFilter is RemoteSelectField as a filter chip: the chip's search box queries the server.
// readOnly keeps the chip to `current` alone, for a user who may not search the records.
export function RemoteFilter<T extends RemoteRow>({
  label,
  icon,
  queryKey,
  search,
  current,
  value,
  onChange,
  readOnly,
}: {
  label: string
  icon: TablerIcon
  queryKey: (q: string) => QueryKey
  search: (q: string) => Promise<T[]>
  current?: RemoteRow
  value: string | null
  onChange: (value: string | null) => void
  readOnly?: boolean
}) {
  const [text, setText] = useState('')
  const [q] = useDebouncedValue(text, 300)
  const [picked, setPicked] = useState<T>()
  const found = useQuery({ queryKey: queryKey(q), queryFn: () => search(q), enabled: !readOnly, placeholderData: keepPreviousData })
  const rows = readOnly ? [] : (found.data ?? [])
  return (
    <FilterChip
      label={label}
      icon={icon}
      data={remoteOptions(rows, [picked, current])}
      value={value}
      onChange={(v) => {
        setPicked(rows.find((r) => String(r.id) === v))
        onChange(v)
      }}
      clearable={!readOnly}
      searchable={!readOnly}
      onSearch={setText}
    />
  )
}
