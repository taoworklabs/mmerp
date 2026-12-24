import { IconFileText, IconListDetails } from '@tabler/icons-react'
import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type JournalEntry, type JournalEntryLine } from '@/shared/api/accounting'
import { useDocumentMutation } from '@/shared/document'
import { formatNumber } from '@/shared/i18n'
import { orgUnit, partner } from '@/shared/master'
import {
  DateField,
  Form,
  FormActions,
  FormRow,
  FormSection,
  LegalEntityField,
  LinesTable,
  LinesTotals,
  MoneyField,
  SelectField,
  TextField,
  orgUnitOptions,
  useLegalEntities,
  useOrgUnits,
  type ErrorFields,
  type LineColumn,
} from '@/shared/ui/form'
import { amount } from '@/shared/value'
import { accountOptions, legalEntityOf, useAccounts } from '../hooks/useAccounting'
import { AccountingPartnerPicker } from './AccountingPartnerPicker'
import { journalEntryDocType } from '../keys'
import { savedPartner } from '../balance'
import { keepUnitsIn, subtree } from '../tree'
import { account, entrySide } from '../values'

type LineValues = {
  account_id: string | null
  partner_id: string | null
  org_unit_id: string | null
  description: string
  debit: number | null
  credit: number | null
}

type Values = { date: string | null; legal_entity_id: string | null; description: string; lines: LineValues[] }

const emptyLine: LineValues = { account_id: null, partner_id: null, org_unit_id: null, description: '', debit: null, credit: null }

function defaults(doc?: JournalEntry): Values {
  return {
    date: doc?.date ?? null,
    legal_entity_id: doc ? String(doc.legal_entity_id) : null,
    description: doc?.description ?? '',
    lines: doc
      ? doc.lines.map((l) => ({
          account_id: String(l.account_id),
          partner_id: l.partner_id ? String(l.partner_id) : null,
          org_unit_id: l.org_unit_id ? String(l.org_unit_id) : null,
          description: l.description ?? '',
          debit: l.debit || null,
          credit: l.credit || null,
        }))
      : [{ ...emptyLine }, { ...emptyLine }],
  }
}

const errorFields: ErrorFields<Values> = {
  journal_entry_description_required: 'description',
  accounting_not_started: 'date',
  account_not_postable: 'lines.*.account_id',
  line_side_invalid: 'lines.*.debit',
  line_amount_invalid: 'lines.*.debit',
  line_org_unit_invalid: 'lines.*.org_unit_id',
  journal_line_partner_required: 'lines.*.partner_id',
  journal_line_partner_not_allowed: 'lines.*.partner_id',
}

type Line = JournalEntry['lines'][number]

type Props = {
  doc?: JournalEntry
  // A new entry: called with its id once created.
  onCreated?: (id: number) => Promise<void>
}

