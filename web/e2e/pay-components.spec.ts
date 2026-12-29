import { expect, test, type APIRequestContext } from './test'
import { created, createUser, employee, ok, paidNobodyBefore, runId, signedInApi, toFlow } from './api'
import { as, signedIn } from './helpers'

// One run: a company with one employee under contract for 30,000,000 and its September timesheet;
// pay runs its payroll.
const run = runId()
const company = `Công ty KT ${run}`
const pay = `ktpay_${run}`
const me = `ktme_${run}`
const bonus = `Thưởng Tết ${run}`
let api: APIRequestContext
let payroll: number
let unit: number
let kind: number

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  const c = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: company } }))
  await paidNobodyBefore(api, c)
  unit = await created(api.post('/api/org-units', { data: { parent_id: c, kind: 'department', name: `Phòng KT ${run}` } }))
  const emp = await created(api.post('/api/hrm/employees', { data: employee(`KTE${run}`, unit, { hire_date: '2026-01-05' }) }))
  await createUser(api, pay, [
    { role: 'hrm.payroll', unit: c },
    { role: 'hrm.hr', unit: c },
  ])
  for (const type of ['hrm.contract', 'hrm.timesheet', 'hrm.payroll']) await api.delete(`/api/approval-rules/${type}`)
  kind = await created(api.post('/api/hrm/contract-types', { data: { name: `Không thời hạn KT ${run}`, fixed_term: false, active: true, category: 'employment' } }))
  const contract = await created(
    api.post('/api/hrm/contracts', { data: { employee_id: emp, contract_type_id: kind, start_date: '2026-01-05', end_date: null, terms: { salary: 30_000_000, lines: [] } } }),
  )
  await ok(api.post(`/api/documents/hrm.contract/${contract}/transitions`, { data: { to: 'posted', version: 1 } }))
  const days = Array.from({ length: 30 }, (_, i) => `2026-09-${String(i + 1).padStart(2, '0')}`).filter((d) => ![0, 6].includes(new Date(`${d}T00:00:00Z`).getUTCDay()))
  const ts = await created(api.post('/api/hrm/timesheets', { data: { org_unit_id: unit, month: '2026-09' } }))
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

