import { Anchor } from '@mmerp/ui'
import { IconBuildingWarehouse, IconCalendarX, IconListDetails, IconPackage } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router'
import { api, ApiError, unwrap, type StockCardRow } from '@/shared/api/core'
import { useRecordLinks } from '@/shared/area'
import { useMe } from '@/shared/auth/me'
import { errorText, formatDate, today as todayIn } from '@/shared/i18n'
import { docNumber } from '@/shared/master'
import { type Column } from '@/shared/ui/DataTable'
import { DateFilter, FilterChip, RemoteFilter } from '@/shared/ui/form'
import { ListPage } from '@/shared/ui/page'
import { EmptyState } from '@/shared/ui/states'
import type { Maybe } from '@/shared/ui/value'
import { amount, code, dong, figure, valueColumn, type ValueDef } from '@/shared/value'
import { useWarehouseOptions } from '../hooks/useStock'
import { stockKeys, type StockCardQuery } from '../keys'
import { docTypeLabelKey, monthToDate } from '../stock'

// The opening balance heads the moves; the closing one is the table's footer.
type Row = StockCardRow & { key: string; edge?: 'opening' | 'closing' }

const edgeRow = (edge: 'opening' | 'closing', date: string, balance: string): Row => ({ key: edge, edge, date, balance, doc_type: '', doc_id: 0, number: '', quantity: '', value: 0 })

// ofMove is a column only a move has a value in: the opening and closing balances leave it empty.
const ofMove = <V,>(def: ValueDef<V>, value: (r: Row) => Maybe<V>): Pick<Column<Row>, 'kind' | 'render'> => ({ kind: def.kind, render: (r) => (r.edge ? '' : def.render(value(r), 'cell')) })

// StockCardPage: the moves of one item in one warehouse over a period, with the running balance.
export function StockCardPage() {
  const { t } = useTranslation()
  const today = todayIn(useMe().timezone)
  const links = useRecordLinks()
  const warehouses = useWarehouseOptions()
  const [search, setSearch] = useSearchParams()
  const range = monthToDate(today)
  const p: StockCardQuery = {
    warehouse_id: search.get('warehouse_id') ?? '',
    item_id: search.get('item_id') ?? '',
    from: search.get('from') || range.from,
    to: search.get('to') || range.to,
  }
  const ready = !!p.warehouse_id && !!p.item_id

  const card = useQuery({
    queryKey: stockKeys.card(p),
    // Sales and Purchasing documents move stock without refreshing this area's queries.
    staleTime: 0,
    queryFn: () =>
      unwrap(api.GET('/stock/card', { params: { query: { warehouse_id: Number(p.warehouse_id), item_id: Number(p.item_id), from: p.from, to: p.to } } })),
    enabled: ready,
    placeholderData: keepPreviousData,
  })
  // A range the server refuses is shown at the dates, not in place of the table.
  const rangeError = card.error instanceof ApiError && card.error.code.startsWith('stock_card_range_') ? errorText(t, card.error) : undefined

  // The picker only knows the item's id from the URL; its on-hand rows name it.
  // ponytail: an item with no stock left anywhere shows no name in the picker; add GET /items/{id} if that matters.
  const named = useQuery({
    queryKey: stockKeys.onHand.list({ warehouse: '', item: p.item_id, q: '', expiring: '', page: 1, pageSize: 20 }),
    queryFn: () => unwrap(api.GET('/stock/on-hand', { params: { query: { item_id: Number(p.item_id), page_size: 20 } } })),
    enabled: !!p.item_id,
  })
  const first = named.data?.items[0]
  const current = first && { id: first.item_id, code: first.item_code, name: first.item_name }

  // The chips edit the URL, which stays the source, so Back reaches them.
  const put = (key: keyof StockCardQuery) => (v: string | null) => {
    const next = Object.entries({ ...p, [key]: v ?? '' }).filter((e) => !!e[1])
    setSearch(new URLSearchParams(next))
  }

  const columns: Column<Row>[] = [
    {
      key: 'date',
      header: t('stock.stock_card.date'),
      role: 'title',
      kind: 'date',
      render: (r) => (r.edge ? t(`stock.stock_card.${r.edge}`) : formatDate(r.date)),
    },
    {
      key: 'document',
      header: t('stock.stock_card.document'),
      role: 'meta',
      kind: 'code',
      render: (r) => {
        if (r.edge) return ''
        const link = r.doc_id ? links(r.doc_type, r.doc_id) : null
        if (link)
          return (
            <Anchor render={<Link to={link} />}>
              {docNumber.as('reference').render({ code: r.number }, 'cell')}
            </Anchor>
          )
        if (r.doc_id) return docNumber.as('reference').render({ code: r.number }, 'cell')
        const key = docTypeLabelKey(r.doc_type)
        return key ? t(key) : r.doc_type
      },
    },
    { key: 'lot', header: t('stock.stock_card.lot'), role: 'meta', ...ofMove(code, (r) => r.lot_code ?? null) },
    { key: 'serial', header: t('stock.stock_card.serial'), role: 'meta', ...ofMove(code, (r) => r.serial_code ?? null) },
    { key: 'quantity', header: t('stock.stock_card.quantity'), role: 'meta', ...ofMove(figure, (r) => ({ value: r.quantity })) },
    { key: 'value', header: t('stock.stock_card.value'), role: 'meta', ...ofMove(amount, (r) => dong(r.value)) },
    valueColumn(figure, { key: 'balance', header: t('stock.stock_card.balance'), role: 'meta', strong: true, value: (r) => ({ value: r.balance }) }),
  ]
  const rows = card.data && [edgeRow('opening', p.from, card.data.opening), ...card.data.rows.map((r, i) => ({ ...r, key: String(i) }))]

  return (
    <ListPage
      title={t('stock.stock_card.title')}
      description={t('stock.stock_card.description')}
      filters={
        <>
          <FilterChip
            label={t('stock.stock_card.warehouse')}
            icon={IconBuildingWarehouse}
            data={warehouses}
            searchable
            value={p.warehouse_id || null}
            onChange={put('warehouse_id')}
          />
          <RemoteFilter
            label={t('stock.stock_card.item')}
            icon={IconPackage}
            current={current}
            value={p.item_id || null}
            onChange={put('item_id')}
            queryKey={stockKeys.pickerItems}
            search={async (q) => (await unwrap(api.GET('/stock/items', { params: { query: { q: q || undefined } } }))).items}
          />
          <DateFilter label={t('stock.stock_card.from')} value={p.from} onChange={put('from')} clearable={false} />
          <DateFilter label={t('stock.stock_card.to')} value={p.to} onChange={put('to')} clearable={false} />
        </>
      }
      list={
        ready && !rangeError
          ? {
              query: { isPending: card.isPending, isError: card.isError, error: card.error, refetch: card.refetch, data: rows && { items: rows, total: rows.length } },
              table: {
                label: t('stock.stock_card.title'),
                columns,
                rowKey: (r) => r.key,
                footer: card.data && edgeRow('closing', p.to, card.data.closing),
              },
              empty: { title: t('stock.stock_card.no_moves') },
              noResults: t('stock.common.no_results'),
            }
          : undefined
      }
    >
      {!ready && <EmptyState icon={IconListDetails} title={t('stock.stock_card.pick')} description={t('stock.stock_card.pick_description')} />}
      {ready && rangeError && <EmptyState icon={IconCalendarX} title={rangeError} />}
    </ListPage>
  )
}
