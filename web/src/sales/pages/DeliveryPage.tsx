import { Anchor } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { DocumentScreen } from '@/shared/document'
import { warehouse } from '@/shared/master'
import { loaded } from '@/shared/ui/loaded'
import { DeliveryForm } from '../components/DeliveryForm'
import { useDelivery } from '../hooks/useSales'
import { deliveryDocType } from '../keys'

const list = '/sales/deliveries'

// DeliveryPage shows a delivery; a draft the user may edit is edited in place.
export function DeliveryPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const state = loaded(useDelivery(id), { to: list, label: t('sales.deliveries.back') })
  if (!state.ok) return state.fallback
  const d = state.data
  return (
    <DocumentScreen
      docType={deliveryDocType}
      doc={d}
      list={{ label: t('sales.deliveries.title'), to: list }}
      subtitle={[
        <Anchor key="order" render={<Link to={`/sales/orders/${d.order_id}`} />} size="sm">
          {t('sales.delivery.order_link', { number: d.order_number })}
        </Anchor>,
        warehouse.as('reference').render({ code: d.warehouse_code, name: d.warehouse_name }, 'inline'),
      ]}
      attachments
    >
      {/* Keyed by version: a reload after a conflict starts from the saved data. */}
      <DeliveryForm key={d.version} order={d.order_id} doc={d} />
    </DocumentScreen>
  )
}