test('a separate payroll: only what is entered, on its own day, not for too few people', async ({ browser }) => {
  const gift = `Quà Tết ${run}`
  await created(api.post('/api/hrm/pay-components', { data: { name: gift, taxable: true, basis: null, active: true } }))
  await createUser(api, me, [])
  for (const n of [2, 3]) {
    const other = await created(api.post('/api/hrm/employees', { data: employee(`KTE${n}${run}`, unit, { hire_date: '2026-10-01', ...(n === 2 && { user_login: me }) }) }))
    const contract = await created(
      api.post('/api/hrm/contracts', { data: { employee_id: other, contract_type_id: kind, start_date: '2026-10-01', end_date: null, terms: { salary: 20_000_000, lines: [] } } }),
    )
    await ok(api.post(`/api/documents/hrm.contract/${contract}/transitions`, { data: { to: 'posted', version: 1 } }))
  }

  const hr = await as(browser, pay, '/hrm/payrolls')
  await hr.getByRole('button', { name: 'Lập bảng lương' }).click()
  const form = hr.getByRole('dialog')
  await form.getByRole('combobox', { name: 'Pháp nhân' }).click()
  await hr.getByRole('option', { name: company }).click()
  await expect(form.getByRole('button', { name: /^Kỳ/ })).toBeVisible()
  await form.getByRole('radio', { name: 'Đợt trả riêng' }).click()
  // Of the month it is paid in: none to choose.
  await expect(form.getByRole('button', { name: /^Kỳ/ })).toHaveCount(0)
  await form.getByRole('textbox', { name: 'Ngày trả lương' }).fill('15/10/2026')
  await form.getByRole('button', { name: 'Lập đợt trả' }).click()

  await expect(hr.getByText('Đợt trả này chưa có khoản nào.', { exact: false })).toBeVisible()
  await expect(hr.getByRole('tab', { name: 'Khoản điều chỉnh' })).toHaveCount(0)
  const number = (await hr.getByRole('heading', { name: /^BL-/ }).textContent())!.match(/BL-\d+-\d+/)![0]
  const enter = async (row: number, code: string) => {
    await hr.getByRole('button', { name: 'Thêm dòng' }).click()
    await hr.getByRole('combobox', { name: `Nhân viên ${row}` }).fill(code)
    await hr.getByRole('option', { name: new RegExp(code) }).click()
    await hr.getByRole('combobox', { name: `Khoản chi trả ${row}` }).click()
    await hr.getByRole('option', { name: gift }).click()
    await hr.getByRole('textbox', { name: `Số tiền ${row}` }).fill('30000000')
  }
  await enter(1, `KTE${run}`)
  await hr.getByRole('button', { name: 'Lưu và tính lại' }).click()
  const lines = hr.getByRole('table', { name: 'Lương từng nhân viên' })
  // Alone in its month: 950,000 on 30,000,000, with no attendance and no insurance.
  await expect(lines.getByRole('row', { name: new RegExp(`^KTE${run}`) })).toContainText('950.000')
  for (const name of [/công/i, /BHXH/, /tăng ca/i]) await expect(lines.getByRole('columnheader', { name })).toHaveCount(0)
  await hr.getByRole('button', { name: 'Chốt', exact: true }).click()
  await expect(hr.getByText('Đợt trả riêng cần ít nhất 3 người', { exact: false })).toBeVisible()

  await hr.getByRole('tab', { name: 'Thưởng, khoản khác (1)' }).click()
  await enter(2, `KTE2${run}`)
  await enter(3, `KTE3${run}`)
  await hr.getByRole('button', { name: 'Lưu và tính lại' }).click()
  await expect(hr.getByRole('tab', { name: 'Thưởng, khoản khác (3)' })).toBeVisible()
  await hr.getByRole('tab', { name: 'Bảng lương' }).click()
  await expect(lines.getByRole('row', { name: new RegExp(`^KTE3${run}`) })).toContainText('950.000')
  await hr.getByRole('button', { name: 'Chốt', exact: true }).click()
  await expect(hr.getByRole('main').getByText('Đã chốt', { exact: true }).first()).toBeVisible()

  await hr.goto('/hrm/payrolls?kind=separate')
  await expect(hr.getByRole('row', { name: new RegExp(number) })).toContainText('Đợt trả riêng')
  await expect(hr.getByRole('row').filter({ hasText: 'Bảng lương tháng' })).toHaveCount(0)

  const mine = await as(browser, me, '/me/payslips')
  await mine.getByRole('link', { name: /Trả riêng ngày 15\/10\/2026/ }).click()
  await expect(mine.getByRole('heading', { name: 'Phiếu chi trả 15/10/2026' })).toBeVisible()
  await expect(mine.getByRole('main')).toContainText('29.050.000')
  await expect(mine.getByRole('main')).not.toContainText('Công chuẩn')
})

