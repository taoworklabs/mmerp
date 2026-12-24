import type { Meta, StoryObj } from '@storybook/react-vite'
import { Anchor } from '../../primitives/typography/Anchor.tsx'
import { Avatar } from '../../primitives/data-display/Avatar.tsx'
import { Lozenge } from '../../primitives/feedback/Lozenge.tsx'
import { Stack } from '../../primitives/layout/Stack.tsx'
import { RecordLink } from './RecordLink.tsx'

const meta: Meta<typeof RecordLink> = {
  title: 'Blocks/RecordLink',
  component: RecordLink,
  decorators: [
    (Story) => (
      <div style={{ width: 340 }}>
        <Story />
      </div>
    ),
  ],
  parameters: {
    docs: {
      description: {
        component:
          "One other record beside a record's own values: a relation (its manager, its partner) or a recent related record. Title and badge on the first line, meta and value on the second. A span, so it may be a field's value.",
      },
    },
  },
}

export default meta

type Story = StoryObj<typeof RecordLink>

export const Person: Story = {
  args: {
    leading: <Avatar size={26} accent="teal" alt="Trần Thị Bình">TB</Avatar>,
    title: <Anchor href="#">Trần Thị Bình</Anchor>,
    meta: 'NV0002 · Phòng Kế toán',
  },
}

export const Document: Story = {
  args: {
    title: <Anchor href="#">DH-2026-00012</Anchor>,
    badge: <Lozenge tone="success">Đã ghi sổ</Lozenge>,
    meta: '15/12/2026',
    value: '12.000.000 ₫',
  },
}

export const List: Story = {
  render: () => (
    <Stack gap="sm">
      <RecordLink title={<Anchor href="#">DH-2026-00012</Anchor>} badge={<Lozenge tone="success">Đã ghi sổ</Lozenge>} meta="15/12/2026" value="12.000.000 ₫" />
      <RecordLink title={<Anchor href="#">DH-2026-00009</Anchor>} badge={<Lozenge tone="neutral">Nháp</Lozenge>} meta="02/12/2026" value="3.500.000 ₫" />
    </Stack>
  ),
}
