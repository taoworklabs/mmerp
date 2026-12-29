import { Anchor, Button, FieldList, Text } from '@mmerp/ui'
import { IconCash, IconTablePlus } from '@tabler/icons-react'
import { useState, type ReactNode } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate } from 'react-router'
import { api, unwrap, type Termination } from '@/shared/api/hrm'
import { useInvalidateRecord } from '@/shared/area'
import { useMe } from '@/shared/auth/me'
import { formatDate, today } from '@/shared/i18n'
import { DateField, Form, FormActions } from '@/shared/ui/form'
import { FormModal } from '@/shared/ui/page'
import { Section } from '@/shared/ui/Section'
import { icon } from '@/shared/ui/theme'
import { useAction } from '@/shared/ui/useAction'
import { payrollDocType, timesheetDocType } from '../keys'

type Payment = NonNullable<Termination['payment']>

// LeavingPayment tells by when someone who left is to be paid and by what, and starts it: a timesheet
// of theirs alone where their unit's is not posted yet, then their leaving payment.
export function LeavingPayment({ termination: x, payment: p }: { termination: Termination; payment: Payment }) {
  const { t } = useTranslation()
  const now = today(useMe().timezone)
  const navigate = useNavigate()
  const invalidate = useInvalidateRecord()
  const action = useAction()
  const [paying, setPaying] = useState(false)
  const can = (a: string) => p.allowed_actions.includes(a)
  const paid = p.payroll?.status === 'posted'
  const paysLate = !!p.payroll?.pay_date && p.payroll.pay_date > p.pay_by
  const late = paysLate || (!paid && p.pay_by < now)
  const status = (doc: string, s: string) => t(`${doc}.status.${s}`, { defaultValue: t(`shared.document.status.${s}`) })

  async function timesheet() {
    const { id } = await unwrap(api.POST('/hrm/timesheets', { body: { employee_id: x.employee_id, org_unit_id: 0, month: x.termination_date.slice(0, 7) } }))
    await invalidate(timesheetDocType, id)
    navigate(`/hrm/timesheets/${id}`)
  }

  return (
    <Section
      title={t('hrm.leaving.title')}
      actions={
        <>
          {can('timesheet') && (
            <Button variant="default" leftSection={<IconTablePlus {...icon.button} />} onClick={() => action.run(timesheet)}>
              {t('hrm.leaving.create_timesheet')}
            </Button>
          )}
          {can('pay') && (
            <Button leftSection={<IconCash {...icon.button} />} onClick={() => setPaying(true)}>
              {t('hrm.leaving.create')}
            </Button>
          )}
        </>
      }
    >
      <FieldList
        rows={[
          [
            t('hrm.leaving.pay_by'),
            <Text key="by" render={<span />} tone={late ? 'warning' : undefined}>
              {formatDate(p.pay_by)}
              {late && ` · ${t(paysLate ? 'hrm.leaving.pays_late' : 'hrm.leaving.overdue')}`}
            </Text>,
          ],
          ...(p.timesheet
            ? [[t('hrm.leaving.timesheet'), <Doc key="ts" to={`/hrm/timesheets/${p.timesheet.id}`} doc={p.timesheet} status={status(timesheetDocType, p.timesheet.status)} />] as [string, ReactNode]]
            : []),
          [
            t('hrm.leaving.paid_by'),
            p.payroll ? (
              <Doc key="p" to={`/hrm/payrolls/${p.payroll.id}`} doc={p.payroll} status={`${status(payrollDocType, p.payroll.status)} · ${t('hrm.payroll.paid_on', { date: formatDate(p.payroll.pay_date) })}`} />
            ) : (
              t('hrm.leaving.not_paid')
            ),
          ],
        ]}
      />
      <Text size="sm" tone="dimmed">
        {t('hrm.leaving.hint')} {p.extended && t('hrm.leaving.extended')}
      </Text>
      {action.error && <Text tone="danger">{action.error}</Text>}
      {action.dialog}
      {paying && <PayModal termination={x} suggested={p.pay_by < now ? now : p.pay_by} onClose={() => setPaying(false)} />}
    </Section>
  )
}

function Doc({ to, doc, status }: { to: string; doc: NonNullable<Payment['payroll']>; status: string }) {
  return (
    <>
      <Anchor render={<Link to={to} />}>{doc.number}</Anchor> · {status}
    </>
  )
}

function PayModal({ termination: x, suggested, onClose }: { termination: Termination; suggested: string; onClose: () => void }) {
  const { t } = useTranslation()
  // One id per opened form: sending it twice returns the document made the first time.
  const [requestId] = useState(() => crypto.randomUUID())
  const navigate = useNavigate()
  const invalidate = useInvalidateRecord()
  const form = useForm<{ pay_date: string | null }>({ mode: 'onTouched', defaultValues: { pay_date: suggested } })
  async function create(v: { pay_date: string | null }) {
    const { id, job_id } = await unwrap(
      api.POST('/hrm/payrolls', { body: { request_id: requestId, kind: 'leaving', employee_id: x.employee_id, legal_entity_id: 0, pay_date: v.pay_date ?? '' } }),
    )
    await invalidate(payrollDocType, id)
    navigate(job_id ? `/hrm/payrolls/${id}?job=${job_id}` : `/hrm/payrolls/${id}`)
  }
  return (
    <FormModal open title={t('hrm.leaving.create')} onOpenChange={onClose}>
      <Form form={form} onSubmit={create} errorFields={{ invalid_pay_date: 'pay_date', leaving_payment_unsupported: 'pay_date' }}>
        <DateField name="pay_date" label={t('hrm.payroll.pay_date')} description={t('hrm.leaving.pay_date_hint', { date: formatDate(x.termination_date) })} required />
        <FormActions submitLabel={t('hrm.payrolls.create_compute')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}
