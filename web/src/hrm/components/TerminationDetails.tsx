import { Stack } from '@mmerp/ui'
import { IconCash, IconClipboardList, IconUserOff } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Termination, type TerminationFields, type TerminationReason } from '@/shared/api/hrm'
import { useInvalidateRecord } from '@/shared/area'
import { defineFields, FieldEditProvider, FieldGroups, kinds, type FieldGroup } from '@/shared/detail'
import { formatDate, formatMoney, formatNumber } from '@/shared/i18n'
import { Notice } from '@/shared/ui/Notice'
import { terminationDocType } from '../keys'
import { terminationReasons } from './TerminationForm'

// The draft as its page edits it; the allowance itself is the server's, computed from these.
type TerminationEdit = Omit<TerminationFields, 'reason'> & { reason: TerminationReason }

const f = defineFields<TerminationEdit>()

const editModel = (x: Termination): TerminationEdit => ({
  termination_date: x.termination_date,
  reason: x.reason,
  decision_date: x.decision_date ?? null,
  pension_eligible: x.pension_eligible,
  insured_months: x.insured_months,
  paid_months: x.paid_months,
  handover: x.handover ?? null,
  note: x.note ?? null,
})

// TerminationDetails is a termination's values in three cards, with what still stands past the
// date above them; each value is edited in place while it is a draft the user may edit, and a
// change saves the whole draft at the version shown. The allowance's amount shows only with
// access to salaries.
export function TerminationDetails({ termination: x }: { termination: Termination }) {
  const { t } = useTranslation()
  const invalidate = useInvalidateRecord()
  const access = x.allowed_actions.includes('edit') ? 'editable' : 'readonly'
  const model = editModel(x)
  const refresh = () => invalidate(terminationDocType, x.id)
  const a = x.allowance

  async function save(patch: Partial<TerminationEdit>) {
    await unwrap(api.PUT('/hrm/terminations/{id}', { params: { path: { id: x.id } }, body: { version: x.version, ...model, ...patch } }))
    await refresh()
  }

  const months = kinds.number<number>({ min: 0 })
  const groups: FieldGroup<TerminationEdit>[] = [
    {
      key: 'main',
      title: t('hrm.termination.section'),
      icon: IconUserOff,
      column: 'start',
      fields: [
        f.field('termination_date', kinds.date(), { label: t('hrm.termination.date'), access, required: true, hint: t('hrm.termination.date_hint') }),
        f.field('reason', kinds.select(terminationReasons.map((r) => ({ value: r, label: t(`hrm.termination.reason.${r}`) }))), {
          label: t('hrm.termination.reason'),
          access,
          required: true,
        }),
        f.field('decision_date', kinds.date(), { label: t('hrm.termination.decision_date'), access }),
      ],
    },
    {
      key: 'allowance',
      title: t('hrm.termination.section_allowance'),
      icon: IconCash,
      column: 'start',
      fields: [
        f.derived('allowance_kind', { label: t('hrm.termination.allowance_kind'), value: t(`hrm.termination.allowance.${a.kind}`) }),
        f.derived('months_worked', { label: t('hrm.termination.months_worked'), value: formatNumber(a.months_worked) }),
        f.field('insured_months', months, { label: t('hrm.termination.insured_months'), access, required: true, hint: t('hrm.termination.insured_months_hint') }),
        f.field('paid_months', months, { label: t('hrm.termination.paid_months'), access, required: true, hint: t('hrm.termination.paid_months_hint') }),
        f.field('pension_eligible', kinds.flag({ on: t('hrm.common.yes'), off: t('hrm.common.no') }), {
          label: t('hrm.termination.pension_eligible'),
          access,
          required: true,
          hint: t('hrm.termination.pension_eligible_hint'),
        }),
        f.derived('years', { label: t('hrm.termination.years'), value: t('hrm.termination.years_value', { years: a.years, months: a.months_counted }) }),
        ...(a.amount != null && a.average != null
          ? [
              f.derived('average', { label: t('hrm.termination.average'), value: formatMoney(a.average) }),
              f.derived('amount', { label: t('hrm.termination.amount'), value: formatMoney(a.amount) }),
            ]
          : [f.derived('amount', { label: t('hrm.termination.amount'), value: t('hrm.termination.amount_hidden'), wide: true })]),
      ],
    },
    {
      key: 'handover',
      title: t('hrm.termination.section_handover'),
      icon: IconClipboardList,
      column: 'start',
      fields: [
        f.field('handover', kinds.textarea({ maxLength: 4000 }), { label: t('hrm.termination.handover'), access, hint: t('hrm.termination.handover_hint'), wide: true }),
        f.field('note', kinds.textarea({ maxLength: 1000 }), { label: t('hrm.termination.note'), access, wide: true }),
      ],
    },
  ]
  return (
    <Stack gap="md">
      {x.warnings.length > 0 && (
        <Notice tone="warning" title={t('hrm.termination.warnings')}>
          <ul>
            {x.warnings.map((w, i) => (
              <li key={i}>{t(`hrm.termination.warning.${w.code}`, warningParams(w.params))}</li>
            ))}
          </ul>
        </Notice>
      )}
      <FieldEditProvider model={model} save={save} reload={refresh}>
        <FieldGroups groups={groups} />
      </FieldEditProvider>
    </Stack>
  )
}

// Dates in a warning read in the user's format; the other params (numbers, days) as they are.
function warningParams(params: Record<string, unknown> | null | undefined) {
  const out: Record<string, unknown> = { ...params }
  for (const k of ['date', 'start_date', 'end_date']) if (typeof out[k] === 'string') out[k] = formatDate(out[k] as string)
  return out
}
