import { Button, Group, InlineMessage, Stack, Text } from '@mmerp/ui'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'
import { api, unwrap, type PITAuthorisationPerson } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import { currentYear } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { DateFilter, LegalEntityFilter, RowSelect, RowText, useLegalEntities, YearFilter } from '@/shared/ui/form'
import { ListPage } from '@/shared/ui/page'
import { Section } from '@/shared/ui/Section'
import { ContentSkeleton, EmptyState, ErrorState } from '@/shared/ui/states'
import { useAction } from '@/shared/ui/useAction'
import { code, valueColumn } from '@/shared/value'
import { hrmKeys } from '../keys'
import { authorisationState, type AuthorisationState, employee } from '../values'

// The first year mmerp has the finalisation forms for.
const firstYear = 2026

const reviewNoteMax = 500

type OtherIncome = NonNullable<PITAuthorisationPerson['other_income']>
// What HR enters for someone who authorises.
type Entry = { other_income: OtherIncome | null; arrived_month: number | null; review_note: string }

// PITAuthorisationsPage records who authorised a legal entity to finalise their PIT for a year,
// among those on its posted payrolls of that year, judged on the day it finalises. The legal
// entity, the year and that day are on the URL; without one there the recorded day is used.
export function PITAuthorisationsPage() {
  const { t } = useTranslation()
  const me = useMe()
  const [params, setParams] = useSearchParams()
  const entities = useLegalEntities({ product: 'hrm', permission: 'hrm.salary.view' }, params.get('legal_entity_id') ?? undefined)
  const entity = entities.chosen
  const thisYear = currentYear(me.timezone)
  const years = Array.from({ length: Math.max(1, thisYear - firstYear + 1) }, (_, i) => firstYear + i)
  const year = Number(params.get('year')) || Math.max(firstYear, thisYear - 1)
  const day = params.get('finalised_on') ?? ''
  const set = (key: string, value: string) => {
    const next = new URLSearchParams(params)
    // Another legal entity or year has its own day.
    if (key !== 'finalised_on') next.delete('finalised_on')
    next.set(key, value)
    setParams(next, { replace: true })
  }
  const query = useQuery({
    queryKey: hrmKeys.pitAuthorisations(entity ?? 0, year, day),
    queryFn: () =>
      unwrap(api.GET('/hrm/pit-authorisations/{legal_entity}/{year}', { params: { path: { legal_entity: entity!, year }, query: day ? { finalised_on: day } : {} } })),
    enabled: entity !== undefined,
  })

  let body
  if (entities.isPending || (entity !== undefined && query.isPending)) body = <ContentSkeleton />
  else if (entities.isError || query.isError) body = <ErrorState queries={[entities, query]} />
  else if (entity === undefined || !query.data) body = <EmptyState title={t('hrm.reports.no_legal_entity')} />
  else if (query.data.people.length === 0) body = <EmptyState title={t('hrm.pit_authorisations.empty', { year })} />
  else
    body = (
      // Keyed by what is stored, so saving or another day starts afresh and a refetch that
      // brings nothing new keeps what was typed.
      <Authorisations
        key={JSON.stringify([entity, year, query.data])}
        entity={entity}
        year={year}
        finalisedOn={query.data.finalised_on}
        recordedOn={query.data.recorded_on}
        people={query.data.people}
        edit={query.data.allowed_actions.includes('edit')}
      />
    )

  return (
    <ListPage
      title={t('hrm.pit_authorisations.title')}
      description={t('hrm.pit_authorisations.description')}
      filters={
        <>
          <LegalEntityFilter label={t('hrm.reports.legal_entity')} options={entities.options} value={entity} onChange={(v) => set('legal_entity_id', v)} />
          <YearFilter label={t('hrm.reports.year')} value={year} years={years} onChange={(y) => set('year', String(y))} />
          <DateFilter label={t('hrm.pit_authorisations.day')} value={day || (query.data?.finalised_on ?? null)} onChange={(d) => d && set('finalised_on', d)} clearable={false} />
        </>
      }
    >
      {body}
    </ListPage>
  )
}

