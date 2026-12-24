import { IconReceipt } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type DeliveryListItem, type DeliverySort } from '@/shared/api/sales'
import { DocumentStatusFilter, useStatusColumn, type DocStatus } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { docNumber, warehouse } from '@/shared/master'
import { valueColumn } from '@/shared/value'
import type { ListColumn } from '@/shared/ui/listView'
import { FilterChip, SearchInput } from '@/shared/ui/form'
import { useListView } from '@/shared/ui/ListView'
import { ListPage } from '@/shared/ui/page'
import { useListParams } from '@/shared/url/listParams'
import { useCustomerFilter } from '../components/partyFilters'
import { useDoc } from '../hooks/useSales'
import { deliveryDocType, salesKeys } from '../keys'

const sorts = ['-date', 'date', '-number', 'number'] as const satisfies readonly DeliverySort[]
const defaults = { filters: { q: '', customer_id: '', status: '', order_id: '' }, sort: '-date', sorts: [...sorts], pageSize: 50 }
const base = '/sales/deliveries'

// DeliveriesPage lists the deliveries the user may see; opened from an order or a customer, only theirs.
// Deliveries are made from an order, so the list has no create button.
export function DeliveriesPage() {
  const { t } = useTranslation()
  const [params, set, filterBar] = useListParams(defaults)
  const customer = useCustomerFilter(filterBar.bind('customer_id'))
  const { q, status, order_id } = params.filters as typeof defaults.filters
  const order = Number(order_id)
  const byOrder = Number.isInteger(order) && order > 0
  const orderNumber = useDoc('order', order, byOrder).data?.number
  const query = { customer: customer.id, q, status, order: order_id, sort: params.sort, page: params.page, pageSize: params.pageSize }
  const list = useQuery({
    queryKey: salesKeys.deliveries.list(query),
    queryFn: () =>
      unwrap(
        api.GET('/sales/deliveries', {
          params: {
            query: {
              q: q || undefined,
              status: (status || undefined) as DocStatus | undefined,
              order_id: byOrder ? order : undefined,
              sort: params.sort as DeliverySort,
              page: params.page,
              customer_id: customer.id,
              page_size: params.pageSize as 50,
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })

  const statusColumn = useStatusColumn<DeliveryListItem>(deliveryDocType)
  const columns: ListColumn<DeliveryListItem>[] = [
    valueColumn(docNumber.as('primary'), { key: 'number', header: t('sales.doc.number'), role: 'title', sortable: true, value: (d) => ({ id: d.id, code: d.number }) }),
    { key: 'date', header: t('sales.delivery.date'), role: 'meta', kind: 'date', sortable: true, render: (d) => formatDate(d.date) },
    valueColumn(docNumber.as('reference'), { key: 'order', header: t('sales.delivery.order'), role: 'meta', value: (d) => ({ id: d.order_id, code: d.order_number }) }),
    valueColumn(warehouse.as('reference'), { key: 'warehouse', header: t('sales.delivery.warehouse'), role: 'meta', value: (d) => ({ name: d.warehouse_name }) }),
    statusColumn,
  ]
  const view = useListView('sales.deliveries', columns)

  return (
    <ListPage
      title={t('sales.deliveries.title')}
      description={t('sales.deliveries.description')}
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      filters={
        <>
          <SearchInput label={t('sales.deliveries.search')} placeholder={t('sales.deliveries.search_hint')} value={q} onSearch={(v) => set({ filters: { q: v } })} />
          <DocumentStatusFilter docType={deliveryDocType} {...filterBar.bind('status')} />
          {/* Only set from an order's page: the chip shows it and takes it off. */}
          {byOrder && (
            <FilterChip label={t('sales.delivery.order')} icon={IconReceipt} data={[{ value: order_id, label: orderNumber ?? order_id }]} {...filterBar.bind('order_id')} />
          )}
          {customer.chip}
        </>
      }
      tools={view.tools}
      list={{
        query: list,
        table: {
          label: t('sales.deliveries.title'),
          columns: view.columns,
          onResize: view.onResize,
          rowKey: (d) => d.id,
          href: (d) => `${base}/${d.id}`,
          sort: params.sort,
          onSort: (sort) => set({ sort }),
        },
        empty: { title: t('sales.deliveries.empty'), description: t('sales.deliveries.empty_description') },
        noResults: t('sales.common.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    />
  )
}
