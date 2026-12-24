import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { DocumentScreen } from '@/shared/document'
import { loaded } from '@/shared/ui/loaded'
import { amount, dong } from '@/shared/value'
import { PaymentForm } from '../components/PaymentForm'
import { usePayment } from '../hooks/usePurchase'
import { paymentDocType } from '../keys'

const list = '/purchase/payments'

// PaymentPage shows a payment; a draft the user may edit is edited in place.
export function PaymentPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const state = loaded(usePayment(id), { to: list, label: t('purchase.payments.back') })
  if (!state.ok) return state.fallback
  const d = state.data
  return (
    <DocumentScreen
      docType={paymentDocType}
      doc={d}
      list={{ label: t('purchase.payments.title'), to: list }}
      subtitle={[d.supplier_name, amount.render(dong(d.amount), 'inline')]}
      attachments
      printLabel={t('purchase.payment.print')}
    >
      {/* Keyed by version: a reload after a conflict starts from the saved data. */}
      <PaymentForm key={d.version} doc={d} cancelTo={list} />
    </DocumentScreen>
  )
}
