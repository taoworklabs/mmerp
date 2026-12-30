import { expect, test, type APIRequestContext } from './test'
import { created, createUser, employee, ok, runId, signedInApi } from './api'
import { as, cancelDocument, status } from './helpers'
import { xlsx } from './xlsx'

// One run: a company that pays September in mmerp on the 30th, and paid August elsewhere on 5 September.
const run = runId()
const code = `DK${run}`
const pay = `dkpay_${run}`
let api: APIRequestContext
let payroll: number

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  const company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty DK ${run}` } }))
  const unit = await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: `Phòng DK ${run}` } }))
  await createUser(api, pay, [
    { role: 'hrm.payroll', unit: company },
    { role: 'hrm.hr', unit: company },
  ])
  for (const type of ['hrm.contract', 'hrm.timesheet', 'hrm.payroll', 'hrm.payroll_opening']) await api.delete(`/api/approval-rules/${type}`)
  const kind = await created(api.post('/api/hrm/contract-types', { data: { name: `Không thời hạn DK ${run}`, fixed_term: false, active: true, category: 'employment' } }))
  const emp = await created(api.post('/api/hrm/employees', { data: employee(code, unit, { hire_date: '2026-08-01' }) }))
  const contract = await created(
    api.post('/api/hrm/contracts', { data: { employee_id: emp, contract_type_id: kind, start_date: '2026-08-01', end_date: null, terms: { salary: 30_000_000, lines: [] } } }),
  )
  await ok(api.post(`/api/documents/hrm.contract/${contract}/transitions`, { data: { to: 'posted', version: 1 } }))
  const ts = await created(api.post('/api/hrm/timesheets', { data: { org_unit_id: unit, month: '2026-09' } }))
  const lines = Array.from({ length: 30 }, (_, i) => `2026-09-${String(i + 1).padStart(2, '0')}`)
    .filter((d) => ![0, 6].includes(new Date(`${d}T00:00:00Z`).getUTCDay()))
    .map((date) => ({ employee_id: emp, date, days: '1' }))
  await ok(api.put(`/api/hrm/timesheets/${ts}`, { data: { version: 1, month: '2026-09', lines } }))
  await ok(api.post(`/api/documents/hrm.timesheet/${ts}/transitions`, { data: { to: 'posted', version: 2 } }))
  payroll = await created(api.post('/api/hrm/payrolls', { data: { legal_entity_id: company, month: '2026-09', pay_date: '2026-09-30' } }))
  await expect.poll(async () => ((await (await api.get(`/api/hrm/payrolls/${payroll}`)).json()) as { computed_at: string | null }).computed_at).not.toBeNull()
})

test('the first payroll asks what was paid before mmerp, and withholds tax on top of it', async ({ browser }) => {
  const hr = await as(browser, pay, `/hrm/payrolls/${payroll}`)
  const main = hr.getByRole('main')
  const row = hr.getByRole('table', { name: 'Lương từng nhân viên' }).getByRole('row', { name: new RegExp(`^${code}`) })
  await expect(row).toContainText('635.000')
  await expect(main.getByText('Chưa khai những lần trả lương trước khi dùng mmerp')).toBeVisible()
  await hr.getByRole('button', { name: 'Chốt', exact: true }).click()
  await expect(hr.getByRole('alert').filter({ hasText: 'bảng lương đầu tiên của pháp nhân' })).toBeVisible()

  await main.getByRole('link', { name: 'Số liệu đầu kỳ' }).click()
  await hr.getByRole('button', { name: 'Lập số liệu đầu kỳ' }).first().click()
  const form = hr.getByRole('dialog')
  await form.getByRole('button', { name: /^Kỳ lương đầu tiên/ }).click()
  // The picker opens on the current year.
  for (let year = new Date().getFullYear(); year > 2026; year--) await hr.getByRole('button', { name: 'Năm trước' }).click()
  await hr.getByRole('gridcell', { name: /^(thg|Tháng) 9$/i }).click()
  await form.getByRole('radio', { name: /Đã trả lương ở nơi khác/ }).click()
  await form.getByRole('button', { name: 'Tạo bản nháp' }).click()
  await expect(hr).toHaveURL(/\/hrm\/payroll-openings\/\d+/)
  const opening = hr.url()

  await hr.getByRole('tab', { name: 'Đã trả (0)' }).click()
  await hr.getByRole('button', { name: 'Nhập từ Excel' }).click()
  const dialog = hr.getByRole('dialog')
  const header = ['Mã NV', 'Họ tên', 'Tháng trả', 'Diện thuế', 'Thu nhập chịu thuế', 'Thu nhập miễn thuế', 'Bảo hiểm nhân viên đóng', 'Giảm trừ bản thân', 'Giảm trừ người phụ thuộc', 'Số người phụ thuộc', 'Thuế đã khấu trừ']
  await dialog.locator('input[type=file]').setInputFiles(xlsx('da-tra.xlsx', [header, [code, '', '09/2026', 'Lũy tiến', 30_000_000, 0, 3_150_000, 15_500_000, 0, 0, 635_000]]))
  await dialog.getByRole('button', { name: 'Nhập', exact: true }).click()
  await expect(dialog.getByText('Đã nhập 1 dòng.')).toBeVisible()
  await dialog.getByRole('button', { name: 'Đóng', exact: true }).last().click()
  await hr.getByRole('tab', { name: 'Đã trả (1)' }).click()
  await expect(hr.getByRole('table', { name: 'Đã trả' })).toContainText('635.000')
  // The tax is what the policy gives, so nothing is pointed out.
  await expect(main.getByText('Có dòng thuế khác số tính theo quy định')).toHaveCount(0)
  await hr.getByRole('button', { name: 'Chốt', exact: true }).click()
  await status(hr, 'Đã chốt')

  await hr.goto(`/hrm/payrolls/${payroll}`)
  await hr.getByRole('button', { name: 'Tính lại' }).click()
  await expect(row).toContainText('3.505.000')
  // Read as the job commits, the page may have the new amounts at the old version until it reads again.
  await hr.reload()
  await expect(row).toContainText('3.505.000')
  await hr.getByRole('button', { name: 'Chốt', exact: true }).click()
  await status(hr, 'Đã chốt')
  const number = (await hr.getByRole('heading', { name: /^BL-/ }).textContent())!.match(/BL-\d+-\d+/)![0]

  await hr.goto(opening)
  await cancelDocument(hr)
  await expect(hr.getByRole('alert').filter({ hasText: number })).toBeVisible()
})
