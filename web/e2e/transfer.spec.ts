import { expect, test, type APIRequestContext } from './test'
import { created, createUser, employee, signedInApi, runId } from './api'
import { signInAs } from './helpers'

const run = runId()
const hr = `tfhr_${run}`
let api: APIRequestContext
let emp: number

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  const company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty TF ${run}` } }))
  const from = await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: `Phòng cũ ${run}` } }))
  await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: `Phòng mới ${run}` } }))
  emp = await created(api.post('/api/hrm/employees', { data: employee(`TF${run}`, from, { hire_date: '2020-01-01' }) }))
  await createUser(api, hr, [{ role: 'hrm.hr', unit: company }])
})

test('HR moves an employee through a transfer, and the profile then shows the new department and where they were', async ({ page }) => {
  await signInAs(page, hr, `/hrm/employees/${emp}`)
  // The profile itself no longer changes the department.
  await expect(page.getByRole('button', { name: 'Sửa Họ tên' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Sửa Phòng ban' })).toHaveCount(0)

  await page.getByRole('button', { name: 'Thao tác khác' }).click()
  await page.getByRole('menuitem', { name: 'Điều chuyển' }).click()
  await page.getByRole('textbox', { name: 'Ngày hiệu lực' }).fill('01/06/2020')
  await page.getByRole('combobox', { name: 'Phòng ban' }).click()
  await page.getByRole('option', { name: `Phòng mới ${run}` }).click()
  await page.getByRole('button', { name: 'Tạo bản nháp' }).click()
  await expect(page.getByRole('heading', { name: /^LC-\d{4}-/ })).toBeVisible()

  // No approval rule: sending puts it in force at once.
  await page.getByRole('button', { name: 'Đưa vào hiệu lực' }).click()
  await expect(page.getByRole('main').getByText('Có hiệu lực', { exact: true }).first()).toBeVisible()

  await page.goto(`/hrm/employees/${emp}?tab=work-history`)
  const history = page.getByRole('table', { name: 'Quá trình công tác' })
  await expect(history.getByRole('row', { name: new RegExp(`Phòng mới ${run}.*01/06/2020.*Hiện tại`) })).toBeVisible()
  await expect(history.getByRole('row', { name: new RegExp(`Phòng cũ ${run}.*01/01/2020.*31/05/2020`) })).toBeVisible()
})
