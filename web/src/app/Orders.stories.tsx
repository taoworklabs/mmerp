import type { Meta, StoryObj } from '@storybook/react-vite'
import { lazy, Suspense } from 'react'
import { Route, Routes } from 'react-router'
import { expect, userEvent, within } from 'storybook/test'
import { sales } from '@/sales'
import { MeProvider } from '@/shared/auth/me'
import { answering, me } from '@/shared/storybook/api'
import { inbox, ordersApi } from '@/shared/storybook/orders'
import { AppLayout } from './AppLayout'

const Sales = lazy(sales.routes!)
const seller = {
  ...me,
  name: 'Trần Thị Mỹ Duyên',
  products: ['sales'],
  permissions: { sales: ['customer.view', 'quote.view', 'order.view', 'order.edit'].map((p) => `sales.${p}`) },
}

// The order list and an order's page themselves, in the app's shell.
function Orders() {
  return (
    <MeProvider me={seller}>
      <Suspense>
        <Routes>
          <Route element={<AppLayout areas={[sales]} />}>
            <Route path="sales/*" element={<Sales />} />
          </Route>
        </Routes>
      </Suspense>
    </MeProvider>
  )
}

// The first story of a run loads the whole app, longer than a query waits by default.
const loading = { timeout: 10_000 }

const meta = {
  title: 'App/Pages/Orders',
  component: Orders,
  // The window the pages must fit; the toolbar has the others.
  globals: { viewport: { value: 'w1280' } },
  parameters: {
    layout: 'fullscreen',
    url: '/sales/orders',
    a11y: { config: { rules: [{ id: 'aria-hidden-focus', selector: '[aria-hidden="true"]:not([data-base-ui-focus-guard])' }, { id: 'label-content-name-mismatch', selector: 'button:not([aria-haspopup="menu"])' }] } },
    docs: { description: { component: 'Sales orders as they are in the app: filter the list, open an order, go back.' } },
  },
  beforeEach: answering(ordersApi(inbox)),
} satisfies Meta<typeof Orders>

export default meta
type Story = StoryObj<typeof meta>

export const List: Story = {
  name: 'Danh sách đơn bán hàng',
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await expect(await page.findByText('Chờ bạn duyệt', {}, loading)).toBeVisible()
    await expect(page.getByText('Chờ bạn duyệt hủy')).toBeVisible()
    await expect(page.getByText('Không cần')).toBeVisible()
  },
}

export const Detail: Story = {
  name: 'Trang một đơn',
  parameters: { url: '/sales/orders/8' },
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await expect(await page.findByRole('heading', { name: 'DH-2026-00139' }, loading)).toBeVisible()
    await expect(page.getByText('Giao hàng:')).toBeVisible()
  },
}

export const Phone: Story = { name: 'Trên điện thoại', globals: { viewport: { value: 'mobile' } } }

// A row opens the order it names.
export const Opens: Story = {
  tags: ['!dev', '!autodocs'],
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await userEvent.click(await page.findByRole('link', { name: 'DH-2026-00139' }, loading))
    await expect(await page.findByRole('heading', { name: 'DH-2026-00139' }, loading)).toBeVisible()
  },
}

// Not knowing whom an order waits for must not make it look like nobody's business.
export const InboxFailed: Story = {
  tags: ['!dev', '!autodocs'],
  beforeEach: () => {
    inbox.fail = true
    return () => {
      inbox.fail = false
    }
  },
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await expect(await page.findAllByText('Chờ duyệt', {}, loading)).toHaveLength(2)
    await expect(page.queryByText('Chờ bạn duyệt')).not.toBeInTheDocument()
  },
}
