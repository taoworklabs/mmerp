import { useTranslation } from 'react-i18next'
import { DocumentPreview } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { warehouse } from '@/shared/master'
import { useAdjustment } from '../hooks/useStock'
import { adjustmentDocType } from '../keys'

// AdjustmentPreview is a stock adjustment in the approval inbox, when a rule holds one for
// approval. It is loaded outside the sales screens, so its strings live in the meta translations.
export default function AdjustmentPreview({ id }: { id: number }) {
  const { t } = useTranslation()
  return (
    <DocumentPreview
      docType={adjustmentDocType}
      query={useAdjustment(id)}
      rows={(d) => [
        [t('stock.preview.warehouse'), warehouse.as('reference').render({ code: d.warehouse_code, name: d.warehouse_name }, 'detail')],
        [t('stock.preview.date'), formatDate(d.date)],
        [t('stock.preview.reason'), d.reason],
        [t('stock.preview.lines'), String(d.lines.length)],
      ]}
    />
  )
}
