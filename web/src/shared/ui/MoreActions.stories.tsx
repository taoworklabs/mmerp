import { Button, Group, Menu } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconDownload, IconPencil, IconTrash } from '@tabler/icons-react'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { MenuAction } from './MenuAction'
import { MoreActions } from './MoreActions'

// The destructive action goes last, after a divider, so it is not hit by mistake.
function Items() {
  return (
    <>
      <MenuAction icon={IconDownload} onClick={() => {}}>
        Xuất Excel
      </MenuAction>
      <MenuAction icon={IconPencil} onClick={() => {}}>
        Sửa
      </MenuAction>
      <Menu.Separator />
      <MenuAction icon={IconTrash} danger onClick={() => {}}>
        Xóa
      </MenuAction>
    </>
  )
}

const meta = {
  title: 'App/UI/MoreActions',
  component: MoreActions,
  args: { children: <Items /> },
  parameters: {
    docs: {
      description: {
        component:
          'The "…" button holding actions not worth a button; destructive ones go last.\n\n**Use when** the page header beyond three buttons, or a row end with two or more actions.\n\n**Avoid** the primary action: always a visible button.\n\n**Don\'t** put a destructive action first in the menu: easy to hit by mistake; put it last, after a divider.',
      },
    },
  },
} satisfies Meta<typeof MoreActions>

export default meta
type Story = StoryObj<typeof meta>

// In a page header, between the secondary and the primary button.
export const Page: Story = {
  args: { place: 'page' },
  render: (args) => (
    <Group gap="xs">
      <Button variant="default">Hủy</Button>
      <MoreActions {...args} />
      <Button>Lưu</Button>
    </Group>
  ),
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(page.getByRole('button', { name: 'Thao tác khác' }))
    const items = await page.findAllByRole('menuitem')
    await expect(items.map((i) => i.textContent)).toEqual(['Xuất Excel', 'Sửa', 'Xóa'])
  },
}

// At the end of a row: quiet.
export const Row: Story = {
  args: { place: 'row' },
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(page.getByRole('button', { name: 'Thao tác khác' }))
    await waitFor(() => expect(page.getByRole('menuitem', { name: 'Xóa' })).toBeVisible())
  },
}
