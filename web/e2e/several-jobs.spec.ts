import { expect, test, type APIRequestContext } from './test'
import { created, createUser, employee, ok, runId, signedInApi } from './api'
import { as, signInAs } from './helpers'

// One person working for two companies: P has an account and takes a second job; T was entered as two
// profiles that nobody joined.
const run = runId()
const login = { hr: `sjhr_${run}`, me: `sjme_${run}` }
const names = { a: `Công ty SA ${run}`, b: `Công ty SB ${run}` }
const digits = String(Date.now()).slice(-9)
let api: APIRequestContext
let first: number
let twin: number

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  await api.delete('/api/approval-rules/hrm.contract')
  const company = (name: string) => created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name } }))
  const [a, b] = [await company(names.a), await company(names.b)]
  await createUser(api, login.me, [])
  await createUser(api, login.hr, [
    { role: 'hrm.hr', unit: null },
    { role: 'hrm.sensitive_viewer', unit: null },
  ])
  first = await created(api.post('/api/hrm/employees', { data: employee(`SA${run}`, a, { user_login: login.me, sensitive: { national_id: `079${digits}` } }) }))
  const kind = await created(api.post('/api/hrm/contract-types', { data: { name: `Không thời hạn SJ ${run}`, fixed_term: false, active: true, category: 'employment' } }))
  const contract = await created(
    api.post('/api/hrm/contracts', { data: { employee_id: first, contract_type_id: kind, start_date: '2026-01-01', end_date: null, part_time: false, terms: { salary: 20_000_000, lines: [] } } }),
  )
  await ok(api.post(`/api/documents/hrm.contract/${contract}/transitions`, { data: { to: 'posted', version: 1 } }))
  await created(api.post('/api/hrm/leave-types', { data: { name: `Việc riêng SJ ${run}`, deducts_balance: false, paid: false, active: true } }))
  const sensitive = { national_id: `001${digits}` }
  twin = await created(api.post('/api/hrm/employees', { data: employee(`TA${run}`, a, { sensitive }) }))
  await created(api.post('/api/hrm/employees', { data: employee(`TB${run}`, b, { sensitive }) }))
})

test('a second job: added from the profile, seen from both, and chosen in the personal space', async ({ browser }) => {
  const page = await as(browser, login.hr, `/hrm/employees/${first}`)
  await page.getByRole('button', { name: 'Thao tác khác' }).click()
  await page.getByRole('menuitem', { name: 'Thêm công việc ở pháp nhân khác' }).click()
  await expect(page.getByRole('heading', { name: `Công việc khác của Nhân viên SA${run}` })).toBeVisible()
  await expect(page.getByText(`Người này vẫn giữ công việc trên hồ sơ SA${run}`)).toBeVisible()
  await page.getByRole('textbox', { name: 'Mã nhân viên' }).fill(`SB${run}`)
  await page.getByRole('combobox', { name: 'Phòng ban' }).click()
  await page.getByRole('option', { name: names.a }).click()
  await page.getByRole('textbox', { name: 'Ngày vào làm' }).fill('02/03/2026')
  await page.getByRole('button', { name: 'Tạo nhân viên' }).click()
  await expect(page.getByText(/đang có một công việc ở cùng pháp nhân/)).toBeVisible()
  await page.getByRole('combobox', { name: 'Phòng ban' }).click()
  await page.getByRole('option', { name: names.b }).click()
  await page.getByRole('button', { name: 'Tạo nhân viên' }).click()

  const relations = page.getByRole('region', { name: 'Quan hệ' })
  await expect(relations).toContainText(names.a)
  const second = Number(page.url().split('/').pop())
  await relations.getByRole('link', { name: `SA${run}` }).click()
  await expect(relations.getByRole('link', { name: `SB${run}` })).toBeVisible()
  await expect(relations).toContainText(names.b)
  // One person, one national ID: nothing to warn of.
  await expect(page.getByText('Số CCCD hoặc hộ chiếu này còn nằm trên hồ sơ khác')).toHaveCount(0)

  const own = await as(browser, login.me, '/me/profile')
  await expect(own.getByText(`SA${run}`, { exact: true })).toBeVisible()
  await own.getByRole('combobox', { name: /^Công việc/ }).click()
  await own.getByRole('option', { name: new RegExp(names.b) }).click()
  await expect(own.getByText(`SB${run}`, { exact: true })).toBeVisible()
  await own.goto(`/me/requests?job=${second}`)
  await own.getByRole('link', { name: 'Tạo đơn nghỉ' }).click()
  await expect(own.getByRole('combobox', { name: 'Công việc' })).toContainText(names.b)
  await own.getByRole('combobox', { name: 'Loại nghỉ' }).click()
  await own.getByRole('option', { name: `Việc riêng SJ ${run}` }).click()
  await own.getByRole('textbox', { name: /^Từ ngày/ }).fill('07/09/2026')
  await own.getByRole('textbox', { name: /^Đến ngày/ }).fill('07/09/2026')
  await own.getByRole('textbox', { name: /^Lý do/ }).click()
  await expect(own.getByText('Khoảng ngày đã chọn có 1 ngày làm việc.')).toBeVisible()
  await own.getByRole('button', { name: 'Tạo bản nháp' }).click()
  await expect(own.getByRole('heading', { name: /^NP-/ })).toBeVisible()
  const filed = await (await api.get(`/api/hrm/leaves/${own.url().split('/').pop()}`)).json()
  expect(filed.employee_id).toBe(second)
})

test('two profiles with one national ID: told, compared, joined, and taken apart again', async ({ page }) => {
  await signInAs(page, login.hr, `/hrm/employees/${twin}`)
  const warning = page.getByText('Số CCCD hoặc hộ chiếu này còn nằm trên hồ sơ khác')
  await expect(warning).toBeVisible()
  await page.getByRole('main').getByRole('button', { name: 'Nối với hồ sơ có sẵn' }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog).toContainText(names.b)
  await expect(dialog).toContainText('Số CCCD hoặc hộ chiếu')
  await dialog.getByRole('button', { name: 'Nối hồ sơ', exact: true }).click()
  await expect(dialog).toBeHidden()
  const relations = page.getByRole('region', { name: 'Quan hệ' })
  await expect(relations.getByRole('link', { name: `TB${run}` })).toBeVisible()
  await expect(warning).toHaveCount(0)

  await page.getByRole('button', { name: 'Thao tác khác' }).click()
  await page.getByRole('menuitem', { name: 'Gỡ khỏi các công việc khác' }).click()
  await dialog.getByRole('button', { name: 'Gỡ khỏi các công việc khác' }).click()
  await expect(relations.getByRole('link', { name: `TB${run}` })).toHaveCount(0)
  await expect(warning).toBeVisible()
})
