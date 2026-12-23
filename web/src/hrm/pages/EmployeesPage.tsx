import { Button } from '@mmerp/ui'
import { IconCircleDot, IconId, IconFileExport, IconFileImport, IconPlus, IconUsers, IconUserStar } from '@tabler/icons-react'
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type EmployeeListItem, type EmployeeSort } from '@/shared/api/hrm'
import { formatDate } from '@/shared/i18n'
import { ExportButton, exportInBackground, ImportDialog } from '@/shared/jobs'
import { orgUnit, sharedNames } from '@/shared/master'
import { ListIcon } from '@/shared/ui/ListIcon'
import { MenuAction } from '@/shared/ui/MenuAction'
import { MoreActions } from '@/shared/ui/MoreActions'
import { FilterChip, OrgUnitFilter, SearchInput, useOrgUnits } from '@/shared/ui/form'
import { useListView } from '@/shared/ui/ListView'
import type { ListColumn } from '@/shared/ui/listView'
import { ListPage } from '@/shared/ui/page'
import { icon } from '@/shared/ui/theme'
import { idFilter, useListParams } from '@/shared/url/listParams'
import { code, email, phone, valueColumn } from '@/shared/value'
import { ManagerFilter } from '../components/EmployeeField'
import { useEmployeeActions } from '../hooks/useEmployeeActions'
import { useJobTitles } from '../hooks/useJobTitles'
import { hrmKeys } from '../keys'
import { employee, employeeState, employeeStateOf } from '../values'

// Every sort the API offers; `satisfies` fails tsc if the API drops one.
const sorts = ['code', '-code', 'full_name', '-full_name', 'hire_date', '-hire_date'] as const satisfies readonly EmployeeSort[]
// Who works here now is the everyday list; clearing the status shows those who left too.
const defaults = { filters: { q: '', status: 'active', org_unit_id: '', job_title_id: '', manager_id: '' }, sort: 'code', sorts: [...sorts], pageSize: 50 }

// The units whose employees the user may see.
const unitScope = { product: 'hrm', permission: 'hrm.employee.view' }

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

  // The units the filter above has read; no request of its own.
  const parents = sharedNames(useOrgUnits(unitScope).data ?? [])

  const columns: ListColumn<EmployeeListItem>[] = [
    valueColumn(employee.as('primary'), { key: 'full_name', header: t('hrm.employee.full_name'), role: 'title', sortable: true, value: (e) => ({ id: e.id, name: e.full_name }) }),
    valueColumn(code, { key: 'code', header: t('hrm.employee.code'), role: 'meta', sortable: true, value: (e) => e.code }),
    valueColumn(orgUnit.as('reference'), {
      key: 'org_unit',
      header: t('hrm.employee.org_unit'),
      role: 'meta',
      value: (e) => ({ id: e.org_unit_id, name: e.org_unit_name, qualifier: parents.get(e.org_unit_id) }),
    }),
    { key: 'job_title', header: t('hrm.employee.job_title'), role: 'meta', render: (e) => e.job_title_name },
    // Off by default with the email: at 1280px they would squeeze the unit and the job title.
    { key: 'hire_date', header: t('hrm.employee.hire_date'), role: 'hidden', kind: 'date', sortable: true, render: (e) => formatDate(e.hire_date), optional: true },
    valueColumn(phone, { key: 'phone', header: t('hrm.employee.phone'), role: 'hidden', value: (e) => e.phone }),
    { ...valueColumn(email, { key: 'email', header: t('hrm.employee.email'), role: 'hidden', value: (e: EmployeeListItem) => e.email }), optional: true },
    valueColumn(employeeState, { key: 'status', header: t('hrm.employee.status'), role: 'status', value: (e) => employeeStateOf(t, e) }),
  ]

  const view = useListView('hrm.employees', columns)
  return (
    <ListPage
      title={t('hrm.employees.title')}
      leading={<ListIcon icon={IconUsers} />}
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
            {...unitScope}
            {...filterBar.bind('org_unit_id')}
          />
        </>
      }
      moreFilters={[
        {
          key: 'job_title_id',
          label: t('hrm.employee.job_title'),
          icon: IconId,
          set: job_title_id !== '',
          chip: (
            <FilterChip
              label={t('hrm.employee.job_title')}
              icon={IconId}
              searchable
              data={jobTitles.map((x) => ({ value: String(x.id), label: x.name }))}
              {...filterBar.bind('job_title_id')}
            />
          ),
        },
        { key: 'manager_id', label: t('hrm.employee.manager'), icon: IconUserStar, set: manager_id !== '', chip: <ManagerFilter {...filterBar.bind('manager_id')} /> },
      ]}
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
          // Who left steps back only among who is here; a list of leavers is about them.
          muted: status === '' ? (e) => e.status === 'terminated' : undefined,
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
