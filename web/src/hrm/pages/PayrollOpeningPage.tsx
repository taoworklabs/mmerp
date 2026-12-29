import { Anchor, Button, Text } from '@mmerp/ui'
import { IconEdit, IconFileImport } from '@tabler/icons-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { api, unwrap, type PayrollOpening } from '@/shared/api/hrm'
import { DocumentScreen, useDocumentMutation } from '@/shared/document'
import { formatMonth, formatMonthShort, formatNumber } from '@/shared/i18n'
import { ExportButton, ImportDialog } from '@/shared/jobs'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { Form, FormActions, MonthField, RadioField } from '@/shared/ui/form'
import { loaded } from '@/shared/ui/loaded'
import { Notice } from '@/shared/ui/Notice'
import { FormModal } from '@/shared/ui/page'
import { Section } from '@/shared/ui/Section'
import { icon } from '@/shared/ui/theme'
import { amount, dong, valueColumn } from '@/shared/value'
import { useOpening } from '../hooks/useOpening'
import { openingDocType } from '../keys'
import { employee, personOf } from '../values'

type Pay = NonNullable<PayrollOpening['pays']>[number]
type Person = NonNullable<PayrollOpening['people']>[number]
type Month = { month: string; people: number; taxable: number; exempt: number; insurance: number; tax: number }

// PayrollOpeningPage holds what a legal entity paid before it used mmerp: brought in from Excel, summed
// by month to be held against the returns already filed, then approved.
export function PayrollOpeningPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const opening = useOpening(id)
  const [editing, setEditing] = useState(false)
  const state = loaded(opening, { to: '/hrm/payroll-openings', label: t('hrm.openings.back') })
  if (!state.ok) return state.fallback
  const o = state.data
  const can = (a: string) => o.allowed_actions.includes(a)
  const pays = o.pays ?? []
  const off = pays.filter((x) => x.tax_due !== null)
  return (
    <DocumentScreen
      docType={openingDocType}
      doc={o}
      list={{ label: t('hrm.openings.title'), to: '/hrm/payroll-openings' }}
      subtitle={[o.legal_entity_name, t('hrm.opening.from', { month: formatMonth(o.first_month) })]}
      extraActions={() =>
        can('edit') && (
          <Button variant="default" leftSection={<IconEdit {...icon.button} />} onClick={() => setEditing(true)}>
            {t('hrm.opening.edit')}
          </Button>
        )
      }
      notice={
        <>
          {o.nothing_paid && <Notice tone="info">{t('hrm.opening.nothing_paid_notice')}</Notice>}
          {o.pays === null && <Notice tone="info">{t('hrm.opening.hidden')}</Notice>}
          {o.people?.length === 0 && o.status === 'draft' && (
            <Notice tone="info" title={t('hrm.opening.no_people')}>
              {t('hrm.opening.no_people_hint')}
            </Notice>
          )}
          {off.length > 0 && (
            <Notice tone="warning" title={t('hrm.opening.tax_off')}>
              {t('hrm.opening.tax_off_hint')}
            </Notice>
          )}
          {(o.warnings ?? []).length > 0 && (
            <Notice tone="warning" title={t('hrm.opening.not_paid')}>
              {o.warnings
                ?.slice(0, 10)
                .map((w) => `${w.employee.code} · ${w.employee.full_name}`)
                .join(', ')}
              {(o.warnings?.length ?? 0) > 10 && ` ${t('hrm.opening.more_people', { count: (o.warnings?.length ?? 0) - 10 })}`}
            </Notice>
          )}
        </>
      }
      tabs={
        o.pays === null
          ? []
          : [
              { value: 'months', label: t('hrm.opening.tab.months'), content: <Months pays={pays} /> },
              { value: 'pays', label: `${t('hrm.opening.tab.pays')} (${pays.length})`, content: <Pays opening={o} pays={pays} /> },
              { value: 'people', label: `${t('hrm.opening.tab.people')} (${o.people?.length ?? 0})`, content: <People opening={o} people={o.people ?? []} /> },
              { value: 'checklist', label: t('hrm.opening.tab.checklist'), content: <Checklist /> },
            ]
      }
    >
      {editing && <EditOpening opening={o} onClose={() => setEditing(false)} />}
    </DocumentScreen>
  )
}

