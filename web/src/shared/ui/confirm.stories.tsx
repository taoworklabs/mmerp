import { Button, Group } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { useConfirm } from './confirm'

// Ask is a button that asks before deleting.
function Ask() {
  const [ask, dialog] = useConfirm()
  return (
    <Group>
      <Button variant="default" onClick={() => void ask({ title: 'Hỏi xác nhận', message: 'Xóa bản ghi mẫu này?', confirmLabel: 'Xóa', danger: true })}>
        Hỏi xác nhận
      </Button>
      {dialog}
    </Group>
  )
}

const meta = {
  title: 'App/UI/useConfirm',
  component: Ask,
  parameters: {
    docs: {
      description: {
        component:
          'A confirmation dialog; its confirm button repeats the exact verb.\n\n**Use when** before deleting, cancelling or any step the server cannot undo.\n\n**Avoid** undoable changes: apply and offer Undo; needs input: use FormModal.\n\n**Don\'t** label the confirm button "Yes" or "OK": users must reread the question.',
      },
    },
  },
} satisfies Meta<typeof Ask>

export default meta
type Story = StoryObj<typeof meta>

// The dialog opens on its confirm button, which says Xóa; Quay lại closes it.
export const Default: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(page.getByRole('button', { name: 'Hỏi xác nhận' }))
    const dialog = await page.findByRole('dialog', { name: 'Hỏi xác nhận' })
    await expect(within(dialog).getByText('Xóa bản ghi mẫu này?')).toBeVisible()
    await waitFor(() => expect(within(dialog).getByRole('button', { name: 'Xóa' })).toHaveFocus())
    await userEvent.click(within(dialog).getByRole('button', { name: 'Quay lại' }))
    await waitFor(() => expect(page.queryByRole('dialog')).toBeNull())
  },
}
