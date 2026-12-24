import { useTranslation } from 'react-i18next'
import type { OrderListItem } from '@/shared/api/purchase'
import { useStatusColumn } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { docNumber, orgUnit, partner } from '@/shared/master'
import type { ListColumn } from '@/shared/ui/listView'
import { amount, dong, valueColumn } from '@/shared/value'
import { orderDocType } from '../keys'
import { invoicing, orderProgress, payment, receiving } from '../values'

// useOrderColumns: the columns of a list of purchase orders. A supplier's own list leaves the
// supplier out, and what the list page keeps off by default, as nothing there turns it on.
export function useOrderColumns({ ofSupplier = false } = {}): ListColumn<OrderListItem>[] {
  const { t } = useTranslation()
  const status = useStatusColumn<OrderListItem>(orderDocType)
  const columns: ListColumn<OrderListItem>[] = [
    valueColumn(docNumber.as('primary'), { key: 'number', header: t('purchase.doc.number'), role: 'title', sortable: true, value: (d) => ({ id: d.id, code: d.number }) }),
    valueColumn(partner.as('reference'), { key: 'supplier', header: t('purchase.doc.supplier'), role: 'meta', value: (d) => ({ id: d.supplier_id, name: d.supplier_name, code: d.supplier_code }) }),
    { key: 'date', header: t('purchase.doc.date_col'), role: 'meta', kind: 'date', sortable: true, render: (d) => formatDate(d.date) },
    // Off by default with the invoicing: at 1280px they would squeeze the supplier.
    { ...valueColumn(orgUnit.as('reference'), { key: 'org_unit', header: t('purchase.doc.org_unit'), role: 'hidden', value: (d: OrderListItem) => ({ name: d.org_unit_name }) }), optional: true },
    valueColumn(amount, { key: 'total', header: t('purchase.doc.total_col'), role: 'meta', sortable: true, value: (d) => dong(d.total) }),
    valueColumn(receiving, { key: 'receipt_state', header: t('purchase.order.receipt_state.title'), role: 'meta', value: (d) => orderProgress(d).receiving }),
    { ...valueColumn(invoicing, { key: 'invoice_state', header: t('purchase.order.invoice_state.title'), role: 'hidden', value: (d: OrderListItem) => orderProgress(d).invoicing }), optional: true },
    valueColumn(payment, { key: 'payment_state', header: t('purchase.payment_state.title'), role: 'meta', value: (d) => orderProgress(d).payment }),
    status,
  ]
  return ofSupplier ? columns.filter((c) => c.key !== 'supplier' && !c.optional) : columns
}
