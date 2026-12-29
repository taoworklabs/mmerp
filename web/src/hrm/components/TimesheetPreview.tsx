import { useTranslation } from 'react-i18next'
import { DocumentPreview } from '@/shared/document'
import { formatMonth } from '@/shared/i18n'
import { orgUnit } from '@/shared/master'
import { figure } from '@/shared/value'
import { useTimesheet } from '../hooks/useTimesheet'
import { timesheetDocType } from '../keys'
import { employee, personOf } from '../values'

// TimesheetPreview is the read-only summary of a timesheet in the approval inbox; its strings
// live in the meta translations, since it loads outside the hrm screens.
export default function TimesheetPreview({ id }: { id: number }) {
  const { t } = useTranslation()
  return (
    <DocumentPreview
      docType={timesheetDocType}
      query={useTimesheet(id)}
      rows={(ts) => {
        // Half days, so the sum stays exact.
        const halves = ts.lines.reduce((sum, l) => sum + (l.days === '1' ? 2 : 1), 0)
        return [
          ts.employee && [t('hrm.timesheet.employee'), employee.as('reference').render(personOf(ts.employee), 'detail')],
          [t('hrm.timesheet.org_unit'), orgUnit.as('reference').render({ name: ts.org_unit_name }, 'detail')],
          [t('hrm.timesheet.month'), formatMonth(ts.period_start.slice(0, 7))],
          [t('hrm.timesheet.employees'), figure.render({ value: String(ts.employees.length) }, 'detail')],
          [t('hrm.timesheet.days_worked'), figure.render({ value: String(halves / 2) }, 'detail')],
        ]
      }}
    />
  )
}
