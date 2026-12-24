import { Group } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import type { Doc } from '@/shared/api/sales'
import { delivery, invoicing, orderProgress, payment } from '../values'

// DocProgress is how far a confirmed order is delivered, invoiced and paid. A quotation has none:
// what became of it is its state.
export function DocProgress({ doc }: { doc: Pick<Doc, 'kind' | 'status' | 'delivery_state' | 'invoice_state' | 'payment_state'> }) {
  const { t } = useTranslation()
  if (doc.kind === 'quote' || doc.status !== 'posted') return null
  const progress = orderProgress(doc)
  return (
    <Group gap="sm" role="group" aria-label={t('sales.order.progress')}>
      {delivery.render(progress.delivery, 'inline')}
      {invoicing.render(progress.invoicing, 'inline')}
      {payment.render(progress.payment, 'inline')}
    </Group>
  )
}
