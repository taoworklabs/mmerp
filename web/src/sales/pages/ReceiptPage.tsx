import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { DocumentScreen } from '@/shared/document'
import { loaded } from '@/shared/ui/loaded'
import { amount, dong } from '@/shared/value'
import { ReceiptForm } from '../components/ReceiptForm'
import { useReceipt } from '../hooks/useSales'
import { receiptDocType } from '../keys'

const list = '/sales/receipts'

// ReceiptPage shows a receipt; a draft the user may edit is edited in place.
export function ReceiptPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const state = loaded(useReceipt(id), { to: list, label: t('sales.receipts.back') })
  if (!state.ok) return state.fallback
  const d = state.data
  return (
    <DocumentScreen
      docType={receiptDocType}
      doc={d}
      list={{ label: t('sales.receipts.title'), to: list }}
      subtitle={[d.customer_name, amount.render(dong(d.amount), 'inline')]}
      attachments
      printLabel={t('sales.receipt.print')}
    >
      {/* Keyed by version: a reload after a conflict starts from the saved data. */}
      <ReceiptForm key={d.version} doc={d} cancelTo={list} />
    </DocumentScreen>
  )
}
