import { Anchor, Text } from '@mmerp/ui'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type LegalEntityMonth, type LegalEntityMonths } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import { formatDateTime, formatMonthShort } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { Form, FormActions, IntegerField, TextField } from '@/shared/ui/form'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal } from '@/shared/ui/page'
import { Section } from '@/shared/ui/Section'
import { StatusBadge } from '@/shared/ui/StatusBadge'
import { usePolicyChanged } from '../hooks/usePolicy'

type Row = LegalEntityMonth & { entity: number; name: string }

// EntityMonths: how many people each legal entity insured in the months its rate turns on. A posted
// payroll tells its own; the rest are stated here, and so is that a payroll was put right outside.
export function EntityMonths({ entities, edit }: { entities: LegalEntityMonths[]; edit: boolean }) {
  const { t } = useTranslation()
  const me = useMe()
  const [open, setOpen] = useState<Row | null>(null)
  const rows: Row[] = entities.flatMap((e) => e.months.map((m) => ({ ...m, entity: e.id, name: e.name })))
  const columns: Column<Row>[] = [
    { key: 'name', header: t('hrm.question.legal_entity'), role: 'title', render: (m) => m.name },
    { key: 'month', header: t('hrm.entity_months.month'), role: 'meta', render: (m) => formatMonthShort(m.month) },
    {
      key: 'status',
      header: t('hrm.policy.status'),
      role: 'status',
      kind: 'status',
      render: (m) =>
        m.changed ? (
          <StatusBadge tone="danger">{t('hrm.entity_months.changed')}</StatusBadge>
        ) : m.source === 'missing' ? (
          <StatusBadge tone="warning">{t('hrm.entity_months.missing')}</StatusBadge>
        ) : (
          <Text size="sm" tone="dimmed">
            {t(m.source === 'payroll' ? 'hrm.entity_months.counted' : 'hrm.entity_months.stated')}
          </Text>
        ),
    },
    {
      key: 'people',
      header: t('hrm.entity_months.people'),
      role: 'meta',
      render: (m) =>
        m.most == null ? (m.source === 'payroll' ? t('hrm.entity_months.hidden') : '–') : m.least === m.most ? m.most : t('hrm.entity_months.between', { least: m.least, most: m.most }),
    },
    {
      key: 'source',
      header: t('hrm.entity_months.source'),
      role: 'meta',
      render: (m) =>
        m.payroll_id ? <Anchor render={<Link to={`/hrm/payrolls/${m.payroll_id}`} />}>{t('hrm.entity_months.payroll', { number: m.payroll_number })}</Anchor> : (m.basis ?? '–'),
    },
    {
      key: 'by',
      header: t('hrm.question.confirmed_by'),
      role: 'meta',
      render: (m) => (m.confirmed_at ? t('hrm.question.by_at', { name: m.confirmed_by, at: formatDateTime(m.confirmed_at, me.timezone) }) : '–'),
    },
  ]
  return (
    <Section title={t('hrm.entity_months.title')} description={t('hrm.entity_months.hint')}>
      <DataTable
        label={t('hrm.entity_months.title')}
        columns={columns}
        rows={rows}
        rowKey={(m) => `${m.entity}:${m.month}`}
        onRowClick={edit ? (m) => (m.source !== 'payroll' || m.changed) && setOpen(m) : undefined}
      />
      {open && <MonthModal row={open} onClose={() => setOpen(null)} />}
    </Section>
  )
}

type MonthForm = { least: number | null; most: number | null; basis: string }

function MonthModal({ row, onClose }: { row: Row; onClose: () => void }) {
  const { t } = useTranslation()
  const changed = usePolicyChanged()
  const settle = row.source === 'payroll'
  const form = useForm<MonthForm>({ mode: 'onTouched', defaultValues: { least: settle ? null : row.least, most: settle ? null : row.most, basis: '' } })
  async function save(v: MonthForm) {
    await unwrap(
      api.POST('/hrm/policy/legal-entities/months', {
        body: { legal_entity_id: row.entity, month: row.month, least: settle ? null : v.least, most: settle ? null : v.most, basis: v.basis.trim() },
      }),
    )
    await changed()
    notifySuccess(t('hrm.entity_months.saved'))
    onClose()
  }
  const at = { month: formatMonthShort(row.month), name: row.name }
  return (
    <FormModal open title={t(settle ? 'hrm.entity_months.settle_for' : 'hrm.entity_months.state_for', at)} onOpenChange={onClose}>
      <Form form={form} onSubmit={save}>
        {settle ? (
          <Text>{t('hrm.entity_months.settle_message')}</Text>
        ) : (
          <>
            <IntegerField name="least" label={t('hrm.entity_months.least')} description={t('hrm.entity_months.least_hint')} min={0} required />
            <IntegerField
              name="most"
              label={t('hrm.entity_months.most')}
              description={t('hrm.entity_months.most_hint')}
              min={0}
              required
              rules={{ validate: (v) => v == null || Number(v) >= Number(form.getValues('least') ?? 0) || t('hrm.entity_months.most_below') }}
            />
          </>
        )}
        <TextField name="basis" label={t('hrm.question.answer_basis')} description={t(settle ? 'hrm.entity_months.settle_basis_hint' : 'hrm.entity_months.basis_hint')} multiline required maxLength={500} />
        <FormActions submitLabel={t('hrm.entity_months.save')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}
