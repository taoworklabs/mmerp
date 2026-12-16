import { expect, test } from '@playwright/test'
import { created, createUser, ok, runId, signedInApi } from './api'
import { as } from './helpers'

// An item's page: its values edited one at a time, and its stock across the company for a
// catalogue admin who may view stock. Ten cartons are entered by an adjustment.
const run = runId()
const login = `itm_${run}`
const name = `Nước suối ${run}`
let item = 0
let warehouse = ''

const iso = new Date().toLocaleDateString('sv-SE', { timeZone: 'Asia/Ho_Chi_Minh' })

test.beforeAll(async ({ baseURL }) => {
  const api = await signedInApi(baseURL!)
  const company = await created(
    api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty HH ${run}`, legal_name: `Công ty TNHH HH ${run}` } }),
  )
  await createUser(api, login, [
    { role: 'item.admin', unit: null },
    { role: 'stock.viewer', unit: company },
  ])
  const { items } = (await (await api.get('/api/stock/warehouses?page_size=100')).json()) as {
    items: { id: number; name: string; legal_entity_id: number; is_default: boolean }[]
  }
  const w = items.find((x) => x.legal_entity_id === company && x.is_default)!
  warehouse = w.name
  item = await created(api.post('/api/items', { data: { code: `NS${run}`, name, unit: 'thùng', price: 90_000, vat_rate: '8', active: true, tracking: 'quantity' } }))
  const adj = await created(
    api.post('/api/stock/adjustments', {
      data: { request_id: crypto.randomUUID(), date: iso, warehouse_id: w.id, reason: 'Tồn đầu kỳ', lines: [{ item_id: item, quantity: '10', unit_cost: 50_000 }] },
    }),
  )
  const { version } = (await (await api.get(`/api/stock/adjustments/${adj}`)).json()) as { version: number }
  await ok(api.post(`/api/documents/stock.adjustment/${adj}/transitions`, { data: { to: 'posted', version } }))
})

test('the list opens the item; its stock reads across the company and its values edit in place', async ({ browser }) => {
  const page = await as(browser, login, '/stock/items')
  await page.getByRole('link', { name }).click()
  await expect(page.getByRole('heading', { name })).toBeVisible()

  // On hand, held for orders and available, then the warehouse holding it.
  await expect(page.getByText('10 thùng').first()).toBeVisible()
  await expect(page.getByText('0 thùng', { exact: true })).toBeVisible()
  const byWarehouse = page.getByRole('list', { name: 'Tồn theo kho' })
  await expect(byWarehouse.getByRole('listitem').filter({ hasText: warehouse })).toContainText('10 thùng')
  await page.getByRole('tab', { name: 'Tồn kho' }).click()
  await expect(page.getByRole('table', { name: 'Tồn kho' }).getByRole('row')).toHaveCount(2)
  await page.getByRole('tab', { name: 'Tổng quan' }).click()

  // A value saved on its own.
  await page.getByRole('button', { name: /^Sửa Đơn giá mặc định/ }).click()
  const price = page.getByRole('dialog', { name: /^Sửa đơn giá mặc định/ })
  await price.getByRole('textbox', { name: /^Đơn giá mặc định/ }).fill('95000')
  await price.getByRole('button', { name: 'Lưu' }).click()
  await expect(price).toHaveCount(0)
  await expect(page.getByText('95.000')).toBeVisible()

  // Moved stock keeps its tracking: the server's refusal shows in the popover.
  await page.getByRole('button', { name: 'Sửa Cách theo dõi tồn kho' }).click()
  const tracking = page.getByRole('dialog', { name: 'Sửa cách theo dõi tồn kho' })
  await tracking.getByRole('combobox', { name: /^Cách theo dõi tồn kho/ }).click()
  await page.getByRole('option', { name: 'Theo lô' }).click()
  await tracking.getByRole('button', { name: 'Lưu' }).click()
  await expect(tracking.getByText('Mặt hàng đã có phát sinh kho nên không đổi được cách theo dõi (lô, serial).')).toBeVisible()
})
