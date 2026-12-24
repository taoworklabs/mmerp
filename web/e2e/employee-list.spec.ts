import { expect, test } from './test'
import { created, createUser, employee, signedInApi, runId } from './api'
import { signInAs } from './helpers'

// One run: a department with 25 employees, enough for a second page at 20 per page, and an
// HR user scoped to it.
const run = runId()
const hrA = `hr_a_${run}`

test.beforeAll(async ({ baseURL }) => {
  const api = await signedInApi(baseURL!)
  const company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty ${run}`, tax_code: '0101234567' } }))
  const a = await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: `Phòng A ${run}` } }))
  for (let i = 0; i <= 24; i++) {
    await created(api.post('/api/hrm/employees', { data: employee(`A${run}-${String(i).padStart(2, '0')}`, a) }))
  }
  await createUser(api, hrA, [{ role: 'hrm.hr', unit: a }])
})

test('filters, sort and page live on the URL and Back restores each step', async ({ page }) => {
  await signInAs(page, hrA, '/hrm/employees')
  const table = page.getByRole('table', { name: 'Nhân viên' })

  await page.getByLabel('Tìm kiếm').fill(run)
  await page.getByLabel('Tìm kiếm').press('Enter')
  await expect(page).toHaveURL(new RegExp(`\\?q=${run}$`))
  await expect(table.getByRole('row')).toHaveCount(26) // header + 25

  await page.getByRole('button', { name: 'Họ tên' }).click()
  await expect(page).toHaveURL(/sort=full_name/)
  // No wait for the header: a click before it re-renders still toggles.
  await page.getByRole('button', { name: 'Họ tên' }).click()
  await expect(page).toHaveURL(/sort=-full_name/)
  await expect(table.getByRole('row').nth(1)).toContainText(`A${run}-24`)

  await page.getByRole('combobox', { name: 'Số dòng mỗi trang' }).click()
  await page.getByRole('option', { name: '20 / trang' }).click()
  await expect(page).toHaveURL(/page_size=20/)
  await page.getByRole('button', { name: 'Trang 2' }).click()
  await expect(page).toHaveURL(/page=2/)
  await expect(table.getByRole('row')).toHaveCount(6)

  await page.goBack()
  await expect(page).not.toHaveURL(/page=2/)
  await expect(table.getByRole('row')).toHaveCount(21)
  await page.goBack()
  await expect(page).not.toHaveURL(/page_size/)
  await page.goBack()
  await expect(page).toHaveURL(/sort=full_name/)
  await expect(table.getByRole('row').nth(1)).toContainText(`A${run}-00`)
  await page.goBack()
  await expect(page).toHaveURL(new RegExp(`\\?q=${run}$`))
  await page.goBack()
  await expect(page).toHaveURL(/\/hrm\/employees$/)
  await expect(page.getByLabel('Tìm kiếm')).toHaveValue('')
})

test('one page shows no page buttons, and a filter from the menu is set, kept on the URL and cleared', async ({ page }) => {
  await signInAs(page, hrA, `/hrm/employees?q=A${run}-0`)
  await expect(page.getByText('10 dòng')).toBeVisible()
  await expect(page.getByRole('navigation', { name: 'Phân trang' })).toHaveCount(0)

  const manager = page.getByRole('combobox', { name: 'Quản lý trực tiếp' })
  await expect(manager).toHaveCount(0)
  await page.getByRole('button', { name: 'Bộ lọc', exact: true }).click()
  await page.getByRole('menuitem', { name: 'Quản lý trực tiếp' }).click()
  await manager.click()
  await page.getByRole('option').first().click()
  await expect(page).toHaveURL(/manager_id=\d+/)
  // Set, its chip is there from the start.
  await page.reload()
  await expect(page.getByRole('button', { name: 'Xóa lọc Quản lý trực tiếp' })).toBeVisible()
  await page.getByRole('button', { name: 'Bộ lọc', exact: true }).click()
  await page.getByRole('menuitem', { name: 'Xóa bộ lọc' }).click()
  await expect(page).toHaveURL(/\/hrm\/employees$/)
})
