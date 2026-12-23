import { Group } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { DotLabel } from './DotLabel'

const meta = {
  title: 'App/UI/DotLabel',
  component: DotLabel,
  args: { tone: 'success', children: 'Đang làm' },
  parameters: {
    docs: {
      description: {
        component: [
          'A state as a coloured dot and its name.',
          '**Use when** a table says a state that asks nothing of anyone; `defineState` picks it by itself.',
          '**Avoid** where someone must act or something is wrong: that is a StatusBadge.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta<typeof DotLabel>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}

export const Tones: Story = {
  render: () => (
    <Group>
      <DotLabel tone="success">Đang làm</DotLabel>
      <DotLabel tone="neutral">Đã nghỉ việc</DotLabel>
      <DotLabel tone="warning">Chờ duyệt</DotLabel>
      <DotLabel tone="danger">Đã hủy</DotLabel>
      <DotLabel tone="info">Đang gửi</DotLabel>
    </Group>
  ),
}
