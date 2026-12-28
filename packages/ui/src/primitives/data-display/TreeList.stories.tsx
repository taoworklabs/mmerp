import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, within } from 'storybook/test'
import { TreeList, type TreeListProps, type TreeNode } from './TreeList.tsx'

type Account = { code: string; name: string }

const nodes: TreeNode<Account>[] = [
  {
    key: '111',
    item: { code: '111', name: 'Tiền mặt' },
    children: [
      { key: '1111', item: { code: '1111', name: 'Tiền Việt Nam' }, children: [] },
      { key: '1112', item: { code: '1112', name: 'Ngoại tệ' }, children: [] },
    ],
  },
  { key: '112', item: { code: '112', name: 'Tiền gửi ngân hàng' }, children: [] },
]

const meta: Meta<TreeListProps<Account>> = {
  title: 'Text and data/TreeList',
  component: TreeList,
  args: {
    label: 'Hệ thống tài khoản',
    nodes,
    render: (a) => `${a.code} · ${a.name}`,
    meta: () => 'Tài sản',
    toggleLabel: (a, folded) => `${folded ? 'Mở' : 'Gập'} ${a.name}`,
    hiddenLabel: (count) => `${count} mục con`,
  },
}

export default meta

type Story = StoryObj<TreeListProps<Account>>

export const Default: Story = {}

export const Folding: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    await userEvent.click(canvas.getByRole('button', { name: 'Gập Tiền mặt' }))
    await expect(canvas.getByRole('button', { name: 'Mở Tiền mặt' })).toHaveAttribute('aria-expanded', 'false')
    await expect(canvas.queryByText('1111 · Tiền Việt Nam')).not.toBeInTheDocument()
    await expect(canvas.getByText('2 mục con')).toBeInTheDocument()
  },
}
