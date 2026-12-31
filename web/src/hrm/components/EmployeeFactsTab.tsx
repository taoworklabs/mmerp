import { Stack, Text } from '@mmerp/ui'
import { useQuery } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Employee, type EmployeeFact, type JobInsured } from '@/shared/api/hrm'
import { useInvalidateRecord } from '@/shared/area'
import { useMe } from '@/shared/auth/me'
import { formatDate, formatDateTime, formatDecimal, formatMonthShort } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { DecimalField, Form, FormActions, MonthField, SelectField, TextField } from '@/shared/ui/form'
import { Notice } from '@/shared/ui/Notice'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal, TabContent } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { EmptyState } from '@/shared/ui/states'
import { employeeDocType, hrmKeys } from '../keys'
import { factState } from '../values'

// A fact every country shares is named by the app; the policy names its own.
const factName = (t: TFunction, f: EmployeeFact) => f.name ?? t(`hrm.fact.${f.key}`, { defaultValue: f.key })

const options = (t: TFunction, f: EmployeeFact) =>
  f.kind === 'flag'
    ? [
        { value: '1', label: t('hrm.fact.yes') },
        { value: '0', label: t('hrm.fact.no') },
      ]
    : f.options.map((o) => ({ value: o.id, label: o.name || t(`hrm.fact.option.${o.id}`, { defaultValue: o.id }) }))

const valueText = (t: TFunction, f: EmployeeFact, v: string) => options(t, f).find((o) => o.value === v)?.label ?? (f.kind === 'number' ? formatDecimal(v, 6) : t(`hrm.fact.option.${v}`, { defaultValue: v }))

// The months a statement holds, the last one only when something ends it.
const months = (s: EmployeeFact['statements'][number]) => {
  const from = formatMonthShort(s.from.slice(0, 7))
  return s.until ? `${from} – ${formatMonthShort(s.until.slice(0, 7))}` : from
}

// EmployeeFactsTab is what an employee states for insurance and tax. All of it is sensitive: shown
// only with view_sensitive, and each load is audited.
export function EmployeeFactsTab({ employee }: { employee: Employee }) {
  const { t } = useTranslation()
  if (!employee.allowed_actions.includes('view_sensitive')) return <EmptyState title={t('shared.sensitive.no_permission')} />
  return <Facts employee={employee} />
}

function Facts({ employee }: { employee: Employee }) {
  const { t } = useTranslation()
  const me = useMe()
  const invalidate = useInvalidateRecord()
  const canEdit = employee.allowed_actions.includes('edit')
  const [stating, setStating] = useState<EmployeeFact | null>(null)
  const query = useQuery({
    queryKey: hrmKeys.employees.facts(employee.id),
    queryFn: () => unwrap(api.GET('/hrm/employees/{id}/facts', { params: { path: { id: employee.id } } })),
    // Every load writes an audit row; reload only when asked.
    refetchOnWindowFocus: false,
  })
  const close = () => {
    setStating(null)
    // Someone else may have stated it since: what is listed is read again either way.
    void invalidate(employeeDocType, employee.id)
  }
  const columns: Column<EmployeeFact>[] = [
    { key: 'name', header: t('hrm.fact.name'), role: 'title', render: (f) => factName(t, f) },
    {
      key: 'value',
      header: t('hrm.fact.value'),
      role: 'meta',
      render: (f) => {
        const s = f.statements[0]
        if (s && s.outdated) return factState.render({ state: 'outdated' }, 'cell')
        if (s && s.expired) return factState.render({ state: 'expired' }, 'cell')
        if (s) return valueText(t, f, s.value)
        return (
          <Text size="sm" tone="dimmed">
            {f.unstated != null
              ? t('hrm.fact.unstated', { value: valueText(t, f, f.unstated) })
              : f.trial != null
                ? t('hrm.fact.trial', { value: valueText(t, f, f.trial) })
                : t('hrm.fact.unknown')}
          </Text>
        )
      },
    },
    { key: 'from', header: t('hrm.fact.from'), role: 'meta', kind: 'date', render: (f) => (f.statements[0] ? months(f.statements[0]) : null) },
    { key: 'note', header: t('hrm.fact.note'), role: 'meta', render: (f) => f.statements[0]?.note },
    {
      key: 'by',
      header: t('hrm.fact.by'),
      role: 'meta',
      render: (f) => {
        const s = f.statements[0]
        if (!s) return null
        const at = formatDateTime(s.created_at, me.timezone)
        return s.created_by ? t('hrm.fact.by_at', { name: s.created_by, at }) : at
      },
    },
  ]
  return (
    <TabContent>
      <QueryView query={query}>
        {(d) => (
          <Stack gap="md">
            <Notice tone="info" title={t('hrm.fact.hint')}>
              {t('hrm.fact.inert')}
            </Notice>
            {d.insured && <Insured insured={d.insured} />}
            <DataTable label={t('hrm.fact.title')} columns={columns} rows={d.facts} rowKey={(f) => f.key} onRowClick={canEdit ? setStating : undefined} />
            {stating && <StateModal employeeId={employee.id} fact={stating} openFrom={d.open_from} onClose={close} />}
          </Stack>
        )}
      </QueryView>
    </TabContent>
  )
}

