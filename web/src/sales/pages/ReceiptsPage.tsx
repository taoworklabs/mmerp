import { Button } from '@mmerp/ui'
import { IconCash, IconPlus } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type ReceiptListItem, type ReceiptSort } from '@/shared/api/sales'
import { DocumentStatusFilter, useStatusColumn, type DocStatus } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { docNumber, partner } from '@/shared/master'
import { amount, dong, valueColumn } from '@/shared/value'
import type { ListColumn } from '@/shared/ui/listView'
import { FilterChip, SearchInput } from '@/shared/ui/form'
import { useListView } from '@/shared/ui/ListView'
import { ListPage } from '@/shared/ui/page'
import { icon } from '@/shared/ui/theme'
import { useListParams } from '@/shared/url/listParams'
import { useCustomerFilter } from '../components/partyFilters'
import { useReceiptActions } from '../hooks/useSales'
import { receiptDocType, salesKeys } from '../keys'

const sorts = ['-date', 'date', '-number', 'number', '-amount', 'amount'] as const satisfies readonly ReceiptSort[]
const defaults = { filters: { q: '', customer_id: '', status: '', method: '' }, sort: '-date', sorts: [...sorts], pageSize: 50 }
const base = '/sales/receipts'
const methods = ['cash', 'bank'] as const

// ReceiptsPage lists the customer receipts the user may see.
export function ReceiptsPage() {
  const { t } = useTranslation()
  const [params, set, filterBar] = useListParams(defaults)
  const customer = useCustomerFilter(filterBar.bind('customer_id'))
  const { q, status, method } = params.filters as typeof defaults.filters
  const canCreate = useReceiptActions().data?.includes('create')
  const query = { customer: customer.id, q, status, method, sort: params.sort, page: params.page, pageSize: params.pageSize }
  const list = useQuery({
    queryKey: salesKeys.receipts.list(query),
    queryFn: () =>
      unwrap(
        api.GET('/sales/receipts', {
          params: {
            query: {
              q: q || undefined,
              status: (status || undefined) as DocStatus | undefined,
              method: (method || undefined) as (typeof methods)[number] | undefined,
              sort: params.sort as ReceiptSort,
              page: params.page,
              customer_id: customer.id,
              page_size: params.pageSize as 50,
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })

  const statusColumn = useStatusColumn<ReceiptListItem>(receiptDocType)
  const columns: ListColumn<ReceiptListItem>[] = [
    valueColumn(docNumber.as('primary'), { key: 'number', header: t('sales.doc.number'), role: 'title', sortable: true, value: (d) => ({ id: d.id, code: d.number }) }),
    { key: 'date', header: t('sales.receipt.date'), role: 'meta', kind: 'date', sortable: true, render: (d) => formatDate(d.date) },
    valueColumn(partner.as('reference'), { key: 'customer', header: t('sales.doc.customer'), role: 'meta', value: (d) => ({ id: d.customer_id, name: d.customer_name }) }),
    { key: 'method', header: t('sales.receipt.method'), role: 'meta', render: (d) => t(`sales.receipt.method_${d.method}`) },
    valueColumn(amount, { key: 'amount', header: t('sales.receipt.amount_vnd'), role: 'meta', sortable: true, value: (d) => dong(d.amount) }),
    statusColumn,
  ]
  const view = useListView('sales.receipts', columns)

  return (
    <ListPage
      title={t('sales.receipts.title')}
      description={t('sales.receipts.description')}
      action={
        canCreate && (
          <Button render={<Link to={`${base}/new`} />} leftSection={<IconPlus {...icon.button} />}>
            {t('sales.receipts.create')}
          </Button>
        )
      }
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      filters={
        <>
          <SearchInput label={t('sales.receipts.search')} placeholder={t('sales.receipts.search_hint')} value={q} onSearch={(v) => set({ filters: { q: v } })} />
          <DocumentStatusFilter docType={receiptDocType} {...filterBar.bind('status')} />
          <FilterChip
            label={t('sales.receipt.method')}
            icon={IconCash}
            data={methods.map((m) => ({ value: m, label: t(`sales.receipt.method_${m}`) }))}
            {...filterBar.bind('method')}
          />
          {customer.chip}
        </>
      }
      tools={view.tools}
      list={{
        query: list,
        table: {
          label: t('sales.receipts.title'),
          columns: view.columns,
          onResize: view.onResize,
          rowKey: (d) => d.id,
          href: (d) => `${base}/${d.id}`,
          sort: params.sort,
          onSort: (sort) => set({ sort }),
        },
        empty: { title: t('sales.receipts.empty'), description: t('sales.receipts.empty_description') },
        noResults: t('sales.common.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    />
  )
}
