import { Group } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import type { DocListItem } from '@/shared/api/sales'
import { DocumentStatus, documentStateOf, useAwaitingMe } from '@/shared/document'
import { formatDate, formatNumber } from '@/shared/i18n'
import type { ListColumn } from '@/shared/ui/listView'
import { valueColumn } from '@/shared/value'
import { orderDocType, quoteDocType, type Kind } from '../keys'
import { customer, delivery, dong, invoicing, order, orderProgress, orderState, payment, total } from '../values'
import { QuoteProgress } from './DocProgress'

// useDocColumns: the columns of a list of quotations or orders. A customer's own list leaves the
// customer out, and what the list page keeps off by default, as nothing there turns it on.
export function useDocColumns(kind: Kind, { ofCustomer = false } = {}): ListColumn<DocListItem>[] {
  const quotes = useQuoteColumns()
  const orders = useOrderColumns()
  const columns = kind === 'quote' ? quotes : orders
  return ofCustomer ? columns.filter((c) => c.key !== 'customer' && !c.optional) : columns
}

function useOrderColumns(): ListColumn<DocListItem>[] {
  const { t } = useTranslation()
  const awaiting = useAwaitingMe(orderDocType)
  return [
    valueColumn(order.as('primary'), { key: 'number', header: t('sales.doc.number'), role: 'title', sortable: true, value: (d) => ({ id: d.id, code: d.number }) }),
    valueColumn(customer.as('reference'), { key: 'customer', header: t('sales.doc.customer'), role: 'meta', value: (d) => ({ id: d.customer_id, name: d.customer_name, code: d.customer_code }) }),
    { key: 'date', header: t('sales.doc.date_col'), role: 'meta', kind: 'date', sortable: true, render: (d) => formatDate(d.date) },
    // Off by default with the invoicing: at 1280px they would squeeze the customer.
    { key: 'org_unit', header: t('sales.doc.org_unit'), role: 'hidden', render: (d) => d.org_unit_name, optional: true },
    valueColumn(total, { key: 'total', header: t('sales.doc.total_col'), role: 'meta', sortable: true, value: (d) => dong(d.total) }),
    valueColumn(delivery, { key: 'delivery_state', header: t('sales.order.delivery_state.title'), role: 'meta', value: (d) => orderProgress(d).delivery }),
    { ...valueColumn(invoicing, { key: 'invoice_state', header: t('sales.order.invoice_state.title'), role: 'hidden', value: (d: DocListItem) => orderProgress(d).invoicing }), optional: true },
    valueColumn(payment, { key: 'payment_state', header: t('sales.payment_state.title'), role: 'meta', value: (d) => orderProgress(d).payment }),
    valueColumn(orderState, { key: 'status', header: t('sales.doc.status'), role: 'status', value: (d) => documentStateOf(t, d, awaiting) }),
  ]
}

function useQuoteColumns(): ListColumn<DocListItem>[] {
  const { t } = useTranslation()
  return [
    { key: 'number', header: t('sales.doc.number'), role: 'title', kind: 'code', sortable: true, render: (d) => d.number },
    { key: 'customer', header: t('sales.doc.customer'), role: 'meta', render: (d) => d.customer_name },
    { key: 'date', header: t('sales.quote.date'), role: 'meta', kind: 'date', sortable: true, render: (d) => formatDate(d.date) },
    { key: 'valid_until', header: t('sales.quote.valid_until'), role: 'hidden', kind: 'date', render: (d) => formatDate(d.valid_until) },
    { key: 'org_unit', header: t('sales.doc.org_unit'), role: 'hidden', render: (d) => d.org_unit_name },
    { key: 'total', header: t('sales.doc.total_vnd'), role: 'meta', kind: 'number', sortable: true, render: (d) => formatNumber(d.total) },
    {
      key: 'status',
      header: t('sales.doc.status'),
      role: 'status',
      kind: 'status',
      render: (d) => (
        <Group gap="xs" wrap={false}>
          <DocumentStatus docType={quoteDocType} status={d.status} />
          <QuoteProgress doc={d} />
        </Group>
      ),
    },
  ]
}
