import type { Meta, StoryObj } from '@storybook/react-vite'
import { Group } from '../layout/Group.tsx'
import { Badge } from './Badge.tsx'

const meta: Meta<typeof Badge> = {
  title: 'Labels/Badge',
  component: Badge,
  parameters: {
    docs: {
      description: {
        component: [
          'A count beside what it counts.',
          '**Use when** a number: fields still to fix, unread items.',
          '**Avoid** for a state in words (Lozenge) or a count on the corner of an icon (Indicator).',
          '**Accessibility:** Give an `aria-label` that says what is counted.',
        ].join('\n\n'),
      },
    },
  },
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
