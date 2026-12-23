import type { Column } from '@/shared/ui/DataTable'
import type { Maybe } from '@/shared/ui/value'
import type { ValueDef } from './define'

// valueColumn is a table's column of one kind of value: the definition sets its look and layout, the
// page only says which value. role stays the column's place on a phone's card.
export function valueColumn<T, V>(def: ValueDef<V>, { value, ...column }: Omit<Column<T>, 'kind' | 'render'> & { value: (row: T) => Maybe<V> }): Column<T> {
  return { ...column, kind: def.kind, render: (row) => def.render(value(row), 'cell') }
}
