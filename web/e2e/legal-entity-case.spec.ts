import { expect, test, type APIRequestContext } from './test'
import { created, createUser, employee, ok, paidNobodyBefore, runId, signedInApi } from './api'
import { as } from './helpers'

// One run: Old was paying people before Decree 424/2026 took effect, New was not. Both have a
// draft payroll of February 2027, the first month the decree sets the rate of. Someone confirms
// the third while its form is open. Late was converted in February and starts on mmerp in March.
const run = runId()
const login = `lec_${run}`
const names = { old: `Công ty cũ ${run}`, fresh: `Công ty mới ${run}`, stale: `Công ty song song ${run}`, late: `Công ty chuyển đổi ${run}` }
let api: APIRequestContext
let old: number
let fresh: number
let late: number

const workdays = (month: string, last: number) =>
  Array.from({ length: last }, (_, i) => `${month}-${String(i + 1).padStart(2, '0')}`).filter((d) => ![0, 6].includes(new Date(`${d}T00:00:00Z`).getUTCDay()))

// company has one person on 20,000,000; pay computes a month of theirs, and posts one before the decree.
async function company(name: string, code: string) {
  const c = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name } }))
  await paidNobodyBefore(api, c)
  const unit = await created(api.post('/api/org-units', { data: { parent_id: c, kind: 'department', name: `${name} P` } }))
  const emp = await created(api.post('/api/hrm/employees', { data: employee(code, unit, { hire_date: '2027-01-01' }) }))
  const kind = await created(api.post('/api/hrm/contract-types', { data: { name: `Không thời hạn ${name}`, fixed_term: false, active: true, category: 'employment' } }))
  const contract = await created(
    api.post('/api/hrm/contracts', { data: { employee_id: emp, contract_type_id: kind, start_date: '2027-01-01', end_date: null, terms: { salary: 20_000_000, lines: [] } } }),
  )
  await ok(api.post(`/api/documents/hrm.contract/${contract}/transitions`, { data: { to: 'posted', version: 1 } }))
  const pay = async (month: string, days: number): Promise<number> => {
    const ts = await created(api.post('/api/hrm/timesheets', { data: { org_unit_id: unit, month } }))
    await ok(api.put(`/api/hrm/timesheets/${ts}`, { data: { version: 1, month, lines: workdays(month, days).map((date) => ({ employee_id: emp, date, days: '1' })) } }))
    await ok(api.post(`/api/documents/hrm.timesheet/${ts}/transitions`, { data: { to: 'posted', version: 2 } }))
    const { id, job_id } = await (await api.post('/api/hrm/payrolls', { data: { legal_entity_id: c, month, pay_date: `${month}-${days}` } })).json()
    await expect.poll(async () => (await (await api.get(`/api/jobs/${job_id}`)).json()).state, { timeout: 30_000 }).toBe('completed')
    if (month < '2027-02') {
      const doc = await (await api.get(`/api/hrm/payrolls/${id}`)).json()
      await ok(api.post(`/api/documents/hrm.payroll/${id}/transitions`, { data: { to: 'posted', version: doc.version } }))
    }
    return id
  }
  return { id: c, pay }
}

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  // Contracts, timesheets and payrolls post at once here; other files set their own rules again.
  for (const type of ['hrm.contract', 'hrm.timesheet', 'hrm.payroll']) await api.delete(`/api/approval-rules/${type}`)
  await createUser(api, login, [
    { role: 'hrm.payroll', unit: null },
    { role: 'hrm.hr', unit: null },
  ])
  const a = await company(names.old, `LEO${run}`)
  await a.pay('2027-01', 31)
  old = await a.pay('2027-02', 28)
  await (await company(names.stale, `LES${run}`)).pay('2027-01', 31)
  fresh = await (await company(names.fresh, `LEN${run}`)).pay('2027-02', 28)
  const c = await company(names.late, `LEL${run}`)
  await ok(
    api.post('/api/hrm/policy/legal-entities/answers', {
      data: { key: 'oa_case', legal_entities: [{ id: c.id, replaces: null }], option: 'small_converted', date: '2027-02-10', basis: 'Giấy chuyển đổi 02' },
    }),
  )
  late = await c.pay('2027-03', 31)
})

test('a list opened before someone else confirmed records nothing', async ({ browser }) => {
  const page = await as(browser, login, '/hrm/policy')
  const table = page.getByRole('table', { name: /^Trường hợp áp dụng Nghị định 424/ })
  const row = table.getByRole('row').filter({ hasText: names.stale })
  await row.getByRole('checkbox').click()
  await page.getByRole('button', { name: 'Xác nhận 1 pháp nhân thường' }).click()
  const q = await (await api.get('/api/hrm/policy/legal-entities')).json()
  const entity = q.questions[0].legal_entities.find((e: { name: string }) => e.name === names.stale)
  await ok(
    api.post('/api/hrm/policy/legal-entities/answers', {
      data: { key: 'oa_case', legal_entities: [{ id: entity.id, replaces: null }], option: 'reduced_decision', date: '2028-06-30', from_month: '2027-02', basis: 'Quyết định 12' },
    }),
  )
  const form = page.getByRole('dialog')
  await form.getByRole('textbox', { name: /^Căn cứ/ }).fill('Danh sách cũ')
  await form.getByRole('button', { name: 'Xác nhận' }).click()
  await expect(form.getByText(`Đã có người xác nhận cho: ${names.stale}`)).toBeVisible()
  await form.getByRole('button', { name: 'Hủy' }).click()
  await expect(row).toContainText('Đang có quyết định đóng 0,3%')
  await expect(row).toContainText('Quyết định 12')
})

