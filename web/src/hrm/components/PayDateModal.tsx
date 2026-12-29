import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Payroll } from '@/shared/api/hrm'
import { useDocumentMutation } from '@/shared/document'
import { DateField, Form, FormActions } from '@/shared/ui/form'
import { FormModal } from '@/shared/ui/page'
import { payrollDocType } from '../keys'

// PayDateModal moves the pay date of a draft; tax goes by it, so saving queues a new
// computation, whose job onQueued follows.
export function PayDateModal({ payroll, onQueued, onClose }: { payroll: Payroll; onQueued: (job: number) => void; onClose: () => void }) {
  const { t } = useTranslation()
  const mutation = useDocumentMutation(payrollDocType, payroll.id, payroll.version, { onReload: onClose })
  const form = useForm<{ pay_date: string | null }>({ mode: 'onTouched', defaultValues: { pay_date: payroll.pay_date } })

  async function save(v: { pay_date: string | null }) {
    const out = await mutation.run((version) =>
      unwrap(api.PUT('/hrm/payrolls/{id}/pay-date', { params: { path: { id: payroll.id } }, body: { version, pay_date: v.pay_date ?? '' } })),
    )
    onQueued(out.job_id)
    onClose()
  }

  return (
    <>
      <FormModal open title={t('hrm.payroll.change_pay_date')} onOpenChange={onClose}>
        <Form form={form} onSubmit={save} errorFields={{ invalid_pay_date: 'pay_date', separate_payroll_unsupported: 'pay_date', leaving_payment_unsupported: 'pay_date' }}>
          <DateField name="pay_date" label={t('hrm.payroll.pay_date')} description={t(payroll.kind === 'monthly' ? 'hrm.payroll.pay_date_hint' : 'hrm.payroll.separate_pay_date_hint')} required />
          <FormActions submitLabel={t('hrm.payroll.save_compute')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
        </Form>
      </FormModal>
      {mutation.dialog}
    </>
  )
}
