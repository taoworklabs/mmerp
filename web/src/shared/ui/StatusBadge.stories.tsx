import { Group } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconCalendarEvent } from '@tabler/icons-react'
import { StatusBadge } from './StatusBadge'

const meta: Meta<typeof StatusBadge> = {
  title: 'App/UI/StatusBadge',
  component: StatusBadge,
  args: { tone: 'success', children: 'Đang làm' },
  parameters: {
    docs: {
      description: {
        component: [
          "A record's status badge, coloured by meaning, always naming the status.",
          "**Use when** a module's own status or progress.",
          "**Avoid** a document's status: use DocumentStatus.",
          "**Don't** pick a tone that does not match the meaning: green for a neutral status.",
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof StatusBadge>

export const Default: Story = {}

export const WithIcon: Story = { args: { tone: 'warning', icon: IconCalendarEvent, children: 'Làm đến 31/12/2026' } }

// Every tone, each for one meaning: a record's state or progress.
export const Tones: Story = {
  render: () => (
    <Group>
      <StatusBadge tone="success">Đang làm</StatusBadge>
      <StatusBadge tone="neutral">Đã nghỉ</StatusBadge>
      <StatusBadge tone="info">Thông tin</StatusBadge>
      <StatusBadge tone="warning">Sắp hết hạn</StatusBadge>
      <StatusBadge tone="danger">Bị khóa</StatusBadge>
    </Group>
  ),
}