test('a payroll waits for the case of its legal entity to be confirmed', async ({ browser }) => {
  const page = await as(browser, login, `/hrm/payrolls/${old}`)
  await expect(page.getByText(`Chưa xác nhận trường hợp áp dụng của ${names.old}`)).toBeVisible()
  await page.getByRole('link', { name: 'Mở Quy định & mức đóng' }).click()

  const table = page.getByRole('table', { name: /^Trường hợp áp dụng Nghị định 424/ })
  const row = (name: string) => table.getByRole('row').filter({ hasText: name })
  // The usual answer goes to several at once, where closed payrolls show it can be right.
  await expect(row(names.fresh).getByRole('checkbox')).toBeDisabled()
  await row(names.old).getByRole('checkbox').click()
  await page.getByRole('button', { name: 'Xác nhận 1 pháp nhân thường' }).click()
  const form = page.getByRole('dialog')
  await form.getByRole('textbox', { name: /^Căn cứ/ }).fill('Giấy đăng ký doanh nghiệp năm 2019')
  await form.getByRole('button', { name: 'Xác nhận' }).click()
  await expect(row(names.old)).toContainText('Thành lập trước 01/02/2027')
  await expect(row(names.old)).toContainText('Giấy đăng ký doanh nghiệp năm 2019')

  // An exception is given on its own, with its date.
  await row(names.fresh).getByRole('cell', { name: names.fresh }).click()
  await form.getByRole('combobox', { name: /^Trường hợp áp dụng/ }).click()
  await page.getByRole('option', { name: /^Thành lập từ hợp tác xã/ }).click()
  await form.getByRole('textbox', { name: /^Ngày thành lập/ }).fill('10/02/2027')
  await form.getByRole('textbox', { name: /^Căn cứ/ }).fill('Giấy chuyển đổi 01')
  await form.getByRole('button', { name: 'Xác nhận' }).click()
  await expect(row(names.fresh)).toContainText('Đã xác nhận')

  // Both are computed again on what was confirmed, each at its own rate, and sent.
  for (const [id, name, own] of [
    [old, names.old, false],
    [fresh, names.fresh, true],
  ] as const) {
    await page.goto(`/hrm/payrolls/${id}`)
    const stale = page.getByText('Dữ liệu nguồn đã thay đổi')
    await expect(stale).toBeVisible()
    const { version } = await (await api.get(`/api/hrm/payrolls/${id}`)).json()
    await page.getByRole('button', { name: 'Tính lại' }).click()
    // Computed, and read again: the version on screen is the one sent.
    await expect.poll(async () => (await (await api.get(`/api/hrm/payrolls/${id}`)).json()).version, { timeout: 30_000 }).toBeGreaterThan(version)
    await page.goto(`/hrm/payrolls/${id}`)
    await expect(page.getByRole('button', { name: 'Chốt', exact: true })).toBeVisible()
    await expect(stale).toHaveCount(0)
    const standing = page.getByText(`Mức riêng của ${name}`)
    if (own) {
      await expect(standing).toBeVisible()
      await expect(page.getByText(/Doanh nghiệp mới từ hợp tác xã, hộ kinh doanh: 0%/)).toBeVisible()
    } else await expect(standing).toHaveCount(0)
    await page.getByRole('button', { name: 'Chốt', exact: true }).click()
    await expect(page.getByRole('main').getByText('Đã chốt', { exact: true }).first()).toBeVisible()
  }
})

test('months before mmerp are stated for an enterprise at 0%', async ({ browser }) => {
  const page = await as(browser, login, `/hrm/payrolls/${late}`)
  await expect(page.getByText('Chưa biết số người tham gia BHXH của các tháng trước')).toBeVisible()
  await expect(page.getByText(/phụ thuộc vào số người ở các tháng: 02\/2027\./)).toBeVisible()
  await page.getByRole('link', { name: 'Mở số người theo tháng' }).click()
  const row = page.getByRole('table', { name: 'Số người thuộc diện BHXH theo tháng' }).getByRole('row').filter({ hasText: names.late })
  await expect(row).toContainText('Chưa khai')
  await row.getByRole('cell', { name: names.late }).click()
  const form = page.getByRole('dialog')
  await form.getByRole('textbox', { name: /^Chắc chắn thuộc diện/ }).fill('9')
  await form.getByRole('textbox', { name: /^Tất cả người/ }).fill('8')
  await form.getByRole('textbox', { name: /^Căn cứ/ }).fill('D02-LT tháng 02/2027')
  await form.getByRole('button', { name: 'Lưu' }).click()
  await expect(form.getByText('Không được ít hơn số chắc chắn thuộc diện.')).toBeVisible()
  await form.getByRole('textbox', { name: /^Tất cả người/ }).fill('10')
  await form.getByRole('button', { name: 'Lưu' }).click()
  await expect(row).toContainText(/9\sđến\s10/)
  await expect(row).toContainText('D02-LT tháng 02/2027')

  await page.goto(`/hrm/payrolls/${late}`)
  const { version } = await (await api.get(`/api/hrm/payrolls/${late}`)).json()
  await page.getByRole('button', { name: 'Tính lại' }).click()
  // Computed, and read again: the version on screen is the one sent.
  await expect.poll(async () => (await (await api.get(`/api/hrm/payrolls/${late}`)).json()).version, { timeout: 30_000 }).toBeGreaterThan(version)
  await page.goto(`/hrm/payrolls/${late}`)
  await expect(page.getByText('Chưa biết số người tham gia BHXH của các tháng trước')).toHaveCount(0)
  await expect(page.getByText(`Mức riêng của ${names.late}`, { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Chốt', exact: true }).click()
  await expect(page.getByRole('main').getByText('Đã chốt', { exact: true }).first()).toBeVisible()
})
