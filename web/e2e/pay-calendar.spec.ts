import { expect, test, type APIRequestContext } from './test'
import { created, createUser, employee, ok, runId, signedInApi } from './api'
import { pickMonth, signInAs } from './helpers'

// One company with someone under contract and their April timesheet posted, and no pay calendar yet.
const run = runId()
const login = `pcal_${run}`
let api: APIRequestContext
let company: number

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  for (const type of ['hrm.contract', 'hrm.timesheet']) await api.delete(`/api/approval-rules/${type}`)
  company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty LT ${run}` } }))
  const emp = await created(api.post('/api/hrm/employees', { data: employee(`LT${run}`, company, { hire_date: '2026-01-01' }) }))
  const kind = await created(api.post('/api/hrm/contract-types', { data: { name: `Không thời hạn LT ${run}`, fixed_term: false, active: true, category: 'employment' } }))
  const contract = await created(
    api.post('/api/hrm/contracts', { data: { employee_id: emp, contract_type_id: kind, start_date: '2026-01-01', end_date: null, terms: { salary: 20_000_000, lines: [] } } }),
  )
  await ok(api.post(`/api/documents/hrm.contract/${contract}/transitions`, { data: { to: 'posted', version: 1 } }))
  const lines = Array.from({ length: 30 }, (_, i) => `2026-04-${String(i + 1).padStart(2, '0')}`)
    .filter((d) => ![0, 6].includes(new Date(`${d}T00:00:00Z`).getUTCDay()))
    .map((date) => ({ employee_id: emp, date, days: '1' }))
  const ts = await created(api.post('/api/hrm/timesheets', { data: { org_unit_id: company, month: '2026-04' } }))
  await ok(api.put(`/api/hrm/timesheets/${ts}`, { data: { version: 1, month: '2026-04', lines } }))
  await ok(api.post(`/api/documents/hrm.timesheet/${ts}/transitions`, { data: { to: 'posted', version: 2 } }))
  await createUser(api, login, [{ role: 'hrm.payroll', unit: company }])
})

test('pay days come from a rule, one period differs, and a payroll starts on the calendar', async ({ page }) => {
  await signInAs(page, login, '/hrm/pay-calendar?year=2026')
  const dialog = page.getByRole('dialog')
  await expect(page.getByText('Chưa có quy tắc ngày trả').first()).toBeVisible()
  await page.getByRole('button', { name: 'Thêm quy tắc' }).click()
  await dialog.getByRole('button', { name: /^Áp dụng từ kỳ/ }).click()
  await pickMonth(page, '2026-01')
  await dialog.getByRole('combobox', { name: 'Trả trong' }).click()
  await page.getByRole('option', { name: 'Tháng sau kỳ lương', exact: true }).click()
  await dialog.getByRole('radio', { name: 'Một ngày trong tháng' }).click()
  await dialog.getByRole('textbox', { name: 'Ngày', exact: true }).fill('10')
  await dialog.getByRole('button', { name: 'Lưu' }).click()
  await expect(dialog).toBeHidden()
  const periods = page.getByRole('table', { name: 'Các kỳ lương năm 2026' })
  const april = periods.getByRole('row', { name: /^04\/2026/ })
  // 10 May is a Sunday.
  await expect(april).toContainText('08/05/2026 · Thứ Sáu')
  await expect(april).toContainText('Dời từ 10/05/2026, là ngày nghỉ trong tuần')
  await expect(page.getByText('Chưa nhập ngày lễ năm 2026')).toBeVisible()

  // Another rule never takes the place of this one unasked.
  await page.getByRole('button', { name: 'Thêm quy tắc' }).click()
  await dialog.getByRole('button', { name: /^Áp dụng từ kỳ/ }).click()
  await pickMonth(page, '2026-01')
  await dialog.getByRole('button', { name: 'Lưu' }).click()
  await expect(dialog.getByText(/^Đã có quy tắc áp dụng từ kỳ này/)).toBeVisible()
  await dialog.getByRole('button', { name: 'Hủy' }).click()

  const row = (month: string) => periods.getByRole('row', { name: new RegExp(`^${month}`) })
  await row('05/2026').getByRole('button', { name: /Thao tác/ }).click()
  await page.getByRole('menuitem', { name: 'Đặt ngày riêng' }).click()
  await dialog.getByRole('textbox', { name: /^Ngày trả lương/ }).fill('29/05/2026')
  await dialog.getByRole('textbox', { name: 'Lý do' }).fill('Trả sớm')
  await dialog.getByRole('button', { name: 'Lưu' }).click()
  await expect(dialog).toBeHidden()
  await expect(row('05/2026')).toContainText('Ngày riêng: Trả sớm')
  await expect(row('05/2026')).toContainText('Trả cùng tháng với kỳ 04/2026')

  await page.goto('/hrm/payrolls')
  await page.getByRole('button', { name: 'Lập bảng lương' }).click()
  await dialog.getByRole('combobox', { name: 'Pháp nhân' }).click()
  await page.getByRole('option', { name: `Công ty LT ${run}` }).click()
  await dialog.getByRole('button', { name: /^Kỳ/ }).click()
  await pickMonth(page, '2026-04')
  const date = dialog.getByRole('textbox', { name: /^Ngày trả lương/ })
  await expect(date).toHaveValue('08/05/2026')
  await expect(dialog.getByText(/^Theo lịch trả lương là 08\/05\/2026\./)).toBeVisible()
  await date.fill('28/05/2026')
  await dialog.getByRole('button', { name: 'Lập và tính lương' }).click()
  await expect(page.getByText('Lịch trả lương là 08/05/2026, bảng này trả 28/05/2026')).toBeVisible()
  await expect(page.getByText(/^Muộn 20 ngày so với lịch/)).toBeVisible()
  await page.getByRole('button', { name: 'Dùng ngày theo lịch' }).click()
  await expect(page.getByText('Lịch trả lương là 08/05/2026')).toHaveCount(0)
  await expect(page.getByRole('main')).toContainText('08/05/2026')
})
