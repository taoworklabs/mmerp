import { Text } from '@mmerp/ui'
import { IconCash, IconFileText, IconListDetails } from '@tabler/icons-react'
import { useState } from 'react'
import type { TFunction } from 'i18next'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Contract, type ContractFields } from '@/shared/api/hrm'
import { useDocumentMutation } from '@/shared/document'
import { CheckboxField, DateField, Form, FormActions, FormRow, FormSection, LinesTable, MoneyField, ReadValue, SelectField, TextField, type LineColumn, type ErrorFields } from '@/shared/ui/form'
import { amount, dong } from '@/shared/value'
import { useContractTypes } from '../hooks/useContract'
import { contractDocType } from '../keys'

export type Line = { kind: 'allowance' | 'support'; name: string; amount: number | null; taxable: boolean; insured?: boolean | null }
// In the form a choice is text, and none is made yet for a support from before it was asked.
type LineValues = Omit<Line, 'insured'> & { insured: 'yes' | 'no' | null }

type Values = {
  contract_type_id: string | null
  start_date: string | null
  end_date: string | null
  part_time: boolean
  salary: number | null
  lines: LineValues[]
}

const errorFields: ErrorFields<Values> = {
  contract_end_before_start: 'end_date',
  contract_end_required: 'end_date',
  contract_end_not_allowed: 'end_date',
  appendix_outside_contract: 'start_date',
  contract_type_inactive: 'contract_type_id',
  invalid_contract_terms: 'salary',
  contract_line_name_required: 'lines.*.name',
  invalid_contract_line_amount: 'lines.*.amount',
  contract_line_insured_required: 'lines.*.insured',
}

type Props = {
  // The saved contract: a draft the user may edit is edited here, otherwise it shows read-only.
  doc?: Contract
  // A new one's employee, and for an appendix its original (whose terms it starts from).
  employeeId?: number
  parent?: Contract
  onCreated?: (id: number) => Promise<void>
}

// ContractForm creates a contract or an appendix, and edits a draft on its page as a whole: one
// save at the version shown. Without access to salaries the terms say so and nothing is edited.
export function ContractForm({ doc, employeeId, parent, onCreated }: Props) {
  const { t } = useTranslation()
  // One id per opened form: sending it twice returns the document made the first time.
  const [requestId] = useState(() => crypto.randomUUID())
  const types = useContractTypes()
  const appendix = doc ? doc.parent_id !== null && doc.parent_id !== undefined : !!parent
  const terms = doc ? (doc.terms ?? null) : (parent?.terms ?? null)
  const hidden = !!doc && !terms
  const ro = doc ? !doc.allowed_actions.includes('edit') || hidden : false
  const mutation = useDocumentMutation(contractDocType, doc?.id ?? 0, doc?.version ?? 0)
  const form = useForm<Values>({
    mode: 'onTouched',
    defaultValues: {
      contract_type_id: doc ? String(doc.contract_type_id) : parent ? String(parent.contract_type_id) : null,
      start_date: doc?.start_date ?? null,
      end_date: doc?.end_date ?? null,
      part_time: (doc ?? parent)?.part_time ?? false,
      salary: terms?.salary ?? null,
      lines: terms?.lines.map((l) => ({ ...l, insured: l.insured == null ? null : l.insured ? 'yes' : 'no' })) ?? [],
    },
  })
  // Inactive kinds stay visible on contracts that already use them.
  const current = form.watch('contract_type_id')
  // The kind decides whether an original has an end date; the API checks the same.
  const fixedTerm = types.data?.find((x) => String(x.id) === current)?.fixed_term ?? false
  const options = (types.data ?? []).filter((x) => x.active || String(x.id) === current).map((x) => ({ value: String(x.id), label: x.name }))
  // Read before the kinds load, or by whom may not list them, the saved kind keeps its name.
  if (doc && !options.some((o) => o.value === String(doc.contract_type_id))) options.push({ value: String(doc.contract_type_id), label: doc.contract_type_name })

  async function save(v: Values) {
    const body: ContractFields = {
      contract_type_id: Number(v.contract_type_id),
      start_date: v.start_date ?? '',
      end_date: appendix || !fixedTerm ? null : v.end_date,
      part_time: v.part_time,
      terms: {
        salary: v.salary ?? 0,
        lines: v.lines.map((l) => ({ kind: l.kind, name: l.name.trim(), amount: l.amount ?? 0, taxable: l.kind === 'allowance' || l.taxable, insured: l.kind === 'allowance' ? null : l.insured && l.insured === 'yes' })),
      },
    }
    if (doc) {
      await mutation.run((version) => unwrap(api.PUT('/hrm/contracts/{id}', { params: { path: { id: doc.id } }, body: { version, ...body } })))
      return
    }
    const { id } = await unwrap(api.POST('/hrm/contracts', { body: { request_id: requestId, employee_id: employeeId ?? 0, parent_id: parent?.id, ...body } }))
    await onCreated?.(id)
  }

  const mainInputs = (
    <>
      <SelectField name="contract_type_id" label={t('hrm.contract.kind')} required readOnly={appendix || ro} data={options} />
      <DateField name="start_date" label={t('hrm.contract.start_date')} required readOnly={ro} />
      {!appendix &&
        (fixedTerm || (ro && doc?.end_date) ? (
          <DateField name="end_date" label={t('hrm.contract.end_date')} description={t('hrm.contract.end_date_required_hint')} required readOnly={ro} />
        ) : (
          doc && <ReadValue label={t('hrm.contract.end_date')}>{t('hrm.contract.no_end')}</ReadValue>
        ))}
      {ro && doc?.part_time == null ? (
        <ReadValue label={t('hrm.contract.part_time')}>{t('hrm.contract.not_stated')}</ReadValue>
      ) : (
        <CheckboxField name="part_time" label={t('hrm.contract.part_time')} description={t('hrm.contract.part_time_hint')} readOnly={ro} />
      )}
    </>
  )
  const linesTable = ro ? (
    <SavedLines lines={terms?.lines ?? []} />
  ) : (
    <LinesTable
      name="lines"
      label={t('hrm.contract.section_lines')}
      columns={lineColumns(t)}
      newLine={() => ({ kind: 'allowance', name: '', amount: null, taxable: true, insured: null })}
      addLabel={t('hrm.contract.add_line')}
      lineLabel={(n) => t('hrm.contract.line_title', { n })}
      removeLabel={(n) => t('hrm.contract.remove_line', { n })}
    />
  )

  return (
    <Form form={form} onSubmit={save} errorFields={errorFields}>
      <FormSection
        title={t(appendix ? 'hrm.contract.section_appendix' : 'hrm.contract.section')}
        description={t(appendix ? 'hrm.contract.section_appendix_hint' : 'hrm.contract.section_hint')}
        icon={IconFileText}
      >
        {mainInputs}
      </FormSection>
      <FormSection title={t('hrm.contract.section_terms')} description={t('hrm.contract.section_terms_hint')} icon={IconCash}>
        {hidden ? (
          <ReadValue label={t('hrm.contract.salary')}>{t('hrm.contract.terms_hidden')}</ReadValue>
        ) : (
          <MoneyField name="salary" label={t('hrm.contract.salary')} required readOnly={ro} />
        )}
      </FormSection>
      {!hidden && (
        <FormSection title={t('hrm.contract.section_lines')} description={t('hrm.contract.section_lines_hint')} icon={IconListDetails} wide>
          <FormRow>{linesTable}</FormRow>
        </FormSection>
      )}
      {!ro && <FormActions submitLabel={t(doc ? 'hrm.common.save' : 'hrm.common.create_draft')} cancelTo={doc ? undefined : `/hrm/employees/${employeeId}?tab=contracts`} />}
      {mutation.dialog}
    </Form>
  )
}

