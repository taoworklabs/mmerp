import { expect, test } from './test'
import { created, createUser, employee, password, runId, signedInApi } from './api'
import { signedIn } from './helpers'

// A typeable select used from the keyboard alone: type part of a name, arrow down, Enter.
const run = runId()
const unit = `Xưởng ${run}u`

test.beforeAll(async ({ baseURL }) => {
  const api = await signedInApi(baseURL!)
  const company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty KB ${run}`, tax_code: '0101234567' } }))
  await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: unit } }))
})

test('remote select is typeable and keyboard-selectable', async ({ page }) => {
  await signedIn(page, '/hrm/employees/new')
  const field = page.getByRole('combobox', { name: 'Phòng ban' })
  await field.focus()
  // Only this unit's name holds the tag with its trailing u (the company's has the bare tag).
  await field.pressSequentially(`${run}u`)
  await expect(page.getByRole('option', { name: unit })).toBeVisible()
  await field.press('ArrowDown')
  await field.press('Enter')
  await expect(field).toHaveValue(unit)
})

// Dates: a leave request of an employee with a login, a leave in March and one in July to filter by.
const user = `kbd_${run}`

test.describe('dates', () => {
  test.beforeAll(async ({ baseURL }) => {
    const api = await signedInApi(baseURL!)
    const company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty ngày ${run}` } }))
    const dept = await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: `Phòng ngày ${run}` } }))
    await createUser(api, user, [])
    const manager = await created(api.post('/api/hrm/employees', { data: employee(`KM${run}`, dept) }))
    await created(api.post('/api/hrm/employees', { data: employee(`KE${run}`, dept, { user_login: user, manager_id: manager }) }))
    const type = await created(api.post('/api/hrm/leave-types', { data: { name: `Phép ngày ${run}`, deducts_balance: false, paid: true, active: true } }))
    const as = await signedInApi(baseURL!, user, password)
    for (const day of ['2026-03-05', '2026-07-08']) {
      await created(as.post('/api/hrm/leaves', { data: { leave_type_id: type, start_date: day, end_date: day, days: '1', reason: null } }))
    }
  })

  test('month filter changes the list month', async ({ page }) => {
    await signedIn(page, '/hrm/leaves')
    const rows = page.getByRole('main')
    const pick = async (name: string, month: RegExp) => {
      await page.getByRole('button', { name }).click()
      await page.getByRole('gridcell', { name: month }).click()
    }
    await pick('Tháng', /^(thg|Tháng) 7$/i)
    await expect(page.getByRole('button', { name: 'Tháng: 07/2026' })).toBeVisible()
    await expect(rows.getByText('08/07/2026 – 08/07/2026').first()).toBeVisible()
    await expect(rows.getByText('05/03/2026 – 05/03/2026')).toHaveCount(0)
    await pick('Tháng: 07/2026', /^(thg|Tháng) 3$/i)
    await expect(rows.getByText('05/03/2026 – 05/03/2026').first()).toBeVisible()
    await expect(rows.getByText('08/07/2026 – 08/07/2026')).toHaveCount(0)
  })
})
