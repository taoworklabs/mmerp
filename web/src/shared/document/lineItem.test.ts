import { expect, test } from 'vitest'
import { replaceItem, type CatalogueItem, type ItemLine } from './lineItem'

const paper: CatalogueItem = { id: 1, code: 'GIAY-A4', name: 'Giấy A4 Double A 80gsm', unit: 'ram', price: 68_000, vat_rate: '10' }
const paperA3: CatalogueItem = { id: 2, code: 'GIAY-A3', name: 'Giấy A3 IK Plus 70gsm', unit: 'ram', price: 145_000, vat_rate: '10' }
const ink: CatalogueItem = { id: 3, code: 'MUC-136', name: 'Hộp mực HP 136A', unit: 'hộp', price: 1_250_000, vat_rate: '8' }

const empty: ItemLine = { item_id: null, item_code: '', description: '', quantity: '1', unit_price: null, vat_rate: null }
const picked = (item: CatalogueItem, over: Partial<ItemLine> = {}): ItemLine => ({ ...replaceItem(empty, item).next, quantity: '20', ...over })

test('a first pick fills the line and replaces nothing', () => {
  const { next, replaced, unit } = replaceItem(empty, paper)
  expect(next).toMatchObject({ item_id: '1', item_code: 'GIAY-A4', description: paper.name, unit_price: 68_000, vat_rate: '10', unit: 'ram', quantity: '1' })
  expect(replaced).toEqual([])
  expect(unit).toBeUndefined()
})

test('values still as the previous item gave them are replaced without notice', () => {
  const { next, replaced } = replaceItem(picked(paper), paperA3)
  expect(next).toMatchObject({ description: paperA3.name, unit_price: 145_000, quantity: '20' })
  expect(replaced).toEqual([])
})

test('typed values are replaced and reported', () => {
  const { next, replaced } = replaceItem(picked(paper, { description: 'Giấy A4 giao kho Huế', unit_price: 65_000 }), paperA3)
  expect(next.description).toBe(paperA3.name)
  expect(next.unit_price).toBe(145_000)
  expect(replaced).toEqual(['description', 'unit_price'])
})

test('a changed VAT rate is reported', () => {
  expect(replaceItem(picked(paper, { vat_rate: '8' }), paperA3).replaced).toEqual(['vat_rate'])
})

test('the quantity stays when the unit changes, and the change says so', () => {
  const { next, unit } = replaceItem(picked(paper), ink)
  expect(next.quantity).toBe('20')
  expect(unit).toEqual({ from: 'ram', to: 'hộp' })
})

test('a saved line, whose catalogue values are unknown, reports what differs from the new item', () => {
  const saved: ItemLine = { item_id: '1', item_code: 'GIAY-A4', description: 'Giấy A4', quantity: '5', unit_price: 68_000, vat_rate: '10', unit: 'ram' }
  expect(replaceItem(saved, paperA3).replaced).toEqual(['description', 'unit_price'])
})

test('picking the value the new item has anyway reports nothing', () => {
  expect(replaceItem(picked(paper, { unit_price: 145_000 }), paperA3).replaced).toEqual([])
})
