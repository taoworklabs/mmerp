import { Stack, Text } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { useRef, useState } from 'react'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { ApiError } from '@/shared/api/error'
import { MoreActions } from '@/shared/ui/MoreActions'
import { Notice } from '@/shared/ui/Notice'
import { useStatusChange } from './useStatusChange'

// Customer is a record whose status the menu changes, saved like the server does: at the version
// sent, which a stale one fails. With `quiet` stopping touches nothing else, so it asks nothing.
function Customer({ quiet = false }: { quiet?: boolean }) {
  const [c, setC] = useState({ active: true, version: 1 })
  // The server's own version, which a write must name.
  const stored = useRef(1)
  const [log, setLog] = useState<string[]>([])
  const status = useStatusChange({
    active: c.active,
    allowed: true,
    change: async (active) => {
      if (c.version !== stored.current) throw new ApiError(409, 'version_conflict')
      stored.current += 1
      setLog((l) => [...l, `${active ? 'kích hoạt' : 'ngừng'} ở bản ${c.version}`])
      setC({ active, version: stored.current })
    },
    deactivate: {
      label: 'Ngừng giao dịch',
      ask: quiet ? undefined : async () => ({ title: 'Ngừng giao dịch với Công ty ABC?', message: '2 báo giá hoặc đơn hàng chưa duyệt sẽ không gửi duyệt được.', confirmLabel: 'Ngừng giao dịch', danger: true }),
      done: 'Đã ngừng giao dịch với Công ty ABC.',
    },
    reactivate: { label: 'Kích hoạt lại', done: 'Đã kích hoạt lại Công ty ABC.' },
  })
  return (
    <Stack gap="md">
      <MoreActions place="page">{status.item}</MoreActions>
      {status.error && <Notice tone="danger">{status.error}</Notice>}
      <Text size="sm">{c.active ? 'Đang giao dịch' : 'Ngừng giao dịch'}</Text>
      <Text size="sm" tone="dimmed">
        {log.join('; ')}
      </Text>
      {status.dialog}
    </Stack>
  )
}

const meta = {
  title: 'App/Detail/useStatusChange',
  component: Customer,
} satisfies Meta<typeof Customer>

export default meta
type Story = StoryObj<typeof meta>

// Stopping asks first, naming what follows; starting again applies at once, and Undo writes again
// at the version the page shows by then.
export const Default: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(page.getByRole('button', { name: 'Thao tác khác' }))
    await userEvent.click(await page.findByRole('menuitem', { name: 'Ngừng giao dịch' }))
    const dialog = await page.findByRole('dialog', { name: 'Ngừng giao dịch với Công ty ABC?' })
    await expect(within(dialog).getByText('2 báo giá hoặc đơn hàng chưa duyệt sẽ không gửi duyệt được.')).toBeVisible()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Ngừng giao dịch' }))
    await waitFor(() => expect(page.getByText('ngừng ở bản 1')).toBeVisible())

    await userEvent.click(page.getByRole('button', { name: 'Thao tác khác' }))
    await userEvent.click(await page.findByRole('menuitem', { name: 'Kích hoạt lại' }))
    await expect(page.queryByRole('dialog')).toBeNull()
    await userEvent.click(await page.findByRole('button', { name: 'Hoàn tác' }))
    await waitFor(() => expect(page.getByText('ngừng ở bản 1; kích hoạt ở bản 2; ngừng ở bản 3')).toBeVisible())
  },
}

// Stopping that touches no other document (retiring an item) applies at once too, with Undo.
export const WithoutAsking: Story = {
  args: { quiet: true },
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(page.getByRole('button', { name: 'Thao tác khác' }))
    await userEvent.click(await page.findByRole('menuitem', { name: 'Ngừng giao dịch' }))
    await expect(page.queryByRole('dialog')).toBeNull()
    await userEvent.click(await page.findByRole('button', { name: 'Hoàn tác' }))
    await waitFor(() => expect(page.getByText('ngừng ở bản 1; kích hoạt ở bản 2')).toBeVisible())
  },
}
