import { expect, test } from '@playwright/test'
import { password, runId } from './api'
import { admin, signInAs } from './helpers'

const run = runId()

test('an administrator builds the tree and grants a role from the admin screens', async ({ page }) => {
  await signInAs(page, admin.login, '/admin/org-units')
  await page.getByRole('button', { name: 'Tạo đơn vị' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('combobox', { name: 'Loại' }).click()
  await page.getByRole('option', { name: 'Pháp nhân' }).click()
  await dialog.getByRole('textbox', { name: 'Tên', exact: true }).fill(`UI ${run}`)
  await dialog.getByLabel('Mã số thuế').fill('0309999999')
  await dialog.getByRole('button', { name: 'Lưu' }).click()
  await expect(page.getByRole('list', { name: 'Cây tổ chức' }).getByText(`UI ${run}`)).toBeVisible()

  await page.getByRole('navigation').getByRole('link', { name: 'Người dùng' }).click()
  await page.getByRole('link', { name: 'Tạo người dùng' }).click()
  await page.getByRole('textbox', { name: 'Tên đăng nhập' }).fill(`ui_${run}`)
  await page.getByRole('textbox', { name: 'Họ tên' }).fill(`UI ${run}`)
  await page.getByLabel(/^Mật khẩu/).fill(password)
  await page.getByRole('button', { name: 'Tạo người dùng' }).click()
  await expect(page.getByRole('heading', { name: `UI ${run}` })).toBeVisible()

  await page.getByRole('button', { name: 'Cấp vai trò' }).click()
  await page.getByRole('dialog').getByRole('combobox', { name: 'Vai trò' }).click()
  await page.getByRole('option', { name: 'Xem hồ sơ nhân viên' }).click()
  await page.getByRole('dialog').getByRole('button', { name: 'Cấp vai trò' }).click()
  // Granted from the header, the role shows in the overview's digest and in its tab.
  await expect(page.getByRole('region', { name: 'Vai trò' }).getByText('Xem hồ sơ nhân viên')).toBeVisible()
  await expect(page.getByRole('region', { name: 'Vai trò' }).getByText('Toàn công ty')).toBeVisible()
  await page.getByRole('tab', { name: 'Vai trò (1)' }).click()
  await expect(page.getByRole('table', { name: 'Vai trò' }).getByText('Xem hồ sơ nhân viên')).toBeVisible()
})

test('an administrator renames a user and sets their email, each in its own popover', async ({ page }) => {
  await signInAs(page, admin.login, '/admin/users')
  await page.getByRole('link', { name: 'Tạo người dùng' }).click()
  await expect(page).toHaveURL(/\/admin\/users\/new$/)
  await page.getByRole('textbox', { name: 'Tên đăng nhập' }).fill(`ue_${run}`)
  await page.getByRole('textbox', { name: 'Họ tên' }).fill(`UE ${run}`)
  // A password the policy refuses: the broken rules above the cards, the password focused again.
  await page.getByLabel(/^Mật khẩu/).fill('abc')
  await page.getByRole('button', { name: 'Tạo người dùng' }).click()
  await expect(page.getByRole('listitem').filter({ hasText: /^Có ít nhất \d+ ký tự\.$/ })).toBeVisible()
  await expect(page.getByLabel(/^Mật khẩu/)).toBeFocused()
  await page.getByLabel(/^Mật khẩu/).fill(password)
  await page.getByRole('button', { name: 'Tạo người dùng' }).click()
  await expect(page.getByRole('heading', { name: `UE ${run}` })).toBeVisible()

  const account = page.getByRole('region', { name: 'Tài khoản' })
  await account.getByRole('button', { name: 'Sửa Họ tên' }).click()
  const name = page.getByRole('dialog', { name: 'Sửa họ tên' })
  // A name may not be emptied.
  await name.getByRole('textbox', { name: /^Họ tên/ }).fill('  ')
  await name.getByRole('button', { name: 'Lưu' }).click()
  await expect(name.getByText('Chưa nhập.')).toBeVisible()
  await name.getByRole('textbox', { name: /^Họ tên/ }).fill(`UE đổi ${run}`)
  await name.getByRole('button', { name: 'Lưu' }).click()
  await expect(name).toHaveCount(0)
  await expect(page.getByRole('heading', { name: `UE đổi ${run}` })).toBeVisible()

  await page.getByRole('region', { name: 'Liên hệ' }).getByRole('button', { name: 'Sửa Email' }).click()
  const email = page.getByRole('dialog', { name: 'Sửa email' })
  await email.getByRole('textbox', { name: /^Email/ }).fill('khong-hop-le')
  await email.getByRole('button', { name: 'Lưu' }).click()
  await expect(email.getByRole('textbox', { name: /^Email/ })).toHaveAttribute('aria-invalid', 'true')
  await email.getByRole('textbox', { name: /^Email/ }).fill(`ue_${run}@example.com`)
  await email.getByRole('button', { name: 'Lưu' }).click()
  await expect(email).toHaveCount(0)
  await expect(page.getByRole('region', { name: 'Liên hệ' }).getByRole('link', { name: `ue_${run}@example.com` })).toBeVisible()
})
