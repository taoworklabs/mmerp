import { Button } from '@mmerp/ui'
import { IconBuildingSkyscraper, IconPlus } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type JournalEntryListItem, type JournalEntrySort } from '@/shared/api/accounting'
import { DocumentStatusFilter, useStatusColumn, type DocStatus } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { docNumber, orgUnit } from '@/shared/master'
import { FilterChip, SearchInput, useLegalEntities } from '@/shared/ui/form'
import { useListView } from '@/shared/ui/ListView'
import type { ListColumn } from '@/shared/ui/listView'
import { ListPage } from '@/shared/ui/page'
import { icon } from '@/shared/ui/theme'
import { useListParams } from '@/shared/url/listParams'
import { amount, dong, valueColumn } from '@/shared/value'
import { legalEntityOf, useJournalEntryActions } from '../hooks/useAccounting'
import { accountingKeys, journalEntryDocType } from '../keys'

const sorts = ['-date', 'date', '-number', 'number'] as const satisfies readonly JournalEntrySort[]
const defaults = { filters: { q: '', status: '', legal_entity: '' }, sort: '-date', sorts: [...sorts], pageSize: 50 }
const base = '/accounting/journal-entries'

// JournalEntriesPage lists the manual journal entries the user may see.
export function JournalEntriesPage() {
  const { t } = useTranslation()
  const canCreate = useJournalEntryActions().data?.includes('create') ?? false
  const entities = useLegalEntities({ product: 'accounting', permission: 'accounting.view' }).options
  const [params, set, filterBar] = useListParams(defaults)
  const { q, status, legal_entity } = params.filters as typeof defaults.filters
  const query = { q, status, legal_entity, sort: params.sort, page: params.page, pageSize: params.pageSize }
  const list = useQuery({
    queryKey: accountingKeys.entries.list(query),
    queryFn: () =>
      unwrap(
        api.GET('/accounting/journal-entries', {
          params: {
            query: {
              q: q || undefined,
              status: (status || undefined) as DocStatus | undefined,
              legal_entity_id: Number(legal_entity) || undefined,
              sort: params.sort as JournalEntrySort,
              page: params.page,
              page_size: params.pageSize as 50,
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })

  const statusColumn = useStatusColumn<JournalEntryListItem>(journalEntryDocType)
  const columns: ListColumn<JournalEntryListItem>[] = [
    valueColumn(docNumber.as('primary'), { key: 'number', header: t('accounting.entry.number'), role: 'title', sortable: true, value: (d) => ({ id: d.id, code: d.number }) }),
    { key: 'date', header: t('accounting.entry.date'), role: 'meta', kind: 'date', sortable: true, render: (d) => formatDate(d.date) },
    { key: 'description', header: t('accounting.entry.description'), role: 'meta', render: (d) => d.description },
    valueColumn(orgUnit.as('reference'), { key: 'legal_entity', header: t('accounting.common.legal_entity'), role: 'hidden', value: (d) => legalEntityOf(entities, d.legal_entity_id) }),
    valueColumn(amount, { key: 'total', header: t('accounting.entry.total'), role: 'meta', value: (d) => dong(d.total) }),
    statusColumn,
  ]
  const view = useListView('accounting.journal_entries', columns)

  return (
    <ListPage
      title={t('accounting.entries.title')}
      description={t('accounting.entries.description')}
      action={
        canCreate && (
          <Button render={<Link to={`${base}/new`} />} leftSection={<IconPlus {...icon.button} />}>
            {t('accounting.entries.create')}
          </Button>
        )
      }
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      filters={
        <>
          <SearchInput label={t('accounting.entries.search')} placeholder={t('accounting.entries.search_hint')} value={q} onSearch={(v) => set({ filters: { q: v } })} />
          <DocumentStatusFilter docType={journalEntryDocType} {...filterBar.bind('status')} />
          {entities.length > 1 && <FilterChip label={t('accounting.common.legal_entity')} icon={IconBuildingSkyscraper} data={entities} {...filterBar.bind('legal_entity')} />}
        </>
      }
      tools={view.tools}
      list={{
        query: list,
        table: {
          label: t('accounting.entries.title'),
          columns: view.columns,
          onResize: view.onResize,
          rowKey: (d) => d.id,
          href: (d) => `${base}/${d.id}`,
          sort: params.sort,
          onSort: (sort) => set({ sort }),
        },
        empty: { title: t('accounting.entries.empty'), description: t('accounting.entries.empty_description') },
        noResults: t('accounting.common.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    />
  )
}
