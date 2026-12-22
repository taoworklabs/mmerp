import type { Meta, StoryObj } from '@storybook/react-vite'
import { Navigate, Route, Routes } from 'react-router'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { approvalRule } from '@/shared/storybook/api'
import { ApprovalRules } from './ApprovalRules'

const meta = {
  title: 'App/Document/ApprovalRules',
  component: ApprovalRules,
  args: { product: 'hrm', basePath: '/rules' },
  // Opens on the editor of the sample rule, where an area would mount it.
  render: (args) => (
    <Routes>
      <Route index element={<Navigate to="/rules/hrm.leave_request" replace />} />
      <Route path="rules/*" element={<ApprovalRules {...args} />} />
    </Routes>
  ),
  beforeEach: () => approvalRule.reset(),
  // Wide enough for the panel to sit beside the diagram.
  globals: { viewport: { value: 'desktop' } },
  parameters: {
    docs: {
      description: {
        component:
          'Lists a product’s approval rules and edits one as a diagram, with a panel for the box that is selected.\n\n**Use when** an area lets its administrators set who approves its documents.\n\n**Avoid** showing the progress of one document: that is ApprovalPanel.',
      },
    },
  },
} satisfies Meta<typeof ApprovalRules>

export default meta
type Story = StoryObj<typeof meta>

const manager = 'Bước duyệt: Quản lý trực tiếp'

// editor finds things in the page: popups render outside the canvas.
function editor(canvasElement: HTMLElement) {
  const page = within(canvasElement.ownerDocument.body)
  const panel = () => within(page.getByRole('complementary', { name: 'Sửa quy trình' }))
  return {
    page,
    panel,
    box: (name: string) => page.findByRole('button', { name }),
    due: () => panel().getByRole('textbox', { name: /^Hạn duyệt \(giờ\)/ }),
    async pick(field: RegExp, option: string | RegExp) {
      await userEvent.click(panel().getByRole('combobox', { name: field }))
      await userEvent.click(await page.findByRole('option', { name: option }))
    },
    // insert adds a step at the first or the last + of the diagram.
    async insert(at: 0 | -1) {
      const plus = await page.findAllByRole('button', { name: 'Thêm vào đây' })
      await userEvent.click(plus.at(at)!)
      await userEvent.click(await page.findByRole('menuitem', { name: /^Bước duyệt/ }))
    },
  }
}

export const Default: Story = {}

export const InsertStep: Story = {
  play: async ({ canvasElement }) => {
    const { page, panel, insert } = editor(canvasElement)
    await insert(0)
    await waitFor(() => expect(panel().getByRole('combobox', { name: /^Ai duyệt/ })).toHaveFocus())
    await expect(await page.findByText('Có thay đổi chưa lưu')).toBeVisible()
    await userEvent.click(page.getByRole('link', { name: 'Quy trình duyệt' }))
    await expect(await page.findByRole('dialog', { name: 'Rời trang?' })).toBeInTheDocument()
  },
}

export const MoveAndDeleteStep: Story = {
  play: async ({ canvasElement }) => {
    const { page, panel, box, insert, pick } = editor(canvasElement)
    await insert(-1)
    await pick(/^Ai duyệt/, 'Người có vai trò, tại đơn vị của chứng từ')
    await pick(/^Vai trò/, 'Nhân sự')
    await userEvent.click(panel().getByRole('button', { name: 'Chuyển lên' }))
    const step = await box('Bước duyệt: Nhân sự')
    await expect(step).toHaveAttribute('aria-pressed', 'true')
    // The panel opens afresh on the moved step and fills in a moment later.
    await waitFor(() => expect(panel().getByRole('combobox', { name: /^Vai trò/ })).toHaveValue('Nhân sự'))
    // It now comes before the split.
    await expect(page.getAllByRole('button', { name: /^(Bước duyệt|Tùy trường hợp)/ })[0]).toBe(step)
    await userEvent.click(panel().getByRole('button', { name: 'Xóa bước' }))
    await expect(page.queryByRole('button', { name: 'Bước duyệt: Nhân sự' })).not.toBeInTheDocument()
    await expect(panel().getByText(/^Bấm vào một ô trên sơ đồ để sửa/)).toBeVisible()
  },
}

