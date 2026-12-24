import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { DocumentScreen } from '@/shared/document'
import { ContractForm } from '../components/ContractForm'
import { loaded } from '@/shared/ui/loaded'
import { useContract } from '../hooks/useContract'
import { contractDocType } from '../keys'
import { employee } from '../values'

export function ContractPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const contract = useContract(id)

  const state = loaded(contract, { to: '/hrm/contracts', label: t('hrm.contracts.back') })
  if (!state.ok) return state.fallback
  const c = state.data
  return (
    <DocumentScreen
      docType={contractDocType}
      doc={c}
      list={{ label: t('hrm.contracts.title'), to: '/hrm/contracts' }}
      subtitle={[
        employee.as('reference').render({ id: c.employee_id, name: c.employee_name }, 'inline'),
        c.parent_number ? t('hrm.contract.appendix_of', { number: c.parent_number }) : c.contract_type_name,
      ]}
      subject={c.employee_name}
      attachments
      printLabel={t('hrm.contract.print')}
    >
      {/* Keyed by version: a reload after a conflict starts from the saved data. */}
      <ContractForm key={`${c.id}-${c.version}`} doc={c} />
    </DocumentScreen>
  )
}
