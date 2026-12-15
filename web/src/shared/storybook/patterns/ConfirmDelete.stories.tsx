import { Group, Stack, Text } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconDownload, IconTrash } from '@tabler/icons-react'
import { expect, userEvent, within } from 'storybook/test'
import { ApiError } from '@/shared/api/error'
import { rows } from '@/shared/storybook/samples'
import { MenuAction } from '@/shared/ui/MenuAction'
import { MoreActions } from '@/shared/ui/MoreActions'
import { Notice } from '@/shared/ui/Notice'
import { useAction } from '@/shared/ui/useAction'

// ConfirmDelete's delete always fails, as if offline, to show the error staying by the region.
function ConfirmDelete() {
  const { run, error, dialog } = useAction()
  const remove = () =>
    void run(
      async () => {
        throw new ApiError(503, 'network_error')
      },
      { confirm: { title: 'Hỏi xác nhận', message: 'Xóa bản ghi mẫu này?', confirmLabel: 'Xóa', danger: true } },
    )
  return (
    <Stack gap="md">
      <Group justify="space-between">
        <Text size="sm">{`${rows[0]!.code} · ${rows[0]!.name}`}</Text>
        <MoreActions>
          <MenuAction icon={IconDownload} onClick={() => {}}>
            Xuất Excel
          </MenuAction>
          <MenuAction icon={IconTrash} danger onClick={remove}>
            Xóa
          </MenuAction>
        </MoreActions>
      </Group>
      {error && <Notice tone="danger">{error}</Notice>}
      {dialog}
    </Stack>
  )
}

const meta = {
  title: 'App/Patterns/ConfirmDelete',
  component: ConfirmDelete,
  parameters: {
    docs: {
      description: {
        component: [
          'A destructive action: last in the menu, confirmed with its exact verb, its error kept by the region.',
          '**Use when** deleting, cancelling or anything that cannot be undone.',
          '**Avoid** undoable changes: apply and offer Undo.',
          '**Do** the confirm button repeats the exact verb: "Cancel document".',
          "**Don't** ask to confirm something undoable: apply it and offer Undo.",
          '**Built from** MoreActions, useAction, useConfirm, Notice.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta<typeof ConfirmDelete>

export default meta
type Story = StoryObj<typeof meta>

// Xóa asks first, its button repeating the verb; the failure then shows beside the record.
export const Default: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(page.getByRole('button', { name: 'Thao tác khác' }))
    await userEvent.click(await page.findByRole('menuitem', { name: 'Xóa' }))
    const confirm = await page.findByRole('dialog', { name: 'Hỏi xác nhận' })
    await expect(within(confirm).getByText('Xóa bản ghi mẫu này?')).toBeVisible()
    await userEvent.click(within(confirm).getByRole('button', { name: 'Xóa' }))
    await expect(await page.findByText('Không kết nối được tới máy chủ. Kiểm tra mạng rồi thử lại.')).toBeVisible()
  },
}
