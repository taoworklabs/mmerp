import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { DocumentScreen } from '@/shared/document'
import { loaded } from '@/shared/ui/loaded'
import { TransferForm } from '../components/TransferForm'
import { useTransfer } from '../hooks/useTransfer'
import { transferDocType } from '../keys'
import { employee } from '../values'

export function TransferPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const state = loaded(useTransfer(id), { to: '/hrm/transfers', label: t('hrm.transfers.back') })
  if (!state.ok) return state.fallback
  const x = state.data
  return (
    <DocumentScreen
      docType={transferDocType}
      doc={x}
      list={{ label: t('hrm.transfers.title'), to: '/hrm/transfers' }}
      subtitle={[
        employee.as('reference').render({ id: x.employee_id, name: x.employee_name }, 'inline'),
      ]}
      subject={x.employee_name}
      attachments
    >
      {/* Keyed by version: a reload after a conflict starts from the saved data. */}
      <TransferForm key={`${x.id}-${x.version}`} doc={x} employeeId={x.employee_id} />
    </DocumentScreen>
  )
}
