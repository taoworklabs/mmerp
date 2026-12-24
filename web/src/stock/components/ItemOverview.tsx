import { IconId, IconPackages, IconReceiptTax } from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Item, type ItemDetail, type ItemPatch, type ItemStock, type OnHandRow } from '@/shared/api/core'
import { useInvalidateRecord } from '@/shared/area'
import { useCan, useMe } from '@/shared/auth/me'
import { defineFields, kinds, RecentRecords, useRecordForm, useStatusChange, type Access, type Facts, type FieldGroup } from '@/shared/detail'
import { formatDate, formatDecimal, today as todayIn } from '@/shared/i18n'
import { useVatRates, warehouse } from '@/shared/master'
import type { Column } from '@/shared/ui/DataTable'
import { TabTable, type RecordTab } from '@/shared/ui/page'
import { code, quantity, valueColumn } from '@/shared/value'
import { useItemRows, useItemStock } from '../hooks/useStock'
import { itemDocType, stockKeys } from '../keys'
import { stockCardPath } from '../stock'

// ItemEdit is the item as its pages edit it; the code only when it is created. Whether it is sold
// is its status, changed from the page's menu.
export type ItemEdit = Omit<ItemPatch, 'version' | 'active'> & { code?: string | null }

const f = defineFields<ItemEdit>()

const trackings = ['none', 'quantity', 'lot', 'serial'] as const satisfies readonly Item['tracking'][]

const editModel = (it: ItemDetail): ItemEdit => ({
  name: it.name,
  unit: it.unit,
  price: it.price,
  vat_rate: it.vat_rate,
  tracking: it.tracking,
  allow_negative: it.allow_negative,
})

const blank: ItemEdit = { code: null, name: '', unit: '', price: undefined, vat_rate: '10', tracking: 'none', allow_negative: false }

// useItemGroups is the item as its pages show it, the page of an existing one (it) and the page of
// a new one alike. Only an item counted by quantity may go below zero.
function useItemGroups(it: ItemDetail | undefined, access: Access, tracking: Item['tracking'] | undefined): FieldGroup<ItemEdit>[] {
  const { t } = useTranslation()
  const vat = useVatRates()
  return [
    {
      key: 'general',
      title: t('stock.item.section.general'),
      icon: IconId,
      fields: [
        f.field('name', kinds.text({ maxLength: 300 }), { label: t('stock.item.name'), access, required: true }),
        // Given when the item is created (or taken from the series), never changed after.
        it
          ? f.derived('code', { label: t('stock.item.code'), value: it.code })
          : f.field('code', kinds.text({ maxLength: 50 }), { label: t('stock.item.code'), access: 'editable', hint: t('shared.form.code_hint') }),
        f.field('unit', kinds.text({ maxLength: 30 }), { label: t('stock.item.unit'), access, required: true, hint: t('stock.item.unit_hint') }),
      ],
    },
    {
      key: 'pricing',
      title: t('stock.item.section.pricing'),
      icon: IconReceiptTax,
      fields: [
        f.field('price', kinds.money(), { label: t('stock.item.price'), access, required: true, hint: t('stock.item.price_hint') }),
        f.field('vat_rate', kinds.select(vat.options()), { label: t('stock.item.vat_rate'), access, required: true }),
      ],
    },
    {
      key: 'stock',
      title: t('stock.item.section.stock'),
      icon: IconPackages,
      fields: [
        f.field('tracking', kinds.select(trackings.map((x) => ({ value: x, label: t(`stock.item.tracking_${x}`) }))), {
          label: t('stock.item.tracking'),
          access,
          required: true,
          hint: t('stock.item.tracking_hint'),
        }),
        ...(tracking === 'quantity'
          ? [
              f.field('allow_negative', kinds.flag({ on: t('stock.item.negative_on'), off: t('stock.item.negative_off') }), {
                label: t('stock.item.allow_negative'),
                access,
                required: true,
                hint: t('stock.item.allow_negative_hint'),
              }),
            ]
          : []),
      ],
    },
  ]
}

// useItemOverview is the item page's adapter: each field saved on its own at the item's version.
export function useItemOverview(it: ItemDetail) {
  const invalidate = useInvalidateRecord()
  const access = it.allowed_actions.includes('edit') ? 'editable' : 'readonly'
  const reload = () => invalidate(itemDocType, it.id)
  async function save(patch: Partial<ItemEdit>) {
    await unwrap(api.PATCH('/items/{id}', { params: { path: { id: it.id } }, body: { ...patch, version: it.version } }))
    await reload()
  }
  const groups = useItemGroups(it, access, it.tracking)
  return { model: editModel(it), save, reload, groups }
}

// useNewItemFields is the adapter of a new item's page; it is sold from the start.
export function useNewItemFields() {
  const qc = useQueryClient()
  const form = useRecordForm(blank)
  const tracking = useWatch({ control: form.control, name: 'tracking' }) as Item['tracking']
  const groups = useItemGroups(undefined, 'editable', tracking)
  async function create(v: ItemEdit) {
    const { id } = await unwrap(
      api.POST('/items', {
        body: {
          code: v.code ?? '',
          name: v.name ?? '',
          unit: v.unit ?? '',
          price: v.price ?? 0,
          vat_rate: v.vat_rate ?? '',
          tracking: v.tracking,
          allow_negative: v.tracking === 'quantity' && !!v.allow_negative,
          active: true,
        },
      }),
    )
    // The pickers too: an item's name and price fill new lines.
    await qc.invalidateQueries({ queryKey: stockKeys.items.all() })
    return id
  }
  return { form, initial: blank, create, groups, errorFields: { item_code_taken: 'code', item_negative_not_quantity: 'allow_negative' } }
}

