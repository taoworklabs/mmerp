import { expect, test, type APIRequestContext } from './test'
import { created, createUser, employee, signedInApi, runId } from './api'
import { signInAs } from './helpers'

const run = runId()
const hr = `rhhr_${run}`
let api: APIRequestContext
let old: number

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  const one = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty RA ${run}` } }))
  await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty RB ${run}` } }))
  old = await created(
    api.post('/api/hrm/employees', {
      data: employee(`RA${run}`, one, { phone: '0912345678', termination_date: '2026-02-01', sensitive: { national_id: '079123456789' } }),
    }),
  )
  await createUser(api, hr, [
    { role: 'hrm.hr', unit: null },
    { role: 'hrm.sensitive_viewer', unit: null },
  ])
})

test('HR takes on someone who left at another legal entity, and the two profiles link to each other', async ({ page }) => {
  await signInAs(page, hr, `/hrm/employees/${old}`)
  await page.getByRole('button', { name: 'Thao tác khác' }).click()
  await page.getByRole('menuitem', { name: 'Tiếp nhận lại hoặc sang pháp nhân khác' }).click()
  await expect(page.getByRole('heading', { name: `Tiếp nhận Nhân viên RA${run}` })).toBeVisible()
  await expect(page.getByRole('textbox', { name: 'Điện thoại' })).toHaveValue('0912345678')

  await page.getByRole('textbox', { name: 'Mã nhân viên' }).fill(`RB${run}`)
  await page.getByRole('combobox', { name: 'Phòng ban' }).click()
  await page.getByRole('option', { name: `Công ty RB ${run}` }).click()
  await page.getByRole('textbox', { name: 'Ngày vào làm' }).fill('02/02/2026')
  await page.getByRole('button', { name: 'Tạo nhân viên' }).click()

  const relations = page.getByRole('region', { name: 'Quan hệ' })
  await relations.getByRole('link', { name: `RA${run}` }).click()
  await expect(page).toHaveURL(new RegExp(`/hrm/employees/${old}$`))
  await expect(relations.getByRole('link', { name: `RB${run}` })).toBeVisible()
})
