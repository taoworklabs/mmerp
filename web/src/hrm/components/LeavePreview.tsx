import { useTranslation } from 'react-i18next'
import { DocumentPreview } from '@/shared/document'
import { figure } from '@/shared/value'
import { useLeave } from '../hooks/useLeave'
import { leaveDocType } from '../keys'
import { leaveRows } from '../leaveRows'
import { employee, employeeOf } from '../values'

// LeavePreview is the read-only view of a leave request in the approval inbox. It is
// loaded outside the hrm screens, so its strings live in the meta translations.
export default function LeavePreview({ id }: { id: number }) {
  const { t } = useTranslation()
  return (
    <DocumentPreview
      docType={leaveDocType}
      query={useLeave(id)}
      rows={(l) => [
        [t('hrm.leave.employee'), employee.as('reference').render(employeeOf(l), 'detail')],
        ...leaveRows(t, l),
        l.balance !== null && l.balance !== undefined && [t('hrm.leave.balance'), figure.render({ value: l.balance }, 'detail')],
      ]}
    />
  )
}
