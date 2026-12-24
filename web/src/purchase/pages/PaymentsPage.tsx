import { Button } from '@mmerp/ui'
import { IconCash, IconPlus } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type PaymentListItem, type PaymentSort } from '@/shared/api/purchase'
import { DocumentStatusFilter, useStatusColumn, type DocStatus } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { docNumber, partner } from '@/shared/master'
import type { ListColumn } from '@/shared/ui/listView'
import { FilterChip, SearchInput } from '@/shared/ui/form'
import { useListView } from '@/shared/ui/ListView'
import { ListPage } from '@/shared/ui/page'
import { icon } from '@/shared/ui/theme'
import { useListParams } from '@/shared/url/listParams'
import { amount, dong, valueColumn } from '@/shared/value'
import { useSupplierFilter } from '../components/supplierFilter'
import { usePaymentActions } from '../hooks/usePurchase'
import { paymentDocType, purchaseKeys } from '../keys'

const sorts = ['-date', 'date', '-number', 'number', '-amount', 'amount'] as const satisfies readonly PaymentSort[]
const defaults = { filters: { q: '', supplier_id: '', status: '', method: '' }, sort: '-date', sorts: [...sorts], pageSize: 50 }
const base = '/purchase/payments'
const methods = ['cash', 'bank'] as const

// PaymentsPage lists the supplier payments the user may see.
export function PaymentsPage() {
  const { t } = useTranslation()
  const [params, set, filterBar] = useListParams(defaults)
  const supplier = useSupplierFilter(filterBar.bind('supplier_id'))
  const { q, status, method } = params.filters as typeof defaults.filters
  const canCreate = usePaymentActions().data?.includes('create')
  const query = { supplier: supplier.id, q, status, method, sort: params.sort, page: params.page, pageSize: params.pageSize }
  const list = useQuery({
    queryKey: purchaseKeys.payments.list(query),
    queryFn: () =>
      unwrap(
        api.GET('/purchase/payments', {
          params: {
            query: {
              q: q || undefined,
              status: (status || undefined) as DocStatus | undefined,
              method: (method || undefined) as (typeof methods)[number] | undefined,
              sort: params.sort as PaymentSort,
              page: params.page,
              supplier_id: supplier.id,
              page_size: params.pageSize as 50,
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })

  const statusColumn = useStatusColumn<PaymentListItem>(paymentDocType)
  const columns: ListColumn<PaymentListItem>[] = [
    valueColumn(docNumber.as('primary'), { key: 'number', header: t('purchase.doc.number'), role: 'title', sortable: true, value: (d) => ({ id: d.id, code: d.number }) }),
    { key: 'date', header: t('purchase.payment.date'), role: 'meta', kind: 'date', sortable: true, render: (d) => formatDate(d.date) },
    valueColumn(partner.as('reference'), { key: 'supplier', header: t('purchase.doc.supplier'), role: 'meta', value: (d) => ({ id: d.supplier_id, name: d.supplier_name }) }),
    { key: 'method', header: t('purchase.payment.method'), role: 'meta', render: (d) => t(`purchase.payment.method_${d.method}`) },
    valueColumn(amount, { key: 'amount', header: t('purchase.payment.amount_vnd'), role: 'meta', sortable: true, value: (d) => dong(d.amount) }),
    statusColumn,
  ]
  const view = useListView('purchase.payments', columns)

  return (
    <ListPage
      title={t('purchase.payments.title')}
      description={t('purchase.payments.description')}
      action={
        canCreate && (
          <Button render={<Link to={`${base}/new`} />} leftSection={<IconPlus {...icon.button} />}>
            {t('purchase.payments.create')}
          </Button>
        )
      }
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      filters={
        <>
          <SearchInput label={t('purchase.payments.search')} placeholder={t('purchase.payments.search_hint')} value={q} onSearch={(v) => set({ filters: { q: v } })} />
          <DocumentStatusFilter docType={paymentDocType} {...filterBar.bind('status')} />
          <FilterChip
            label={t('purchase.payment.method')}
            icon={IconCash}
            data={methods.map((m) => ({ value: m, label: t(`purchase.payment.method_${m}`) }))}
            {...filterBar.bind('method')}
          />
          {supplier.chip}
        </>
      }
      tools={view.tools}
      list={{
        query: list,
        table: {
          label: t('purchase.payments.title'),
          columns: view.columns,
          onResize: view.onResize,
          rowKey: (d) => d.id,
          href: (d) => `${base}/${d.id}`,
          sort: params.sort,
          onSort: (sort) => set({ sort }),
        },
        empty: { title: t('purchase.payments.empty'), description: t('purchase.payments.empty_description') },
        noResults: t('purchase.common.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    />
  )
}
