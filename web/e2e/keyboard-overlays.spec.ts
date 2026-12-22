import { expect, test, type Page } from './test'
import { createUser, runId, signedInApi } from './api'
import { signedIn } from './helpers'

// Popups opened inside a dialog. Fresh users, so nothing else is touched.
const run = runId()
const login = { from: `kov_${run}a`, to: `kov_${run}b` }

test.beforeAll(async ({ baseURL }) => {
  const api = await signedInApi(baseURL!)
  await createUser(api, login.from, [])
  await createUser(api, login.to, [])
})

async function openCreate(page: Page) {
  await signedIn(page, '/delegations')
  await page.getByRole('button', { name: 'Tạo ủy quyền' }).first().click()
  const dialog = page.getByRole('dialog')
  await expect(dialog).toBeVisible()
  return dialog
}

test('select and date field work inside a dialog', async ({ page }) => {
  const dialog = await openCreate(page)
  await dialog.getByRole('combobox', { name: 'Người ủy quyền' }).click()
  await page.getByRole('option', { name: `${login.from} (${login.from})`, exact: true }).click()
  await dialog.getByRole('combobox', { name: /^Người được ủy quyền/ }).click()
  await page.getByRole('option', { name: `${login.to} (${login.to})`, exact: true }).click()
  // Typed first (leaving the field keeps it) so the picker opens on a known month, then a day is clicked in it.
  const from = dialog.getByRole('textbox', { name: /^Từ ngày/ })
  await from.fill('01/06/2030')
  await from.press('Tab')
  const to = dialog.getByRole('textbox', { name: /^Đến ngày/ })
  await to.fill('10/06/2030')
  await to.press('Tab')
  await to.click()
  await page.getByRole('gridcell', { name: '15', exact: true }).click()
  await expect(to).toHaveValue('15/06/2030')
  await dialog.getByRole('button', { name: 'Tạo ủy quyền' }).click()
  await expect(page.getByText('Đã tạo ủy quyền.')).toBeVisible()
  await expect(page.getByRole('row', { name: new RegExp(`${login.from}.*${login.to}.*Sắp tới`) })).toBeVisible()
})
