import { Button } from '@mmerp/ui'
import { IconPlus } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type OvertimeListItem, type OvertimeSort } from '@/shared/api/hrm'
import { DocumentStatusFilter, useStatusColumn, type DocStatus } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { docNumber } from '@/shared/master'
import { MonthFilter, OrgUnitFilter, SearchInput } from '@/shared/ui/form'
import { useListView } from '@/shared/ui/ListView'
import type { ListColumn } from '@/shared/ui/listView'
import { ListPage } from '@/shared/ui/page'
import { SidePanel, usePeek } from '@/shared/ui/SidePanel'
import { icon } from '@/shared/ui/theme'
import { useListParams } from '@/shared/url/listParams'
import { figure, valueColumn } from '@/shared/value'
import OvertimePreview from '../components/OvertimePreview'
import { useOvertimeActions } from '../hooks/useOvertime'
import { hrmKeys, overtimeDocType } from '../keys'
import { monthBounds } from '../month'
import { employee, employeeOf } from '../values'

const sorts = ['-date', 'date', '-number', 'number'] as const satisfies readonly OvertimeSort[]
const defaults = { filters: { q: '', status: '', org_unit: '', month: '' }, sort: '-date', sorts: [...sorts], pageSize: 50 }

// OvertimesPage lists the overtime requests the user may see; a row opens its preview beside the list.
// team: in the personal space, only the requests of the user's reports.
export function OvertimesPage({ team = false }: { team?: boolean }) {
  const { t } = useTranslation()
  const actions = useOvertimeActions().data
  const canCreate = !team && (actions?.includes('create') ?? false)
  const texts = team
    ? { title: t('hrm.me.team.overtimes.title'), description: t('hrm.me.team.overtimes.description'), empty: t('hrm.me.team.overtimes.empty'), emptyDescription: t('hrm.me.team.overtimes.empty_description') }
    : { title: t('hrm.overtimes.title'), description: t('hrm.overtimes.description'), empty: t('hrm.overtimes.empty'), emptyDescription: t('hrm.overtimes.empty_description') }
  const [params, set, filterBar] = useListParams(defaults)
  const peek = usePeek()
  const { q, status, org_unit, month } = params.filters as typeof defaults.filters
  const query = { team, q, status, orgUnit: org_unit, month, sort: params.sort, page: params.page, pageSize: params.pageSize }
  const list = useQuery({
    queryKey: hrmKeys.overtimes.list(query),
    queryFn: () =>
      unwrap(
        api.GET('/hrm/overtimes', {
          params: {
            query: {
              reports: team || undefined,
              q: q || undefined,
              status: (status || undefined) as DocStatus | undefined,
              org_unit_id: org_unit ? Number(org_unit) : undefined,
              ...monthBounds(month),
              sort: params.sort as OvertimeSort,
              page: params.page,
              page_size: params.pageSize as 50,
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })

  const statusColumn = useStatusColumn<OvertimeListItem>(overtimeDocType)
  const columns: ListColumn<OvertimeListItem>[] = [
    valueColumn(docNumber.as('primary'), { key: 'number', header: t('hrm.overtime.number'), role: 'title', sortable: true, value: (o) => ({ id: o.id, code: o.number }) }),
    valueColumn(employee.as('reference'), { key: 'employee', header: t('hrm.overtime.employee'), role: 'meta', value: employeeOf }),
    { key: 'date', header: t('hrm.overtime.date'), role: 'meta', kind: 'date', sortable: true, render: (o) => formatDate(o.date) },
    { key: 'day_kind', header: t('hrm.overtime.day_kind'), role: 'hidden', render: (o) => t(`hrm.overtime.day_kind.${o.day_kind}`) },
    valueColumn(figure, { key: 'day_hours', header: t('hrm.overtime.day_hours'), role: 'hidden', value: (o) => ({ value: o.day_hours }) }),
    valueColumn(figure, { key: 'night_hours', header: t('hrm.overtime.night_hours'), role: 'hidden', value: (o) => ({ value: o.night_hours }) }),
    statusColumn,
  ]
  const view = useListView(team ? 'hrm.me.team.overtimes' : 'hrm.overtimes', columns)
  const href = (id: number) => (team ? `/me/requests/overtime/${id}` : `/hrm/overtimes/${id}`)
  const open = list.data?.items.find((l) => String(l.id) === peek.id)

  return (
    <ListPage
      title={texts.title}
      description={texts.description}
      action={
        canCreate && (
          <Button render={<Link to="/hrm/overtimes/new" />} leftSection={<IconPlus {...icon.button} />}>
            {t('hrm.overtimes.create')}
          </Button>
        )
      }
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      filters={
        <>
          <SearchInput label={t('hrm.overtimes.search')} placeholder={t('hrm.common.search_request_hint')} value={q} onSearch={(v) => set({ filters: { q: v } })} />
          <DocumentStatusFilter docType={overtimeDocType} {...filterBar.bind('status')} />
          {!team && <OrgUnitFilter product="hrm" permission="hrm.overtime.view" label={t('hrm.common.org_unit')} {...filterBar.bind('org_unit')} />}
          <MonthFilter label={t('hrm.common.month')} {...filterBar.bind('month')} />
        </>
      }
      tools={view.tools}
      list={{
        query: list,
        table: {
          label: texts.title,
          columns: view.columns,
          onResize: view.onResize,
          rowKey: (l) => l.id,
          href: (l) => href(l.id),
          onRowClick: (l) => peek.open(l.id),
          sort: params.sort,
          onSort: (sort) => set({ sort }),
        },
        empty: { title: texts.empty, description: texts.emptyDescription },
        noResults: t('hrm.overtimes.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    >
      <SidePanel title={open?.number ?? ''} href={open ? href(open.id) : ''} open={!!open} onOpenChange={(o) => !o && peek.close()}>
        {open && <OvertimePreview id={open.id} />}
      </SidePanel>
    </ListPage>
  )
}
