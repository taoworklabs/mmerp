import { Button } from '@mmerp/ui'
import { IconCash, IconFileInvoice, IconPlus, IconTruckDelivery } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type DocSort, type PaymentState } from '@/shared/api/sales'
import { DocumentStatusFilter, type DocStatus } from '@/shared/document'
import { FilterChip, SearchInput } from '@/shared/ui/form'
import { ListPage } from '@/shared/ui/page'
import { useListView } from '@/shared/ui/ListView'
import { icon } from '@/shared/ui/theme'
import { useListParams } from '@/shared/url/listParams'
import { useCustomerFilter } from '../components/partyFilters'
import { useDocColumns } from '../components/docColumns'
import { useDocActions } from '../hooks/useSales'
import { docTypeOf, pathOf, salesKeys, type Kind } from '../keys'

const sorts = ['-date', 'date', '-number', 'number', '-total', 'total'] as const satisfies readonly DocSort[]
const deliveryStates = ['none', 'partial', 'full', 'not_applicable'] as const
type DeliveryState = (typeof deliveryStates)[number]
const paymentStates: PaymentState[] = ['unpaid', 'partial', 'paid']
const invoiceStates = ['none', 'partial', 'full'] as const
const defaults = { filters: { q: '', customer_id: '', status: '', delivery_state: '', invoice_state: '', payment_state: '' }, sort: '-date', sorts: [...sorts], pageSize: 50 }

// DocsPage lists the quotations or the orders the user may see.
export function DocsPage({ kind: docKind }: { kind: Kind }) {
  const { t } = useTranslation()
  const docType = docTypeOf(docKind)
  const base = `/sales/${pathOf(docKind)}`
  const canCreate = useDocActions(docKind).data?.includes('create') ?? false
  const [params, set, filterBar] = useListParams(defaults)
  const customer = useCustomerFilter(filterBar.bind('customer_id'))
  const { q, status, delivery_state, invoice_state, payment_state } = params.filters as typeof defaults.filters
  const query = { customer: customer.id, q, status, delivery_state, invoice_state, payment_state, sort: params.sort, page: params.page, pageSize: params.pageSize }
  const list = useQuery({
    queryKey: salesKeys.docs.list(docKind, query),
    queryFn: () => {
      const p = {
        params: {
          query: {
            q: q || undefined,
            status: (status || undefined) as DocStatus | undefined,
            sort: params.sort as DocSort,
            page: params.page,
            customer_id: customer.id,
            page_size: params.pageSize as 50,
          },
        },
      }
      if (docKind === 'quote') return unwrap(api.GET('/sales/quotes', p))
      const orderQuery = {
        ...p.params.query,
        delivery_state: (delivery_state || undefined) as DeliveryState | undefined,
        invoice_state: (invoice_state || undefined) as (typeof invoiceStates)[number] | undefined,
        payment_state: (payment_state || undefined) as PaymentState | undefined,
      }
      return unwrap(api.GET('/sales/orders', { params: { query: orderQuery } }))
    },
    placeholderData: keepPreviousData,
  })

  const columns = useDocColumns(docKind)
  const view = useListView(`sales.${pathOf(docKind)}`, columns)

  return (
    <ListPage
      title={t(`sales.${pathOf(docKind)}.title`)}
      description={t(`sales.${pathOf(docKind)}.description`)}
      action={
        canCreate && (
          <Button render={<Link to={`${base}/new`} />} leftSection={<IconPlus {...icon.button} />}>
            {t(`sales.${pathOf(docKind)}.create`)}
          </Button>
        )
      }
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      filters={
        <>
          <SearchInput label={t('sales.doc.search')} placeholder={t('sales.doc.search_hint')} value={q} onSearch={(v) => set({ filters: { q: v } })} />
          <DocumentStatusFilter docType={docType} {...filterBar.bind('status')} />
          {docKind === 'order' && (
            <FilterChip
              label={t('sales.order.delivery_state.title')}
              icon={IconTruckDelivery}
              data={deliveryStates.map((s) => ({ value: s, label: t(`sales.order.delivery_state.${s}`) }))}
              {...filterBar.bind('delivery_state')}
            />
          )}
          {docKind === 'order' && (
            <FilterChip
              label={t('sales.order.invoice_state.title')}
              icon={IconFileInvoice}
              data={invoiceStates.map((s) => ({ value: s, label: t(`sales.order.invoice_state.${s}`) }))}
              {...filterBar.bind('invoice_state')}
            />
          )}
          {docKind === 'order' && (
            <FilterChip
              label={t('sales.payment_state.title')}
              icon={IconCash}
              data={paymentStates.map((s) => ({ value: s, label: t(`sales.payment_state.${s}`) }))}
              {...filterBar.bind('payment_state')}
            />
          )}
          {customer.chip}
        </>
      }
      tools={view.tools}
      list={{
        query: list,
        table: {
          label: t(`sales.${pathOf(docKind)}.title`),
          columns: view.columns,
          onResize: view.onResize,
          rowKey: (d) => d.id,
          href: (d) => `${base}/${d.id}`,
          sort: params.sort,
          onSort: (sort) => set({ sort }),
        },
        empty: { title: t(`sales.${pathOf(docKind)}.empty`), description: t(`sales.${pathOf(docKind)}.empty_description`) },
        noResults: t('sales.common.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    >
    </ListPage>
  )
}