export const TabbingKeepsSelection: Story = {
  play: async ({ canvasElement }) => {
    const { panel, box } = editor(canvasElement)
    const split = await box('Cùng lúc')
    await userEvent.click(split)
    for (let i = 0; i < 4; i++) await userEvent.tab()
    await expect(split).not.toHaveFocus()
    await expect(split).toHaveAttribute('aria-pressed', 'true')
    await expect(panel().getByRole('button', { name: 'Thêm nhánh' })).toBeVisible()
  },
}

export const ClearedDueTimeSaves: Story = {
  play: async ({ canvasElement }) => {
    const { page, box, due } = editor(canvasElement)
    const save = async (hours: number | undefined) => {
      await userEvent.click(page.getByRole('button', { name: 'Lưu' }))
      await waitFor(() => expect(approvalRule.current.rule?.flow[0]?.split?.otherwise?.[0]?.step?.due_hours).toBe(hours))
    }
    const step = await box(manager)
    await userEvent.click(step)
    await userEvent.type(due(), '8')
    await save(8)
    await userEvent.clear(due())
    await expect(step).not.toHaveAttribute('aria-invalid', 'true')
    await save(undefined)
  },
}

// Fewer users than approvals asked for is a problem, so the count stays on screen to be fixed.
export const TooFewUsers: Story = {
  play: async ({ canvasElement }) => {
    const { page, panel, box, pick } = editor(canvasElement)
    const step = await box(manager)
    const approvals = () => panel().getByRole('textbox', { name: /^Cần bao nhiêu người đồng ý/ })
    await userEvent.click(step)
    await userEvent.clear(approvals())
    await userEvent.type(approvals(), '2')
    await pick(/^Ai duyệt/, 'Những người cụ thể')
    await pick(/^Người duyệt/, 'Trần Thị Bình (binh.tran)')
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(page.queryByRole('listbox')).not.toBeInTheDocument())
    await expect(step).toHaveAttribute('aria-invalid', 'true')
    await userEvent.clear(approvals())
    await userEvent.type(approvals(), '1')
    await waitFor(() => expect(step).not.toHaveAttribute('aria-invalid', 'true'))
  },
}

export const DiscardResetsPanel: Story = {
  play: async ({ canvasElement }) => {
    const { page, panel, box, due } = editor(canvasElement)
    const advanced = () => panel().getByRole('button', { name: 'Nâng cao' })
    await userEvent.click(await box(manager))
    await userEvent.click(advanced())
    await expect(advanced()).toHaveAttribute('aria-expanded', 'true')
    await userEvent.type(due(), '8')
    await userEvent.click(await page.findByRole('button', { name: 'Bỏ thay đổi' }))
    const dialog = await page.findByRole('dialog')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Bỏ thay đổi' }))
    await waitFor(() => expect(page.queryByRole('dialog')).not.toBeInTheDocument())
    await expect(due()).toHaveValue('')
    await expect(advanced()).toHaveAttribute('aria-expanded', 'false')
  },
}

export const NarrowScreen: Story = {
  globals: { viewport: { value: 'tablet' } },
  play: async ({ canvasElement }) => {
    const { page, box } = editor(canvasElement)
    await userEvent.click(await box(manager))
    const drawer = await page.findByRole('dialog', { name: 'Sửa quy trình' })
    await userEvent.type(within(drawer).getByRole('textbox', { name: /^Hạn duyệt \(giờ\)/ }), '8')
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(page.queryByRole('dialog')).not.toBeInTheDocument())
    // Focus coming back to the box must not open it again.
    await new Promise((done) => setTimeout(done, 500))
    await expect(page.queryByRole('dialog')).not.toBeInTheDocument()
    await userEvent.click(page.getByRole('button', { name: 'Lưu' }))
    await waitFor(() => expect(approvalRule.current.rule?.flow[0]?.split?.otherwise?.[0]?.step?.due_hours).toBe(8))
    // The box says so to a screen reader too.
    await expect(page.getByRole('button', { name: /^Bước duyệt: Quản lý trực tiếp .*8/ })).toBeInTheDocument()
  },
}
