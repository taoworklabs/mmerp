import { breakpoint, Button, FilterBar, Page as KitPage, PagingBar as KitPagingBar, useMediaQuery } from '@mmerp/ui'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { formatNumber } from '@/shared/i18n'
import { pageSizes } from '@/shared/url/listParams'
import { DataTable, type DataTableProps } from '../DataTable'
import { ContentSkeleton, EmptyState, ErrorState } from '../states'
import classes from './ListPage.module.css'
import { listState, type ListQuery } from './listState'
import { MoreFilters, type MoreFilter } from './MoreFilters'
import { PageHeader, type PageHeaderProps } from './Page'

export type Paging = { page: number; pageSize: number; total: number; onPage: (page: number) => void; onPageSize: (size: number) => void }

// A list's rows: the query result, the table to show them in, the texts of its two empty states and its paging.
export type ListBody<T> = {
  query: ListQuery<T> & { error: unknown; refetch: () => unknown }
  table: Omit<DataTableProps<T>, 'rows'>
  empty: { title: string; description?: string }
  noResults: string
  paging?: Omit<Paging, 'total'>
}

// ListPage: title and the create button, optional view tabs on the header's rule, a filter bar, the table, then paging. The filter bar's
// chips wrap onto more lines when they do not fit; tools (saved views, columns) sit at its right end
// from 1024px; bulk, while rows are selected, takes the whole bar's place. From 1024px the page fills
// the window and only its content scrolls, the table in a section of its own under the header's. Given list, it shows loading, error, empty or the table and pages it;
// children (an alert above the table, a side panel, a modal) come first.
export function ListPage<T>({
  action,
  tabs,
  filters,
  moreFilters,
  tools,
  bulk,
  list,
  onClearFilters,
  children,
  ...header
}: Omit<PageHeaderProps, 'actions' | 'leading'> & {
  action?: ReactNode
  // Ways to view the same list (tree, table): a Tabs element holding only its list, set on the header's rule.
  tabs?: ReactNode
  filters?: ReactNode
  // Filters asked for less often, behind "+ Bộ lọc" at the bar's end, which then also clears them all.
  moreFilters?: MoreFilter[]
  // Given while any filter is set: a "Clear filters" button ends the bar.
  onClearFilters?: () => void
  tools?: ReactNode
  bulk?: ReactNode
  list?: ListBody<T>
  children?: ReactNode
}) {
  const { t } = useTranslation()
  const wide = useMediaQuery(`(min-width: ${breakpoint.md})`, true)
  return (
    <KitPage
      variant="list"
      header={<PageHeader {...header} actions={action} tabs={tabs} />}
      filters={
        (filters || (wide && (tools || bulk))) && (
          <FilterBar
            label={t('shared.list.filters')}
            tools={tools}
            bulk={bulk}
            filters={
              <>
                {filters}
                {moreFilters && <MoreFilters filters={moreFilters} onClear={onClearFilters} />}
                {!moreFilters && onClearFilters && (
                  <Button variant="subtle" tone="neutral" data-quiet="" onClick={onClearFilters}>
                    {t('shared.list.clear_filters')}
                  </Button>
                )}
              </>
            }
          />
        )
      }
      footer={list?.paging && !!list.query.data?.total && <PagingBar {...list.paging} total={list.query.data.total} />}
    >
      <div className={classes.content}>
        {children}
        {list && <ListContent list={list} onClearFilters={onClearFilters} />}
      </div>
    </KitPage>
  )
}

function ListContent<T>({ list, onClearFilters }: { list: ListBody<T>; onClearFilters?: () => void }) {
  const { t } = useTranslation()
  const { query } = list
  switch (listState(query, !!onClearFilters)) {
    case 'loading':
      return <ContentSkeleton />
    case 'error':
      return <ErrorState queries={[query]} />
    case 'empty':
      return <EmptyState {...list.empty} />
    case 'no_results':
      return (
        <EmptyState
          title={list.noResults}
          action={
            <Button variant="default" onClick={onClearFilters}>
              {t('shared.list.clear_filters')}
            </Button>
          }
        />
      )
    case 'rows':
      return <DataTable {...list.table} rows={query.data?.items ?? []} />
  }
}

// PagingBar is a list's paging under its table: a list page's, or a record tab's.
export function PagingBar({ page, pageSize, total, onPage, onPageSize }: Paging) {
  const { t } = useTranslation()
  return (
    <KitPagingBar
      total={total}
      page={page}
      pageSize={pageSize}
      pageSizes={pageSizes}
      onPage={onPage}
      onPageSize={onPageSize}
      totalText={t('shared.list.total', { total: formatNumber(total) })}
      pageSizeText={(n) => t('shared.list.per_page', { n })}
      pageSizeLabel={t('shared.list.page_size')}
      labels={{ previous: t('shared.list.previous'), next: t('shared.list.next'), page: (p) => t('shared.list.page', { page: p }) }}
      navigationLabel={t('shared.list.paging')}
    />
  )
}
