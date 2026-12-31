import { Button } from '@mmerp/ui'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Payroll } from '@/shared/api/hrm'
import { useDocumentMutation } from '@/shared/document'
import { errorText, formatDate, formatMonth } from '@/shared/i18n'
import { Notice } from '@/shared/ui/Notice'
import { payrollDocType } from '../keys'
import { daysBetween } from '../me/days'

// From so many days late the law wants the late pay made up for.
const madeUpFor = 15

// CalendarDate tells that a payroll pays on another day than the calendar, whoever approves it included,
// and what follows; who may edit it can take the calendar's.
export function CalendarDate({ payroll: p, ready, onQueued }: { payroll: Payroll; ready?: () => boolean; onQueued?: (job: number) => void }) {
  const { t } = useTranslation()
  const mutation = useDocumentMutation(payrollDocType, p.id, p.version)
  const [error, setError] = useState<string | null>(null)
  const date = p.calendar_date
  if (!date || date === p.pay_date) return null
  async function take() {
    if (ready && !ready()) return
    setError(null)
    try {
      const out = await mutation.run((version) => unwrap(api.PUT('/hrm/payrolls/{id}/pay-date', { params: { path: { id: p.id } }, body: { version, pay_date: date! } })))
      onQueued?.(out.job_id)
    } catch (err) {
      setError(errorText(t, err))
    }
  }
  const late = daysBetween(date, p.pay_date)
  return (
    <Notice tone={late >= madeUpFor ? 'warning' : 'info'} title={t('hrm.payroll.calendar_differs', { calendar: formatDate(date), date: formatDate(p.pay_date) })}>
      {date.slice(0, 7) !== p.pay_date.slice(0, 7) && <div>{t('hrm.payroll.calendar_month', { month: formatMonth(p.pay_date.slice(0, 7)) })}</div>}
      {late >= madeUpFor && <div>{t('hrm.payroll.calendar_late', { days: late })}</div>}
      {error && <div>{error}</div>}
      {onQueued && (
        <Button variant="subtle" onClick={() => void take()}>
          {t('hrm.payroll.use_calendar')}
        </Button>
      )}
      {mutation.dialog}
    </Notice>
  )
}
