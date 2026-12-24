import { useTranslation } from 'react-i18next'
import { DocumentPreview } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { figure } from '@/shared/value'
import { useOvertime } from '../hooks/useOvertime'
import { overtimeDocType } from '../keys'
import { employee, employeeOf } from '../values'

// OvertimePreview is the read-only view of an overtime request in the approval inbox. It is
// loaded outside the hrm screens, so its strings live in the meta translations.
export default function OvertimePreview({ id }: { id: number }) {
  const { t } = useTranslation()
  return (
    <DocumentPreview
      docType={overtimeDocType}
      query={useOvertime(id)}
      rows={(o) => [
        [t('hrm.overtime.employee'), employee.as('reference').render(employeeOf(o), 'detail')],
        [t('hrm.overtime.date'), formatDate(o.date)],
        [t('hrm.overtime.day_kind'), t(`hrm.overtime.day_kind.${o.day_kind}`)],
        [t('hrm.overtime.day_hours'), figure.render({ value: o.day_hours }, 'detail')],
        [t('hrm.overtime.night_hours'), figure.render({ value: o.night_hours }, 'detail')],
        o.reason && [t('hrm.overtime.reason'), o.reason],
      ]}
    />
  )
}
