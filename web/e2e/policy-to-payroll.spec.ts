import { expect, test, type APIRequestContext, type Page } from './test'
import { created, createUser, employee, ok, paidNobodyBefore, runId, signedInApi } from './api'
import { as } from './helpers'

// One run: a company paying four people in March 2038, then a value drafted from April. The months
// are far from every other file's payrolls, and before the values policy.spec.ts tries.
const run = runId()
const login = { pay: `ppay_${run}`, boss: `pboss_${run}` }
const name = `Công ty QĐ ${run}`
const salaries = [22_345_678, 6_111_111, 31_999_999, 61_234_567]
let api: APIRequestContext
let company: number
let unit: number
const people: number[] = []

const workdays = (month: string, last: number) =>
  Array.from({ length: last }, (_, i) => `${month}-${String(i + 1).padStart(2, '0')}`).filter((d) => ![0, 6].includes(new Date(`${d}T00:00:00Z`).getUTCDay()))

type Line = { employee_code: string; net: number; cost: number; items: { code: string; class: string; amount: number }[] }
type Doc = { version: number; status: string; lines: Line[] }
const payroll = async (id: number) => (await (await api.get(`/api/hrm/payrolls/${id}`)).json()) as Doc

async function compute(month: string, last: number) {
  const ts = await created(api.post('/api/hrm/timesheets', { data: { org_unit_id: unit, month } }))
  const lines = people.flatMap((id) => workdays(month, last).map((date) => ({ employee_id: id, date, days: '1' })))
  await ok(api.put(`/api/hrm/timesheets/${ts}`, { data: { version: 1, month, lines } }))
  await ok(api.post(`/api/documents/hrm.timesheet/${ts}/transitions`, { data: { to: 'posted', version: 2 } }))
  const { id, job_id } = await (await api.post('/api/hrm/payrolls', { data: { legal_entity_id: company, month, pay_date: `${month}-${last}` } })).json()
  await expect.poll(async () => (await (await api.get(`/api/jobs/${job_id}`)).json()).state, { timeout: 30_000 }).toBe('completed')
  return id as number
}

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  // Contracts, timesheets and payrolls post at once here; other files set their own rules again.
  for (const type of ['hrm.contract', 'hrm.timesheet', 'hrm.payroll']) await api.delete(`/api/approval-rules/${type}`)
  await createUser(api, login.pay, [{ role: 'hrm.payroll', unit: null }])
  await createUser(api, login.boss, [{ role: 'hrm.policy_approver', unit: null }])
  company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name } }))
  await paidNobodyBefore(api, company)
  unit = await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: `Phòng QĐ ${run}` } }))
  const kind = await created(api.post('/api/hrm/contract-types', { data: { name: `Không thời hạn QĐ ${run}`, fixed_term: false, active: true, category: 'employment' } }))
  for (const [i, salary] of salaries.entries()) {
    const id = await created(api.post('/api/hrm/employees', { data: employee(`QD${i}${run}`, unit, { hire_date: '2038-01-01' }) }))
    const contract = await created(
      api.post('/api/hrm/contracts', { data: { employee_id: id, contract_type_id: kind, start_date: '2038-01-01', end_date: null, terms: { salary, lines: [] } } }),
    )
    await ok(api.post(`/api/documents/hrm.contract/${contract}/transitions`, { data: { to: 'posted', version: 1 } }))
    people.push(id)
  }
  await ok(
    api.post('/api/hrm/policy/legal-entities/answers', { data: { key: 'oa_case', legal_entities: [{ id: company, replaces: null }], option: 'existing', date: '2020-01-01', basis: 'Đăng ký doanh nghiệp' } }),
  )
  const march = await compute('2038-03', 31)
  await ok(api.post(`/api/documents/hrm.payroll/${march}/transitions`, { data: { to: 'posted', version: (await payroll(march)).version } }))
})

const digits = (s: string | null) => Number((s ?? '').replace(/[^\d]/g, ''))

