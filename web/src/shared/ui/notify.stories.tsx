import { Button, Group } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { notifyError, notifySuccess, notifyUndo } from './notify'

// Raise has a button that raises the real toast.
function Raise({ show }: { show: () => void }) {
  return (
    <Group>
      <Button variant="default" onClick={show}>
        Hiện thông báo
      </Button>
    </Group>
  )
}

const meta = {
  title: 'App/UI/notify',
  component: Raise,
  parameters: {
    docs: {
      description: {
        component:
          'A short toast about something that happened: success, a background failure, undo.\n\n**Use when** reporting an action\'s outcome.\n\n**Avoid** asking the user, or an open form\'s error: put it beside its cause.',
      },
    },
  },
} satisfies Meta<typeof Raise>

export default meta
type Story = StoryObj<typeof meta>

const raise = async (canvasElement: HTMLElement) => {
  await userEvent.click(within(canvasElement).getByRole('button', { name: 'Hiện thông báo' }))
  return within(canvasElement.ownerDocument.body)
}

// notifySuccess, after a save: gone after 3 seconds.
export const Success: Story = {
  args: { show: () => notifySuccess('Đã lưu.') },
  play: async ({ canvasElement }) => {
    const page = await raise(canvasElement)
    await waitFor(() => expect(page.getByText('Đã lưu.')).toBeVisible())
  },
}

// notifyError: a background job failed while the user was elsewhere; it stays until closed.
export const Error: Story = {
  args: { show: () => notifyError('Tính lương thất bại. Mở bảng lương để xem lý do.') },
  play: async ({ canvasElement }) => {
    const page = await raise(canvasElement)
    await waitFor(() => expect(page.getByText('Tính lương thất bại. Mở bảng lương để xem lý do.')).toBeVisible())
  },
}

// notifyUndo: a reversible change already applied, with Hoàn tác for 5 seconds.
export const Undo: Story = {
  args: { show: () => notifyUndo('Đã ngừng dùng mặt hàng.', 'Hoàn tác', () => notifySuccess('Đã hoàn tác.')) },
  play: async ({ canvasElement }) => {
    const page = await raise(canvasElement)
    await waitFor(() => expect(page.getByText('Đã ngừng dùng mặt hàng.')).toBeVisible())
    await userEvent.click(page.getByRole('button', { name: 'Hoàn tác' }))
    await waitFor(() => expect(page.getByText('Đã hoàn tác.')).toBeVisible())
  },
}
