import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type TransferListItem, type TransferSort } from '@/shared/api/hrm'
import { DocumentStatusFilter, useStatusColumn, type DocStatus } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { docNumber, orgUnit } from '@/shared/master'
import { OrgUnitFilter, SearchInput } from '@/shared/ui/form'
import { useListView } from '@/shared/ui/ListView'
import type { ListColumn } from '@/shared/ui/listView'
import { ListPage } from '@/shared/ui/page'
import { SidePanel, usePeek } from '@/shared/ui/SidePanel'
import { useListParams } from '@/shared/url/listParams'
import { valueColumn } from '@/shared/value'
import TransferPreview from '../components/TransferPreview'
import { hrmKeys, transferDocType } from '../keys'
import { employee, employeeOf } from '../values'

// Every sort the API offers; `satisfies` fails tsc if the API drops one.
const sorts = ['-date', 'date', '-number', 'number'] as const satisfies readonly TransferSort[]
const defaults = { filters: { q: '', status: '', org_unit_id: '' }, sort: '-date', sorts: [...sorts], pageSize: 50 }

// place is where someone works and as what, in one cell so both sides of the move fit the list.
const place = (unit: string, jobTitle: string | null) => (
  <>
    {orgUnit.as('reference').render({ name: unit }, 'cell')}
    {jobTitle && ` · ${jobTitle}`}
  </>
)

// TransfersPage: every transfer in the user's scope. New ones start from the employee.
export function TransfersPage() {
  const { t } = useTranslation()
  const [params, set, filterBar] = useListParams(defaults)
  const peek = usePeek()
  const filters = params.filters as typeof defaults.filters
  const { q, status, org_unit_id } = filters
  const query = { ...filters, sort: params.sort, page: params.page, pageSize: params.pageSize }
  const list = useQuery({
    queryKey: hrmKeys.transfers.list(query),
    queryFn: () =>
      unwrap(
        api.GET('/hrm/transfers', {
          params: {
            query: {
              q: q || undefined,
              status: (status || undefined) as DocStatus | undefined,
              org_unit_id: org_unit_id ? Number(org_unit_id) : undefined,
              sort: params.sort as TransferSort,
              page: params.page,
              page_size: params.pageSize as 50,
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })

  const statusColumn = useStatusColumn<TransferListItem>(transferDocType)
  const columns: ListColumn<TransferListItem>[] = [
    valueColumn(docNumber.as('primary'), { key: 'number', header: t('hrm.transfer.number'), role: 'title', sortable: true, value: (x) => ({ id: x.id, code: x.number }) }),
    valueColumn(employee.as('reference'), { key: 'employee', header: t('hrm.transfer.employee'), role: 'meta', value: employeeOf }),
    { key: 'from', header: t('hrm.transfer.from'), role: 'meta', render: (x) => place(x.previous_org_unit_name, x.previous_job_title_name) },
    { key: 'to', header: t('hrm.transfer.to'), role: 'meta', render: (x) => place(x.org_unit_name, x.job_title_name) },
    { key: 'date', header: t('hrm.transfer.date'), role: 'meta', kind: 'date', sortable: true, render: (x) => formatDate(x.effective_date) },
    statusColumn,
  ]
  const view = useListView('hrm.transfers', columns)
  const open = list.data?.items.find((x) => String(x.id) === peek.id)

  return (
    <ListPage
      title={t('hrm.transfers.title')}
      description={t('hrm.transfers.description')}
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      filters={
        <>
          <SearchInput label={t('hrm.transfers.search')} placeholder={t('hrm.common.search_request_hint')} value={q} onSearch={(v) => set({ filters: { q: v } })} />
          <DocumentStatusFilter docType={transferDocType} {...filterBar.bind('status')} />
          <OrgUnitFilter label={t('hrm.transfer.from_org_unit')} product="hrm" permission="hrm.transfer.view" {...filterBar.bind('org_unit_id')} />
        </>
      }
      tools={view.tools}
      list={{
        query: list,
        table: {
          label: t('hrm.transfers.title'),
          columns: view.columns,
          onResize: view.onResize,
          rowKey: (x) => x.id,
          href: (x) => `/hrm/transfers/${x.id}`,
          onRowClick: (x) => peek.open(x.id),
          sort: params.sort,
          onSort: (sort) => set({ sort }),
        },
        empty: { title: t('hrm.transfers.empty'), description: t('hrm.transfers.empty_description') },
        noResults: t('hrm.transfers.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    >
      <SidePanel title={open?.number ?? ''} href={`/hrm/transfers/${open?.id ?? ''}`} open={!!open} onOpenChange={(o) => !o && peek.close()}>
        {open && <TransferPreview id={open.id} />}
      </SidePanel>
    </ListPage>
  )
}
