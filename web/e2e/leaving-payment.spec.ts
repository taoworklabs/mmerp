import { expect, test, type APIRequestContext } from './test'
import { created, createUser, employee, ok, paidNobodyBefore, runId, signedInApi } from './api'
import { as } from './helpers'

// One run: a company of three under contract since January 2026, July paid. One of them leaves on 7 August.
const run = runId()
const pay = `lvpay_${run}`
let api: APIRequestContext
let company: number
let unit: number
let staff: number[]
let termination: number

const workdays = (last: number, month = '2026-08') =>
  Array.from({ length: last }, (_, i) => `${month}-${String(i + 1).padStart(2, '0')}`).filter((d) => ![0, 6].includes(new Date(`${d}T00:00:00Z`).getUTCDay()))

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty LV ${run}` } }))
  await paidNobodyBefore(api, company)
  unit = await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: `Phòng LV ${run}` } }))
  await createUser(api, pay, [
    { role: 'hrm.payroll', unit: company },
    { role: 'hrm.hr', unit: company },
  ])
  for (const type of ['hrm.contract', 'hrm.timesheet', 'hrm.payroll', 'hrm.termination']) await api.delete(`/api/approval-rules/${type}`)
  const kind = await created(api.post('/api/hrm/contract-types', { data: { name: `Không thời hạn LV ${run}`, fixed_term: false, active: true, category: 'employment' } }))
  staff = []
  for (const n of [1, 2, 3]) {
    const e = await created(api.post('/api/hrm/employees', { data: employee(`LV${n}${run}`, unit, { hire_date: '2026-01-05' }) }))
    const c = await created(
      api.post('/api/hrm/contracts', { data: { employee_id: e, contract_type_id: kind, start_date: '2026-01-05', end_date: null, terms: { salary: 22_000_000, lines: [] } } }),
    )
    await ok(api.post(`/api/documents/hrm.contract/${c}/transitions`, { data: { to: 'posted', version: 1 } }))
    staff.push(e)
  }
  // July is closed: the company pays through mmerp.
  const ts = await created(api.post('/api/hrm/timesheets', { data: { org_unit_id: unit, month: '2026-07' } }))
  const july = staff.flatMap((e) => workdays(31, '2026-07').map((date) => ({ employee_id: e, date, days: '1' })))
  await ok(api.put(`/api/hrm/timesheets/${ts}`, { data: { version: 1, month: '2026-07', lines: july } }))
  await ok(api.post(`/api/documents/hrm.timesheet/${ts}/transitions`, { data: { to: 'posted', version: 2 } }))
  const paid = await created(api.post('/api/hrm/payrolls', { data: { legal_entity_id: company, month: '2026-07', pay_date: '2026-07-31' } }))
  const doc = async () => (await (await api.get(`/api/hrm/payrolls/${paid}`)).json()) as { computed_at: string | null; version: number }
  await expect.poll(async () => (await doc()).computed_at).not.toBeNull()
  await ok(api.post(`/api/documents/hrm.payroll/${paid}/transitions`, { data: { to: 'posted', version: (await doc()).version } }))
  termination = await created(api.post('/api/hrm/terminations', { data: { employee_id: staff[0], termination_date: '2026-08-07', reason: 'employee_resignation', decision_date: null, pension_eligible: false, insured_months: 7, paid_months: 0, handover: null, note: null } }))
  await ok(api.post(`/api/documents/hrm.termination/${termination}/transitions`, { data: { to: 'posted', version: 1 } }))
})

test('someone who leaves is paid before the month closes, and the month then leaves them out', async ({ browser }) => {
  const hr = await as(browser, pay, '/hrm')
  await hr.getByRole('link', { name: /Người nghỉ việc chưa thanh toán/ }).click()
  await expect(hr).toHaveURL(/\/hrm\/terminations\?unpaid=1/)
  await expect(hr.getByRole('row', { name: new RegExp(`LV1${run}`) })).toContainText('27/08/2026')

  await hr.goto(`/hrm/terminations/${termination}`)
  const section = hr.getByRole('region', { name: 'Thanh toán khi nghỉ việc' })
  await expect(section).toContainText('27/08/2026')
  await expect(section.getByRole('button', { name: 'Lập thanh toán thôi việc' })).toHaveCount(0)
  await section.getByRole('button', { name: 'Lập bảng công riêng' }).click()
  await expect(hr).toHaveURL(/\/hrm\/timesheets\/\d+$/)
  const sheet = Number(hr.url().split('/').pop())
  await expect(hr.getByRole('main')).toContainText(`LV1${run}`)
  await expect(hr.getByRole('main')).not.toContainText(`LV2${run}`)
  const lines = workdays(7).map((date) => ({ employee_id: staff[0], date, days: '1' }))
  await ok(api.put(`/api/hrm/timesheets/${sheet}`, { data: { version: 1, month: '2026-08', lines } }))
  await hr.reload()
  await hr.getByRole('button', { name: 'Chốt', exact: true }).click()
  await expect(hr.getByRole('main').getByText('Đã chốt', { exact: true }).first()).toBeVisible()

  await hr.goto(`/hrm/terminations/${termination}`)
  await section.getByRole('button', { name: 'Lập thanh toán thôi việc' }).click()
  const form = hr.getByRole('dialog')
  await form.getByRole('textbox', { name: 'Ngày trả lương' }).fill('06/08/2026')
  await form.getByRole('button', { name: 'Lập và tính lương' }).click()
  await expect(form.getByText('từ ngày làm việc cuối.', { exact: false })).toBeVisible()
  await form.getByRole('textbox', { name: 'Ngày trả lương' }).fill('21/08/2026')
  // The message goes as the field is left, and the button moves up.
  await form.getByRole('textbox', { name: 'Ngày trả lương' }).press('Tab')
  await expect(form.getByText('từ ngày làm việc cuối.', { exact: false })).toHaveCount(0)
  await form.getByRole('button', { name: 'Lập và tính lương' }).click()
  await expect(hr).toHaveURL(/\/hrm\/payrolls\/\d+/)
  const main = hr.getByRole('main')
  // 5 of 21 days of 22,000,000, beside the leave earned and not taken.
  await expect(hr.getByRole('table', { name: 'Lương từng nhân viên' })).toContainText('5.238.095')
  await expect(main).toContainText('Thanh toán thôi việc')
  await hr.getByRole('button', { name: 'Chốt', exact: true }).click()
  await expect(main.getByText('Đã chốt', { exact: true }).first()).toBeVisible()
  const number = (await hr.getByRole('heading', { name: /^BL-/ }).textContent())!.match(/BL-\d+-\d+/)![0]

  await hr.goto(`/hrm/terminations/${termination}`)
  await expect(section.getByRole('link', { name: number })).toBeVisible()
  await expect(section).toContainText('Đã chốt')

  // The unit's timesheet and the month's payroll go on without them.
  const ts = await created(api.post('/api/hrm/timesheets', { data: { org_unit_id: unit, month: '2026-08' } }))
  const rest = staff.slice(1).flatMap((e) => workdays(31).map((date) => ({ employee_id: e, date, days: '1' })))
  await ok(api.put(`/api/hrm/timesheets/${ts}`, { data: { version: 1, month: '2026-08', lines: rest } }))
  await ok(api.post(`/api/documents/hrm.timesheet/${ts}/transitions`, { data: { to: 'posted', version: 2 } }))
  const month = await created(api.post('/api/hrm/payrolls', { data: { legal_entity_id: company, month: '2026-08', pay_date: '2026-08-31' } }))
  await expect.poll(async () => ((await (await api.get(`/api/hrm/payrolls/${month}`)).json()) as { computed_at: string | null }).computed_at).not.toBeNull()
  await hr.goto(`/hrm/payrolls/${month}`)
  await expect(hr.getByText('Đã thanh toán khi nghỉ việc')).toBeVisible()
  await expect(hr.getByRole('link', { name: number })).toBeVisible()
  await expect(hr.getByRole('table', { name: 'Lương từng nhân viên' })).not.toContainText(`LV1${run}`)
})
