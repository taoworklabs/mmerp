import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type NewPolicyChange, type PolicyValue } from '@/shared/api/hrm'
import { DateField, DecimalField, Form, FormActions, LinesTable, MoneyField, RadioField, TextField, type LineColumn } from '@/shared/ui/form'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal } from '@/shared/ui/page'
import { usePolicyChanged } from '../hooks/usePolicy'
import { fromForm, policyName, toForm, type ContentForm } from '../policy'

type ProposalForm = ContentForm & { kind: string | null; effective_from: string | null; document: string; promulgated_on: string | null; note: string }

// ProposeModal asks for a new version of a value, starting from the one given; with fixed, for
// another content of that very version.
export function ProposeModal({ value, fixed, onClose }: { value: PolicyValue; fixed?: boolean; onClose: () => void }) {
  const { t } = useTranslation()
  const changed = usePolicyChanged()
  const form = useForm<ProposalForm>({
    mode: 'onTouched',
    defaultValues: {
      ...toForm(value.kind, value.content),
      kind: fixed ? 'bundle_correction' : 'statutory_update',
      effective_from: fixed ? value.effective_from : null,
      document: '',
      promulgated_on: null,
      note: '',
    },
  })
  const law = useWatch({ control: form.control, name: 'kind' }) === 'statutory_update'
  async function save(v: ProposalForm) {
    await unwrap(
      api.POST('/hrm/policy/changes', {
        body: {
          key: value.key,
          effective_from: v.effective_from!,
          kind: v.kind as NewPolicyChange['kind'],
          content: fromForm(value.kind, v),
          document: v.document.trim(),
          promulgated_on: law ? v.promulgated_on : null,
          note: v.note.trim(),
        },
      }),
    )
    await changed()
    notifySuccess(t('hrm.policy.sent'))
    onClose()
  }
  const steps = value.kind === 'brackets'
  return (
    <FormModal open wide={steps} title={t('hrm.policy.propose_for', { name: policyName(t, value.key) })} onOpenChange={onClose}>
      <Form form={form} onSubmit={save} errorFields={{ policy_change_waiting: 'effective_from', ...(steps ? {} : { invalid_policy_value: 'value' }) }}>
        <RadioField
          name="kind"
          label={t('hrm.policy.kind')}
          required
          data={(['statutory_update', 'bundle_correction'] as const).map((k) => ({ value: k, label: t(`hrm.policy.kind.${k}`), description: t(`hrm.policy.kind_hint.${k}`) }))}
        />
        <DateField name="effective_from" label={t('hrm.policy.effective_from')} description={t('hrm.policy.effective_hint')} readOnly={fixed} required />
        <ValueField kind={value.kind} />
        <TextField name="document" label={t('hrm.policy.document')} description={t('hrm.policy.document_hint')} required maxLength={300} />
        {law && <DateField name="promulgated_on" label={t('hrm.policy.promulgated_on')} required />}
        <TextField name="note" label={t(law ? 'hrm.policy.note' : 'hrm.policy.note_correction')} multiline required={!law} maxLength={1000} />
        <FormActions submitLabel={t('hrm.policy.send')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}

function ValueField({ kind }: { kind: PolicyValue['kind'] }) {
  const { t } = useTranslation()
  const label = t('hrm.policy.new_value')
  if (kind === 'amount') return <MoneyField name="value" label={label} required />
  if (kind === 'rate') return <DecimalField name="value" label={label} scale={4} unit="%" required />
  if (kind === 'number') return <DecimalField name="value" label={label} scale={4} required />
  const columns: LineColumn[] = [
    { key: 'upper', header: t('hrm.policy.bracket_upper'), numeric: true, cell: (i, bare) => <MoneyField name={`brackets.${i}.upper`} label={t('hrm.policy.bracket_upper')} bare={bare} /> },
    {
      key: 'rate',
      header: t('hrm.policy.bracket_rate'),
      numeric: true,
      required: true,
      width: 160,
      cell: (i, bare) => <DecimalField name={`brackets.${i}.rate`} label={t('hrm.policy.bracket_rate')} scale={4} required bare={bare} />,
    },
  ]
  return (
    <LinesTable
      label={t('hrm.policy.brackets')}
      name="brackets"
      columns={columns}
      newLine={() => ({ upper: null, rate: '' })}
      addLabel={t('hrm.policy.bracket_add')}
      lineLabel={(n) => t('hrm.policy.bracket_n', { n })}
      removeLabel={(n) => t('hrm.policy.bracket_remove', { n })}
      minLines={1}
    />
  )
}

export type Decision = { decision: 'reject' | 'defer'; reason: string; until: string | null }

// DecisionModal asks why a change is rejected, or why and until when a decision waits.
export function DecisionModal({ decision, send, onClose }: { decision: Decision['decision']; send: (d: Decision) => Promise<unknown>; onClose: () => void }) {
  const { t } = useTranslation()
  const changed = usePolicyChanged()
  const form = useForm<{ reason: string; until: string | null }>({ mode: 'onTouched', defaultValues: { reason: '', until: null } })
  const defer = decision === 'defer'
  async function save(v: { reason: string; until: string | null }) {
    await send({ decision, reason: v.reason.trim(), until: defer ? v.until : null })
    await changed()
    notifySuccess(t(defer ? 'hrm.policy.defer_done' : 'hrm.policy.rejected'))
    onClose()
  }
  return (
    <FormModal open title={t(defer ? 'hrm.policy.defer_title' : 'hrm.policy.reject_title')} onOpenChange={onClose}>
      <Form form={form} onSubmit={save} errorFields={{ invalid_policy_deferral: 'until', policy_reason_required: 'reason' }}>
        {defer && <DateField name="until" label={t('hrm.policy.deferred_until')} description={t('hrm.policy.defer_hint')} required />}
        <TextField name="reason" label={t('hrm.policy.reason')} multiline required maxLength={1000} />
        <FormActions submitLabel={t(defer ? 'hrm.policy.defer' : 'hrm.policy.reject')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}
