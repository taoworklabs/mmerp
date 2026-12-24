import type { DocListItem, PaymentState } from '@/shared/api/sales'
import { defineDocumentState } from '@/shared/document'
import type { Maybe, MoneyData, Stage } from '@/shared/ui/value'
import { defineEntity, defineMoney, defineProgress } from '@/shared/value'

export const customer = defineEntity({ identity: 'name-first' })
export const order = defineEntity({ identity: 'code-only' })
export const orderState = defineDocumentState({ posted: 'sales.order.status.posted' })
export const total = defineMoney({ unit: 'column' })
export const delivery = defineProgress({ what: 'sales.order.delivery_state.title', notApplicable: 'sales.order.delivery_state.not_needed' })
export const invoicing = defineProgress({ what: 'sales.order.invoice_state.title' })
export const payment = defineProgress({ what: 'sales.payment_state.title' })

// Sales has đồng only.
export const dong = (minor: number): MoneyData => ({ minor, currency: 'VND' })

const paid: Record<PaymentState, Stage> = { unpaid: 'none', partial: 'partial', paid: 'full' }

// orderProgress is how far a confirmed order has come. The API calls a draft or cancelled order
// undelivered too, but nothing is owed on it, so it has no progress.
export function orderProgress(d: Pick<DocListItem, 'status' | 'delivery_state' | 'invoice_state' | 'payment_state'>): Record<'delivery' | 'invoicing' | 'payment', Maybe<Stage>> {
  if (d.status !== 'posted') return { delivery: null, invoicing: null, payment: null }
  return {
    delivery: d.delivery_state === 'not_applicable' ? { missing: 'notApplicable' } : (d.delivery_state ?? null),
    invoicing: d.invoice_state ?? null,
    payment: d.payment_state ? paid[d.payment_state] : null,
  }
}
