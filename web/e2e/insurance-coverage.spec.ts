import { expect, test, type APIRequestContext } from './test'
import { created, createUser, employee, ok, paidNobodyBefore, runId, signedInApi } from './api'
import { as } from './helpers'

// Two companies in March 2026: one with someone drawing a pension, which the law settles, one with
// a probation contract signed on its own, which it does not for health insurance.
const run = runId()
const login = `inc_${run}`
const code = { ordinary: `INA${run}`, pension: `INB${run}`, probation: `IND${run}` }
let api: APIRequestContext
let settled: number
let waiting: number

const days = Array.from({ length: 31 }, (_, i) => `2026-03-${String(i + 1).padStart(2, '0')}`).filter((d) => ![0, 6].includes(new Date(`${d}T00:00:00Z`).getUTCDay()))

async function payroll(name: string, people: [string, number][], state?: (ids: Record<string, number>) => Promise<unknown>) {
  const c = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `${name} ${run}` } }))
  await paidNobodyBefore(api, c)
  const unit = await created(api.post('/api/org-units', { data: { parent_id: c, kind: 'department', name: `${name} P ${run}` } }))
  const ids: Record<string, number> = {}
  for (const [who, kind] of people) {
    const emp = await created(api.post('/api/hrm/employees', { data: employee(who, unit, { hire_date: '2026-03-01' }) }))
    const contract = await created(
      api.post('/api/hrm/contracts', { data: { employee_id: emp, contract_type_id: kind, start_date: '2026-03-01', end_date: null, terms: { salary: 20_000_000, lines: [] } } }),
    )
    await ok(api.post(`/api/documents/hrm.contract/${contract}/transitions`, { data: { to: 'posted', version: 1 } }))
    ids[who] = emp
  }
  await state?.(ids)
  const lines = Object.values(ids).flatMap((employee_id) => days.map((date) => ({ employee_id, date, days: '1' })))
  const ts = await created(api.post('/api/hrm/timesheets', { data: { org_unit_id: unit, month: '2026-03' } }))
  await ok(api.put(`/api/hrm/timesheets/${ts}`, { data: { version: 1, month: '2026-03', lines } }))
  await ok(api.post(`/api/documents/hrm.timesheet/${ts}/transitions`, { data: { to: 'posted', version: 2 } }))
  const { id, job_id } = await (await api.post('/api/hrm/payrolls', { data: { legal_entity_id: c, month: '2026-03', pay_date: '2026-03-31' } })).json()
  await expect.poll(async () => (await (await api.get(`/api/jobs/${job_id}`)).json()).state, { timeout: 30_000 }).toBe('completed')
  return id as number
}

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  for (const type of ['hrm.contract', 'hrm.timesheet', 'hrm.payroll']) await api.delete(`/api/approval-rules/${type}`)
  await createUser(api, login, [
    { role: 'hrm.payroll', unit: null },
    { role: 'hrm.hr', unit: null },
    { role: 'hrm.sensitive_viewer', unit: null },
  ])
  const type = (name: string, category: string) => created(api.post('/api/hrm/contract-types', { data: { name, fixed_term: false, active: true, category } }))
  const labour = await type(`Không thời hạn BH ${run}`, 'employment')
  settled = await payroll('Công ty rõ', [[code.ordinary, labour], [code.pension, labour]], (ids) =>
    ok(api.post(`/api/hrm/employees/${ids[code.pension]}/facts`, { data: { key: 'vn.pension', value: 'receiving', from_month: '2026-03', replaces: null } })),
  )
  waiting = await payroll('Công ty chờ', [[code.ordinary + '2', labour], [code.probation, await type(`Thử việc BH ${run}`, 'probation')]])
})

test('a payroll says who pays what nobody pays here, and is sent', async ({ browser }) => {
  const page = await as(browser, login, `/hrm/payrolls/${settled}`)
  const row = page.getByRole('row').filter({ hasText: code.pension })
  await expect(row).toContainText('BHYT: cơ quan BHXH đóng (Đang hưởng lương hưu')
  await expect(row).toContainText('BHXH: không thuộc diện')
  await expect(page.getByRole('row').filter({ hasText: code.ordinary })).not.toContainText('BHYT:')
  await page.getByRole('button', { name: 'Chốt', exact: true }).click()
  await expect(page.getByRole('main').getByText('Đã chốt', { exact: true }).first()).toBeVisible()
})

test('a payroll with someone the law leaves open is computed and not sent', async ({ browser }) => {
  const page = await as(browser, login, `/hrm/payrolls/${waiting}`)
  await expect(page.getByText('Có trường hợp luật chưa quy định rõ')).toBeVisible()
  await expect(page.getByText(/BHYT · Hợp đồng thử việc ký riêng/)).toContainText(code.probation)
  await page.getByRole('button', { name: 'Chốt', exact: true }).click()
  await expect(page.getByText(/^Bảng lương có trường hợp luật chưa quy định rõ/)).toBeVisible()
  await expect(page.getByRole('main').getByText('Đã chốt', { exact: true })).toHaveCount(0)
})
