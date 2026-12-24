import type { DocListItem, PaymentState } from '@/shared/api/sales'
import { documentLooks, type DocStatus } from '@/shared/document'
import type { Maybe, Stage, StateData } from '@/shared/ui/value'
import { defineActive, defineProgress, defineState } from '@/shared/value'

export const customerState = defineActive({ on: 'sales.customer.status.active', off: 'sales.customer.status.inactive' })
export const quoteState = defineState<DocStatus | 'ordered' | 'expired'>({
  ...documentLooks('sales.quote.status.posted'),
  ordered: { label: 'sales.quote.progress.ordered', tone: 'info' },
  expired: { label: 'sales.quote.progress.expired', tone: 'neutral' },
})
export const delivery = defineProgress({ what: 'sales.order.delivery_state.title', notApplicable: 'sales.order.delivery_state.not_needed' })
export const invoicing = defineProgress({ what: 'sales.order.invoice_state.title' })
export const payment = defineProgress({ what: 'sales.payment_state.title' })

// quoteStateOf is where a quotation has got to: a confirmed one may since have been ordered, or have
// run out. What waits for the viewer still shows first.
export function quoteStateOf(state: StateData<DocStatus>, { ordered, expired }: Pick<DocListItem, 'ordered' | 'expired'>): StateData<DocStatus | 'ordered' | 'expired'> {
  if (state.state !== 'posted' || state.notice || !(ordered || expired)) return state
  return { state: ordered ? 'ordered' : 'expired' }
}

const paid: Record<PaymentState, Stage> = { unpaid: 'none', partial: 'partial', paid: 'full' }

// paidStage is how much of a posted document has been paid; the rest have nothing to pay.
export const paidStage = (d: { status: DocStatus; payment_state?: PaymentState }): Maybe<Stage> => (d.status === 'posted' && d.payment_state ? paid[d.payment_state] : null)

// orderProgress is how far a confirmed order has come. The API calls a draft or cancelled order
// undelivered too, but nothing is owed on it, so it has no progress.
export function orderProgress(d: Pick<DocListItem, 'status' | 'delivery_state' | 'invoice_state' | 'payment_state'>): Record<'delivery' | 'invoicing' | 'payment', Maybe<Stage>> {
  if (d.status !== 'posted') return { delivery: null, invoicing: null, payment: null }
  return {
    delivery: d.delivery_state === 'not_applicable' ? { missing: 'notApplicable' } : (d.delivery_state ?? null),
    invoicing: d.invoice_state ?? null,
    payment: paidStage(d),
  }
}
