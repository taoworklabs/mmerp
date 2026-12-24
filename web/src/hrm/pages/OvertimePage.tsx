import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { DocumentScreen } from '@/shared/document'
import { OvertimeForm } from '../components/OvertimeForm'
import { OvertimeMonth } from '../components/OvertimeMonth'
import { formatMonthShort } from '@/shared/i18n'
import { loaded } from '@/shared/ui/loaded'
import { useOvertime } from '../hooks/useOvertime'
import { overtimeDocType } from '../keys'
import { useRequestPaths } from '../requestPaths'
import { employee } from '../values'

export function OvertimePage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const paths = useRequestPaths('overtime')
  const overtime = useOvertime(id)

  const state = loaded(overtime, { to: paths.list, label: t('hrm.overtimes.back') })
  if (!state.ok) return state.fallback
  const o = state.data
  return (
    <DocumentScreen
      docType={overtimeDocType}
      doc={o}
      list={{ label: t('hrm.overtimes.title'), to: paths.list }}
      subtitle={[
        employee.as('reference').render({ id: o.employee_id, name: o.employee_name }, 'inline'),
      ]}
      subject={o.employee_name}
      aside={[{ key: 'hours', title: t('hrm.overtime.hours_title', { month: formatMonthShort(o.date) }), content: <OvertimeMonth doc={o} /> }]}
      attachments
      short
    >
      {/* Keyed by version: a reload after a conflict starts from the saved data. */}
      <OvertimeForm key={`${o.id}-${o.version}`} doc={o} />
    </DocumentScreen>
  )
}
