import { Stack, Text } from '@mmerp/ui'
import { useQuery } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type EntityImpact, type ImpactMonth, type ImpactPerson, type ImpactProblem, type PayColumn } from '@/shared/api/hrm'
import { formatMonthShort, formatNumber } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { Notice } from '@/shared/ui/Notice'
import { FormModal } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { ContentSkeleton } from '@/shared/ui/states'
import { hrmKeys } from '../keys'
import { itemName } from '../payItems'

// A change of an amount keeps its sign, so more and less never look alike.
const signed = (n: number) => (n > 0 ? `+${formatNumber(n)}` : formatNumber(n))

function problemText(t: TFunction, p: ImpactProblem) {
  const name = p.name ?? t(`hrm.legal_param.${p.key}`, { defaultValue: t(`hrm.fact.${p.key}`, { defaultValue: p.key }) })
  return p.code === 'fact_missing' || p.code === 'policy_changes_within_period' ? t(`hrm.impact.what.${p.code}`, { name }) : t('hrm.impact.what.other', { name })
}

type Row = { entity: EntityImpact; month?: ImpactMonth }

// PolicyImpact previews what the waiting bundle does to each legal entity's latest payroll, and
// for who may see pay, to whom. It never keeps anyone from deciding: a failure only says so.
export function PolicyImpact({ digest }: { digest: string }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState<{ entity: EntityImpact; month: string } | null>(null)
  const query = useQuery({ queryKey: hrmKeys.policy.impact(digest), queryFn: () => unwrap(api.GET('/hrm/policy/update/impact')) })
  if (query.isError) return <Notice tone="warning">{t('hrm.impact.load_failed')}</Notice>
  if (!query.data) return <ContentSkeleton />
  const rows = query.data.legal_entities.flatMap((entity): Row[] => (entity.months.length === 0 ? [{ entity }] : entity.months.map((month) => ({ entity, month }))))
  const sum = (m: ImpactMonth | undefined, n: number | null | undefined) =>
    !m || m.problem ? '–' : n == null ? t('hrm.impact.hidden') : n === 0 ? t('hrm.impact.same') : signed(n)
  const columns: Column<Row>[] = [
    { key: 'entity', header: t('hrm.impact.legal_entity'), role: 'title', render: (r) => r.entity.name },
    { key: 'month', header: t('hrm.impact.month'), role: 'meta', render: (r) => (r.month ? formatMonthShort(r.month.month) : null) },
    { key: 'basis', header: t('hrm.impact.basis'), role: 'meta', render: (r) => (r.month ? `${r.entity.payroll_number} (${formatMonthShort(r.entity.payroll_month)})` : t('hrm.impact.no_payroll')) },
    {
      key: 'affected',
      header: t('hrm.impact.affected'),
      role: 'meta',
      render: ({ month: m }) => {
        if (!m) return null
        if (m.problem) return t('hrm.impact.problem', { what: problemText(t, m.problem) })
        return (
          <>
            {t('hrm.impact.of', { n: m.affected, all: m.employees })}
            {m.unpriced > 0 && (
              <Text size="sm" tone="danger">
                {t('hrm.impact.unpriced', { count: m.unpriced })}
              </Text>
            )}
          </>
        )
      },
    },
    { key: 'net', header: t('hrm.impact.net'), role: 'meta', kind: 'number', render: (r) => sum(r.month, r.month?.net_change) },
    { key: 'cost', header: t('hrm.impact.cost'), role: 'meta', kind: 'number', render: (r) => sum(r.month, r.month?.cost_change) },
  ]
  // The list tells each one's pay: only where the user may see it, and there is someone in it.
  const opens = (r: Row) => r.entity.detail && !!r.month && r.month.affected + r.month.unpriced > 0
  return (
    <Stack gap="xs">
      <Text weight={600}>{t('hrm.impact.title')}</Text>
      <Text size="sm" tone="dimmed">
        {t('hrm.impact.hint')} {query.data.legal_entities.some((e) => !e.detail && e.months.length > 0) && t('hrm.impact.hidden_hint')}
      </Text>
      <DataTable
        label={t('hrm.impact.title')}
        columns={columns}
        rows={rows}
        rowKey={(r) => `${r.entity.id}:${r.month?.month ?? ''}`}
        onRowClick={rows.some(opens) ? (r) => opens(r) && setOpen({ entity: r.entity, month: r.month!.month }) : undefined}
      />
      {open && <People digest={digest} entity={open.entity} month={open.month} onClose={() => setOpen(null)} />}
    </Stack>
  )
}

function People({ digest, entity, month, onClose }: { digest: string; entity: EntityImpact; month: string; onClose: () => void }) {
  const { t } = useTranslation()
  const query = useQuery({
    queryKey: hrmKeys.policy.impactPeople(digest, entity.id, month),
    queryFn: () => unwrap(api.GET('/hrm/policy/update/impact/{legal_entity}/{month}', { params: { path: { legal_entity: entity.id, month } } })),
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
        {p.items.map((i) => (
          <Text key={`${i.class}:${i.code}`} size="sm">
            {t('hrm.impact.item', { name: name(i), old: formatNumber(i.old), new: formatNumber(i.new) })}
          </Text>
        ))}
      </Stack>
    )
  }
  const columns: Column<ImpactPerson>[] = [
    { key: 'person', header: t('hrm.impact.person'), role: 'title', render: (p) => `${p.code} · ${p.full_name}` },
    { key: 'net', header: t('hrm.impact.net_from_to'), role: 'meta', kind: 'number', render: (p) => (p.problem ? '–' : formatNumber(p.new_net)) },
    { key: 'change', header: t('hrm.impact.change'), role: 'meta', kind: 'number', render: (p) => (p.problem ? '–' : p.new_net === p.old_net ? t('hrm.impact.same') : signed(p.new_net - p.old_net)) },
    { key: 'why', header: t('hrm.impact.why'), role: 'meta', render: why },
  ]
  return <DataTable label={t('hrm.impact.affected')} columns={columns} rows={people} rowKey={(p) => p.employee_id} />
}