// Months sums what was paid, a row for each calendar month.
function Months({ pays }: { pays: Pay[] }) {
  const { t } = useTranslation()
  const rows = new Map<string, Month & { who: Set<number> }>()
  for (const x of pays) {
    const m = rows.get(x.month) ?? { month: x.month, people: 0, taxable: 0, exempt: 0, insurance: 0, tax: 0, who: new Set<number>() }
    m.who.add(x.employee.id)
    for (const k of ['taxable', 'exempt', 'insurance', 'tax'] as const) m[k] += x[k]
    rows.set(x.month, { ...m, people: m.who.size })
  }
  const money = (key: 'taxable' | 'exempt' | 'insurance' | 'tax'): Column<Month> => valueColumn(amount, { key, header: t(`hrm.opening.${key}`), role: 'meta', value: (m) => dong(m[key]) })
  return (
    <Section description={t(pays.length > 0 ? 'hrm.opening.months_hint' : 'hrm.opening.no_pays')}>
      {pays.length > 0 && (
        <DataTable
          label={t('hrm.opening.tab.months')}
          rows={[...rows.values()].sort((a, b) => a.month.localeCompare(b.month))}
          rowKey={(m) => m.month}
          columns={[
            { key: 'month', header: t('hrm.opening.month'), role: 'title', render: (m) => formatMonthShort(m.month) },
            { key: 'people', header: t('hrm.opening.people_paid'), role: 'meta', kind: 'number', render: (m) => formatNumber(m.people) },
            money('taxable'),
            money('exempt'),
            money('insurance'),
            money('tax'),
          ]}
        />
      )}
    </Section>
  )
}

function Pays({ opening: o, pays }: { opening: PayrollOpening; pays: Pay[] }) {
  const { t } = useTranslation()
  const money = (key: 'taxable' | 'exempt' | 'insurance' | 'personal_deduction' | 'dependent_deduction' | 'tax'): Column<Pay> =>
    valueColumn(amount, { key, header: t(`hrm.opening.${key}`), role: 'meta', value: (x) => dong(x[key]) })
  return (
    <Section description={t('hrm.opening.pays_hint')} actions={<Excel opening={o} what="pays" count={pays.length} />}>
      {pays.length > 0 && (
        <DataTable
          label={t('hrm.opening.tab.pays')}
          rows={pays}
          rowKey={(x) => `${x.employee.id}:${x.month}:${x.class}`}
          columns={[
            valueColumn(employee.as('reference'), { key: 'employee', header: t('hrm.payroll.employee'), role: 'title', value: (x: Pay) => personOf(x.employee) }),
            { key: 'month', header: t('hrm.opening.month'), role: 'meta', kind: 'date', render: (x) => formatMonthShort(x.month) },
            { key: 'class', header: t('hrm.opening.class'), role: 'meta', render: (x) => t(`hrm.opening.class.${x.class}`) },
            money('tax'),
            {
              key: 'due',
              header: t('hrm.opening.tax_due'),
              role: 'meta',
              kind: 'number',
              render: (x) =>
                x.tax_due !== null && (
                  <Text render={<span />} size="inherit" tone="warning">
                    {formatNumber(x.tax_due)}
                  </Text>
                ),
            },
            money('taxable'),
            money('exempt'),
            money('insurance'),
            money('personal_deduction'),
            money('dependent_deduction'),
          ]}
        />
      )}
    </Section>
  )
}

function People({ opening: o, people }: { opening: PayrollOpening; people: Person[] }) {
  const { t } = useTranslation()
  return (
    <Section description={t('hrm.opening.people_hint')} actions={<Excel opening={o} what="people" count={people.length} />}>
      {people.length > 0 && (
        <DataTable
          label={t('hrm.opening.tab.people')}
          rows={people}
          rowKey={(x) => x.employee.id}
          columns={[
            valueColumn(employee.as('reference'), { key: 'employee', header: t('hrm.payroll.employee'), role: 'title', value: (x: Person) => personOf(x.employee) }),
            valueColumn(amount, { key: 'insured', header: t('hrm.opening.insured_salary'), role: 'meta', value: (x: Person) => dong(x.insured_salary) }),
            { key: 'overtime', header: t('hrm.opening.overtime_hours'), role: 'meta', kind: 'number', render: (x) => formatNumber(Number(x.overtime_hours || 0)) },
          ]}
        />
      )}
    </Section>
  )
}

