import { expect, test, type APIRequestContext } from './test'
import { createUser, runId, signedInApi } from './api'
import { as } from './helpers'

// pay proposes, boss approves. The value is far ahead, on a date of this run, so no payroll of
// another file waits for it.
const run = runId()
const login = { pay: `plpay_${run}`, boss: `plboss_${run}` }
const from = `01/${String(1 + Math.floor(Math.random() * 12)).padStart(2, '0')}/${2040 + Math.floor(Math.random() * 50)}`
let api: APIRequestContext

test.beforeAll(async ({ baseURL }) => {
  api = await signedInApi(baseURL!)
  await createUser(api, login.pay, [{ role: 'hrm.payroll', unit: null }])
  await createUser(api, login.boss, [{ role: 'hrm.policy_approver', unit: null }])
})

test('statutory policy: proposed by one person, approved by another, dropped again', async ({ browser }) => {
  const pay = await as(browser, login.pay, '/hrm/legal-params') // the old address
  await expect(pay.getByRole('heading', { name: 'Quy định & mức đóng', level: 1 })).toBeVisible()
  const listed = pay.getByRole('table', { name: 'Đang áp dụng' })
  await expect(listed.getByRole('row', { name: /^Tỷ lệ BHXH người lao động/ })).toContainText('8%')
  await listed.getByRole('link', { name: 'Tỷ lệ kinh phí công đoàn' }).click()

  await pay.getByRole('button', { name: 'Đề xuất thay đổi' }).click()
  const form = pay.getByRole('dialog')
  await form.getByRole('textbox', { name: /^Hiệu lực từ/ }).fill(from)
  await form.getByRole('textbox', { name: /^Giá trị mới/ }).fill('1,75')
  await form.getByRole('textbox', { name: /^Văn bản/ }).fill('Nghị định thử nghiệm')
  await form.getByRole('button', { name: 'Gửi duyệt' }).click()
  await expect(form.getByText('Chưa nhập.')).toBeVisible() // a law has a date of issue
  await form.getByRole('textbox', { name: /^Ngày ban hành/ }).fill('01/12/2026')
  await form.getByRole('button', { name: 'Gửi duyệt' }).click()
  const waiting = (page: typeof pay) => page.getByRole('region', { name: 'Đang chờ duyệt' }).filter({ hasText: from })
  await expect(waiting(pay)).toContainText('1,75%')
  await expect(waiting(pay).getByRole('button', { name: 'Rút lại' })).toBeVisible()
  await expect(waiting(pay).getByRole('button', { name: 'Duyệt', exact: true })).toHaveCount(0)

  const boss = await as(browser, login.boss, '/hrm/policy')
  await boss.getByRole('table', { name: 'Đang chờ duyệt' }).getByRole('row').filter({ hasText: from }).getByRole('link').click()
  await expect(boss.getByRole('button', { name: 'Đề xuất thay đổi' })).toHaveCount(0)
  const approve = async () => {
    await waiting(boss).getByRole('button', { name: 'Duyệt', exact: true }).click()
    await boss.getByRole('dialog').getByRole('button', { name: 'Duyệt', exact: true }).click()
    await expect(waiting(boss)).toHaveCount(0)
  }
  await approve()
  const version = (page: typeof pay) => page.getByRole('table', { name: 'Các phiên bản' }).getByRole('row').filter({ hasText: from })
  await expect(version(boss)).toContainText('Giá trị riêng')
  await expect(boss.getByRole('table', { name: 'Lịch sử' }).getByRole('row').filter({ hasText: from })).toContainText('Nghị định thử nghiệm')

  await pay.reload()
  await version(pay).getByRole('button', { name: 'Thao tác khác' }).click()
  await pay.getByRole('menuitem', { name: 'Bỏ giá trị riêng' }).click()
  await pay.getByRole('dialog').getByRole('button', { name: 'Gửi duyệt' }).click()
  await expect(waiting(pay)).toContainText('Theo bộ quy định')
  await boss.reload()
  await approve()
  await expect(version(boss)).toHaveCount(0)
})
