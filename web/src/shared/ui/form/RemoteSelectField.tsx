import { Combobox, useDebouncedValue } from '@mmerp/ui'
import type { Icon as TablerIcon } from '@tabler/icons-react'
import { keepPreviousData, useQuery, type QueryKey } from '@tanstack/react-query'
import { useState } from 'react'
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
  onPicked?: (row: T) => void
}) {
  const [text, setText] = useState('')
  const [q] = useDebouncedValue(text, 300)
  const [picked, setPicked] = useState<T>()
  // The last results stay while the next search runs: an emptied list would drop the option
  // highlighted with the arrow keys before Enter picks it.
  const found = useQuery({ queryKey: queryKey(q), queryFn: () => search(q), enabled: !readOnly, placeholderData: keepPreviousData })
  const rows = found.data ?? []
  const options = remoteOptions(rows, [picked, current])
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
      // Select puts the chosen option's label into the search box; that is not a search.
      onSearch={(s) => setText(options.some((o) => o.label === s) ? '' : s)}
      onChange={(v) => {
        const row = rows.find((r) => String(r.id) === v)
        if (!row) return
        setPicked(row)
        onPicked?.(row)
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
      nothingFound="—"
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
