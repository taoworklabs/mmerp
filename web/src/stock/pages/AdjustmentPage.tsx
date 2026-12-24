import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { DocumentScreen } from '@/shared/document'
import { warehouse } from '@/shared/master'
import { loaded } from '@/shared/ui/loaded'
import { AdjustmentForm } from '../components/AdjustmentForm'
import { useAdjustment } from '../hooks/useStock'
import { adjustmentDocType } from '../keys'

const list = '/stock/adjustments'

// AdjustmentPage shows a stock adjustment; a draft the user may edit is edited in place.
export function AdjustmentPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const state = loaded(useAdjustment(id), { to: list, label: t('stock.adjustments.back') })
  if (!state.ok) return state.fallback
  const d = state.data
  return (
    <DocumentScreen
      docType={adjustmentDocType}
      doc={d}
      list={{ label: t('stock.adjustments.title'), to: list }}
      subtitle={[warehouse.as('reference').render({ code: d.warehouse_code, name: d.warehouse_name }, 'inline')]}
      attachments
      printLabel={t('stock.adjustment.print')}
    >
      {/* Keyed by version: a reload after a conflict starts from the saved data. */}
      <AdjustmentForm key={d.version} doc={d} />
    </DocumentScreen>
  )
}
