import { expect, test, type APIRequestContext } from './test'
import { created, createUser, employee, ok, runId, signedInApi } from './api'
import { as } from './helpers'

// One run: a company paying three people in December 2026. Long has a contract of a year, Short
// one for services in December only, Guest one a foreigner might have. Another company paid Early
// for a one-month contract in June 2026, when everyone was taxed by the schedule.
const run = runId()
const reporter = `pit_${run}`
const code = { long: `PAL${run}`, short: `PAS${run}`, guest: `PAG${run}`, early: `PAE${run}` }
let api: APIRequestContext
let company: number
let before: number

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  // Contracts, timesheets and payrolls post at once here; other files set their own rules again.
  for (const type of ['hrm.contract', 'hrm.timesheet', 'hrm.payroll']) await api.delete(`/api/approval-rules/${type}`)
  await createUser(api, reporter, [
    { role: 'hrm.payroll', unit: null },
    { role: 'hrm.sensitive_viewer', unit: null },
  ])
  const type = (name: string, category: string) => created(api.post('/api/hrm/contract-types', { data: { name: `${name} ${run}`, fixed_term: true, active: true, category } }))
  const fixed = await type('Có thời hạn', 'employment')
  const service = await type('Dịch vụ', 'service')
  company = await paid(`Công ty UQ ${run}`, '2026-12', 31, [
    [code.long, fixed, '2027-11-30'],
    [code.short, service, '2026-12-31'],
    [code.guest, fixed, '2027-11-30'],
  ])
  before = await paid(`Công ty UQ cũ ${run}`, '2026-06', 30, [[code.early, fixed, '2026-06-30']])
})

// paid makes a company that hired people on the first of the month and closed its payroll.
async function paid(name: string, month: string, last: number, people: [code: string, kind: number, end: string][]) {
  const company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name } }))
  const unit = await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: `Phòng ${name}` } }))
  const days = Array.from({ length: last }, (_, i) => `${month}-${String(i + 1).padStart(2, '0')}`).filter((d) => ![0, 6].includes(new Date(`${d}T00:00:00Z`).getUTCDay()))
  const lines = []
  for (const [who, kind, end] of people) {
    const id = await created(api.post('/api/hrm/employees', { data: employee(who, unit, { hire_date: `${month}-01` }) }))
    const contract = await created(
      api.post('/api/hrm/contracts', { data: { employee_id: id, contract_type_id: kind, start_date: `${month}-01`, end_date: end, terms: { salary: 22_000_000, lines: [] } } }),
    )
    await ok(api.post(`/api/documents/hrm.contract/${contract}/transitions`, { data: { to: 'posted', version: 1 } }))
    lines.push(...days.map((date) => ({ employee_id: id, date, days: '1' })))
  }
  const ts = await created(api.post('/api/hrm/timesheets', { data: { org_unit_id: unit, month } }))
  await ok(api.put(`/api/hrm/timesheets/${ts}`, { data: { version: 1, month, lines } }))
  await ok(api.post(`/api/documents/hrm.timesheet/${ts}/transitions`, { data: { to: 'posted', version: 2 } }))
  const { id, job_id } = await (await api.post('/api/hrm/payrolls', { data: { legal_entity_id: company, month, pay_date: `${month}-${last}` } })).json()
  await expect.poll(async () => (await (await api.get(`/api/jobs/${job_id}`)).json()).state, { timeout: 30_000 }).toBe('completed')
  const doc = await (await api.get(`/api/hrm/payrolls/${id}`)).json()
  await ok(api.post(`/api/documents/hrm.payroll/${id}/transitions`, { data: { to: 'posted', version: doc.version } }))
  return company
}

test('authorisations: judged on the finalisation day, taken with what the person declared', async ({ browser }) => {
  const url = `/hrm/reports/pit-authorisations?legal_entity_id=${company}&year=2026`
  const page = await as(browser, reporter, url)
  const table = page.getByRole('table', { name: 'Người có lương năm 2026' })
  const row = (c: string) => table.getByRole('row').filter({ hasText: c })
  // Nobody can be picked before the day is known.
  await expect(row(code.long)).toBeVisible()
  await expect(page.getByText('Chọn ngày quyết toán ở phía trên trước.')).toBeVisible()
  await expect(table.getByRole('checkbox')).toHaveCount(0)

  await page.goto(`${url}&finalised_on=2027-03-20`)
  await expect(row(code.short)).toContainText('Không được ủy quyền')
  await expect(row(code.short).getByRole('checkbox')).toBeDisabled()
  await page.getByRole('button', { name: 'Chọn người đủ điều kiện có lương tháng 12' }).click()
  const save = page.getByRole('button', { name: 'Lưu ủy quyền' })
  await expect(page.getByText('Cần điền trước khi lưu: 2 người')).toBeVisible()
  await expect(save).toBeDisabled()
  await page.getByRole('button', { name: 'Người còn lại không có thu nhập khác' }).click()
  await expect(save).toBeEnabled()

  // A foreigner who came in the year needs a word on their residency.
  await row(code.guest).getByRole('combobox', { name: /lần đầu đến Việt Nam$/ }).click()
  await page.getByRole('option', { name: 'Tháng 6', exact: true }).click()
  await expect(row(code.guest)).toContainText('Cần xem xét')
  await expect(save).toBeDisabled()
  await row(code.guest).getByRole('textbox', { name: /^Ghi chú xem xét của/ }).fill('Đã xem hộ chiếu')
  await save.click()
  await expect(page.getByText('Đã lưu ủy quyền quyết toán.')).toBeVisible()

  // What was recorded comes back without the day on the URL.
  await page.goto(url)
  await expect(row(code.guest)).toContainText('Cần xem xét')
  await expect(row(code.guest).getByRole('textbox')).toHaveValue('Đã xem hộ chiếu')
  await expect(row(code.long)).toContainText('Đã ủy quyền')
  await expect(save).toBeDisabled()
})

test('tax classes: the rules tell them, and one from before is confirmed before the returns are made', async ({ browser }) => {
  const told = await as(browser, reporter, `/hrm/reports?legal_entity_id=${company}&year=2026`)
  await told.getByRole('link', { name: 'Diện tính thuế' }).click()
  await expect(told.getByText('Không có dòng lương nào cần xác nhận.')).toBeVisible()

  const page = await as(browser, reporter, `/hrm/reports?legal_entity_id=${before}&year=2026`)
  await page.getByRole('link', { name: 'Diện tính thuế' }).click()
  const row = page.getByRole('table', { name: 'Dòng lương trả trong năm 2026' }).getByRole('row').filter({ hasText: code.early })
  await expect(row).toContainText('Hợp đồng dưới 3 tháng')
  await expect(row).toContainText('Cần xác nhận')
  await page.getByRole('button', { name: 'Chọn các dòng cần xác nhận' }).click()
  await page.getByRole('button', { name: 'Xác nhận diện' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('combobox', { name: /^Diện tính thuế/ }).click()
  await page.getByRole('option', { name: /^Cư trú, 10%/ }).click()
  await dialog.getByRole('textbox', { name: /^Căn cứ/ }).fill('Hợp đồng một tháng')
  await dialog.getByRole('button', { name: 'Xác nhận diện' }).click()
  await expect(page.getByText('Đã xác nhận diện tính thuế.')).toBeVisible()
  await expect(row).toContainText('Hợp đồng một tháng')
})
