import { Group } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import type { Doc } from '@/shared/api/sales'
import { StatusBadge } from '@/shared/ui/StatusBadge'
import { delivery, invoicing, orderProgress, payment } from '../values'

// DocProgress is a document's derived progress: a quotation ordered, or expired while still posted;
// how far a confirmed order is delivered, invoiced and paid.
export function DocProgress({ doc }: { doc: Pick<Doc, 'kind' | 'status' | 'ordered' | 'expired' | 'delivery_state' | 'invoice_state' | 'payment_state'> }) {
  const { t } = useTranslation()
  if (doc.kind === 'quote') return <QuoteProgress doc={doc} />
  if (doc.status !== 'posted') return null
  const progress = orderProgress(doc)
  return (
    <Group gap="sm" role="group" aria-label={t('sales.order.progress')}>
      {delivery.render(progress.delivery, 'inline')}
      {invoicing.render(progress.invoicing, 'inline')}
      {payment.render(progress.payment, 'inline')}
    </Group>
  )
}

export function QuoteProgress({ doc }: { doc: Pick<Doc, 'ordered' | 'expired'> }) {
  const { t } = useTranslation()
  if (doc.ordered) return <StatusBadge tone="info">{t('sales.quote.progress.ordered')}</StatusBadge>
  if (doc.expired) return <StatusBadge tone="neutral">{t('sales.quote.progress.expired')}</StatusBadge>
  return null
}
