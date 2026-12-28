import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, within } from 'storybook/test'
import { Lozenge } from './Lozenge.tsx'

const meta: Meta<typeof Lozenge> = {
  title: 'Labels/Lozenge',
  component: Lozenge,
  parameters: {
    docs: {
      description: {
        component: [
          'A state in one to three words.',
          '**Use when** it changes what someone does or how they read the record.',
          '**Avoid** for a count (Badge) or what only sorts a record, which is quiet text.',
          '**Accessibility:** The words carry the meaning; the colour only repeats it.',
        ].join('\n\n'),
      },
    },
  },
}

export default meta

type Story = StoryObj<typeof Lozenge>

export const Primary: Story = {
  args: { tone: 'primary', children: 'Mới' },
}

export const Success: Story = {
  args: { tone: 'success', children: 'Đã duyệt' },
}

export const Warning: Story = {
  args: { tone: 'warning', children: 'Chờ duyệt' },
}

export const Danger: Story = {
  args: { tone: 'danger', children: 'Từ chối' },
}

export const Info: Story = {
  args: { tone: 'info', children: 'Đang xử lý' },
}

export const Discovery: Story = {
  args: { tone: 'discovery', children: 'Đề xuất' },
}

export const Gray: Story = {
  args: { tone: 'neutral', children: 'Đã hủy' },
}

export const Filled: Story = {
  args: { variant: 'filled', children: 'Đã ghi sổ' },
}

export const Outline: Story = {
  args: { variant: 'outline', children: 'Bản nháp' },
}

const longStatus = 'Chờ trưởng phòng Kinh doanh, kế toán trưởng và giám đốc chi nhánh phê duyệt điều chỉnh đơn giá'

export const Long: Story = {
  args: { children: longStatus },
  render: (args) => (
    <div style={{ width: 120 }}>
      <Lozenge {...args} />
    </div>
  ),
  play: async ({ canvasElement }) => {
    const lozenge = within(canvasElement).getByText(longStatus)
    expect(getComputedStyle(lozenge).textOverflow).toBe('ellipsis')
    expect(lozenge.scrollWidth).toBeGreaterThan(lozenge.clientWidth)
  },
}
