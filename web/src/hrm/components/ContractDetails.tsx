import { Stack, Text } from '@mmerp/ui'
import { IconCash, IconFileText } from '@tabler/icons-react'
import { useEffect, useRef } from 'react'
import { FormProvider, useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Contract } from '@/shared/api/hrm'
import { useInvalidateRecord } from '@/shared/area'
import { defineFields, defineKind, FieldEditProvider, FieldGroups, kinds, type EditorProps, type FieldGroup } from '@/shared/detail'
import { LinesTable } from '@/shared/ui/form'
import { useContractTypes } from '../hooks/useContract'
import { contractDocType } from '../keys'
import { lineColumns, SavedLines, type Line } from './ContractForm'

// The draft as its page edits it: the header and the terms (salary and lines), which save together.
type ContractEdit = { contract_type_id: number; start_date: string; end_date: string | null; salary: number; lines: Line[] }

const f = defineFields<ContractEdit>()

// LinesEditor edits the allowances and supports as the table the create form uses, in a form of its
// own whose every change goes to the popover's draft.
function LinesEditor({ value, onChange, error }: EditorProps<Line[]>) {
  const { t } = useTranslation()
  const form = useForm<{ lines: Line[] }>({ defaultValues: { lines: value } })
  const changed = useRef(onChange)
  changed.current = onChange
  useEffect(() => {
    const sub = form.watch((v) => changed.current((v.lines ?? []) as Line[]))
    return () => sub.unsubscribe()
  }, [form])
  return (
    <FormProvider {...form}>
      <Stack gap="xs">
        <LinesTable
          name="lines"
          label={t('hrm.contract.section_lines')}
          columns={lineColumns(t)}
          newLine={() => ({ kind: 'allowance', name: '', amount: null, taxable: true })}
          addLabel={t('hrm.contract.add_line')}
          lineLabel={(n) => t('hrm.contract.line_title', { n })}
          removeLabel={(n) => t('hrm.contract.remove_line', { n })}
        />
        {error && (
          <Text size="sm" tone="danger" role="alert">
            {error}
          </Text>
        )}
      </Stack>
    </FormProvider>
  )
}

const linesKind = defineKind<Line[]>({
  display: (lines) => <SavedLines lines={lines} />,
  Editor: LinesEditor,
  // Names trimmed; an allowance is always taxable.
  normalize: (lines) => lines.map((l) => ({ ...l, name: l.name.trim(), taxable: l.kind === 'allowance' || l.taxable })),
  check: (lines, t) => (lines.some((l) => !l.name || l.amount === null) ? t('shared.form.required') : null),
  width: 720,
})

// ContractDetails is a contract's values in two cards (the contract, then its salary, allowances and
// supports), each edited in place while it is a draft the user may edit; a change saves the whole
// draft at the version shown. Without access to salaries the terms say so and nothing is edited.
export function ContractDetails({ contract: c }: { contract: Contract }) {
  const { t } = useTranslation()
  const invalidate = useInvalidateRecord()
  const types = useContractTypes()
  const appendix = c.parent_id !== null && c.parent_id !== undefined
  const terms = c.terms ?? null
  const access = c.allowed_actions.includes('edit') && terms ? 'editable' : 'readonly'
  const model: ContractEdit = {
    contract_type_id: c.contract_type_id,
    start_date: c.start_date,
    end_date: c.end_date ?? null,
    salary: terms?.salary ?? 0,
    lines: terms?.lines.map((l) => ({ ...l })) ?? [],
  }
  const refresh = () => invalidate(contractDocType, c.id)
  // The kind decides whether an original has an end date; the API checks the same.
  const fixedTerm = types.data?.find((x) => x.id === c.contract_type_id)?.fixed_term ?? false

  async function save(patch: Partial<ContractEdit>) {
    const v = { ...model, ...patch }
    const fixed = types.data?.find((x) => x.id === v.contract_type_id)?.fixed_term ?? false
    const body = {
      version: c.version,
      contract_type_id: v.contract_type_id,
      start_date: v.start_date,
      end_date: appendix || !fixed ? null : v.end_date,
      terms: { salary: v.salary, lines: v.lines.map((l) => ({ ...l, amount: l.amount ?? 0 })) },
    }
    await unwrap(api.PUT('/hrm/contracts/{id}', { params: { path: { id: c.id } }, body }))
    await refresh()
  }

  // Inactive kinds stay readable on contracts that already use them.
  const choices = (types.data ?? []).filter((x) => x.active || x.id === c.contract_type_id).map((x) => ({ value: x.id, label: x.name }))
  const groups: FieldGroup<ContractEdit>[] = [
    {
      key: 'main',
      title: t(appendix ? 'hrm.contract.section_appendix' : 'hrm.contract.section'),
      icon: IconFileText,
      column: 'start',
      fields: [
        // An appendix keeps its contract's kind.
        f.field('contract_type_id', kinds.selectId(choices), {
          label: t('hrm.contract.kind'),
          access: appendix ? 'readonly' : access,
          required: true,
          display: () => c.contract_type_name,
        }),
        f.field('start_date', kinds.date(), { label: t('hrm.contract.start_date'), access, required: true }),
        ...(appendix
          ? []
          : [
              fixedTerm || c.end_date
                ? f.field('end_date', kinds.date(), { label: t('hrm.contract.end_date'), access, required: fixedTerm, hint: t('hrm.contract.end_date_required_hint') })
                : f.derived('end_date', { label: t('hrm.contract.end_date'), value: t('hrm.contract.no_end') }),
            ]),
      ],
    },
    {
      key: 'terms',
      title: t('hrm.contract.section_terms'),
      icon: IconCash,
      column: 'start',
      fields: terms
        ? [
            f.field('salary', kinds.money(), { label: t('hrm.contract.salary'), access, required: true }),
            f.field('lines', linesKind, { label: t('hrm.contract.section_lines'), access, wide: true }),
          ]
        : [f.derived('terms', { label: t('hrm.contract.salary'), value: t('hrm.contract.terms_hidden'), wide: true })],
    },
  ]
  return (
    <FieldEditProvider model={model} save={save} reload={refresh}>
      <FieldGroups groups={groups} />
    </FieldEditProvider>
  )
}
