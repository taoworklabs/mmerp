import { Anchor, Button, Group, Stack, Text } from '@mmerp/ui'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router'
import { api, unwrap, type PITClassLine } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import { currentYear, formatDate } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { Form, FormActions, LegalEntityFilter, RadioField, TextField, useLegalEntities, YearFilter } from '@/shared/ui/form'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal, ListPage } from '@/shared/ui/page'
import { Section } from '@/shared/ui/Section'
import { ContentSkeleton, EmptyState, ErrorState } from '@/shared/ui/states'
import { amount, code, dong, valueColumn } from '@/shared/value'
import { hrmKeys } from '../keys'
import { employee, taxClassState } from '../values'

// The first year mmerp has the finalisation forms for.
const firstYear = 2026

type TaxClass = NonNullable<PITClassLine['class']>
const classes: TaxClass[] = ['progressive', 'flat', 'non_resident']

const keyOf = (l: PITClassLine) => `${l.payroll_id}-${l.employee_id}`

// PITClassesPage confirms where the tax returns have the payroll lines whose rules did not say so,
// when a contract or a statement speaks against the progressive class. The legal entity and the
// year are on the URL.
export function PITClassesPage() {
  const { t } = useTranslation()
  const me = useMe()
  const [params, setParams] = useSearchParams()
  const entities = useLegalEntities({ product: 'hrm', permission: 'hrm.salary.view' }, params.get('legal_entity_id') ?? undefined)
  const entity = entities.chosen
  const thisYear = currentYear(me.timezone)
  const years = Array.from({ length: Math.max(1, thisYear - firstYear + 1) }, (_, i) => firstYear + i)
  const year = Number(params.get('year')) || Math.max(firstYear, thisYear)
  const set = (key: string, value: string) => {
    const next = new URLSearchParams(params)
    next.set(key, value)
    setParams(next, { replace: true })
  }
  const query = useQuery({
    queryKey: hrmKeys.pitClasses(entity ?? 0, year),
    queryFn: () => unwrap(api.GET('/hrm/pit-classes/{legal_entity}/{year}', { params: { path: { legal_entity: entity!, year } } })),
    enabled: entity !== undefined,
    // Every load writes an audit row; reload only when asked.
    refetchOnWindowFocus: false,
  })

  let body
  if (entities.isPending || (entity !== undefined && query.isPending)) body = <ContentSkeleton />
  else if (entities.isError || query.isError) body = <ErrorState queries={[entities, query]} />
  else if (entity === undefined || !query.data) body = <EmptyState title={t('hrm.reports.no_legal_entity')} />
  else
    body = (
      <Lines
        key={JSON.stringify([entity, year, query.data.lines])}
        entity={entity}
        year={year}
        lines={query.data.lines}
        inferred={query.data.inferred}
        edit={query.data.allowed_actions.includes('edit')}
      />
    )

  return (
    <ListPage
      title={t('hrm.pit_classes.title')}
      description={t('hrm.pit_classes.description')}
      filters={
        <>
          <LegalEntityFilter label={t('hrm.reports.legal_entity')} options={entities.options} value={entity} onChange={(v) => set('legal_entity_id', v)} />
          <YearFilter label={t('hrm.reports.year')} value={year} years={years} onChange={(y) => set('year', String(y))} />
        </>
      }
    >
      {body}
    </ListPage>
  )
}