// lineColumns are the allowances and supports of the terms, one row each; only a support may be tax-free.
export function lineColumns(t: TFunction): LineColumn<Line>[] {
  return [
    {
      key: 'kind',
      header: t('hrm.contract.line_kind_col'),
      required: true,
      width: 168,
      value: (l) => t(`hrm.contract.line.${l.kind}`),
      cell: (i, bare) => (
        <SelectField
          name={`lines.${i}.kind`}
          label={t('hrm.contract.line_kind', { n: i + 1 })}
          bare={bare}
          required
          data={[
            { value: 'allowance', label: t('hrm.contract.line.allowance') },
            { value: 'support', label: t('hrm.contract.line.support') },
          ]}
        />
      ),
    },
    {
      key: 'name',
      header: t('hrm.contract.line_name_col'),
      required: true,
      value: (l) => l.name,
      cell: (i, bare) => <TextField name={`lines.${i}.name`} label={t('hrm.contract.line_name', { n: i + 1 })} bare={bare} required maxLength={200} />,
    },
    {
      key: 'amount',
      header: t('hrm.contract.line_amount_col'),
      numeric: true,
      required: true,
      width: 128,
      value: (l) => amount.render(l.amount === null ? null : dong(l.amount), 'cell'),
      cell: (i, bare) => <MoneyField name={`lines.${i}.amount`} label={t('hrm.contract.line_amount', { n: i + 1 })} bare={bare} required />,
    },
    {
      key: 'taxable',
      header: t('hrm.contract.line_taxable_col'),
      width: 72,
      value: (l) => (l.kind === 'support' ? t(l.taxable ? 'hrm.common.yes' : 'hrm.common.no') : ''),
      cell: (i, bare) => <TaxableCell index={i} bare={bare} />,
    },
    {
      key: 'insured',
      header: t('hrm.contract.line_insured_col'),
      width: 132,
      value: (l) => (l.kind === 'support' ? (l.insured == null ? t('hrm.contract.not_stated') : t(l.insured ? 'hrm.common.yes' : 'hrm.common.no')) : ''),
      cell: (i, bare) => <InsuredCell index={i} bare={bare} />,
    },
  ]
}

// TaxableCell asks only of a support; an allowance is always taxable.
function TaxableCell({ index, bare }: { index: number; bare: boolean }) {
  const { t } = useTranslation()
  const kind = useWatch({ name: `lines.${index}.kind` }) as Line['kind']
  if (kind !== 'support') return null
  return <CheckboxField name={`lines.${index}.taxable`} label={t('hrm.contract.line.taxable')} bare={bare} />
}

// InsuredCell asks only of a support, and picks nothing for the user; an allowance is always insured.
function InsuredCell({ index, bare }: { index: number; bare: boolean }) {
  const { t } = useTranslation()
  const kind = useWatch({ name: `lines.${index}.kind` }) as Line['kind']
  if (kind !== 'support') return null
  return (
    <SelectField
      name={`lines.${index}.insured`}
      label={t('hrm.contract.line_insured', { n: index + 1 })}
      bare={bare}
      required
      data={[
        { value: 'yes', label: t('hrm.common.yes') },
        { value: 'no', label: t('hrm.common.no') },
      ]}
    />
  )
}

// SavedLines shows the allowances and supports of a contract that is not edited.
function SavedLines({ lines }: { lines: Line[] }) {
  const { t } = useTranslation()
  if (lines.length === 0)
    return (
      <Text size="sm" tone="dimmed">
        {t('hrm.contract.no_lines')}
      </Text>
    )
  return <LinesTable readOnly label={t('hrm.contract.section_lines')} columns={lineColumns(t)} lines={lines} lineLabel={(n) => t('hrm.contract.line_title', { n })} />
}
