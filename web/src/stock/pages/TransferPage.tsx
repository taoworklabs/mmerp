import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { DocumentScreen } from '@/shared/document'
import { warehouse } from '@/shared/master'
import { loaded } from '@/shared/ui/loaded'
import { TransferForm } from '../components/TransferForm'
import { useTransfer } from '../hooks/useStock'
import { transferDocType } from '../keys'

const list = '/stock/transfers'

// TransferPage shows a transfer; a draft the user may edit is edited in place.
export function TransferPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const state = loaded(useTransfer(id), { to: list, label: t('stock.transfers.back') })
  if (!state.ok) return state.fallback
  const d = state.data
  return (
    <DocumentScreen
      docType={transferDocType}
      doc={d}
      list={{ label: t('stock.transfers.title'), to: list }}
      subtitle={[
        <span key="route">
          {warehouse.as('reference').render({ code: d.from_warehouse_code, name: d.from_warehouse_name }, 'inline')} → {warehouse.as('reference').render({ code: d.to_warehouse_code, name: d.to_warehouse_name }, 'inline')}
        </span>,
      ]}
      attachments
      printLabel={t('stock.transfer.print')}
    >
      {/* Keyed by version: a reload after a conflict starts from the saved data. */}
      <TransferForm key={d.version} doc={d} />
    </DocumentScreen>
  )
}
