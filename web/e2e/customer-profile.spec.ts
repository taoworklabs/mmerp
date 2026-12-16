import { expect, test } from '@playwright/test'
import { created, createUser, runId, signedInApi } from './api'
import { signInAs } from './helpers'

// One run: team A owning one customer, a sales user of A who may edit partners, and one who may
// only edit the customer.
const run = runId()
const staff = `cus_staff_${run}`
const roleOnly = `cus_role_${run}`
const name = `Công ty Hải Âu ${run}`
let ids: { customer: number; partner: number }

test.beforeAll(async ({ baseURL }) => {
  const api = await signedInApi(baseURL!)
  const company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty KH ${run}`, tax_code: '0101234567' } }))
  const a = await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: `Kinh doanh KH ${run}` } }))
  const customer = await created(
    api.post('/api/sales/customers', {
      data: {
        code: `KHP${run}`,
        partner: { name, tax_code: null, address: '1 Lê Lợi, Huế', phone: null, email: null, contact_name: 'Chị Hương' },
        payment_terms: '30 ngày',
        org_unit_id: a,
        active: true,
      },
    }),
  )
  const { partner_id: partner } = await (await api.get(`/api/sales/customers/${customer}`)).json()
  await createUser(api, staff, [
    { role: 'sales.staff', unit: a },
    { role: 'partner.editor', unit: a },
  ])
  await createUser(api, roleOnly, [{ role: 'sales.staff', unit: a }])
  ids = { customer, partner }
})

test('the identity and the customer role are each edited in place, at their own version', async ({ page, baseURL }) => {
  await signInAs(page, staff, `/sales/customers/${ids.customer}`)
  const contact = page.getByRole('region', { name: 'Liên hệ' })
  const sales = page.getByRole('region', { name: 'Bán hàng' })

  // A field of the partner: the phone, saved by Enter.
  await contact.getByRole('button', { name: 'Sửa Điện thoại' }).click()
  const phone = page.getByRole('dialog', { name: 'Sửa điện thoại' })
  await phone.getByRole('textbox', { name: 'Điện thoại' }).fill('0234 382 2222')
  await page.keyboard.press('Enter')
  await expect(contact.getByRole('link', { name: '0234 382 2222' })).toBeVisible()
  // A click while the popover is still closing would only close it.
  await expect(phone).toHaveCount(0)

  // The customer's status, from the page's menu: stopping trade asks first.
  await page.getByRole('button', { name: 'Thao tác khác' }).click()
  await page.getByRole('menuitem', { name: 'Ngừng giao dịch' }).click()
  const stop = page.getByRole('dialog', { name: `Ngừng giao dịch với ${name}?` })
  await expect(stop.getByText('Khách hàng sẽ không được đưa vào chứng từ mới cho đến khi được kích hoạt lại.')).toBeVisible()
  await stop.getByRole('button', { name: 'Ngừng giao dịch' }).click()
  await expect(page.getByText('Ngừng giao dịch', { exact: true })).toBeVisible()
  // Trading again applies at once; Undo stops it again, at the version saved by then.
  await page.getByRole('button', { name: 'Thao tác khác' }).click()
  await page.getByRole('menuitem', { name: 'Kích hoạt lại' }).click()
  await expect(page.getByText('Đang giao dịch', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Hoàn tác' }).click()
  await expect(page.getByText('Ngừng giao dịch', { exact: true })).toBeVisible()

  // Someone else saves the partner meanwhile: the customer's version is untouched, so the role
  // still saves, while an edit of the identity is refused on the older partner.
  const api = await signedInApi(baseURL!)
  const { version } = await (await api.get(`/api/partners/${ids.partner}`)).json()
  expect((await api.patch(`/api/partners/${ids.partner}`, { data: { version, contact_name: 'Anh Tuấn' } })).status()).toBe(200)

  await sales.getByRole('button', { name: 'Sửa Điều kiện thanh toán' }).click()
  const terms = page.getByRole('dialog', { name: 'Sửa điều kiện thanh toán' })
  await terms.getByRole('textbox', { name: 'Điều kiện thanh toán' }).fill('45 ngày')
  await terms.getByRole('button', { name: 'Lưu' }).click()
  await expect(terms).toHaveCount(0)
  await expect(sales.getByText('45 ngày')).toBeVisible()
  // Saving refreshed the page, so the identity is on the newer partner now.
  await expect(contact.getByText('Anh Tuấn')).toBeVisible()

  expect((await api.patch(`/api/partners/${ids.partner}`, { data: { version: version + 1, address: '9 Trần Phú, Đà Nẵng' } })).status()).toBe(200)
  await page.getByRole('region', { name: 'Thông tin chung' }).getByRole('button', { name: 'Sửa Mã số thuế' }).click()
  const tax = page.getByRole('dialog', { name: 'Sửa mã số thuế' })
  await tax.getByRole('textbox', { name: 'Mã số thuế' }).fill(`03${run}`)
  await tax.getByRole('button', { name: 'Lưu' }).click()
  await expect(tax.getByText('Bản ghi vừa được người khác sửa')).toBeVisible()
  await tax.getByRole('button', { name: 'Xem bản mới' }).click()
  await expect(page.locator('section[aria-label="Liên hệ"]').getByText('9 Trần Phú, Đà Nẵng')).toBeVisible()
  await tax.getByRole('button', { name: 'Lưu' }).click()
  await expect(tax).toHaveCount(0)
  await expect(page.getByRole('region', { name: 'Thông tin chung' }).getByText(`03${run}`)).toBeVisible()
})

test('who may edit the customer but not the partner edits only the role', async ({ page }) => {
  await signInAs(page, roleOnly, `/sales/customers/${ids.customer}`)
  await expect(page.getByRole('heading', { name })).toBeVisible()
  await expect(page.getByRole('region', { name: 'Bán hàng' }).getByRole('button', { name: 'Sửa Điều kiện thanh toán' })).toBeVisible()
  await expect(page.getByRole('region', { name: 'Thông tin chung' }).getByRole('button', { name: /^Sửa / })).toHaveCount(0)
  await expect(page.getByRole('region', { name: 'Liên hệ' }).getByRole('button', { name: /^Sửa / })).toHaveCount(0)
})

test("the partner's page edits the same identity", async ({ page }) => {
  await signInAs(page, staff, `/sales/partners/${ids.partner}`)
  const contact = page.getByRole('region', { name: 'Liên hệ' })
  await contact.getByRole('button', { name: 'Sửa Người liên hệ' }).click()
  const editor = page.getByRole('dialog', { name: 'Sửa người liên hệ' })
  await editor.getByRole('textbox', { name: 'Người liên hệ' }).fill('Chị Lan')
  await page.keyboard.press('Enter')
  await expect(contact.getByText('Chị Lan')).toBeVisible()
  // Beside its values, the customers and suppliers it is.
  await page.getByRole('list', { name: 'Vai trò' }).getByRole('link', { name: `KHP${run}` }).click()
  await expect(page.getByRole('region', { name: 'Liên hệ' }).getByText('Chị Lan')).toBeVisible()
})
