import { Group } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconCalendarEvent } from '@tabler/icons-react'
import { StatusLozenge } from './StatusLozenge'

const meta: Meta<typeof StatusLozenge> = {
  title: 'App/UI/StatusLozenge',
  component: StatusLozenge,
  args: { tone: 'success', children: 'Đang làm' },
  parameters: {
    docs: {
      description: {
        component: [
          "A record's status lozenge, coloured by meaning, always naming the status.",
          "**Use when** a module's own status or progress.",
          "**Avoid** a document's status: use DocumentStatus.",
          "**Don't** pick a tone that does not match the meaning: green for a neutral status.",
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof StatusLozenge>

export const Default: Story = {}

export const WithIcon: Story = { args: { tone: 'warning', icon: IconCalendarEvent, children: 'Làm đến 31/12/2026' } }

// Every tone, each for one meaning: a record's state or progress.
export const Tones: Story = {
  render: () => (
    <Group>
      <StatusLozenge tone="success">Đang làm</StatusLozenge>
      <StatusLozenge tone="neutral">Đã nghỉ</StatusLozenge>
      <StatusLozenge tone="info">Thông tin</StatusLozenge>
      <StatusLozenge tone="warning">Sắp hết hạn</StatusLozenge>
      <StatusLozenge tone="danger">Bị khóa</StatusLozenge>
    </Group>
  ),
}
