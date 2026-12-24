import { IconCash, IconClipboardList, IconUserOff } from '@tabler/icons-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Termination, type TerminationFields, type TerminationReason } from '@/shared/api/hrm'
import { useDocumentMutation } from '@/shared/document'
import { CheckboxField, DateField, Form, FormActions, FormSection, IntegerField, ReadValue, SelectField, TextField, type ErrorFields } from '@/shared/ui/form'
import { amount, dong, figure } from '@/shared/value'
import { terminationDocType } from '../keys'

// The reasons of the Labour Code, in its order; `satisfies` fails tsc if the API changes them.
export const terminationReasons = [
  'contract_expired',
  'work_completed',
  'mutual_agreement',
  'imprisonment',
  'foreigner_expelled',
  'death',
  'employer_ceased',
  'dismissal',
  'employee_resignation',
  'employer_unilateral',
  'absent_without_reason',
  'restructuring',
  'work_permit_expired',
  'probation_failed',
] as const satisfies readonly TerminationReason[]

type Values = {
  termination_date: string | null
  reason: string | null
  decision_date: string | null
  pension_eligible: boolean
  insured_months: number | null
  paid_months: number | null
  handover: string
  note: string
}

const errorFields: ErrorFields<Values> = {
  termination_before_hire: 'termination_date',
  invalid_termination_reason: 'reason',
  invalid_termination_months: 'insured_months',
}

type Props = {
  // The saved termination: a draft the user may edit is edited here, otherwise it shows read-only.
  doc?: Termination
  employeeId?: number
  onCreated?: (id: number) => Promise<void>
}

// TerminationForm creates a termination, and edits a draft on its page as a whole: one save at
// the version shown. A saved one also shows the allowance the server worked out from its values;
// its amount only with access to salaries.
export function TerminationForm({ doc, employeeId, onCreated }: Props) {
  const { t } = useTranslation()
  // One id per opened form: sending it twice returns the document made the first time.
  const [requestId] = useState(() => crypto.randomUUID())
  const ro = doc ? !doc.allowed_actions.includes('edit') : false
  const mutation = useDocumentMutation(terminationDocType, doc?.id ?? 0, doc?.version ?? 0)
  const form = useForm<Values>({
    mode: 'onTouched',
    defaultValues: {
      termination_date: doc?.termination_date ?? null,
      reason: doc?.reason ?? null,
      decision_date: doc?.decision_date ?? null,
      pension_eligible: doc?.pension_eligible ?? false,
      insured_months: doc?.insured_months ?? null,
      paid_months: doc?.paid_months ?? 0,
      handover: doc?.handover ?? '',
      note: doc?.note ?? '',
    },
  })

  async function save(v: Values) {
    const body: TerminationFields = {
      termination_date: v.termination_date ?? '',
      reason: v.reason as TerminationReason,
      decision_date: v.decision_date,
      pension_eligible: v.pension_eligible,
      insured_months: v.insured_months ?? 0,
      paid_months: v.paid_months ?? 0,
      handover: v.handover.trim() || null,
      note: v.note.trim() || null,
    }
    if (doc) {
      await mutation.run((version) => unwrap(api.PUT('/hrm/terminations/{id}', { params: { path: { id: doc.id } }, body: { version, ...body } })))
      return
    }
    const { id } = await unwrap(api.POST('/hrm/terminations', { body: { request_id: requestId, employee_id: employeeId ?? 0, ...body } }))
    await onCreated?.(id)
  }

  const reasons = terminationReasons.map((r) => ({ value: r, label: t(`hrm.termination.reason.${r}`) }))
  const fields = {
    main: (
      <>
        <DateField name="termination_date" label={t('hrm.termination.date')} description={t('hrm.termination.date_hint')} required readOnly={ro} />
        <SelectField name="reason" label={t('hrm.termination.reason')} required readOnly={ro} data={reasons} />
        <DateField name="decision_date" label={t('hrm.termination.decision_date')} readOnly={ro} />
      </>
    ),
    allowance: (
      <>
        <IntegerField name="insured_months" label={t('hrm.termination.insured_months')} description={t('hrm.termination.insured_months_hint')} required readOnly={ro} min={0} max={1200} />
        <IntegerField name="paid_months" label={t('hrm.termination.paid_months')} description={t('hrm.termination.paid_months_hint')} readOnly={ro} min={0} max={1200} />
        <CheckboxField name="pension_eligible" label={t('hrm.termination.pension_eligible')} description={t('hrm.termination.pension_eligible_hint')} readOnly={ro} />
        {doc && <Allowance allowance={doc.allowance} />}
      </>
    ),
    handover: (
      <>
        <TextField name="handover" label={t('hrm.termination.handover')} description={t('hrm.termination.handover_hint')} multiline wide showEmpty maxLength={4000} readOnly={ro} />
        <TextField name="note" label={t('hrm.termination.note')} multiline wide maxLength={1000} readOnly={ro} />
      </>
    ),
  }

  return (
    <Form form={form} onSubmit={save} errorFields={errorFields}>
      <FormSection title={t('hrm.termination.section')} description={t('hrm.termination.section_hint')} icon={IconUserOff}>
        {fields.main}
      </FormSection>
      <FormSection title={t('hrm.termination.section_allowance')} description={t('hrm.termination.section_allowance_hint')} icon={IconCash}>
        {fields.allowance}
      </FormSection>
      <FormSection title={t('hrm.termination.section_handover')} description={t('hrm.termination.section_handover_hint')} icon={IconClipboardList}>
        {fields.handover}
      </FormSection>
      {!ro && <FormActions submitLabel={t(doc ? 'hrm.common.save' : 'hrm.common.create_draft')} cancelTo={doc ? undefined : `/hrm/employees/${employeeId}`} />}
      {mutation.dialog}
    </Form>
  )
}

// Allowance is what the server worked out at the last save: the kind, the months and years
// counted, and with access to salaries the average and the amount.
function Allowance({ allowance: a }: { allowance: Termination['allowance'] }) {
  const { t } = useTranslation()
  return (
    <>
      <ReadValue label={t('hrm.termination.allowance_kind')}>{t(`hrm.termination.allowance.${a.kind}`)}</ReadValue>
      <ReadValue label={t('hrm.termination.months_worked')}>{figure.render({ value: String(a.months_worked) }, 'detail')}</ReadValue>
      <ReadValue label={t('hrm.termination.years')}>{t('hrm.termination.years_value', { years: a.years, months: a.months_counted })}</ReadValue>
      {a.amount != null && a.average != null ? (
        <>
          <ReadValue label={t('hrm.termination.average')}>{amount.render(dong(a.average), 'detail')}</ReadValue>
          <ReadValue label={t('hrm.termination.amount')}>{amount.render(dong(a.amount), 'detail')}</ReadValue>
        </>
      ) : (
        <ReadValue label={t('hrm.termination.amount')}>{t('hrm.termination.amount_hidden')}</ReadValue>
      )}
    </>
  )
}
