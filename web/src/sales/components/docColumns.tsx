import { useTranslation } from 'react-i18next'
import type { DocListItem } from '@/shared/api/sales'
import { documentStateOf, useAwaitingMe, useStatusColumn } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { docNumber, partner } from '@/shared/master'
import type { ListColumn } from '@/shared/ui/listView'
import { amount, dong, valueColumn } from '@/shared/value'
import { orderDocType, quoteDocType, type Kind } from '../keys'
import { delivery, invoicing, orderProgress, payment, quoteState, quoteStateOf } from '../values'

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
  const status = useStatusColumn<DocListItem>(orderDocType)
  return [
    valueColumn(docNumber.as('primary'), { key: 'number', header: t('sales.doc.number'), role: 'title', sortable: true, value: (d) => ({ id: d.id, code: d.number }) }),
    valueColumn(partner.as('reference'), { key: 'customer', header: t('sales.doc.customer'), role: 'meta', value: (d) => ({ id: d.customer_id, name: d.customer_name, code: d.customer_code }) }),
    { key: 'date', header: t('sales.doc.date_col'), role: 'meta', kind: 'date', sortable: true, render: (d) => formatDate(d.date) },
    // Off by default with the invoicing: at 1280px they would squeeze the customer.
    { key: 'org_unit', header: t('sales.doc.org_unit'), role: 'hidden', render: (d) => d.org_unit_name, optional: true },
    valueColumn(amount, { key: 'total', header: t('sales.doc.total_col'), role: 'meta', sortable: true, value: (d) => dong(d.total) }),
    valueColumn(delivery, { key: 'delivery_state', header: t('sales.order.delivery_state.title'), role: 'meta', value: (d) => orderProgress(d).delivery }),
    { ...valueColumn(invoicing, { key: 'invoice_state', header: t('sales.order.invoice_state.title'), role: 'hidden', value: (d: DocListItem) => orderProgress(d).invoicing }), optional: true },
    valueColumn(payment, { key: 'payment_state', header: t('sales.payment_state.title'), role: 'meta', value: (d) => orderProgress(d).payment }),
    status,
  ]
}

function useQuoteColumns(): ListColumn<DocListItem>[] {
  const { t } = useTranslation()
  const awaiting = useAwaitingMe(quoteDocType)
  return [
    valueColumn(docNumber.as('primary'), { key: 'number', header: t('sales.doc.number'), role: 'title', sortable: true, value: (d) => ({ id: d.id, code: d.number }) }),
    valueColumn(partner.as('reference'), { key: 'customer', header: t('sales.doc.customer'), role: 'meta', value: (d) => ({ id: d.customer_id, name: d.customer_name, code: d.customer_code }) }),
    { key: 'date', header: t('sales.doc.date_col'), role: 'meta', kind: 'date', sortable: true, render: (d) => formatDate(d.date) },
    { key: 'valid_until', header: t('sales.quote.valid_until'), role: 'hidden', kind: 'date', render: (d) => formatDate(d.valid_until) },
    { key: 'org_unit', header: t('sales.doc.org_unit'), role: 'hidden', render: (d) => d.org_unit_name },
    valueColumn(amount, { key: 'total', header: t('sales.doc.total_col'), role: 'meta', sortable: true, value: (d) => dong(d.total) }),
    valueColumn(quoteState, { key: 'status', header: t('sales.doc.status'), role: 'status', value: (d) => quoteStateOf(documentStateOf(t, d, awaiting), d) }),
  ]
}
