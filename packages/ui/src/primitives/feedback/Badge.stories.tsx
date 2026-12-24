import type { Meta, StoryObj } from '@storybook/react-vite'
import { Group } from '../layout/Group.tsx'
import { Badge } from './Badge.tsx'

const meta: Meta<typeof Badge> = {
  title: 'Feedback/Badge',
  component: Badge,
  args: { tone: 'danger', children: 2, 'aria-label': '2 trường còn lỗi' },
}

export default meta

type Story = StoryObj<typeof Badge>

export const Default: Story = {}

export const Counts: Story = {
  render: () => (
    <Group gap="xs">
      <Badge>{3}</Badge>
      <Badge tone="info">{12}</Badge>
      <Badge tone="danger">{128}</Badge>
    </Group>
  ),
}