function Lines({ entity, year, lines, inferred, edit }: { entity: number; year: number; lines: PITClassLine[]; inferred: number; edit: boolean }) {
  const { t } = useTranslation()
  const [picked, setPicked] = useState(new Set<string | number>())
  const [confirming, setConfirming] = useState(false)
  const columns: Column<PITClassLine>[] = [
    valueColumn(code, { key: 'code', header: t('hrm.employee.code'), role: 'title', value: (l) => l.code }),
    valueColumn(employee.as('reference'), { key: 'name', header: t('hrm.employee.full_name'), role: 'meta', value: (l: PITClassLine) => ({ id: l.employee_id, name: l.full_name }) }),
    { key: 'payroll', header: t('hrm.pit_classes.payroll'), role: 'meta', render: (l) => <Anchor render={<Link to={`/hrm/payrolls/${l.payroll_id}`} />}>{l.payroll_number}</Anchor> },
    { key: 'pay_date', header: t('hrm.payroll.pay_date'), role: 'meta', kind: 'date', render: (l) => formatDate(l.pay_date) },
    valueColumn(amount, { key: 'income', header: t('hrm.pit_classes.income'), role: 'meta', value: (l) => dong(l.income) }),
    valueColumn(amount, { key: 'tax', header: t('hrm.pit_classes.tax'), role: 'meta', value: (l) => dong(l.tax) }),
    {
      key: 'signs',
      header: t('hrm.pit_classes.signs'),
      role: 'meta',
      render: (l) => (
        <Stack gap="xs">
          {l.signs.map((s) => (
            <Text key={s} size="sm">
              {t(`hrm.pit_classes.sign.${s}`)}
            </Text>
          ))}
        </Stack>
      ),
    },
    {
      key: 'class',
      header: t('hrm.pit_classes.class'),
      role: 'status',
      kind: 'text',
      render: (l) => (
        <Stack gap="xs">
          {l.computed && <Text size="sm">{t('hrm.pit_classes.computed', { name: t(`hrm.pit_classes.class.${l.computed}`) })}</Text>}
          {taxClassState.render({ state: l.open ? (l.class ? 'changed' : 'open') : 'confirmed' }, 'cell')}
          {l.class && <Text size="sm">{t(`hrm.pit_classes.class.${l.class}`)}</Text>}
          {l.note && (
            <Text size="sm" tone="dimmed">
              {t('hrm.pit_classes.confirmed', { note: l.note, name: l.confirmed_by })}
            </Text>
          )}
        </Stack>
      ),
    },
  ]
  return (
    <Section title={t('hrm.pit_classes.lines', { year })}>
      <Stack gap="md">
        <Text size="sm" tone="dimmed">
          {t('hrm.pit_classes.inferred', { count: inferred })}
        </Text>
        {lines.length === 0 ? (
          <EmptyState title={t('hrm.pit_classes.empty')} />
        ) : (
          <>
            {edit && (
              <Group gap="xs">
                <Button disabled={picked.size === 0} onClick={() => setConfirming(true)}>
                  {t('hrm.pit_classes.confirm')}
                </Button>
                <Button variant="default" onClick={() => setPicked(new Set(lines.filter((l) => l.open).map(keyOf)))}>
                  {t('hrm.pit_classes.pick_open')}
                </Button>
              </Group>
            )}
            <DataTable
              label={t('hrm.pit_classes.lines', { year })}
              columns={columns}
              rows={lines}
              rowKey={keyOf}
              selection={edit ? { selected: picked, onChange: setPicked } : undefined}
            />
          </>
        )}
        {confirming && <ConfirmModal entity={entity} year={year} lines={lines.filter((l) => picked.has(keyOf(l)))} onClose={() => setConfirming(false)} />}
      </Stack>
    </Section>
  )
}

function ConfirmModal({ entity, year, lines, onClose }: { entity: number; year: number; lines: PITClassLine[]; onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const form = useForm<{ class: TaxClass | null; note: string }>({ mode: 'onTouched', defaultValues: { class: null, note: '' } })
  async function save(v: { class: TaxClass | null; note: string }) {
    await unwrap(
      api.PUT('/hrm/pit-classes/{legal_entity}/{year}', {
        params: { path: { legal_entity: entity, year } },
        body: { class: v.class!, note: v.note.trim(), lines: lines.map((l) => ({ payroll_id: l.payroll_id, employee_id: l.employee_id, signs: l.signs, was: l.class })) },
      }),
    )
    notifySuccess(t('hrm.pit_classes.saved'))
    onClose()
    await Promise.all([qc.invalidateQueries({ queryKey: hrmKeys.pitClasses(entity, year) }), qc.invalidateQueries({ queryKey: hrmKeys.pitAuthorisations(entity, year) })])
  }
  return (
    <FormModal open title={t('hrm.pit_classes.confirm')} onOpenChange={onClose}>
      <Form form={form} onSubmit={save}>
        <Text size="sm">{t('hrm.pit_classes.confirming', { count: lines.length })}</Text>
        <RadioField
          name="class"
          label={t('hrm.pit_classes.class')}
          description={t('hrm.pit_classes.class_hint')}
          required
          data={classes.map((c) => ({ value: c, label: t(`hrm.pit_classes.class.${c}`), description: t(`hrm.pit_classes.class_hint.${c}`) }))}
        />
        <TextField name="note" label={t('hrm.pit_classes.note')} description={t('hrm.pit_classes.note_hint')} multiline required maxLength={500} />
        <FormActions submitLabel={t('hrm.pit_classes.confirm')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}
