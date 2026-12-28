import { InlineMessage, Stack, Text } from '@mmerp/ui'
import { useQuery } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type EntityImpact, type ImpactMonth, type ImpactPerson, type ImpactProblem, type PayColumn } from '@/shared/api/hrm'
import { formatDate, formatMonthShort, formatNumber } from '@/shared/i18n'
import { orgUnit } from '@/shared/master'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { Notice } from '@/shared/ui/Notice'
import { FormModal } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { ContentSkeleton } from '@/shared/ui/states'
import { amount, dong, valueColumn } from '@/shared/value'
import { hrmKeys } from '../keys'
import { itemName } from '../payItems'
import { employee } from '../values'

// A change of an amount keeps its sign, so more and less never look alike.
const signed = (n: number) => (n > 0 ? `+${formatNumber(n)}` : formatNumber(n))

// The problems with words of their own.
const told = new Set(['fact_missing', 'policy_changes_within_period', 'policy_changes_within_window', 'accumulation_order'])

function problemText(t: TFunction, p: ImpactProblem) {
  const name = p.name ?? t(`hrm.legal_param.${p.key}`, { defaultValue: t(`hrm.fact.${p.key}`, { defaultValue: p.key }) })
  return told.has(p.code) ? t(`hrm.impact.what.${p.code}`, { name }) : t('hrm.impact.what.other', { name })
}

type Row = { entity: EntityImpact; month?: ImpactMonth }

// What is simulated: a waiting change by its id, or the waiting bundle by its digest.
type Of = { change: number } | { digest: string }
const keyOf = (of: Of) => ('change' in of ? of.change : of.digest)
const queryOf = (of: Of) => ('change' in of ? { change_id: of.change } : {})

// PolicyImpact shows what something waiting would have made of each legal entity's latest payroll,
// and for who may see pay, of whom. It is a simulation on the past and says what it leaves out. It
// never keeps anyone from deciding: a failure only says so.
export function PolicyImpact({ of }: { of: Of }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState<{ entity: EntityImpact; month: string } | null>(null)
  const query = useQuery({ queryKey: hrmKeys.policy.impact(keyOf(of)), queryFn: () => unwrap(api.GET('/hrm/policy/impact', { params: { query: queryOf(of) } })) })
  if (query.isError) return <Notice tone="warning">{t('hrm.impact.load_failed')}</Notice>
  if (!query.data) return <ContentSkeleton />
  const entities = query.data.legal_entities
  const rows = entities.flatMap((entity): Row[] => (entity.months.length === 0 ? [{ entity }] : entity.months.map((month) => ({ entity, month }))))
  // Without the permission no row has an amount, so the columns go.
  const amounts = entities.some((e) => e.detail)
  const sum = (m: ImpactMonth | undefined, n: number | null | undefined) => (!m || m.problem || n == null ? null : n === 0 ? t('hrm.impact.same') : signed(n))
  const columns: Column<Row>[] = [
    valueColumn(orgUnit.as('reference'), { key: 'entity', header: t('hrm.impact.legal_entity'), role: 'title', value: (r) => ({ id: r.entity.id, name: r.entity.name }) }),
    {
      key: 'basis',
      header: t('hrm.impact.basis'),
      role: 'meta',
      render: (r) => (r.month ? t('hrm.impact.basis_of', { month: formatMonthShort(r.entity.payroll_month), number: r.entity.payroll_number }) : t('hrm.impact.no_payroll')),
    },
    { key: 'month', header: t('hrm.impact.month'), role: 'meta', render: (r) => (r.month ? t('hrm.impact.month_of', { month: formatMonthShort(r.month.month) }) : null) },
    { key: 'from', header: t('hrm.impact.effective'), role: 'meta', kind: 'date', render: (r) => (r.month?.effective_from ? formatDate(r.month.effective_from) : null) },
    {
      key: 'affected',
      header: t('hrm.impact.affected'),
      role: 'meta',
      render: ({ month: m }) => {
        if (!m) return null
        if (m.problem) return t('hrm.impact.problem', { what: problemText(t, m.problem) })
        return (
          <>
            {t('hrm.impact.of', { n: m.affected ?? t('hrm.impact.withheld'), all: m.employees })}
            {m.unpriced !== 0 && (
              <InlineMessage tone="danger">
                {m.unpriced == null ? t('hrm.impact.unpriced_some') : t('hrm.impact.unpriced', { n: m.unpriced })}
              </InlineMessage>
            )}
            {m.open !== 0 && (
              <InlineMessage tone="warning">
                {m.open == null ? t('hrm.impact.open_some') : t('hrm.impact.open', { n: m.open })}
              </InlineMessage>
            )}
          </>
        )
      },
    },
    ...(amounts
      ? ([
          { key: 'net', header: t('hrm.impact.net'), role: 'meta', kind: 'number', render: (r) => sum(r.month, r.month?.net_change) },
          { key: 'cost', header: t('hrm.impact.cost'), role: 'meta', kind: 'number', render: (r) => sum(r.month, r.month?.cost_change) },
        ] satisfies Column<Row>[])
      : []),
  ]
  // The list tells each one's pay: only where the user may see it, and there is someone in it.
  const opens = (r: Row) => r.entity.detail && !!r.month && (r.month.affected ?? 0) + (r.month.unpriced ?? 0) + (r.month.open ?? 0) > 0
  return (
    <Stack gap="xs">
      <Text weight={600}>{t('hrm.impact.title')}</Text>
      <Notice tone="info" title={t('hrm.impact.simulation')}>
        {t('hrm.impact.limits')}
        {!amounts && entities.length > 0 && ` ${t('hrm.impact.no_amounts')}`}
      </Notice>
      <DataTable
        label={t('hrm.impact.title')}
        columns={columns}
        rows={rows}
        rowKey={(r) => `${r.entity.id}:${r.month?.month ?? ''}`}
        onRowClick={rows.some(opens) ? (r) => opens(r) && setOpen({ entity: r.entity, month: r.month!.month }) : undefined}
      />
      {open && <People of={of} entity={open.entity} month={open.month} onClose={() => setOpen(null)} />}
    </Stack>
  )
}

