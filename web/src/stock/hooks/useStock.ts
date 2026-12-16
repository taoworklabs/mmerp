import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { api, unwrap, type ItemStock } from '@/shared/api/core'
import type { Option } from '@/shared/ui/form'
import { stockKeys } from '../keys'

// useWarehouseOptions lists the active warehouses, "code · name", for a filter or a picker.
export function useWarehouseOptions(): Option[] {
  // ponytail: one page of 100 warehouses; a picker with search when tenants have more.
  const query = { q: '', active: 'true', sort: 'code', page: 1, pageSize: 100 }
  const list = useQuery({
    queryKey: stockKeys.warehouses.list(query),
    queryFn: () => unwrap(api.GET('/stock/warehouses', { params: { query: { active: 'true', sort: 'code', page_size: 100 } } })),
  })
  return (list.data?.items ?? []).map((w) => ({ value: String(w.id), label: `${w.code} · ${w.name}` }))
}

// useAdjustmentActions: what the user may do before picking a stock adjustment (create).
export function useAdjustmentActions() {
  return useQuery({
    queryKey: stockKeys.adjustments.actions(),
    queryFn: async () => (await unwrap(api.GET('/stock/adjustments/actions'))).allowed_actions,
  })
}

export function useAdjustment(id: number) {
  return useQuery({
    queryKey: stockKeys.adjustments.detail(id),
    queryFn: () => unwrap(api.GET('/stock/adjustments/{id}', { params: { path: { id } } })),
  })
}

export function useTransferActions() {
  return useQuery({
    queryKey: stockKeys.transfers.actions(),
    queryFn: async () => (await unwrap(api.GET('/stock/transfers/actions'))).allowed_actions,
  })
}

export function useTransfer(id: number) {
  return useQuery({
    queryKey: stockKeys.transfers.detail(id),
    queryFn: () => unwrap(api.GET('/stock/transfers/{id}', { params: { path: { id } } })),
  })
}

export function useStocktakeActions() {
  return useQuery({
    queryKey: stockKeys.stocktakes.actions(),
    queryFn: async () => (await unwrap(api.GET('/stock/stocktakes/actions'))).allowed_actions,
  })
}

export function useStocktake(id: number) {
  return useQuery({
    queryKey: stockKeys.stocktakes.detail(id),
    queryFn: () => unwrap(api.GET('/stock/stocktakes/{id}', { params: { path: { id } } })),
  })
}

export function useItem(id: number) {
  return useQuery({
    queryKey: stockKeys.items.detail(id),
    queryFn: () => unwrap(api.GET('/items/{id}', { params: { path: { id } } })),
  })
}

// useItemStock: the item's stock across the company. Sales and Purchasing documents move it, and
// posted orders hold it, without refreshing this area's queries.
export function useItemStock<T = ItemStock>(id: number, enabled: boolean, select?: (s: ItemStock) => T) {
  return useQuery({
    queryKey: stockKeys.onHand.item(id),
    queryFn: () => unwrap(api.GET('/stock/items/{id}', { params: { path: { id } } })),
    staleTime: 0,
    enabled,
    select,
  })
}

// useItemRows: what the warehouses hold of the item, by lot and serial, a page at a time.
export function useItemRows(id: number, paging: { page: number; pageSize: number }) {
  return useQuery({
    queryKey: stockKeys.onHand.itemRows(id, paging),
    queryFn: () => unwrap(api.GET('/stock/on-hand', { params: { query: { item_id: id, page: paging.page, page_size: paging.pageSize as 20 | 50 | 100 } } })),
    staleTime: 0,
    placeholderData: keepPreviousData,
  })
}