// Insured says which of several jobs insures the person this month, and why.
function Insured({ insured: i }: { insured: JobInsured }) {
  const { t } = useTranslation()
  const where = i.here ? t('hrm.fact.insured.here') : (i.legal_entity_name ?? t('hrm.fact.insured.elsewhere'))
  return (
    <Notice tone={i.by === 'suggested' ? 'warning' : 'info'} title={t('hrm.fact.insured.title', { where })}>
      {t(`hrm.fact.insured.${i.by}`)}
      {i.by === 'first' && i.since && ` ${t('hrm.fact.insured.since', { date: formatDate(i.since) })}`}
    </Notice>
  )
}

type Values = { value: string | null; from_month: string | null; note: string }

function StateModal({ employeeId, fact: f, openFrom, onClose }: { employeeId: number; fact: EmployeeFact; openFrom: string; onClose: () => void }) {
  const { t } = useTranslation()
  const form = useForm<Values>({ mode: 'onTouched', defaultValues: { value: null, from_month: openFrom, note: '' } })
  const earliest = t('hrm.fact.from_hint', { month: formatMonthShort(openFrom) })
  const hint = f.lasts ? `${earliest} ${t(`hrm.fact.lasts.${f.lasts}`)}` : earliest
  async function save(v: Values) {
    await unwrap(
      api.POST('/hrm/employees/{id}/facts', {
        params: { path: { id: employeeId } },
        body: { key: f.key, value: String(v.value), from_month: v.from_month!, note: v.note.trim(), replaces: f.last },
      }),
    )
    notifySuccess(t('hrm.fact.saved'))
    onClose()
  }
  return (
    <FormModal open title={t('hrm.fact.state', { name: factName(t, f) })} onOpenChange={onClose}>
      <Form form={form} onSubmit={save}>
        {f.kind === 'number' ? (
          <DecimalField name="value" label={t('hrm.fact.answer')} scale={6} required />
        ) : (
          <SelectField name="value" label={t('hrm.fact.answer')} required data={options(t, f)} />
        )}
        <MonthField name="from_month" label={t('hrm.fact.from_month')} description={hint} required />
        <TextField name="note" label={t('hrm.fact.note')} description={t('hrm.fact.note_hint')} multiline maxLength={500} />
        {f.statements.length > 0 && (
          <Stack gap="xs">
            <Text size="sm" tone="dimmed">
              {t('hrm.fact.earlier')}
            </Text>
            {f.statements.map((s) => (
              <Text key={s.created_at} size="sm">
                {months(s)}: {valueText(t, f, s.value)}
                {s.note ? ` · ${s.note}` : ''}
              </Text>
            ))}
          </Stack>
        )}
        <FormActions submitLabel={t('hrm.fact.save')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}