test('entries by Excel: taken out, brought back, followed to the computed payroll', async ({ browser }) => {
  const names = await Promise.all(
    Array.from({ length: 50 }, async (_, i) => {
      const name = `Khoản ${i + 1} ${run}`
      return { name, id: await created(api.post('/api/hrm/pay-components', { data: { name, taxable: true, basis: null, active: true } })) }
    }),
  )
  const people = ((await (await api.get(`/api/hrm/employees?q=${run}`)).json()) as { items: { id: number }[] }).items
  const entity = ((await (await api.get(`/api/hrm/payrolls/${payroll}`)).json()) as { legal_entity_id: number }).legal_entity_id
  const id = await created(api.post('/api/hrm/payrolls', { data: { kind: 'separate', legal_entity_id: entity, pay_date: '2026-11-10' } }))
  const version = async () => ((await (await api.get(`/api/hrm/payrolls/${id}`)).json()) as { version: number }).version
  const enter = async (items: unknown[]) => expect((await api.put(`/api/hrm/payrolls/${id}/entries`, { data: { version: await version(), items } })).ok()).toBe(true)
  const computed = () => expect.poll(async () => ((await (await api.get(`/api/hrm/payrolls/${id}`)).json()) as { computed_at: string | null }).computed_at).not.toBeNull()
  expect(people).toHaveLength(3)
  // More than are edited in place.
  await enter(people.flatMap((p) => names.map((c) => ({ employee_id: p.id, component_id: c.id, amount: 100_000, note: '' }))))
  await computed()

  const hr = await as(browser, pay, `/hrm/payrolls/${id}?tab=entries`)
  await expect(hr.getByText('Có 150 khoản, quá nhiều để sửa tại chỗ.', { exact: false })).toBeVisible()
  await expect(hr.getByRole('button', { name: 'Thêm dòng' })).toHaveCount(0)
  await hr.getByRole('button', { name: 'Tải danh sách Excel' }).click()
  const download = hr.waitForEvent('download')
  await hr.getByRole('link', { name: 'Tải file' }).click()
  const file = `test-results/khoan-${run}.xlsx`
  await (await download).saveAs(file)

  await enter([{ employee_id: people[0]!.id, component_id: names[0]!.id, amount: 1, note: '' }])
  await computed()
  await hr.reload()
  await expect(hr.getByRole('tab', { name: 'Thưởng, khoản khác (1)' })).toBeVisible()
  await hr.getByRole('button', { name: 'Nhập từ Excel' }).click()
  const dialog = hr.getByRole('dialog')
  await expect(dialog.getByText('File thay toàn bộ 1 khoản đang có', { exact: false })).toBeVisible()
  await dialog.locator('input[type=file]').setInputFiles(file)
  await dialog.getByRole('button', { name: 'Nhập', exact: true }).click()
  await expect(dialog.getByText('Đã nhập 150 dòng.')).toBeVisible()
  await dialog.getByRole('button', { name: 'Đóng', exact: true }).last().click()
  // Goes on to the payroll it computes: 5,000,000 each.
  await expect(hr.getByRole('tab', { name: 'Thưởng, khoản khác (150)' })).toBeVisible()
  await expect(hr.getByRole('table', { name: 'Lương từng nhân viên' }).getByRole('row', { name: new RegExp(`^KTE2${run}`) })).toContainText('5.000.000')
})

test('approval by kind: only the separate payroll waits', async ({ page, browser }) => {
  await signedIn(page)
  const boss = await createUser(api, `ktboss_${run}`, [{ role: 'hrm.payroll', unit: null }])
  const condition = { field: 'kind', op: 'eq', value: 'separate' }
  await ok(api.put('/api/approval-rules/hrm.payroll', { data: { flow: toFlow([{ condition, approver: { kind: 'user', user_ids: [boss] } }]), max_levels: 1, fallback_product: 'hrm', fallback_role: 'payroll' } }))
  await page.goto('/hrm/approval-rules/hrm.payroll')
  await expect(page.getByText('Đợt trả riêng', { exact: false }).first()).toBeVisible()
  const entity = ((await (await api.get(`/api/hrm/payrolls/${payroll}`)).json()) as { legal_entity_id: number }).legal_entity_id
  const list = (await (await api.get(`/api/hrm/payrolls?legal_entity_id=${entity}&kind=separate`)).json()) as { items: { id: number; status: string }[] }
  const hr = await as(browser, pay, `/hrm/payrolls/${list.items.find((p) => p.status === 'draft')!.id}`)
  await hr.getByRole('button', { name: 'Gửi duyệt' }).click()
  await expect(hr.getByRole('main').getByText('Chờ duyệt', { exact: true }).first()).toBeVisible()
  await api.delete('/api/approval-rules/hrm.payroll')
})
