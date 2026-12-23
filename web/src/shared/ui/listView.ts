import type { ListSettings } from '@/shared/api/core'
import type { Column } from './DataTable'

// A list's column; optional leaves it out until the user turns it on.
export type ListColumn<T> = Column<T> & { optional?: true }

export const listViewKeys = { one: (list: string) => ['core', 'me', 'lists', list] as const }

// Page and the side panel's record are where the user is, not what they look at; a view leaves them out.
const transient = ['page', 'peek']

// viewQuery is the part of a list's URL a saved view keeps, in a stable order so equal views compare equal.
export function viewQuery(search: URLSearchParams): string {
  const out = new URLSearchParams([...search].filter(([k]) => !transient.includes(k)))
  out.sort()
  return out.toString()
}

// shownColumns applies the user's choices to the designed columns: hidden ones go, widths apply.
// The first column names the row and always shows; choices for unknown keys are ignored.
export function shownColumns<T>(columns: ListColumn<T>[], settings: ListSettings | undefined): Column<T>[] {
  const of = new Map((settings?.columns ?? []).map((c) => [c.key, c]))
  return columns.filter((c, i) => i === 0 || !isHidden(c, settings)).map((c) => ({ ...c, width: of.get(c.key)?.width ?? c.width }))
}

// isHidden: the user's choice for the column, or how it was designed until they make one.
export function isHidden(column: ListColumn<never>, settings: ListSettings | undefined): boolean {
  return settings?.columns.find((c) => c.key === column.key)?.hidden ?? column.optional ?? false
}

// withColumn returns settings with one column's choice changed, keeping the rest.
export function withColumn(settings: ListSettings, key: string, patch: { hidden?: boolean; width?: number | null }): ListSettings {
  const columns = settings.columns.some((c) => c.key === key) ? settings.columns : [...settings.columns, { key, hidden: false, width: null }]
  return { ...settings, columns: columns.map((c) => (c.key === key ? { ...c, ...patch } : c)) }
}
