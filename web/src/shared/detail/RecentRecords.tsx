import { Anchor, Panel, RecordLink, Skeleton, Stack } from '@mmerp/ui'
import type { UseQueryResult } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { SeeAll } from '@/shared/ui/page'

// How many related records the aside lists.
const shown = 3

export type RecentRow = {
  key: number
  href: string
  // What names the record: a document's number.
  title: string
  badge?: ReactNode
  meta?: ReactNode
  value?: ReactNode
}

type Props<T> = {
  title: string
  // Where "Xem tất cả" leads: the module's list filtered to the record, or the record's own tab.
  seeAll: { to: string } | { tab: string }
  // The list query, newest first.
  query: UseQueryResult<{ items: T[] }>
  row: (item: T) => RecentRow
}

// RecentRecords is a digest in a record's aside: its latest three related records (orders), each
// opening its page. With none, or none the user may read, it leaves no trace; the tab or list it
// leads to says why.
export function RecentRecords<T>({ title, seeAll, query, row }: Props<T>) {
  if (query.isError) return null
  if (query.isPending)
    return (
      <Panel plain title={title}>
        <Stack gap="sm">
          {Array.from({ length: shown }, (_, i) => (
            <Skeleton key={i} height={36} />
          ))}
        </Stack>
      </Panel>
    )
  const rows = query.data.items.slice(0, shown).map(row)
  if (!rows.length) return null
  return (
    <Panel plain title={title} actions={<SeeAll {...seeAll} />}>
      <Stack gap="md" role="list" aria-label={title}>
        {rows.map((r) => (
          <div key={r.key} role="listitem">
            <RecordLink title={<Anchor render={<Link to={r.href} />}>{r.title}</Anchor>} badge={r.badge} meta={r.meta} value={r.value} />
          </div>
        ))}
      </Stack>
    </Panel>
  )
}