// useItemStatus: retiring keeps the item off new lines only, so either way applies at once with Undo.
export function useItemStatus(it: ItemDetail) {
  const { t } = useTranslation()
  const invalidate = useInvalidateRecord()
  return useStatusChange({
    active: it.active,
    allowed: it.allowed_actions.includes('edit'),
    change: async (active) => {
      await unwrap(api.PATCH('/items/{id}', { params: { path: { id: it.id } }, body: { active, version: it.version } }))
      await invalidate(itemDocType, it.id)
    },
    deactivate: { label: t('stock.items.retire'), done: t('stock.items.retired_done', { name: it.name }) },
    reactivate: { label: t('stock.items.reactivate'), done: t('stock.items.reactivated_done', { name: it.name }) },
  })
}

// useStockOf is the item's stock for who may view stock, when the item is kept in stock at all;
// null otherwise, or when it cannot be read.
export function useStockOf(it: ItemDetail) {
  const tracked = useCan('stock.view') && it.tracking !== 'none'
  const stock = useItemStock(it.id, tracked)
  return tracked && !stock.isError ? stock : null
}

// useItemFacts: on hand, what posted orders hold and what is left, across the company; nothing
// left to sell is a danger, and what is left opens the stock tab.
export function useItemFacts(it: ItemDetail, stock: ReturnType<typeof useStockOf>): Facts {
  const { t } = useTranslation()
  if (!stock) return []
  const qty = (pick: (s: ItemStock) => string) => (stock.data ? `${formatDecimal(pick(stock.data), 3)} ${it.unit}` : '…')
  const out = stock.data && Number(stock.data.available) <= 0
  return [
    { label: t('stock.item.on_hand'), value: qty((s) => s.on_hand) },
    { label: t('stock.item.committed'), value: qty((s) => s.committed) },
    { label: t('stock.item.available'), value: qty((s) => s.available), tone: out ? 'danger' : undefined, to: '?tab=stock' },
  ]
}

// WarehouseStock: the first three warehouses holding the item, each opening its stock card; the
// tab lists them all by lot and serial.
export function WarehouseStock({ it }: { it: ItemDetail }) {
  const { t } = useTranslation()
  const today = todayIn(useMe().timezone)
  const query = useItemStock(it.id, true, (s) => ({ items: s.warehouses }))
  return (
    <RecentRecords
      title={t('stock.item.by_warehouse')}
      seeAll={{ tab: 'stock' }}
      query={query}
      row={(w) => ({
        key: w.warehouse_id,
        href: stockCardPath(w.warehouse_id, it.id, today),
        title: w.warehouse_name,
        meta: w.warehouse_code,
        value: quantity.render({ value: w.on_hand, unit: it.unit }, 'detail'),
      })}
    />
  )
}

// useItemTabs: the item's stock by warehouse, lot and serial, for who may view stock.
export function useItemTabs(it: ItemDetail, stock: ReturnType<typeof useStockOf>): RecordTab[] {
  const { t } = useTranslation()
  if (!stock) return []
  return [{ value: 'stock', label: t('stock.item.stock_tab'), content: <ItemRows it={it} /> }]
}

function ItemRows({ it }: { it: ItemDetail }) {
  const { t } = useTranslation()
  const today = todayIn(useMe().timezone)
  const [paging, setPaging] = useState({ page: 1, pageSize: 20 })
  const rows = useItemRows(it.id, paging)
  const columns: Column<OnHandRow>[] = [
    valueColumn(warehouse.as('primary'), { key: 'warehouse', header: t('stock.on_hand.warehouse'), role: 'title', value: (r) => ({ id: r.warehouse_id, code: r.warehouse_code }) }),
    valueColumn(code, { key: 'lot', header: t('stock.on_hand.lot'), role: 'meta', value: (r) => r.lot_code ?? null }),
    { key: 'expiry', header: t('stock.on_hand.expiry'), role: 'meta', kind: 'date', render: (r) => (r.expiry ? formatDate(r.expiry) : '') },
    valueColumn(code, { key: 'serial', header: t('stock.on_hand.serial'), role: 'meta', value: (r) => r.serial_code ?? null }),
    valueColumn(quantity, { key: 'quantity', header: t('stock.on_hand.quantity'), role: 'meta', strong: true, value: (r) => ({ value: r.quantity, unit: r.unit }) }),
  ]
  return (
    <TabTable
      query={rows}
      table={{
        label: t('stock.item.stock_tab'),
        columns,
        rowKey: (r) => `${r.warehouse_id}:${r.lot_code ?? ''}:${r.serial_code ?? ''}`,
        href: (r) => stockCardPath(r.warehouse_id, it.id, today),
      }}
      empty={{ title: t('stock.item.no_stock') }}
      paging={{ ...paging, onPage: (page) => setPaging((p) => ({ ...p, page })), onPageSize: (pageSize) => setPaging({ page: 1, pageSize }) }}
    />
  )
}
