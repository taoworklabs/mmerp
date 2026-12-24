import { useTranslation } from 'react-i18next'
import { DocumentPreview } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { partner } from '@/shared/master'
import { amount, dong } from '@/shared/value'
import { useInvoice } from '../hooks/usePurchase'
import { invoiceDocType } from '../keys'

// InvoicePreview is an invoice in the approval inbox, when a rule holds one for approval. It is
// loaded outside the purchase screens, so its strings live in the meta translations.
export default function InvoicePreview({ id }: { id: number }) {
  const { t } = useTranslation()
  return (
    <DocumentPreview
      docType={invoiceDocType}
      query={useInvoice(id)}
      rows={(d) => [
        [t('purchase.preview.supplier'), partner.as('reference').render(d.supplier, 'detail')],
        [t('purchase.preview.order'), d.order_number],
        [t('purchase.preview.date'), formatDate(d.date)],
        [t('purchase.preview.lines'), String(d.lines.length)],
        [t('purchase.preview.total'), amount.render(dong(d.totals.total), 'detail')],
      ]}
    />
  )
}
