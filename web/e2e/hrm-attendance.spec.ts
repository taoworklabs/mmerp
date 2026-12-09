import { expect, test, type APIRequestContext } from '@playwright/test'
import { created, createUser, employee, ok, runId, signedInApi } from './api'
import { as } from './helpers'

// One run: a department with one employee who has an account. hr creates the office shift,
// the employee gets it as default, HR's punches for Monday 02/03 show on the attendance screen
// and fill the March timesheet; the employee clocks in from the personal space.
const run = runId()
const login = { hr: `athr_${run}`, staff: `atst_${run}` }
const code = `AT${run}`
let api: APIRequestContext
let dept: number
let emp: number

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  const company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty AT ${run}` } }))
  dept = await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: `Phòng AT ${run}` } }))
  await createUser(api, login.hr, [{ role: 'hrm.hr', unit: null }])
  await createUser(api, login.staff, [])
  emp = await created(api.post('/api/hrm/employees', { data: employee(code, dept, { hire_date: '2026-01-05', user_login: login.staff }) }))
})

test('HR sets up a shift, sees punches on the attendance screen and fills the timesheet from them', async ({ browser }) => {
  const hr = await as(browser, login.hr, '/hrm/shift-types')
  const name = `Hành chính ${run}`
  await hr.getByRole('button', { name: 'Thêm ca' }).click()
  const dialog = hr.getByRole('dialog')
  await dialog.getByLabel('Tên ca').fill(name)
  await dialog.getByRole('button', { name: 'Lưu' }).click()
  await expect(hr.getByRole('row', { name: new RegExp(name) })).toContainText('08:00–17:00')

  const shifts = (await (await api.get('/api/hrm/shift-types')).json()) as { id: number; name: string }[]
  const shift = shifts.find((s) => s.name === name)!.id
  await ok(api.put('/api/hrm/employees/shift', { data: { employee_ids: [emp], shift_type_id: shift } }))
  for (const at of ['2026-03-02T08:00:00+07:00', '2026-03-02T17:00:00+07:00', '2026-03-03T08:40:00+07:00', '2026-03-03T17:00:00+07:00']) {
    await created(api.post('/api/hrm/punches', { data: { employee_id: emp, at } }))
  }

  await hr.goto(`/hrm/attendance?org_unit_id=${dept}&month=2026-03`)
  const row = hr.getByRole('table', { name: 'Ngày công theo chấm công' }).getByRole('row', { name: new RegExp(`^${code}`) })
  await expect(row.getByRole('cell').nth(1)).toHaveText('1')
  // Late on Tuesday: half a day, with the reason as the cell's title.
  await expect(row.getByRole('cell').nth(2)).toContainText('0,5')
  await expect(row.getByRole('cell').nth(2)).toHaveAttribute('title', /Đi muộn/)

  const ts = await created(api.post('/api/hrm/timesheets', { data: { org_unit_id: dept, month: '2026-03' } }))
  await hr.goto(`/hrm/timesheets/${ts}`)
  await hr.getByRole('button', { name: 'Lấy từ chấm công' }).click()
  await hr.getByRole('dialog').getByRole('button', { name: 'Lấy từ chấm công' }).click()
  await expect(hr.getByText('Đã lấy ngày công từ chấm công')).toBeVisible()
  await expect(hr.getByRole('textbox', { name: `Nhân viên ${code}, 02/03/2026` })).toHaveValue('1')
  await expect(hr.getByRole('textbox', { name: `Nhân viên ${code}, 03/03/2026` })).toHaveValue('0,5')
})

test('an employee clocks in from the personal space', async ({ browser }) => {
  const page = await as(browser, login.staff, '/me/days?mode=month')
  await page.getByRole('button', { name: 'Chấm công' }).click()
  await expect(page.getByText('Đã ghi lượt chấm')).toBeVisible()
  await expect(page.getByText(/^Chấm: \d\d:\d\d$/)).toBeVisible()
})
