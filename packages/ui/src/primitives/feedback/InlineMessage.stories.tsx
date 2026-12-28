import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, within } from 'storybook/test'
import { Anchor } from '../typography/Anchor.tsx'
import { InlineMessage } from './InlineMessage.tsx'

const meta: Meta<typeof InlineMessage> = {
  title: 'Messaging/InlineMessage',
  component: InlineMessage,
  parameters: {
    docs: {
      description: {
        component: [
          'A line about the one value, cell or button beside it.',
          '**Use when** a figure in a row is incomplete, or a button beside it failed.',
          '**Avoid** for a whole region (Alert) or a field with an `error` of its own.',
          '**Accessibility:** Quiet by default, as a table would read every row; set `announce` for what just happened.',
        ].join('\n\n'),
      },
    },
  },
  args: { tone: 'info', children: 'Áp dụng từ kỳ lương tháng 11.' },
  argTypes: { action: { control: false } },
}

export default meta

type Story = StoryObj<typeof InlineMessage>

export const Info: Story = {}

export const Success: Story = { args: { tone: 'success', children: 'Đã khớp với sổ quỹ.' } }

export const Warning: Story = { args: { tone: 'warning', children: '3 người chưa có dữ liệu để tính.' } }

export const Danger: Story = { args: { tone: 'danger', children: 'Có khoản chưa quyết toán.' } }

export const Small: Story = { args: { tone: 'danger', size: 'xs', children: 'Tệp lớn hơn 20 MB.' } }

export const WithAction: Story = {
  args: { tone: 'danger', children: 'Không tải được.', action: <Anchor render={<button />} type="button" size="sm">Thử lại</Anchor> },
}

export const Wrapping: Story = {
  args: { tone: 'warning', children: 'Hai người làm việc ở hai pháp nhân trong cùng tháng, nên phần giảm trừ còn lại phải kiểm tra bằng tay.' },
  decorators: [(Story) => <div style={{ width: 240 }}><Story /></div>],
}

export const Announced: Story = {
  args: { tone: 'danger', announce: 'alert', children: 'Giờ này đã có.' },
  play: async ({ canvasElement }) => {
    await expect(within(canvasElement).getByRole('alert')).toHaveTextContent('Giờ này đã có.')
  },
}
