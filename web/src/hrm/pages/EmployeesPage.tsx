import { Button } from '@mmerp/ui'
import { IconCircleDot, IconId, IconFileExport, IconFileImport, IconPlus } from '@tabler/icons-react'
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type EmployeeListItem, type EmployeeSort } from '@/shared/api/hrm'
import { formatDate } from '@/shared/i18n'
import { ExportButton, exportInBackground, ImportDialog } from '@/shared/jobs'
import { PersonName } from '@/shared/ui/avatar'
import { type Column } from '@/shared/ui/DataTable'
import { MenuAction } from '@/shared/ui/MenuAction'
import { MoreActions } from '@/shared/ui/MoreActions'
import { FilterChip, OrgUnitFilter, SearchInput } from '@/shared/ui/form'
import { useListView } from '@/shared/ui/ListView'
import { ListPage } from '@/shared/ui/page'
import { icon } from '@/shared/ui/theme'
import { idFilter, useListParams } from '@/shared/url/listParams'
import { ManagerFilter } from '../components/EmployeeField'
import { EmployeeStatus } from '../components/EmployeeStatus'
import { useEmployeeActions } from '../hooks/useEmployeeActions'
import { useJobTitles } from '../hooks/useJobTitles'
import { hrmKeys } from '../keys'

// Every sort the API offers; `satisfies` fails tsc if the API drops one.
const sorts = ['code', '-code', 'full_name', '-full_name', 'hire_date', '-hire_date'] as const satisfies readonly EmployeeSort[]
// Who works here now is the everyday list; clearing the status shows those who left too.
const defaults = { filters: { q: '', status: 'active', org_unit_id: '', job_title_id: '', manager_id: '' }, sort: 'code', sorts: [...sorts], pageSize: 50 }

export function EmployeesPage() {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const actions = useEmployeeActions().data ?? []
  const canCreate = actions.includes('create')
  const [importing, setImporting] = useState<'hrm.employees' | 'hrm.leave_balance' | null>(null)
  const [params, set, filterBar] = useListParams(defaults)
  const { q, status, org_unit_id, job_title_id, manager_id } = params.filters as typeof defaults.filters
  const jobTitles = useJobTitles().data ?? []
  const query = { q, status, org_unit_id, job_title_id, manager_id, sort: params.sort, page: params.page, pageSize: params.pageSize }
  const list = useQuery({
    queryKey: hrmKeys.employees.list(query),
    queryFn: () =>
      unwrap(
        api.GET('/hrm/employees', {
          params: {
            query: {
              q: q || undefined,
              status: (status || undefined) as 'active' | 'terminated' | undefined,
              org_unit_id: idFilter(org_unit_id),
              job_title_id: idFilter(job_title_id),
              manager_id: idFilter(manager_id),
              sort: params.sort as EmployeeSort,
              page: params.page,
              page_size: params.pageSize as 50,
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })

  const exportParams = { org_unit_id: idFilter(org_unit_id), job_title_id: idFilter(job_title_id), manager_id: idFilter(manager_id), status: status || undefined, q: q || undefined }

  const columns: Column<EmployeeListItem>[] = [
    { key: 'full_name', header: t('hrm.employee.full_name'), role: 'title', kind: 'person', sortable: true, render: (e) => <PersonName name={e.full_name} /> },
    { key: 'code', header: t('hrm.employee.code'), role: 'meta', kind: 'code', sortable: true, render: (e) => e.code },
    { key: 'org_unit', header: t('hrm.employee.org_unit'), role: 'meta', render: (e) => e.org_unit_name },
    { key: 'job_title', header: t('hrm.employee.job_title'), role: 'meta', render: (e) => e.job_title_name ?? '–' },
    { key: 'hire_date', header: t('hrm.employee.hire_date'), role: 'hidden', kind: 'date', sortable: true, render: (e) => formatDate(e.hire_date) },
    { key: 'status', header: t('hrm.employee.status'), role: 'status', kind: 'status', render: (e) => <EmployeeStatus status={e.status} /> },
  ]

  const view = useListView('hrm.employees', columns)
  return (
    <ListPage
      title={t('hrm.employees.title')}
      description={t('hrm.employees.description')}
      action={
        <>
          <ExportButton kind="hrm.employees" params={exportParams} label={t('hrm.employees.export')} />
          {canCreate && (
            <Button render={<Link to="/hrm/employees/new" />} leftSection={<IconPlus {...icon.button} />}>
              {t('hrm.employees.create')}
            </Button>
          )}
          {(actions.includes('view_sensitive') || actions.includes('import_employees') || actions.includes('import_leave_balances')) && (
            <MoreActions place="page">
              {actions.includes('view_sensitive') && (
                <MenuAction icon={IconFileExport} onClick={() => void exportInBackground(qc, t, 'hrm.employees', { ...exportParams, include_sensitive: true })}>
                  {t('hrm.employees.export_sensitive')}
                </MenuAction>
              )}
              {actions.includes('import_employees') && (
                <MenuAction icon={IconFileImport} onClick={() => setImporting('hrm.employees')}>
                  {t('hrm.employees.import')}
                </MenuAction>
              )}
              {actions.includes('import_leave_balances') && (
                <MenuAction icon={IconFileImport} onClick={() => setImporting('hrm.leave_balance')}>
                  {t('hrm.employees.import_balances')}
                </MenuAction>
              )}
            </MoreActions>
          )}
        </>
      }
      filters={
        <>
          <SearchInput label={t('hrm.employees.search')} placeholder={t('hrm.employees.search_hint')} value={q} onSearch={(v) => set({ filters: { q: v } })} />
          <FilterChip
            label={t('hrm.employee.status')}
            icon={IconCircleDot}
            data={[
              { value: 'active', label: t('hrm.employee.status.active') },
              { value: 'terminated', label: t('hrm.employee.status.terminated') },
            ]}
            {...filterBar.bind('status')}
          />
          <OrgUnitFilter
            label={t('hrm.employee.org_unit')}
            product="hrm"
            permission="hrm.employee.view"
            {...filterBar.bind('org_unit_id')}
          />
          <FilterChip
            label={t('hrm.employee.job_title')}
            icon={IconId}
            searchable
            data={jobTitles.map((x) => ({ value: String(x.id), label: x.name }))}
            {...filterBar.bind('job_title_id')}
          />
          <ManagerFilter {...filterBar.bind('manager_id')} />
        </>
      }
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      tools={view.tools}
      list={{
        query: list,
        table: {
          label: t('hrm.employees.title'),
          columns: view.columns,
          onResize: view.onResize,
          rowKey: (e) => e.id,
          href: (e) => `/hrm/employees/${e.id}`,
          sort: params.sort,
          onSort: (sort) => set({ sort }),
        },
        empty: { title: t('hrm.employees.empty'), description: t('hrm.employees.empty_description') },
        noResults: t('hrm.employees.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    >
      {importing === 'hrm.employees' && (
        <ImportDialog
          kind="hrm.employees"
          title={t('hrm.employees.import')}
          description={t('hrm.employees.import_hint')}
          writes={[hrmKeys.employees.all()]}
          onClose={() => setImporting(null)}
        />
      )}
      {importing === 'hrm.leave_balance' && (
        <ImportDialog
          kind="hrm.leave_balance"
          title={t('hrm.employees.import_balances')}
          description={t('hrm.employees.import_balances_hint')}
          writes={[hrmKeys.balances.all()]}
          onClose={() => setImporting(null)}
        />
      )}
    </ListPage>
  )
}

