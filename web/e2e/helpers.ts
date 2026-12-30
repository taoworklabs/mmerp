import { expect, type Browser, type Page } from '@playwright/test'

// Tests run in Node; the web tsconfig has no Node types.
declare const process: { env: Record<string, string | undefined> }

// The root account created at startup; E2E_ADMIN_* point at another one, e.g. on the dev database.
export const admin = {
  login: process.env.E2E_ADMIN_LOGIN ?? 'root',
  password: process.env.E2E_ADMIN_PASSWORD ?? '1234@Abcd',
  name: process.env.E2E_ADMIN_NAME ?? 'root',
}

// The password of every account the tests create.
export const password = 'e2e password'

export async function signIn(page: Page, password = admin.password) {
  await page.getByLabel('Tên đăng nhập').fill(admin.login)
  await page.getByLabel(/^Mật khẩu/).fill(password)
  await page.getByRole('button', { name: 'Đăng nhập' }).click()
}

export async function signedIn(page: Page, url = '/') {
  await page.goto(url)
  await signIn(page)
  await expect(page.getByRole('button', { name: /^Tài khoản:/ })).toBeVisible()
}

// signInAs opens url and signs in as login; the admin keeps its own password.
export async function signInAs(page: Page, login: string, url: string) {
  await page.goto(url)
  await page.getByLabel('Tên đăng nhập').fill(login)
  await page.getByLabel(/^Mật khẩu/).fill(login === admin.login ? admin.password : password)
  await page.getByRole('button', { name: 'Đăng nhập' }).click()
  await expect(page.getByRole('button', { name: /^Tài khoản:/ })).toBeVisible()
}

// as signs login in on a page of its own browser context, so several users act side by side.
export async function as(browser: Browser, login: string, url: string, viewport?: { width: number; height: number }): Promise<Page> {
  const page = await (await browser.newContext(viewport ? { viewport } : {})).newPage()
  await signInAs(page, login, url)
  return page
}

// pickMonth picks a month (YYYY-MM) in the open month picker, which starts on the current year.
export async function pickMonth(page: Page, month: string) {
  const previous = page.getByRole('button', { name: 'Năm trước' })
  const shown = async () => Number((await previous.locator('..').textContent())!.match(/\d{4}/)![0])
  for (let year = await shown(); year > Number(month.slice(0, 4)); year--) await previous.click()
  await page.getByRole('gridcell', { name: new RegExp(`^(thg|Tháng) ${Number(month.slice(5))}$`, 'i') }).click()
}

// status reads the badge in the page header: the activity below still lists earlier statuses.
export const status = (page: Page, text: string) => expect(page.getByRole('main').locator('[data-page-header]').getByText(text, { exact: true })).toBeVisible()

// progress waits for an order's page to say how far something has come: progress(page, 'Giao hàng: Đủ').
export const progress = (page: Page, text: string) => expect(page.getByRole('group', { name: 'Tiến độ đơn hàng' })).toContainText(text.replace(': ', ':'))

// openApproval shows the approval's steps, behind the status badge of a document's page; the "…" menu
// beside it is a popup too, and shows first while the approval loads.
export const openApproval = (page: Page) => page.getByRole('main').locator('[data-page-header] button[aria-haspopup="dialog"]').first().hover()

// cancelDocument cancels the document from its page's "…" menu, and confirms.
export async function cancelDocument(page: Page) {
  await page.getByRole('main').getByRole('button', { name: 'Thao tác khác' }).click()
  await page.getByRole('menuitem', { name: 'Hủy chứng từ' }).click()
  await page.getByRole('dialog').getByRole('button', { name: 'Hủy chứng từ' }).click()
}

export const fixture = (name: string) => new URL(`fixtures/${name}`, import.meta.url).pathname
