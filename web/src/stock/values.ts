import { defineActive } from '@/shared/value'

export const itemState = defineActive({ on: 'stock.item.in_use', off: 'stock.item.retired' })
export const warehouseState = defineActive({ on: 'stock.warehouse.in_use', off: 'stock.warehouse.retired' })