// JournalEntryForm creates a manual journal entry, or edits one whose allowed_actions has edit;
// otherwise it shows it read-only. Each line books one amount on one side of one account.
export function JournalEntryForm({ doc, onCreated }: Props) {
  const { t } = useTranslation()
  const mutation = useDocumentMutation(journalEntryDocType, doc?.id ?? 0, doc?.version ?? 0)
  // One id per opened form: sending it twice returns the entry made the first time.
  const [requestId] = useState(() => crypto.randomUUID())
  const form = useForm<Values>({ mode: 'onTouched', defaultValues: defaults(doc) })
  const ro = doc ? !doc.allowed_actions.includes('edit') : false
  const { data: accounts, isError: accountsFailed, isPending: accountsPending } = useAccounts()
  // An empty list must not read as "no accounts" while they load or when they failed to.
  const noAccounts = accountsFailed ? t('shared.form.search_failed') : accountsPending ? t('shared.state.loading') : undefined
  const entities = useLegalEntities({}).options
  const units = useOrgUnits({}).data ?? []
  // Only postable accounts take lines; a saved line's account still shows.
  const saved = new Set(doc?.lines.map((l) => l.account_id))
  const accountChoices = accountOptions(accounts, (a) => (a.active && a.postable) || saved.has(a.id))
  // A line names a partner exactly when its account is tracked by partner.
  const trackedIds = new Set(accounts?.filter((a) => a.by_partner).map((a) => a.id))
  const tracked = (accountId: string | null) => !!accountId && trackedIds.has(Number(accountId))
  // A line's org unit must belong to the entry's legal entity.
  const inEntity = subtree(units, Number(form.watch('legal_entity_id')))
  const unitChoices = orgUnitOptions(units.filter((u) => inEntity.has(u.id))).map(({ value, label }) => ({ value, label }))

  // Changing the legal entity drops the org units of lines that are not under the new one.
  useEffect(() => {
    const sub = form.watch((v, { name }) => {
      if (name !== 'legal_entity_id' || !v.legal_entity_id || units.length === 0) return
      form.setValue('lines', keepUnitsIn(form.getValues('lines'), units, Number(v.legal_entity_id)))
    })
    return () => sub.unsubscribe()
  }, [form, units])

  // Totals are the server's, as of the last save; a new entry has none yet.
  const totals = doc && (
    <LinesTotals
      note={ro ? undefined : t('accounting.entry.totals_saved')}
      rows={[
        [t('accounting.entry.total_debit'), formatNumber(doc.total_debit)],
        [t('accounting.entry.total_credit'), formatNumber(doc.total_credit)],
      ]}
    />
  )

  async function save(v: Values) {
    const body = {
      date: v.date ?? '',
      legal_entity_id: Number(v.legal_entity_id),
      description: v.description.trim(),
      lines: v.lines.map(
        (l): JournalEntryLine => ({
          account_id: Number(l.account_id),
          partner_id: tracked(l.account_id) && l.partner_id ? Number(l.partner_id) : undefined,
          org_unit_id: l.org_unit_id ? Number(l.org_unit_id) : undefined,
          description: l.description.trim() || undefined,
          debit: l.debit ?? 0,
          credit: l.credit ?? 0,
        }),
      ),
    }
    if (doc) {
      await mutation.run((version) => unwrap(api.PUT('/accounting/journal-entries/{id}', { params: { path: { id: doc.id } }, body: { version, ...body } })))
      return
    }
    const { id } = await unwrap(api.POST('/accounting/journal-entries', { body: { request_id: requestId, ...body } }))
    await onCreated?.(id)
  }

  // Read-only, a column no line fills is left out.
  const lineColumns: LineColumn<Line>[] = [
    {
      key: 'account',
      header: t('accounting.line.account_col'),
      names: true,
      required: true,
      width: 240,
      value: (l) => account.as('reference').render({ id: l.account_id, code: l.account_code, name: l.account_name }, 'cell'),
      cell: (i, bare) => <SelectField name={`lines.${i}.account_id`} label={t('accounting.line.account', { n: i + 1 })} bare={bare} required data={accountChoices} nothingFound={noAccounts} />,
    },
    {
      key: 'partner',
      header: t('accounting.line.partner_col'),
      width: 220,
      value: doc?.lines.some((l) => l.partner_id) ? (l) => partner.as('reference').render({ id: l.partner_id, name: l.partner_name, code: l.partner_code }, 'cell') : undefined,
      cell: (i, bare) => {
        if (!tracked(form.watch(`lines.${i}.account_id`))) return null
        const current = savedPartner(doc?.lines[i], form.watch(`lines.${i}.partner_id`))
        return <AccountingPartnerPicker name={`lines.${i}.partner_id`} label={t('accounting.line.partner', { n: i + 1 })} bare={bare} required current={current} />
      },
    },
    {
      key: 'description',
      header: t('accounting.line.description_col'),
      value: doc?.lines.some((l) => l.description) ? (l) => l.description ?? '' : undefined,
      cell: (i, bare) => <TextField name={`lines.${i}.description`} label={t('accounting.line.description', { n: i + 1 })} bare={bare} maxLength={500} />,
    },
    {
      key: 'org_unit',
      header: t('accounting.line.org_unit_col'),
      width: 200,
      value: doc?.lines.some((l) => l.org_unit_id) ? (l) => orgUnit.as('reference').render(units.find((u) => u.id === l.org_unit_id) ?? null, 'cell') : undefined,
      cell: (i, bare) => <SelectField name={`lines.${i}.org_unit_id`} label={t('accounting.line.org_unit', { n: i + 1 })} bare={bare} clearable data={unitChoices} />,
    },
    {
      key: 'debit',
      header: t('accounting.side.debit_money'),
      numeric: true,
      width: 160,
      value: (l) => amount.render(entrySide(l.debit), 'cell'),
      cell: (i, bare) => <MoneyField name={`lines.${i}.debit`} label={t('accounting.line.debit', { n: i + 1 })} bare={bare} />,
    },
    {
      key: 'credit',
      header: t('accounting.side.credit_money'),
      numeric: true,
      width: 160,
      value: (l) => amount.render(entrySide(l.credit), 'cell'),
      cell: (i, bare) => <MoneyField name={`lines.${i}.credit`} label={t('accounting.line.credit', { n: i + 1 })} bare={bare} />,
    },
  ]

  return (
    <Form form={form} onSubmit={save} errorFields={errorFields}>
      <FormSection title={t('accounting.entry.section.general')} description={t('accounting.entry.section.general_hint')} icon={IconFileText}>
        <DateField name="date" label={t('accounting.entry.date')} required readOnly={ro} />
        {ro ? (
          <SelectField name="legal_entity_id" label={t('accounting.common.legal_entity')} data={entities} readOnly read={doc && orgUnit.as('reference').render(legalEntityOf(entities, doc.legal_entity_id), 'detail')} />
        ) : (
          <LegalEntityField name="legal_entity_id" label={t('accounting.common.legal_entity')} product="accounting" permission="accounting.entry.edit" required />
        )}
        <TextField name="description" label={t('accounting.entry.description')} required maxLength={500} wide readOnly={ro} />
      </FormSection>
      <FormSection
        title={t('accounting.entry.section.lines')}
        description={t(ro ? 'accounting.entry.section.lines_hint_ro' : 'accounting.entry.section.lines_hint')}
        icon={IconListDetails}
        wide
      >
        <FormRow>
          {ro && doc ? (
            <LinesTable readOnly label={t('accounting.entry.section.lines')} columns={lineColumns} lines={doc.lines} lineLabel={(n) => t('accounting.line.title', { n })} footer={totals} />
          ) : (
            <LinesTable
              name="lines"
              label={t('accounting.entry.section.lines')}
              columns={lineColumns}
              newLine={() => ({ ...emptyLine })}
              addLabel={t('accounting.line.add')}
              lineLabel={(n) => t('accounting.line.title', { n })}
              removeLabel={(n) => t('accounting.line.remove', { n })}
              minLines={2}
              footer={totals}
            />
          )}
        </FormRow>
      </FormSection>
      {!ro && <FormActions submitLabel={t(doc ? 'accounting.common.save' : 'accounting.common.create_draft')} cancelTo={doc ? undefined : '/accounting/journal-entries'} />}
      {mutation.dialog}
    </Form>
  )
}
