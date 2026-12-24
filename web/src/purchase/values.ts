import type { OrderListItem, PaymentState } from '@/shared/api/purchase'
import type { DocStatus } from '@/shared/document'
import type { Maybe, Stage } from '@/shared/ui/value'
import { defineActive, defineProgress } from '@/shared/value'

export const supplierState = defineActive({ on: 'purchase.supplier.status.active', off: 'purchase.supplier.status.inactive' })
export const receiving = defineProgress({ what: 'purchase.order.receipt_state.title', notApplicable: 'purchase.order.receipt_state.not_needed' })
export const invoicing = defineProgress({ what: 'purchase.order.invoice_state.title' })
export const payment = defineProgress({ what: 'purchase.payment_state.title' })

const paid: Record<PaymentState, Stage> = { unpaid: 'none', partial: 'partial', paid: 'full' }

// paidStage is how much of a posted document has been paid; the rest have nothing to pay.
export const paidStage = (d: { status: DocStatus; payment_state?: PaymentState }): Maybe<Stage> => (d.status === 'posted' && d.payment_state ? paid[d.payment_state] : null)

// orderProgress is how far a confirmed order has come; nothing is due yet on a draft or cancelled one.
export function orderProgress(
  d: Pick<OrderListItem, 'status'> & Partial<Pick<OrderListItem, 'receipt_state' | 'invoice_state' | 'payment_state'>>,
): Record<'receiving' | 'invoicing' | 'payment', Maybe<Stage>> {
  if (d.status !== 'posted') return { receiving: null, invoicing: null, payment: null }
  return {
    receiving: d.receipt_state === 'not_applicable' ? { missing: 'notApplicable' } : (d.receipt_state ?? null),
    invoicing: d.invoice_state ?? null,
    payment: paidStage(d),
  }
}
