import { Text } from '@mmerp/ui'
import type { UseQueryResult } from '@tanstack/react-query'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { QueryView } from '@/shared/ui/QueryView'

// How many related records a section shows.
const latest = 5

type Props<T> = {
  // The list query, asked for the latest few; its total counts them all.
  query: UseQueryResult<{ items: T[]; total: number }>
  label: string
  columns: Column<T>[]
  rowKey: (row: T) => number
  href: (row: T) => string
  empty: string
}

// LatestList is a record section's content: the latest related records, each opening its page;
// the section's "Xem tất cả" leads to the rest.
export function LatestList<T>({ query, label, columns, rowKey, href, empty }: Props<T>) {
  // Narrower than a list page: only the columns a row keeps as a card.
  const shown = columns.filter((c) => c.role !== 'hidden')
  return (
    <QueryView
      query={query}
      select={(d) => d.items.slice(0, latest)}
      empty={
        <Text size="sm" tone="dimmed">
          {empty}
        </Text>
      }
    >
      {(rows) => <DataTable label={label} columns={shown} rows={rows} rowKey={rowKey} href={href} />}
    </QueryView>
  )
}
