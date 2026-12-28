import { expect, test, type APIRequestContext } from './test'
import { created, createUser, employee, ok, runId, signedInApi } from './api'
import { as, signedIn } from './helpers'

// One run: a company with one employee under contract for 30,000,000 and its September timesheet;
// pay runs its payroll.
const run = runId()
const company = `Công ty KT ${run}`
const pay = `ktpay_${run}`
const bonus = `Thưởng Tết ${run}`
let api: APIRequestContext
let payroll: number

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  const c = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: company } }))
  const p = await created(api.post('/api/org-units', { data: { parent_id: c, kind: 'department', name: `Phòng KT ${run}` } }))
  const emp = await created(api.post('/api/hrm/employees', { data: employee(`KTE${run}`, p, { hire_date: '2026-01-05' }) }))
  await createUser(api, pay, [
    { role: 'hrm.payroll', unit: c },
    { role: 'hrm.hr', unit: c },
  ])
  for (const type of ['hrm.contract', 'hrm.timesheet']) await api.delete(`/api/approval-rules/${type}`)
  const kind = await created(api.post('/api/hrm/contract-types', { data: { name: `Không thời hạn KT ${run}`, fixed_term: false, active: true, category: 'employment' } }))
  const contract = await created(
    api.post('/api/hrm/contracts', { data: { employee_id: emp, contract_type_id: kind, start_date: '2026-01-05', end_date: null, terms: { salary: 30_000_000, lines: [] } } }),
  )
  await ok(api.post(`/api/documents/hrm.contract/${contract}/transitions`, { data: { to: 'posted', version: 1 } }))
  const days = Array.from({ length: 30 }, (_, i) => `2026-09-${String(i + 1).padStart(2, '0')}`).filter((d) => ![0, 6].includes(new Date(`${d}T00:00:00Z`).getUTCDay()))
  const ts = await created(api.post('/api/hrm/timesheets', { data: { org_unit_id: p, month: '2026-09' } }))
  await ok(api.put(`/api/hrm/timesheets/${ts}`, { data: { version: 1, month: '2026-09', lines: days.map((date) => ({ employee_id: emp, date, days: '1' })) } }))
  await ok(api.post(`/api/documents/hrm.timesheet/${ts}/transitions`, { data: { to: 'posted', version: 2 } }))
  payroll = await created(api.post('/api/hrm/payrolls', { data: { legal_entity_id: c, month: '2026-09', pay_date: '2026-09-30' } }))
  await expect.poll(async () => ((await (await api.get(`/api/hrm/payrolls/${payroll}`)).json()) as { computed_at: string | null }).computed_at).not.toBeNull()
})

test('a bonus: added to the catalogue, entered on a payroll, its tax fixed from then on', async ({ page, browser }) => {
  await signedIn(page, '/hrm/pay-components')
  await page.getByRole('button', { name: 'Thêm khoản chi trả' }).click()
  const form = page.getByRole('dialog')
  await form.getByRole('textbox', { name: 'Tên khoản' }).fill(bonus)
  // Whether it is taxed is for the user to say: nothing is chosen, and it is not saved without.
  for (const tax of ['Chịu thuế', 'Miễn thuế']) await expect(form.getByRole('radio', { name: tax })).not.toBeChecked()
  await form.getByRole('button', { name: 'Lưu' }).click()
  await expect(form).toBeVisible()
  await form.getByRole('radio', { name: 'Miễn thuế' }).click()
  await expect(form.getByRole('textbox', { name: 'Căn cứ miễn thuế' })).toBeVisible()
  await form.getByRole('radio', { name: 'Chịu thuế' }).click()
  await expect(form.getByRole('textbox', { name: 'Căn cứ miễn thuế' })).toHaveCount(0)
  await form.getByRole('button', { name: 'Lưu' }).click()
  await expect(form).toBeHidden()

  const hr = await as(browser, pay, `/hrm/payrolls/${payroll}`)
  const lines = hr.getByRole('table', { name: 'Lương từng nhân viên' })
  await expect(lines.getByRole('row', { name: new RegExp(`^KTE${run}`) })).toContainText('30.000.000')
  await hr.getByRole('tab', { name: 'Thưởng, khoản khác' }).click()
  await hr.getByRole('button', { name: 'Thêm dòng' }).click()
  await hr.getByRole('combobox', { name: 'Nhân viên 1' }).fill(`KTE${run}`)
  await hr.getByRole('option', { name: new RegExp(`KTE${run}`) }).click()
  await hr.getByRole('combobox', { name: 'Khoản chi trả 1' }).click()
  await hr.getByRole('option', { name: bonus }).click()
  await hr.getByRole('textbox', { name: 'Số tiền 1' }).fill('30000000')
  await hr.getByRole('button', { name: 'Lưu và tính lại' }).click()
  await expect(hr.getByRole('tab', { name: 'Thưởng, khoản khác (1)' })).toBeVisible()
  await hr.getByRole('tab', { name: 'Bảng lương' }).click()
  await expect(lines.getByRole('columnheader', { name: bonus })).toBeVisible()
  // Taxed with the salary: 4,770,000 on 60,000,000.
  await expect(lines.getByRole('row', { name: new RegExp(`^KTE${run}`) })).toContainText('4.770.000')

  await page.reload()
  await page.getByText(bonus, { exact: true }).click()
  await expect(form.getByText('Đã có trên bảng lương nên không đổi được.', { exact: false })).toBeVisible()
  await expect(form.getByRole('radio')).toHaveCount(0)
})
