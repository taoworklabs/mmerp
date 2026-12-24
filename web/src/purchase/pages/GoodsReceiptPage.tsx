import { Anchor } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { DocumentScreen } from '@/shared/document'
import { warehouse } from '@/shared/master'
import { loaded } from '@/shared/ui/loaded'
import { GoodsReceiptForm } from '../components/GoodsReceiptForm'
import { useGoodsReceipt } from '../hooks/usePurchase'
import { goodsReceiptDocType } from '../keys'

const list = '/purchase/goods-receipts'

// GoodsReceiptPage shows a goodsReceipt; a draft the user may edit is edited in place.
export function GoodsReceiptPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const state = loaded(useGoodsReceipt(id), { to: list, label: t('purchase.goods_receipts.back') })
  if (!state.ok) return state.fallback
  const d = state.data
  return (
    <DocumentScreen
      docType={goodsReceiptDocType}
      doc={d}
      list={{ label: t('purchase.goods_receipts.title'), to: list }}
      subtitle={[
        <Anchor key="order" render={<Link to={`/purchase/orders/${d.order_id}`} />} size="sm">
          {t('purchase.goods_receipt.order_link', { number: d.order_number })}
        </Anchor>,
        warehouse.as('reference').render({ code: d.warehouse_code, name: d.warehouse_name }, 'inline'),
      ]}
      attachments
    >
      {/* Keyed by version: a reload after a conflict starts from the saved data. */}
      <GoodsReceiptForm key={d.version} order={d.order_id} doc={d} />
    </DocumentScreen>
  )
}
