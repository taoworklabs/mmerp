import { Button } from '@mmerp/ui'
import { IconCircleDot, IconPlus } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type CustomerListItem, type CustomerSort } from '@/shared/api/sales'
import type { ListColumn } from '@/shared/ui/listView'
import { orgUnit, partner as customer } from '@/shared/master'
import { code, phone, valueColumn } from '@/shared/value'
import { FilterChip, SearchInput } from '@/shared/ui/form'
import { ListPage } from '@/shared/ui/page'
import { useListView } from '@/shared/ui/ListView'
import { icon } from '@/shared/ui/theme'
import { useListParams } from '@/shared/url/listParams'
import { usePartnerFilter } from '../components/partyFilters'
import { useCustomerActions } from '../hooks/useSales'
import { salesKeys } from '../keys'
import { customerState } from '../values'

// Every sort the API offers; `satisfies` fails tsc if the API drops one.
const sorts = ['code', '-code', 'name', '-name'] as const satisfies readonly CustomerSort[]
const defaults = { filters: { q: '', partner_id: '', active: '' }, sort: 'code', sorts: [...sorts], pageSize: 50 }

export function CustomersPage() {
  const { t } = useTranslation()
  const canCreate = useCustomerActions().data?.includes('create') ?? false
  const [params, set, filterBar] = useListParams(defaults)
  const partner = usePartnerFilter(filterBar.bind('partner_id'))
  const { q, active } = params.filters as typeof defaults.filters
  const query = { partner: partner.id, q, active, sort: params.sort, page: params.page, pageSize: params.pageSize }
  const list = useQuery({
    queryKey: salesKeys.customers.list(query),
    queryFn: () =>
      unwrap(
        api.GET('/sales/customers', {
          params: {
            query: {
              q: q || undefined,
              active: (active || undefined) as 'true' | 'false' | undefined,
              sort: params.sort as CustomerSort,
              page: params.page,
              partner_id: partner.id,
              page_size: params.pageSize as 50,
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })

  const columns: ListColumn<CustomerListItem>[] = [
    valueColumn(customer.as('primary'), { key: 'name', header: t('sales.customer.full_name'), role: 'title', sortable: true, value: (c) => ({ id: c.id, name: c.name }) }),
    valueColumn(code, { key: 'code', header: t('sales.customer.code'), role: 'meta', sortable: true, value: (c) => c.code }),
    valueColumn(code, { key: 'tax_code', header: t('sales.customer.tax_code'), role: 'hidden', value: (c) => c.tax_code }),
    valueColumn(phone, { key: 'phone', header: t('sales.customer.phone'), role: 'hidden', value: (c) => c.phone }),
    valueColumn(orgUnit.as('reference'), { key: 'org_unit', header: t('sales.customer.org_unit'), role: 'meta', value: (c) => ({ name: c.org_unit_name }) }),
    valueColumn(customerState, { key: 'active', header: t('sales.customer.status'), role: 'status', value: (c) => c.active }),
  ]
  const view = useListView('sales.customers', columns)

  return (
    <ListPage
      title={t('sales.customers.title')}
      description={t('sales.customers.description')}
      action={
        canCreate && (
          <Button render={<Link to="/sales/customers/new" />} leftSection={<IconPlus {...icon.button} />}>
            {t('sales.customers.create')}
          </Button>
        )
      }
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      filters={
        <>
          <SearchInput
            label={t('sales.customers.search')}
            placeholder={t('sales.customers.search_hint')}
            value={q}
            onSearch={(v) => set({ filters: { q: v } })}
          />
          <FilterChip
            label={t('sales.customer.status')}
            icon={IconCircleDot}
            data={[
              { value: 'true', label: t('sales.customer.status.active') },
              { value: 'false', label: t('sales.customer.status.inactive') },
            ]}
            {...filterBar.bind('active')}
          />
          {partner.chip}
        </>
      }
      tools={view.tools}
      list={{
        query: list,
        table: {
          label: t('sales.customers.title'),
          columns: view.columns,
          onResize: view.onResize,
          rowKey: (c) => c.id,
          href: (c) => `/sales/customers/${c.id}`,
          sort: params.sort,
          onSort: (sort) => set({ sort }),
        },
        empty: { title: t('sales.customers.empty'), description: t('sales.customers.empty_description') },
        noResults: t('sales.common.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    >
    </ListPage>
  )
}
