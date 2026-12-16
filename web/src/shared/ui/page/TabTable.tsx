import { Stack } from '@mmerp/ui'
import type { UseQueryResult } from '@tanstack/react-query'
import { DataTable, type DataTableProps } from '../DataTable'
import { QueryView } from '../QueryView'
import { EmptyState } from '../states'
import { PagingBar, type Paging } from './ListPage'

// TabTable is a record tab holding a whole list of related records (a customer's orders): the
// full table, paged like a list page, each row opening its page.
export function TabTable<T>({
  query,
  table,
  empty,
  paging,
}: {
  query: UseQueryResult<{ items: T[]; total: number }>
  table: Omit<DataTableProps<T>, 'rows'>
  empty: { title: string; description?: string }
  paging: Omit<Paging, 'total'>
}) {
  return (
    <QueryView query={query} select={(d) => (d.items.length ? d : null)} empty={<EmptyState {...empty} />}>
      {(d) => d && (
        <Stack gap="md">
          <DataTable {...table} rows={d.items} />
          <PagingBar {...paging} total={d.total} />
        </Stack>
      )}
    </QueryView>
  )
}
