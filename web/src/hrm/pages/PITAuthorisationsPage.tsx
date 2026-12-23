import { Button, Group } from '@mmerp/ui'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'
import { api, unwrap, type PITAuthorisationPerson } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import { currentYear } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { LegalEntityFilter, RowSelect, useLegalEntities, YearFilter } from '@/shared/ui/form'
import { ListPage } from '@/shared/ui/page'
import { Section } from '@/shared/ui/Section'
import { ContentSkeleton, EmptyState, ErrorState } from '@/shared/ui/states'
import { useAction } from '@/shared/ui/useAction'
import { hrmKeys } from '../keys'

// The first year mmerp has the finalisation forms for.
const firstYear = 2026

// PITAuthorisationsPage records who authorised a legal entity to finalise their PIT for a year,
// among those on its posted payrolls of that year. The legal entity and the year are on the URL.
export function PITAuthorisationsPage() {
  const { t } = useTranslation()
  const me = useMe()
  const [params, setParams] = useSearchParams()
  const entities = useLegalEntities({ product: 'hrm', permission: 'hrm.salary.view' }, params.get('legal_entity_id') ?? undefined)
  const entity = entities.chosen
  const thisYear = currentYear(me.timezone)
  const years = Array.from({ length: Math.max(1, thisYear - firstYear + 1) }, (_, i) => firstYear + i)
  const year = Number(params.get('year')) || Math.max(firstYear, thisYear - 1)
  const set = (key: string, value: string) => {
    const next = new URLSearchParams(params)
    next.set(key, value)
    setParams(next, { replace: true })
  }
  const query = useQuery({
    queryKey: hrmKeys.pitAuthorisations(entity ?? 0, year),
    queryFn: () => unwrap(api.GET('/hrm/pit-authorisations/{legal_entity}/{year}', { params: { path: { legal_entity: entity!, year } } })),
    enabled: entity !== undefined,
  })

  let body
  if (entities.isPending || (entity !== undefined && query.isPending)) body = <ContentSkeleton />
  else if (entities.isError || query.isError) body = <ErrorState queries={[entities, query]} />
  else if (entity === undefined || !query.data) body = <EmptyState title={t('hrm.reports.no_legal_entity')} />
  else if (query.data.people.length === 0) body = <EmptyState title={t('hrm.pit_authorisations.empty', { year })} />
  else
    body = (
      // Keyed so a refetch after saving, or another entity or year, starts from what is stored.
      <Authorisations
        key={`${entity}-${year}-${query.dataUpdatedAt}`}
        entity={entity}
        year={year}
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
        </>
      }
    >
      {body}
    </ListPage>
  )
}

function Authorisations({ entity, year, people, edit }: { entity: number; year: number; people: PITAuthorisationPerson[]; edit: boolean }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const action = useAction()
  const stored = new Set<string | number>(people.filter((p) => p.authorised).map((p) => p.employee_id))
  const [picked, setPicked] = useState(stored)
  // Months a foreigner was in the country, by employee; none for the whole year.
  const [present, setPresent] = useState(() => new Map(people.map((p) => [p.employee_id, p.present_months])))
  const barred = (p: PITAuthorisationPerson) => p.elsewhere || p.ineligible !== undefined
  // One recorded before what bars them can still be taken off.
  const disabled = new Set<string | number>(people.filter((p) => barred(p) && !p.authorised).map((p) => p.employee_id))
  const changed =
    picked.size !== stored.size || people.some((p) => picked.has(p.employee_id) && (!stored.has(p.employee_id) || present.get(p.employee_id) !== p.present_months))

  const save = () =>
    action.run(
      async () => {
        await unwrap(api.PUT('/hrm/pit-authorisations/{legal_entity}/{year}', { params: { path: { legal_entity: entity, year } }, body: { authorised: [...picked].map((id) => ({ employee_id: Number(id), present_months: present.get(Number(id)) })) } }))
        await qc.invalidateQueries({ queryKey: hrmKeys.pitAuthorisations(entity, year) })
      },
      { success: t('hrm.pit_authorisations.saved') },
    )

  const columns: Column<PITAuthorisationPerson>[] = [
    { key: 'code', header: t('hrm.employee.code'), role: 'title', kind: 'code', render: (p) => p.code },
    { key: 'name', header: t('hrm.employee.full_name'), role: 'meta', render: (p) => p.full_name },
    { key: 'months', header: t('hrm.pit_authorisations.months_paid'), role: 'meta', kind: 'number', render: (p) => p.months_paid },
    { key: 'december', header: t('hrm.pit_authorisations.december'), role: 'meta', render: (p) => (p.december ? t('hrm.pit_authorisations.yes') : '–') },
    {
      key: 'status',
      header: t('hrm.pit_authorisations.status'),
      role: 'status',
      render: (p) =>
        p.elsewhere
          ? t('hrm.pit_authorisations.elsewhere')
          : p.ineligible
            ? t(`hrm.pit_authorisations.ineligible.${p.ineligible}`)
            : picked.has(p.employee_id)
              ? t('hrm.pit_authorisations.authorised')
              : t('hrm.pit_authorisations.not_authorised'),
    },
    {
      key: 'present',
      header: t('hrm.pit_authorisations.present'),
      role: 'meta',
      render: (p) => {
        const months = present.get(p.employee_id)
        if (!edit || !picked.has(p.employee_id)) return months ? t('hrm.pit_authorisations.present_months', { months }) : '–'
        return (
          <RowSelect
            label={t('hrm.pit_authorisations.present_of', { name: p.full_name })}
            options={[
              { value: '12', label: t('hrm.pit_authorisations.present_all') },
              ...Array.from({ length: 11 }, (_, i) => ({ value: String(11 - i), label: t('hrm.pit_authorisations.present_months', { months: 11 - i }) })),
            ]}
            value={String(months ?? 12)}
            onChange={(v) => setPresent(new Map(present).set(p.employee_id, v === '12' ? null : Number(v)))}
          />
        )
      },
    },
  ]

  return (
    <Section
      title={t('hrm.pit_authorisations.people', { year })}
      description={t('hrm.pit_authorisations.evidence')}
      actions={
        edit && (
          <Group gap="xs">
            <Button variant="default" onClick={() => setPicked(new Set(people.filter((p) => p.december && !barred(p)).map((p) => p.employee_id)))}>
              {t('hrm.pit_authorisations.pick_december')}
            </Button>
            <Button disabled={!changed} onClick={() => void save()}>
              {t('hrm.pit_authorisations.save')}
            </Button>
          </Group>
        )
      }
    >
      {action.error && <ErrorState message={action.error} />}
      <DataTable
        label={t('hrm.pit_authorisations.people', { year })}
        columns={columns}
        rows={people}
        rowKey={(p) => p.employee_id}
        selection={edit ? { selected: picked, onChange: setPicked, disabled } : undefined}
      />
    </Section>
  )
}
