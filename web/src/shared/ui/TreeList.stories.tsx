import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, within } from 'storybook/test'
import { OrgUnitName } from './OrgUnitName'
import { TreeList, type TreeNode } from './TreeList'

const meta: Meta<typeof TreeList> = {
  title: 'App/UI/TreeList',
  component: TreeList,
  parameters: {
    docs: {
      description: {
        component: [
          'A hierarchy like an org chart: collapsible branches, lines back to the parent.',
          '**Use when** data with parents and children over several levels.',
          '**Avoid** a flat list: use DataTable with row groups.',
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof TreeList>

type Unit = { kind: 'company' | 'branch' | 'department'; name: string }

const nodes: TreeNode<Unit>[] = [
  {
    key: 1,
    item: { kind: 'company', name: 'Công ty CP Demo' },
    children: [
      { key: 2, item: { kind: 'department', name: 'Kế toán' }, children: [] },
      { key: 3, item: { kind: 'branch', name: 'Chi nhánh Hà Nội' }, children: [{ key: 4, item: { kind: 'department', name: 'Kinh doanh' }, children: [] }] },
    ],
  },
]

// An org chart; folding a branch hides its units and says how many.
export const Default: Story = {
  render: () => <TreeList label="Cây phân cấp" nodes={nodes} render={(unit) => <OrgUnitName unit={unit} />} meta={() => 'Meta'} toggleLabel={(unit) => unit.name} />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const branch = canvas.getByRole('button', { name: 'Chi nhánh Hà Nội' })
    await userEvent.click(branch)
    await expect(branch).toHaveAttribute('aria-expanded', 'false')
    await expect(canvas.queryByText('Kinh doanh')).not.toBeInTheDocument()
  },
}
