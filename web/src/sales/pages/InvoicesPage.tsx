import { IconCash, IconReceipt } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type InvoiceListItem, type InvoiceSort, type PaymentState } from '@/shared/api/sales'
import { DocumentStatusFilter, useStatusColumn, type DocStatus } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { docNumber, partner } from '@/shared/master'
import { amount, dong, valueColumn } from '@/shared/value'
import type { ListColumn } from '@/shared/ui/listView'
import { FilterChip, SearchInput } from '@/shared/ui/form'
import { useListView } from '@/shared/ui/ListView'
import { ListPage } from '@/shared/ui/page'
import { useListParams } from '@/shared/url/listParams'
import { useCustomerFilter } from '../components/partyFilters'
import { useDoc } from '../hooks/useSales'
import { invoiceDocType, salesKeys } from '../keys'
import { paidStage, payment } from '../values'

const sorts = ['-date', 'date', '-number', 'number', '-total', 'total'] as const satisfies readonly InvoiceSort[]
const defaults = { filters: { q: '', customer_id: '', status: '', order_id: '', payment_state: '' }, sort: '-date', sorts: [...sorts], pageSize: 50 }
const base = '/sales/invoices'
const paymentStates: PaymentState[] = ['unpaid', 'partial', 'paid']

// InvoicesPage lists the invoices the user may see; opened from an order or a customer, only theirs.
// Invoices are made from an order, so the list has no create button.
export function InvoicesPage() {
  const { t } = useTranslation()
  const [params, set, filterBar] = useListParams(defaults)
  const customer = useCustomerFilter(filterBar.bind('customer_id'))
  const { q, status, order_id, payment_state } = params.filters as typeof defaults.filters
  const order = Number(order_id)
  const byOrder = Number.isInteger(order) && order > 0
  const orderNumber = useDoc('order', order, byOrder).data?.number
  const query = { customer: customer.id, q, status, order: order_id, payment_state, sort: params.sort, page: params.page, pageSize: params.pageSize }
  const list = useQuery({
    queryKey: salesKeys.invoices.list(query),
    queryFn: () =>
      unwrap(
        api.GET('/sales/invoices', {
          params: {
            query: {
              q: q || undefined,
              status: (status || undefined) as DocStatus | undefined,
              order_id: byOrder ? order : undefined,
              payment_state: (payment_state || undefined) as PaymentState | undefined,
              sort: params.sort as InvoiceSort,
              page: params.page,
              customer_id: customer.id,
              page_size: params.pageSize as 50,
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })

  const statusColumn = useStatusColumn<InvoiceListItem>(invoiceDocType)
  const columns: ListColumn<InvoiceListItem>[] = [
    valueColumn(docNumber.as('primary'), { key: 'number', header: t('sales.doc.number'), role: 'title', sortable: true, value: (d) => ({ id: d.id, code: d.number }) }),
    { key: 'date', header: t('sales.invoice.date'), role: 'meta', kind: 'date', sortable: true, render: (d) => formatDate(d.date) },
    valueColumn(partner.as('reference'), { key: 'customer', header: t('sales.doc.customer'), role: 'meta', value: (d) => ({ id: d.customer_id, name: d.customer_name }) }),
    valueColumn(docNumber.as('reference'), { key: 'order', header: t('sales.delivery.order'), role: 'meta', value: (d) => ({ id: d.order_id, code: d.order_number }) }),
    valueColumn(amount, { key: 'total', header: t('sales.doc.total_col'), role: 'meta', sortable: true, value: (d) => dong(d.total) }),
    valueColumn(payment, { key: 'payment_state', header: t('sales.payment_state.title'), role: 'meta', value: paidStage }),
    statusColumn,
  ]
  const view = useListView('sales.invoices', columns)

  return (
    <ListPage
      title={t('sales.invoices.title')}
      description={t('sales.invoices.description')}
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      filters={
        <>
          <SearchInput label={t('sales.invoices.search')} placeholder={t('sales.invoices.search_hint')} value={q} onSearch={(v) => set({ filters: { q: v } })} />
          <DocumentStatusFilter docType={invoiceDocType} {...filterBar.bind('status')} />
          <FilterChip
            label={t('sales.payment_state.title')}
            icon={IconCash}
            data={paymentStates.map((s) => ({ value: s, label: t(`sales.payment_state.${s}`) }))}
            {...filterBar.bind('payment_state')}
          />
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
          label: t('sales.invoices.title'),
          columns: view.columns,
          onResize: view.onResize,
          rowKey: (d) => d.id,
          href: (d) => `${base}/${d.id}`,
          sort: params.sort,
          onSort: (sort) => set({ sort }),
        },
        empty: { title: t('sales.invoices.empty'), description: t('sales.invoices.empty_description') },
        noResults: t('sales.common.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    />
  )
}
