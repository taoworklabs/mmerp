import { expect, test, type APIRequestContext } from './test'
import { created, createUser, employee, signedInApi, runId } from './api'
import { signInAs } from './helpers'

// One run: a department and a tenant-wide HR user.
const run = runId()
const hr = `jt_hr_${run}`
const title = `Thủ kho ${run}`
let api: APIRequestContext
let unit: number

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  const company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty JT ${run}`, tax_code: '0101234567' } }))
  unit = await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: `Phòng JT ${run}` } }))
  await createUser(api, hr, [{ role: 'hrm.hr', unit: null }])
})

test('HR adds a job title and retires it: who has it keeps it, a transfer no longer offers it to others', async ({ page }) => {
  await signInAs(page, hr, '/hrm/job-titles')
  await page.getByRole('button', { name: 'Thêm chức danh' }).first().click()
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('textbox', { name: /^Tên chức danh/ }).fill(title)
  await dialog.getByRole('button', { name: 'Lưu' }).click()
  await expect(dialog).toBeHidden()

  const titles: { id: number; name: string }[] = await (await api.get('/api/hrm/job-titles')).json()
  const titleId = titles.find((x) => x.name === title)!.id
  await created(api.post('/api/hrm/employees', { data: employee(`JT${run}`, unit, { job_title_id: titleId }) }))
  const other = await created(api.post('/api/hrm/employees', { data: employee(`JU${run}`, unit) }))
  const offered = async () => {
    await page.goto(`/hrm/transfers/new?employee=${other}`)
    await page.getByRole('combobox', { name: 'Chức danh' }).click()
    return page.getByRole('option', { name: title })
  }
  await expect(await offered()).toBeVisible()

  await page.goto('/hrm/job-titles')
  await page.getByRole('table', { name: 'Chức danh' }).getByRole('button', { name: title }).click()
  await dialog.getByRole('checkbox', { name: 'Đang dùng' }).uncheck()
  await dialog.getByRole('button', { name: 'Lưu' }).click()
  await expect(dialog).toBeHidden()

  await page.goto(`/hrm/employees?q=JT${run}`)
  await expect(page.getByRole('table', { name: 'Nhân viên' }).getByRole('row', { name: new RegExp(title) })).toBeVisible()

  // Another active title, so the list has opened when the retired one is looked for.
  await created(api.post('/api/hrm/job-titles', { data: { name: `Kế toán ${run}`, active: true } }))
  const retired = await offered()
  await expect(page.getByRole('option', { name: `Kế toán ${run}` })).toBeVisible()
  await expect(retired).toHaveCount(0)
})