// Excel takes one of the two tables out, listed with who to fill in while it is empty, and back.
function Excel({ opening: o, what, count }: { opening: PayrollOpening; what: 'pays' | 'people'; count: number }) {
  const { t } = useTranslation()
  // The version the file will replace, as seen when the dialog opened.
  const [version, setVersion] = useState<number | null>(null)
  const kind = `hrm.payroll_opening_${what}`
  const editable = o.allowed_actions.includes('import')
  return (
    <>
      <ExportButton key={o.version} kind={kind} params={{ opening_id: o.id }} label={t(count > 0 || !editable ? 'hrm.opening.export' : 'hrm.opening.export_blank')} />
      {editable && (
        <Button variant="default" leftSection={<IconFileImport {...icon.button} />} onClick={() => setVersion(o.version)}>
          {t('hrm.opening.import')}
        </Button>
      )}
      {version !== null && (
        <ImportDialog
          kind={kind}
          params={{ opening_id: o.id, version }}
          title={t(`hrm.opening.import_${what}`)}
          description={t(`hrm.opening.import_${what}_hint`)}
          writes={{ docType: openingDocType, id: o.id }}
          onClose={() => setVersion(null)}
        />
      )}
    </>
  )
}

const checklist = [
  { key: 'employees', to: '/hrm/employees' },
  { key: 'contracts', to: '/hrm/contracts' },
  { key: 'dependents', to: '/hrm/employees' },
  { key: 'leave', to: '/hrm/employees' },
  { key: 'headcount', to: '/hrm/policy' },
] as const

// Checklist names what else is carried over, each where it is entered.
function Checklist() {
  const { t } = useTranslation()
  return (
    <Section description={t('hrm.opening.checklist_hint')}>
      <ul>
        {checklist.map((x) => (
          <li key={x.key}>
            <Anchor render={<Link to={x.to} />}>{t(`hrm.opening.check.${x.key}`)}</Anchor>
            <Text size="sm" tone="dimmed">
              {t(`hrm.opening.check.${x.key}_hint`)}
            </Text>
          </li>
        ))}
      </ul>
    </Section>
  )
}

type Values = { first_month: string | null; paid: 'something' | 'nothing' }

function EditOpening({ opening: o, onClose }: { opening: PayrollOpening; onClose: () => void }) {
  const { t } = useTranslation()
  const mutation = useDocumentMutation(openingDocType, o.id, o.version, { onReload: onClose })
  const form = useForm<Values>({ mode: 'onTouched', defaultValues: { first_month: o.first_month, paid: o.nothing_paid ? 'nothing' : 'something' } })
  async function save(v: Values) {
    await mutation.run((version) =>
      unwrap(api.PUT('/hrm/payroll-openings/{id}', { params: { path: { id: o.id } }, body: { version, first_month: v.first_month ?? '', nothing_paid: v.paid === 'nothing' } })),
    )
    onClose()
  }
  const pays = o.pays?.length ?? 0
  return (
    <>
      <FormModal open title={t('hrm.opening.edit')} onOpenChange={onClose}>
        <Form form={form} onSubmit={save}>
          <MonthField name="first_month" label={t('hrm.opening.first_month')} description={t('hrm.opening.first_month_hint')} required />
          <RadioField
            name="paid"
            label={t('hrm.opening.paid_before')}
            required
            data={(['something', 'nothing'] as const).map((v) => ({
              value: v,
              label: t(`hrm.opening.${v}_paid`),
              description: v === 'nothing' && pays > 0 ? t('hrm.opening.nothing_paid_drops', { count: pays }) : t(`hrm.opening.${v}_paid_hint`),
            }))}
          />
          <FormActions submitLabel={t('hrm.common.save')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
        </Form>
      </FormModal>
      {mutation.dialog}
    </>
  )
}
