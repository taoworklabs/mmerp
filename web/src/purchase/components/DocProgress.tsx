import { Group } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import type { Order } from '@/shared/api/purchase'
import { invoicing, orderProgress, payment, receiving } from '../values'

// DocProgress is how far a confirmed order is received, invoiced and paid.
export function DocProgress({ doc }: { doc: Pick<Order, 'status' | 'receipt_state' | 'invoice_state' | 'payment_state'> }) {
  const { t } = useTranslation()
  if (doc.status !== 'posted') return null
  const progress = orderProgress(doc)
  return (
    <Group gap="sm" role="group" aria-label={t('purchase.order.progress')}>
      {receiving.render(progress.receiving, 'inline')}
      {invoicing.render(progress.invoicing, 'inline')}
      {payment.render(progress.payment, 'inline')}
    </Group>
  )
}