function People({ of, entity, month, onClose }: { of: Of; entity: EntityImpact; month: string; onClose: () => void }) {
  const { t } = useTranslation()
  const query = useQuery({
    queryKey: hrmKeys.policy.impactPeople(keyOf(of), entity.id, month),
    queryFn: () => unwrap(api.GET('/hrm/policy/impact/{legal_entity}/{month}', { params: { path: { legal_entity: entity.id, month }, query: queryOf(of) } })),
    // Every load writes an audit row; reload only when asked.
    refetchOnWindowFocus: false,
  })
  return (
    <FormModal open wide title={t('hrm.impact.people', { entity: entity.name, month: formatMonthShort(month) })} onOpenChange={onClose}>
      <QueryView query={query}>{(d) => <PeopleTable people={d.people} columns={d.columns} />}</QueryView>
    </FormModal>
  )
}

function PeopleTable({ people, columns: items }: { people: ImpactPerson[]; columns: PayColumn[] }) {
  const { t } = useTranslation()
  const name = (c: { code: string; class: PayColumn['class'] }) => {
    const n = itemName(t, 'hrm.payroll.col', items.find((x) => x.code === c.code && x.class === c.class) ?? { ...c, name: null })
    return c.class === 'employer' ? t('hrm.impact.employer', { name: n }) : n
  }
  const why = (p: ImpactPerson) => {
    if (p.problem) return t('hrm.impact.problem_person', { what: problemText(t, p.problem) })
    return (
      <Stack gap="xs">
        {p.coverage.map((c) => (
          <Text key={c.element} size="sm" weight={600}>
            {t('hrm.impact.coverage', { name: c.name, old: t(`hrm.impact.coverage.${c.old}`), new: t(`hrm.impact.coverage.${c.new}`) })}
          </Text>
        ))}
        {p.tax_class && (
          <Text size="sm" weight={600}>
            {t('hrm.impact.tax_class', { name: p.tax_class })}
          </Text>
        )}
        {p.unadded.length > 0 && (
          <InlineMessage tone="warning">
            {t('hrm.impact.unadded', { numbers: p.unadded.join(', ') })}
          </InlineMessage>
        )}
        {p.open && (
          <InlineMessage tone="warning">
            {t('hrm.impact.open_person')}
          </InlineMessage>
        )}
        {p.items.map((i) => (
          <Text key={`${i.class}:${i.code}`} size="sm">
            {t('hrm.impact.item', { name: name(i), old: formatNumber(i.old), new: formatNumber(i.new) })}
          </Text>
        ))}
      </Stack>
    )
  }
  const columns: Column<ImpactPerson>[] = [
    valueColumn(employee.as('reference'), { key: 'person', header: t('hrm.impact.person'), role: 'title', value: (p) => ({ name: p.full_name, code: p.code }) }),
    valueColumn(amount, { key: 'net', header: t('hrm.impact.net_from_to'), role: 'meta', value: (p) => (p.problem ? null : dong(p.new_net)) }),
    { key: 'change', header: t('hrm.impact.change'), role: 'meta', kind: 'number', render: (p) => (p.problem ? '' : p.new_net === p.old_net ? t('hrm.impact.same') : signed(p.new_net - p.old_net)) },
    { key: 'why', header: t('hrm.impact.why'), role: 'meta', render: why },
  ]
  return <DataTable label={t('hrm.impact.affected')} columns={columns} rows={people} rowKey={(p) => p.employee_id} />
}