test('a drafted value: simulated, approved, computed, compared, posted, and kept with the payroll', async ({ browser }) => {
  // Draft.
  const pay = await as(browser, login.pay, '/hrm/policy/ui_employee')
  await pay.getByRole('button', { name: 'Đề xuất thay đổi' }).click()
  const form = pay.getByRole('dialog')
  await form.getByRole('textbox', { name: /^Hiệu lực từ/ }).fill('01/04/2038')
  await form.getByRole('textbox', { name: /^Giá trị mới/ }).fill('1,75')
  await form.getByRole('textbox', { name: /^Văn bản/ }).fill('Nghị định thử nghiệm')
  await form.getByRole('textbox', { name: /^Ngày ban hành/ }).fill('01/12/2026')
  await form.getByRole('button', { name: 'Gửi duyệt' }).click()

  // Preview: what it is made from, from when, and that it is no forecast.
  const row = (page: Page) => page.getByRole('table', { name: 'Mô phỏng trên bảng lương đã chốt gần nhất' }).getByRole('row').filter({ hasText: name })
  await expect(row(pay)).toContainText('03/2038')
  await expect(row(pay)).toContainText('tháng 04/2038')
  await expect(row(pay)).toContainText('01/04/2038')
  await expect(row(pay)).toContainText('4 / 4')
  await expect(pay.getByText('Đây là mô phỏng trên dữ liệu đã qua, không phải dự báo')).toBeVisible()
  await row(pay).getByRole('button', { name }).click()
  const list = pay.getByRole('dialog').getByRole('table')
  const previewed: number[] = []
  for (const [i] of salaries.entries()) previewed.push(digits(await list.getByRole('row').filter({ hasText: `QD${i}${run}` }).getByRole('cell').nth(1).textContent()))
  expect(previewed.every((n) => n > 0)).toBe(true)

  // Who decides sees how many, and no amount: neither on the page nor in what the server sends.
  const boss = await as(browser, login.boss, '/hrm/policy/ui_employee')
  await expect(row(boss)).toContainText('4 / 4')
  await expect(boss.getByText('Bạn không có quyền xem lương', { exact: false })).toBeVisible()
  await expect(boss.getByRole('columnheader', { name: 'Chênh lệch thực lĩnh' })).toHaveCount(0)
  const change = (await (await api.get('/api/hrm/policy')).json()).waiting.find((c: { key: string }) => c.key === 'ui_employee').id
  const sent = await (await boss.request.get(`/api/hrm/policy/impact?change_id=${change}`)).json()
  const seen = sent.legal_entities.find((e: { id: number }) => e.id === company)
  expect(seen.months.map((m: { net_change: unknown; cost_change: unknown }) => [m.net_change, m.cost_change])).toEqual([[null, null]])
  expect((await boss.request.get(`/api/hrm/policy/impact/${company}/2038-04?change_id=${change}`)).status()).toBe(403)

  // Approve.
  const waiting = boss.getByRole('region', { name: 'Đang chờ duyệt' })
  await waiting.getByRole('button', { name: 'Duyệt', exact: true }).click()
  await boss.getByRole('dialog').getByRole('button', { name: 'Duyệt', exact: true }).click()
  await expect(waiting).toHaveCount(0)

  // Calculate and compare, to the đồng.
  const april = await compute('2038-04', 30)
  const nets = async () => {
    const doc = await payroll(april)
    return salaries.map((_, i) => doc.lines.find((l) => l.employee_code === `QD${i}${run}`)!.net)
  }
  expect(await nets()).toEqual(previewed)

  // Post.
  await pay.goto(`/hrm/payrolls/${april}`)
  await pay.getByRole('button', { name: 'Chốt', exact: true }).click()
  await expect(pay.getByRole('main').getByText('Đã chốt', { exact: true }).first()).toBeVisible()

  // Another value from the next month leaves what was paid alone.
  const { id: later } = await (
    await pay.request.post('/api/hrm/policy/changes', {
      data: { key: 'ui_employee', effective_from: '2038-05-01', kind: 'statutory_update', content: { value: '0.03', brackets: null }, document: 'Nghị định sau', promulgated_on: '2026-12-01', note: '' },
    })
  ).json()
  await ok(boss.request.post(`/api/hrm/policy/changes/${later}/decision`, { data: { decision: 'approve', reason: '', until: null } }))
  expect((await payroll(april)).status).toBe('posted')
  expect(await nets()).toEqual(previewed)
})
