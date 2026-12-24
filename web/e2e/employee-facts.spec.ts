import { expect, test, type APIRequestContext } from './test'
import { created, createUser, employee, ok, runId, signedInApi } from './api'
import { as } from './helpers'

// One run: an employee whose insurance and tax statements HR keeps. plain is HR without the
// permission for sensitive fields.
const run = runId()
const login = { hr: `efhr_${run}`, plain: `efpl_${run}` }
let api: APIRequestContext
let emp: number

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  const c = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty KB ${run}` } }))
  const unit = await created(api.post('/api/org-units', { data: { parent_id: c, kind: 'department', name: `Phòng KB ${run}` } }))
  emp = await created(api.post('/api/hrm/employees', { data: employee(`EF${run}`, unit) }))
  await createUser(api, login.hr, [
    { role: 'hrm.hr', unit: c },
    { role: 'hrm.sensitive_viewer', unit: c },
  ])
  await createUser(api, login.plain, [{ role: 'hrm.hr', unit: c }])
})

test('tax and insurance statements: stated, stated again, kept, and refused from an old form', async ({ browser }) => {
  const page = await as(browser, login.hr, `/hrm/employees/${emp}?tab=facts`)
  const table = page.getByRole('table', { name: 'Khai báo thuế và bảo hiểm' })
  const row = table.getByRole('row').filter({ hasText: 'Lương hưu' })
  await expect(row).toContainText('Chưa khai, coi là: Không')
  await expect(table.getByRole('row').filter({ hasText: 'Người nước ngoài' })).toContainText('tạm tính là: Không thuộc trường hợp nào')
  const form = page.getByRole('dialog')
  const pick = async (option: string) => {
    await form.getByRole('combobox', { name: /^Giá trị/ }).click()
    await page.getByRole('option', { name: option, exact: true }).click()
  }
  const receiving = 'Đang hưởng lương hưu, trợ cấp mất sức lao động, hoặc trợ cấp BHXH của cán bộ xã đã nghỉ'
  await row.getByRole('button', { name: /^Lương hưu/ }).click()
  await pick(receiving)
  await form.getByRole('textbox', { name: /^Căn cứ/ }).fill('Quyết định 77')
  await form.getByRole('button', { name: 'Lưu khai báo' }).click()
  await expect(form).toBeHidden()
  await expect(row).toContainText(receiving)
  await expect(row).toContainText('Quyết định 77')

  // Someone states it while the form is open: the form says so and the other statement stays.
  await row.getByRole('button', { name: /^Lương hưu/ }).click()
  await expect(form.getByText(`01/2026: ${receiving} · Quyết định 77`)).toBeVisible()
  const read = await (await api.get(`/api/hrm/employees/${emp}/facts`)).json()
  const pension = read.facts.find((f: { key: string }) => f.key === 'vn.pension')
  await ok(api.post(`/api/hrm/employees/${emp}/facts`, { data: { key: 'vn.pension', value: 'none', from_month: '2026-03', replaces: pension.last } }))
  await pick('Đủ điều kiện hưởng lương hưu, chưa hưởng')
  await form.getByRole('button', { name: 'Lưu khai báo' }).click()
  await expect(form.getByText('Vừa có người khai lại mục này.')).toBeVisible()
  await form.getByRole('button', { name: 'Hủy' }).click()
  await expect(row).toContainText('03/2026')

  // A commitment holds for its year: the form says so, the table to when.
  const commitment = table.getByRole('row').filter({ hasText: 'Cam kết' })
  await expect(commitment).toContainText('Chưa khai, coi là: Không có')
  await expect(table.getByRole('row').filter({ hasText: 'Cư trú thuế' })).toContainText('Chưa khai, coi là: Chưa xác định')
  await commitment.getByRole('button', { name: /^Cam kết/ }).click()
  await expect(form.getByText('sang năm phải khai lại')).toBeVisible()
  const year = new Date().getFullYear()
  await ok(api.post(`/api/hrm/employees/${emp}/facts`, { data: { key: 'vn.tax_commitment', value: 'given', from_month: `${year}-01`, replaces: null } }))
  await form.getByRole('button', { name: 'Hủy' }).click()
  await expect(commitment).toContainText('Đã nhận cam kết')
  await expect(commitment).toContainText(`01/${year} – 12/${year}`)

  const plain = await as(browser, login.plain, `/hrm/employees/${emp}?tab=facts`)
  await expect(plain.getByRole('tab', { name: 'Thuế & bảo hiểm' })).toBeVisible()
  await expect(plain.getByRole('table', { name: 'Khai báo thuế và bảo hiểm' })).toHaveCount(0)
})
