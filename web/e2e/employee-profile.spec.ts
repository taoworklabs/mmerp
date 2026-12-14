import { expect, test } from '@playwright/test'
import { created, createUser, employee, signedInApi, runId } from './api'
import { signInAs } from './helpers'

// One run: department A with one employee holding a national ID, and an HR user of A who may
// read sensitive fields.
const run = runId()
const hrA = `hr_a_${run}`
let ids: { ea: number }

test.beforeAll(async ({ baseURL }) => {
  const api = await signedInApi(baseURL!)
  const company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty ${run}`, tax_code: '0101234567' } }))
  const a = await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: `Phòng A ${run}` } }))
  const ea = await created(api.post('/api/hrm/employees', { data: employee(`A${run}-00`, a, { sensitive: { national_id: '079123456789' } }) }))
  await createUser(api, hrA, [
    { role: 'hrm.hr', unit: a },
    { role: 'hrm.sensitive_viewer', unit: a },
  ])
  ids = { ea }
})

test('HR creates an employee with a sensitive field, edits it and adds a dependent', async ({ page }) => {
  await signInAs(page, hrA, '/hrm/employees')
  await page.getByRole('link', { name: 'Tạo nhân viên' }).click()
  await page.getByRole('textbox', { name: 'Mã nhân viên' }).fill(`N${run}`)
  await page.getByRole('textbox', { name: 'Họ tên' }).fill('Lê Văn Mới')
  await page.getByRole('combobox', { name: 'Phòng ban' }).click()
  await page.getByRole('option', { name: `Phòng A ${run}` }).click()
  await page.getByRole('textbox', { name: 'Ngày vào làm' }).fill('05/01/2026')
  await page.getByRole('button', { name: 'Thêm thông tin nhạy cảm' }).click()
  await expect(page.getByRole('textbox', { name: 'Số CCCD hoặc hộ chiếu' })).toBeFocused()
  await page.getByRole('textbox', { name: 'Số CCCD hoặc hộ chiếu' }).fill('001099000111')
  await page.getByRole('button', { name: 'Tạo nhân viên' }).click()

  await expect(page.getByRole('heading', { name: 'Lê Văn Mới' })).toBeVisible()
  // The toast pauses while hovered; move away so it closes after 3 seconds.
  await expect(page.getByText('Đã tạo nhân viên.')).toBeVisible()
  await page.mouse.move(0, 0)
  await expect(page.getByText('Đã tạo nhân viên.')).toBeHidden()
  const main = page.getByRole('region', { name: 'Thông tin chính' })
  await expect(main.getByText('05/01/2026')).toBeVisible()
  await expect(page.getByText('••••••').first()).toBeVisible()

  // Each value is edited on its own, in a popover anchored to it; Enter saves.
  await main.getByRole('button', { name: 'Sửa Họ tên' }).click()
  const editor = page.getByRole('dialog', { name: 'Sửa họ tên' })
  await expect(editor.getByRole('textbox', { name: 'Họ tên' })).toBeFocused()
  await editor.getByRole('textbox', { name: 'Họ tên' }).fill('Lê Văn Đổi')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('heading', { name: 'Lê Văn Đổi' })).toBeVisible()
  await expect(editor).toHaveCount(0)
  await expect(main.getByText('Đã lưu')).toBeVisible()
  await expect(main.getByRole('button', { name: 'Sửa Họ tên' })).toBeFocused()
  await expect(main.getByText(`Phòng A ${run}`)).toBeVisible()

  await page.getByRole('tab', { name: 'Người phụ thuộc' }).click()
  await expect(page).toHaveURL(/tab=dependents/)
  await page.getByRole('button', { name: 'Thêm người phụ thuộc' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('textbox', { name: 'Họ tên' }).fill('Lê Bé')
  await dialog.getByRole('combobox', { name: 'Quan hệ' }).click()
  await page.getByRole('option', { name: 'Con' }).click()
  // Months are picked, not typed: January of the year the picker opens on.
  await dialog.getByRole('button', { name: 'Giảm trừ từ tháng' }).click()
  await page.getByRole('gridcell', { name: /^(thg|Tháng) 1$/i }).click()
  await dialog.getByRole('button', { name: 'Thêm', exact: true }).click()
  await expect(page.getByRole('table', { name: 'Người phụ thuộc' }).getByText('Lê Bé')).toBeVisible()
})

test('the employee page tabs live on the URL and survive a reload', async ({ page }) => {
  await signInAs(page, hrA, `/hrm/employees/${ids.ea}`)
  await expect(page.getByRole('tab', { name: 'Tổng quan' })).toHaveAttribute('aria-selected', 'true')
  await page.getByRole('tab', { name: 'Người phụ thuộc' }).click()
  await expect(page).toHaveURL(new RegExp(`/hrm/employees/${ids.ea}\\?tab=dependents$`))
  await page.reload()
  await expect(page.getByRole('tab', { name: 'Người phụ thuộc' })).toHaveAttribute('aria-selected', 'true')
  await expect(page.getByRole('button', { name: 'Thêm người phụ thuộc' })).toBeVisible()
  // The first tab is the bare URL.
  await page.getByRole('tab', { name: 'Tổng quan' }).click()
  await expect(page).toHaveURL(new RegExp(`/hrm/employees/${ids.ea}$`))
  // Links to the activity card it replaced open the activity tab.
  await page.goto(`/hrm/employees/${ids.ea}?tab=discussion`)
  await expect(page.getByRole('tab', { name: 'Hoạt động' })).toHaveAttribute('aria-selected', 'true')
  await expect(page.getByRole('group', { name: 'Lọc hoạt động' })).toBeVisible()
})

test('leaving a record asks only when something was edited', async ({ page }) => {
  await signInAs(page, hrA, `/hrm/employees/${ids.ea}`)
  const nav = page.getByRole('navigation', { name: 'Điều hướng chính' }).getByRole('link', { name: 'Nhân viên' })
  await nav.click()
  await expect(page).toHaveURL(/\/hrm\/employees$/)
  await expect(page.getByRole('dialog')).toHaveCount(0)

  // The way out is the browser's Back, within the app: the record is opened from the list, not
  // loaded afresh.
  const openFromList = async () => {
    await page.goto(`/hrm/employees?q=A${run}-00`)
    await page.getByRole('table', { name: 'Nhân viên' }).getByRole('link', { name: `A${run}-00` }).click()
    await expect(page).toHaveURL(new RegExp(`/hrm/employees/${ids.ea}$`))
  }
  // Only opened, an editor loses nothing.
  await openFromList()
  await page.getByRole('button', { name: 'Sửa Họ tên' }).click()
  await page.evaluate(() => history.back())
  await expect(page).toHaveURL(/\/hrm\/employees\?/)

  await openFromList()
  await page.getByRole('button', { name: 'Sửa Họ tên' }).click()
  await page.getByRole('dialog', { name: 'Sửa họ tên' }).getByRole('textbox', { name: 'Họ tên' }).fill('Tên đang sửa')
  // A click elsewhere closes the editor and keeps the draft, which still counts. While the editor
  // is open the rest of the page is hidden from assistive technology, so it is found by tag.
  await page.locator('h1').click()
  await expect(page.getByRole('dialog', { name: 'Sửa họ tên' })).toHaveCount(0)
  await expect(page.getByText('Có thay đổi chưa lưu')).toBeVisible()
  await page.evaluate(() => history.back())
  await expect(page.getByRole('dialog', { name: 'Rời trang?' })).toBeVisible()
  await page.getByRole('button', { name: 'Quay lại' }).click()
  await expect(page).toHaveURL(new RegExp(`/hrm/employees/${ids.ea}$`))
  // Reopened, the editor holds the draft; Esc drops it.
  await page.getByRole('button', { name: 'Sửa Họ tên' }).click()
  await expect(page.getByRole('textbox', { name: 'Họ tên' })).toHaveValue('Tên đang sửa')
  await page.keyboard.press('Escape')
  await expect(page.getByText('Có thay đổi chưa lưu')).toHaveCount(0)

  // A new sensitive value typed in counts too.
  await openFromList()
  await page.getByRole('button', { name: 'Thay đổi Số CCCD hoặc hộ chiếu' }).click()
  await page.getByRole('textbox', { name: 'Số CCCD hoặc hộ chiếu' }).fill('123')
  await page.evaluate(() => history.back())
  await expect(page.getByRole('dialog', { name: 'Rời trang?' })).toBeVisible()
})

test('an edit made on an older version is refused in its editor, then saved on the newer one', async ({ page, baseURL }) => {
  await signInAs(page, hrA, `/hrm/employees/${ids.ea}`)
  const main = page.getByRole('region', { name: 'Thông tin chính' })
  const personal = page.getByRole('region', { name: 'Cá nhân và liên hệ' })
  await main.getByRole('button', { name: 'Sửa Họ tên' }).click()
  const editor = page.getByRole('dialog', { name: 'Sửa họ tên' })
  await editor.getByRole('textbox', { name: 'Họ tên' }).fill('Tên sau xung đột')

  // Meanwhile someone else saves the phone.
  const api = await signedInApi(baseURL!)
  const { version } = await (await api.get(`/api/hrm/employees/${ids.ea}`)).json()
  expect((await api.patch(`/api/hrm/employees/${ids.ea}`, { data: { version, phone: '0912 345 678' } })).status()).toBe(200)

  await editor.getByRole('button', { name: 'Lưu' }).click()
  await expect(editor.getByText('Bản ghi vừa được người khác sửa')).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Tên sau xung đột' })).toHaveCount(0)
  await editor.getByRole('button', { name: 'Xem bản mới' }).click()
  // The newer version is shown under the editor (hidden from assistive technology meanwhile, so
  // found by its label), which keeps the draft to be saved on it.
  await expect(page.locator('section[aria-label="Cá nhân và liên hệ"]').getByText('0912 345 678')).toBeVisible()
  await expect(editor.getByRole('textbox', { name: 'Họ tên' })).toHaveValue('Tên sau xung đột')
  await editor.getByRole('button', { name: 'Lưu' }).click()
  await expect(page.getByRole('heading', { name: 'Tên sau xung đột' })).toBeVisible()
  // Neither save wrote over the other.
  await expect(personal.getByRole('link', { name: '0912 345 678' })).toBeVisible()
})

test('a value is edited in a sheet on a phone, and a rejected one shows why under the input', async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 740 })
  await signInAs(page, hrA, `/hrm/employees/${ids.ea}`)
  await page.getByRole('button', { name: 'Sửa Email' }).click()
  const sheet = page.getByRole('dialog', { name: 'Sửa email' })
  await expect(sheet).toBeVisible()
  // At the bottom of the screen once it has slid in.
  await expect.poll(async () => Math.round(((await sheet.boundingBox())?.y ?? 0) + ((await sheet.boundingBox())?.height ?? 0))).toBe(740)
  await sheet.getByRole('textbox', { name: 'Email' }).fill('khong-hop-le')
  await sheet.getByRole('button', { name: 'Lưu' }).click()
  await expect(sheet.getByText('Email không hợp lệ.')).toBeVisible()
  await sheet.getByRole('textbox', { name: 'Email' }).fill('an@example.com')
  await sheet.getByRole('button', { name: 'Lưu' }).click()
  await expect(sheet).toHaveCount(0)
  await expect(page.getByRole('region', { name: 'Cá nhân và liên hệ' }).getByRole('link', { name: 'an@example.com' })).toBeVisible()
})
