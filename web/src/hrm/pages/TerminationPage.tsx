import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { DocumentScreen } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { loaded } from '@/shared/ui/loaded'
import { Notice } from '@/shared/ui/Notice'
import { LeavingPayment } from '../components/LeavingPayment'
import { TerminationForm } from '../components/TerminationForm'
import { useTermination } from '../hooks/useTermination'
import { terminationDocType } from '../keys'
import { employee } from '../values'

export function TerminationPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const termination = useTermination(id)

  const state = loaded(termination, { to: '/hrm/terminations', label: t('hrm.terminations.back') })
  if (!state.ok) return state.fallback
  const x = state.data
  return (
    <DocumentScreen
      docType={terminationDocType}
      doc={x}
      list={{ label: t('hrm.terminations.title'), to: '/hrm/terminations' }}
      subtitle={[
        employee.as('reference').render({ id: x.employee_id, name: x.employee_name }, 'inline'),
      ]}
      subject={x.employee_name}
      attachments
      printLabel={t('hrm.termination.print')}
    >
      {x.warnings.length > 0 && (
        <Notice tone="warning" title={t('hrm.termination.warnings')}>
          <ul>
            {x.warnings.map((w, i) => (
              <li key={i}>{t(`hrm.termination.warning.${w.code}`, warningParams(w.params))}</li>
            ))}
          </ul>
        </Notice>
      )}
      {x.payment && <LeavingPayment termination={x} payment={x.payment} />}
      {/* Keyed by version: a reload after a conflict starts from the saved data. */}
      <TerminationForm key={`${x.id}-${x.version}`} doc={x} />
    </DocumentScreen>
  )
}

// Dates in a warning read in the user's format; the other params (numbers, days) as they are.
function warningParams(params: Record<string, unknown> | null | undefined) {
  const out: Record<string, unknown> = { ...params }
  for (const k of ['date', 'start_date', 'end_date']) if (typeof out[k] === 'string') out[k] = formatDate(out[k] as string)
  return out
}
