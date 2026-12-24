import { Button } from '@mmerp/ui'
import { IconCircleDot, IconPlus } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type Item, type ItemSort } from '@/shared/api/core'
import { useCan } from '@/shared/auth/me'
import type { ListColumn } from '@/shared/ui/listView'
import { FilterChip, SearchInput } from '@/shared/ui/form'
import { useListView } from '@/shared/ui/ListView'
import { ListPage } from '@/shared/ui/page'
import { icon } from '@/shared/ui/theme'
import { useListParams } from '@/shared/url/listParams'
import { item, useVatRates } from '@/shared/master'
import { amount, code, dong, valueColumn } from '@/shared/value'
import { stockKeys } from '../keys'
import { itemState } from '../values'

const sorts = ['code', '-code', 'name', '-name'] as const satisfies readonly ItemSort[]
const defaults = { filters: { q: '', active: '' }, sort: 'code', sorts: [...sorts], pageSize: 50 }

// ItemsPage: the tenant's catalogue of goods and services; a row opens the item's page, where it
// is edited, retired or sold again.
export function ItemsPage() {
  const { t } = useTranslation()
  const vat = useVatRates()
  // Creating has no allowed_actions; items belong to no product, so nothing gates it.
  const writable = useCan('item.manage')
  const [params, set, filterBar] = useListParams(defaults)
  const { q, active } = params.filters as typeof defaults.filters
  const query = { q, active, sort: params.sort, page: params.page, pageSize: params.pageSize }
  const list = useQuery({
    queryKey: stockKeys.items.list(query),
    queryFn: () =>
      unwrap(
        api.GET('/items', {
          params: {
            query: {
              q: q || undefined,
              active: (active || undefined) as 'true' | 'false' | undefined,
              sort: params.sort as ItemSort,
              page: params.page,
              page_size: params.pageSize as 50,
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })

  const columns: ListColumn<Item>[] = [
    valueColumn(item.as('primary'), { key: 'name', header: t('stock.item.name'), role: 'title', sortable: true, value: (x) => ({ id: x.id, name: x.name }) }),
    valueColumn(code, { key: 'code', header: t('stock.item.code'), role: 'meta', sortable: true, value: (x) => x.code }),
    { key: 'unit', header: t('stock.item.unit'), role: 'hidden', kind: 'code', render: (x) => x.unit },
    valueColumn(amount, { key: 'price', header: t('stock.item.price'), role: 'meta', value: (x) => dong(x.price) }),
    { key: 'tracking', header: t('stock.item.tracking'), role: 'meta', render: (x) => t(`stock.item.tracking_${x.tracking}`) },
    { key: 'vat_rate', header: t('stock.item.vat_rate'), role: 'hidden', kind: 'number', render: (x) => vat.label(x.vat_rate) },
    valueColumn(itemState, { key: 'active', header: t('stock.item.status'), role: 'status', value: (x) => x.active }),
  ]
  const view = useListView('stock.items', columns)
  return (
    <ListPage
      title={t('stock.items.title')}
      description={t('stock.items.description')}
      action={
        writable && (
          <Button render={<Link to="/stock/items/new" />} leftSection={<IconPlus {...icon.button} />}>
            {t('stock.items.create')}
          </Button>
        )
      }
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      filters={
        <>
          <SearchInput label={t('stock.items.search')} placeholder={t('stock.items.search_hint')} value={q} onSearch={(v) => set({ filters: { q: v } })} />
          <FilterChip
            label={t('stock.item.status')}
            icon={IconCircleDot}
            data={[
              { value: 'true', label: t('stock.item.in_use') },
              { value: 'false', label: t('stock.item.retired') },
            ]}
            {...filterBar.bind('active')}
          />
        </>
      }
      tools={view.tools}
      list={{
        query: list,
        table: {
          label: t('stock.items.title'),
          columns: view.columns,
          onResize: view.onResize,
          rowKey: (x) => x.id,
          sort: params.sort,
          onSort: (sort) => set({ sort }),
          href: (x) => `/stock/items/${x.id}`,
        },
        empty: { title: t('stock.items.empty'), description: t('stock.items.empty_description') },
        noResults: t('stock.common.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    />
  )
}
