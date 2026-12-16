import { expect, test } from '@playwright/test'
import { created, createUser, runId, signedInApi } from './api'
import { signInAs } from './helpers'

// One run: team A owning one supplier, a purchasing user of A who may edit partners, and one who
// may only edit the supplier.
const run = runId()
const staff = `sup_staff_${run}`
const roleOnly = `sup_role_${run}`
const name = `Công ty Thép Việt ${run}`
const lone = `Công ty Kim Khí ${run}`
const team = `Mua hàng NCC ${run}`
let ids: { supplier: number; partner: number }

test.beforeAll(async ({ baseURL }) => {
  const api = await signedInApi(baseURL!)
  const company = await created(api.post('/api/org-units', { data: { parent_id: null, kind: 'company', name: `Công ty NCC ${run}`, tax_code: '0101234567' } }))
  const a = await created(api.post('/api/org-units', { data: { parent_id: company, kind: 'department', name: team } }))
  const supplier = await created(
    api.post('/api/purchase/suppliers', {
      data: {
        code: `NCCP${run}`,
        partner: { name, tax_code: null, address: '2 Hùng Vương, Huế', phone: null, email: null, contact_name: 'Anh Nam' },
        payment_terms: '15 ngày',
        org_unit_id: a,
        active: true,
      },
    }),
  )
  const { partner_id: partner } = await (await api.get(`/api/purchase/suppliers/${supplier}`)).json()
  await createUser(api, staff, [
    { role: 'purchase.staff', unit: a },
    { role: 'partner.editor', unit: a },
  ])
  await createUser(api, roleOnly, [{ role: 'purchase.staff', unit: a }])
  await created(api.post('/api/partners', { data: { name: lone, tax_code: null, address: null, phone: null, email: null, contact_name: 'Chị Hoa' } }))
  ids = { supplier, partner }
})

test('the identity and the supplier role are each edited in place, at their own version', async ({ page, baseURL }) => {
  await signInAs(page, staff, `/purchase/suppliers/${ids.supplier}`)
  const contact = page.getByRole('region', { name: 'Liên hệ' })
  const purchase = page.getByRole('region', { name: 'Mua hàng' })

  await contact.getByRole('button', { name: 'Sửa Điện thoại' }).click()
  await page.getByRole('dialog', { name: 'Sửa điện thoại' }).getByRole('textbox', { name: 'Điện thoại' }).fill('0234 381 1111')
  await page.keyboard.press('Enter')
  await expect(contact.getByRole('link', { name: '0234 381 1111' })).toBeVisible()
  // A click while the popover is still closing would only close it.
  await expect(page.getByRole('dialog', { name: 'Sửa điện thoại' })).toHaveCount(0)

  // A field of the supplier role, saved at the supplier's version.
  await purchase.getByRole('button', { name: 'Sửa Điều kiện thanh toán' }).click()
  const terms = page.getByRole('dialog', { name: 'Sửa điều kiện thanh toán' })
  await terms.getByRole('textbox', { name: 'Điều kiện thanh toán' }).fill('20 ngày')
  await terms.getByRole('button', { name: 'Lưu' }).click()
  await expect(terms).toHaveCount(0)
  await expect(purchase.getByText('20 ngày')).toBeVisible()

  // The supplier's status, from the page's menu: stopping trade asks first.
  await page.getByRole('button', { name: 'Thao tác khác' }).click()
  await page.getByRole('menuitem', { name: 'Ngừng giao dịch' }).click()
  const stop = page.getByRole('dialog', { name: `Ngừng giao dịch với ${name}?` })
  await expect(stop.getByText('Nhà cung cấp sẽ không được đưa vào chứng từ mới cho đến khi được kích hoạt lại.')).toBeVisible()
  await stop.getByRole('button', { name: 'Ngừng giao dịch' }).click()
  await expect(page.getByText('Ngừng giao dịch', { exact: true })).toBeVisible()
  // Trading again applies at once; Undo stops it again, at the version saved by then.
  await page.getByRole('button', { name: 'Thao tác khác' }).click()
  await page.getByRole('menuitem', { name: 'Kích hoạt lại' }).click()
  await expect(page.getByText('Đang giao dịch', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Hoàn tác' }).click()
  await expect(page.getByText('Ngừng giao dịch', { exact: true })).toBeVisible()

  // Someone else saves the partner meanwhile: an edit of the identity is refused on the older one.
  const api = await signedInApi(baseURL!)
  const { version } = await (await api.get(`/api/partners/${ids.partner}`)).json()
  expect((await api.patch(`/api/partners/${ids.partner}`, { data: { version, address: '9 Trần Phú, Đà Nẵng' } })).status()).toBe(200)
  await page.getByRole('region', { name: 'Thông tin chung' }).getByRole('button', { name: 'Sửa Mã số thuế' }).click()
  const tax = page.getByRole('dialog', { name: 'Sửa mã số thuế' })
  await tax.getByRole('textbox', { name: 'Mã số thuế' }).fill(`04${run}`)
  await tax.getByRole('button', { name: 'Lưu' }).click()
  await expect(tax.getByText('Bản ghi vừa được người khác sửa')).toBeVisible()
  await tax.getByRole('button', { name: 'Xem bản mới' }).click()
  await expect(page.locator('section[aria-label="Liên hệ"]').getByText('9 Trần Phú, Đà Nẵng')).toBeVisible()
  await tax.getByRole('button', { name: 'Lưu' }).click()
  await expect(tax).toHaveCount(0)
  await expect(page.getByRole('region', { name: 'Thông tin chung' }).getByText(`04${run}`)).toBeVisible()
})

test('who may edit the supplier but not the partner edits only the role', async ({ page }) => {
  await signInAs(page, roleOnly, `/purchase/suppliers/${ids.supplier}`)
  await expect(page.getByRole('heading', { name })).toBeVisible()
  await expect(page.getByRole('region', { name: 'Mua hàng' }).getByRole('button', { name: 'Sửa Điều kiện thanh toán' })).toBeVisible()
  await expect(page.getByRole('region', { name: 'Thông tin chung' }).getByRole('button', { name: /^Sửa / })).toHaveCount(0)
  await expect(page.getByRole('region', { name: 'Liên hệ' }).getByRole('button', { name: /^Sửa / })).toHaveCount(0)
})

test('a new supplier is made over a partner picked, its identity filled and locked', async ({ page }) => {
  await signInAs(page, staff, '/purchase/suppliers/new')
  await page.getByRole('combobox', { name: 'Đối tác có sẵn' }).fill(lone)
  await page.getByRole('option', { name: new RegExp(lone) }).click()
  const contact = page.getByRole('textbox', { name: 'Người liên hệ' })
  await expect(contact).toHaveValue('Chị Hoa')
  await expect(contact).not.toBeEditable()
  await page.getByRole('combobox', { name: 'Đơn vị phụ trách' }).click()
  await page.getByRole('option', { name: team }).click()
  await page.getByRole('button', { name: 'Thêm nhà cung cấp' }).click()
  await expect(page.getByRole('heading', { name: lone })).toBeVisible()
  await expect(page.getByRole('region', { name: 'Liên hệ' }).getByText('Chị Hoa')).toBeVisible()
})