function Authorisations({
  entity,
  year,
  finalisedOn,
  recordedOn,
  people,
  edit,
}: {
  entity: number
  year: number
  finalisedOn: string | null
  recordedOn: string | null
  people: PITAuthorisationPerson[]
  edit: boolean
}) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const action = useAction()
  const stored = new Set<string | number>(people.filter((p) => p.authorised).map((p) => p.employee_id))
  const [picked, setPicked] = useState(stored)
  const [entries, setEntries] = useState(
    () => new Map<number, Entry>(people.map((p) => [p.employee_id, { other_income: p.other_income, arrived_month: p.arrived_month, review_note: p.review_note ?? '' }])),
  )
  const entry = (p: PITAuthorisationPerson) => entries.get(p.employee_id)!
  const enter = (p: PITAuthorisationPerson, change: Partial<Entry>) => setEntries(new Map(entries).set(p.employee_id, { ...entry(p), ...change }))

  const barred = (p: PITAuthorisationPerson) => p.elsewhere || (p.eligibility !== 'eligible' && p.eligibility !== 'review')
  // One recorded before what bars them can still be taken off.
  const disabled = new Set<string | number>(people.filter((p) => barred(p) && !p.authorised).map((p) => p.employee_id))
  const reviewed = (p: PITAuthorisationPerson) => p.eligibility === 'review' || entry(p).arrived_month !== null
  const taken = people.filter((p) => picked.has(p.employee_id))
  const missing = taken.filter((p) => entry(p).other_income === null || (reviewed(p) && entry(p).review_note.trim() === ''))
  const changed =
    picked.size !== stored.size ||
    (stored.size > 0 && finalisedOn !== recordedOn) ||
    taken.some((p) => {
      const e = entry(p)
      return !stored.has(p.employee_id) || p.unsettled || e.other_income !== p.other_income || e.arrived_month !== p.arrived_month || e.review_note !== (p.review_note ?? '')
    })

  const save = () =>
    action.run(
      async () => {
        await unwrap(
          api.PUT('/hrm/pit-authorisations/{legal_entity}/{year}', {
            params: { path: { legal_entity: entity, year } },
            body: {
              finalised_on: finalisedOn!,
              authorised: taken.map((p) => {
                const e = entry(p)
                return { employee_id: p.employee_id, other_income: e.other_income!, arrived_month: e.arrived_month, review_note: reviewed(p) ? e.review_note.trim() : null }
              }),
            },
          }),
        )
        await qc.invalidateQueries({ queryKey: hrmKeys.pitAuthorisations(entity, year) })
      },
      { success: t('hrm.pit_authorisations.saved') },
    )

  const editing = (p: PITAuthorisationPerson) => edit && picked.has(p.employee_id) && !barred(p)
  // Eligible with a reason: the arrival typed here, which HR has to answer for.
  const kind = (p: PITAuthorisationPerson) => (p.eligibility === 'eligible' ? (editing(p) && reviewed(p) ? 'review' : undefined) : p.eligibility)
  const state = (p: PITAuthorisationPerson): AuthorisationState => (p.elsewhere ? 'elsewhere' : (kind(p) ?? (picked.has(p.employee_id) ? 'authorised' : 'not_authorised')))
  // Why, and what HR checked about it.
  const reason = (p: PITAuthorisationPerson) => {
    const reasons: (PITAuthorisationPerson['reasons'][number] | 'arrival')[] = [...p.reasons]
    if (picked.has(p.employee_id) && !barred(p) && entry(p).arrived_month !== null) reasons.push('arrival')
    if (reasons.length === 0 && !p.unsettled) return ''
    return (
      <Stack gap="xs">
        {p.unsettled && (
          <InlineMessage tone="danger">
            {t('hrm.pit_authorisations.unsettled')}
          </InlineMessage>
        )}
        {reasons.map((r) => (
          <Text key={r} size="sm">
            {t(`hrm.pit_authorisations.reason.${r}`)}
          </Text>
        ))}
        {editing(p) && reviewed(p) ? (
          <RowText
            label={t('hrm.pit_authorisations.note_of', { name: p.full_name })}
            value={entry(p).review_note}
            onChange={(review_note) => enter(p, { review_note })}
            maxLength={reviewNoteMax}
            placeholder={t('hrm.pit_authorisations.note_hint')}
          />
        ) : (
          p.review_note && <Text size="sm">{t('hrm.pit_authorisations.note', { note: p.review_note })}</Text>
        )}
      </Stack>
    )
  }

  const arrivals = [
    { value: '1', label: t('hrm.pit_authorisations.arrived_before') },
    ...Array.from({ length: 11 }, (_, i) => ({ value: String(i + 2), label: t('hrm.pit_authorisations.arrived_month', { month: i + 2 }) })),
  ]
  const incomes = (['none', 'withheld_10'] as const).map((value) => ({ value, label: t(`hrm.pit_authorisations.other_income.${value}`) }))

  const columns: Column<PITAuthorisationPerson>[] = [
    valueColumn(code, { key: 'code', header: t('hrm.employee.code'), role: 'title', value: (p) => p.code }),
    // As text, the name and the state wrap: the inputs after them need the room.
    { ...valueColumn(employee.as('reference'), { key: 'name', header: t('hrm.employee.full_name'), role: 'meta', value: (p: PITAuthorisationPerson) => ({ id: p.employee_id, name: p.full_name }) }), kind: 'text' },
    {
      key: 'months',
      header: t('hrm.pit_authorisations.months_paid'),
      role: 'meta',
      render: (p) => t(p.december ? 'hrm.pit_authorisations.months_december' : 'hrm.pit_authorisations.months', { months: p.months_paid }),
    },
    { ...valueColumn(authorisationState, { key: 'status', header: t('hrm.pit_authorisations.status'), role: 'status', value: (p: PITAuthorisationPerson) => ({ state: state(p) }) }), kind: 'text' },
    { key: 'reason', header: t('hrm.pit_authorisations.reason'), role: 'meta', render: reason },
    {
      key: 'other_income',
      header: t('hrm.pit_authorisations.other_income'),
      role: 'meta',
      render: (p) => {
        const value = entry(p).other_income
        if (!editing(p)) return value ? t(`hrm.pit_authorisations.other_income.${value}`) : ''
        return (
          <RowSelect
            label={t('hrm.pit_authorisations.other_income_of', { name: p.full_name })}
            options={incomes}
            value={value}
            placeholder={t('hrm.pit_authorisations.other_income_pick')}
            onChange={(v) => enter(p, { other_income: v as OtherIncome })}
          />
        )
      },
    },
    {
      key: 'arrived',
      header: t('hrm.pit_authorisations.arrived'),
      role: 'meta',
      render: (p) => {
        const month = entry(p).arrived_month
        if (!editing(p)) return month ? t('hrm.pit_authorisations.arrived_month', { month }) : ''
        return (
          <RowSelect
            label={t('hrm.pit_authorisations.arrived_of', { name: p.full_name })}
            options={arrivals}
            value={String(month ?? 1)}
            onChange={(v) => enter(p, { arrived_month: v === '1' ? null : Number(v) })}
          />
        )
      },
    },
  ]

  const unmarked = taken.filter((p) => entry(p).other_income === null)
  return (
    <Section title={t('hrm.pit_authorisations.people', { year })}>
      <Stack gap="md">
        <Text size="sm" tone="dimmed">
          {t('hrm.pit_authorisations.evidence')}
        </Text>
        {action.error && <ErrorState message={action.error} />}
        {finalisedOn === null && <Text>{t('hrm.pit_authorisations.pick_day')}</Text>}
        {edit && finalisedOn !== null && (
          <Group gap="xs">
            <Button disabled={!changed || missing.length > 0} onClick={() => void save()}>
              {t('hrm.pit_authorisations.save')}
            </Button>
            <Button variant="default" onClick={() => setPicked(new Set(people.filter((p) => p.december && !p.elsewhere && p.eligibility === 'eligible').map((p) => p.employee_id)))}>
              {t('hrm.pit_authorisations.pick_december')}
            </Button>
            {unmarked.length > 0 && (
              <Button
                variant="default"
                onClick={() => setEntries(new Map([...entries, ...unmarked.map((p): [number, Entry] => [p.employee_id, { ...entry(p), other_income: 'none' }])]))}
              >
                {t('hrm.pit_authorisations.mark_none')}
              </Button>
            )}
            {missing.length > 0 && (
              <Text size="sm" tone="dimmed">
                {t('hrm.pit_authorisations.missing', { count: missing.length })}
              </Text>
            )}
          </Group>
        )}
        <DataTable
          label={t('hrm.pit_authorisations.people', { year })}
          columns={columns}
          rows={people}
          rowKey={(p) => p.employee_id}
          selection={edit && finalisedOn !== null ? { selected: picked, onChange: setPicked, disabled } : undefined}
        />
      </Stack>
    </Section>
  )
}
