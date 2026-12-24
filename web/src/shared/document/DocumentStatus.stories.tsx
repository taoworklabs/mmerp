import { Group } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { DocumentStatus, type DocStatus } from './DocumentStatus'

const statuses: DocStatus[] = ['draft', 'pending_approval', 'posted', 'cancelled']

const meta = {
  title: 'App/Document/DocumentStatus',
  component: DocumentStatus,
  // A type with no labels of its own falls back to the shared ones.
  args: { docType: 'shared', status: 'draft' },
  parameters: {
    docs: {
      description: {
        component:
          "The lozenge of each document status, fixed colours: draft, pending, posted, cancelled.\n\n**Use when** a text names a status. A document's own status is `DocumentState`, which also says whether it waits for the viewer.\n\n**Avoid** a module's own progress (delivery, payment): use StatusLozenge.",
      },
    },
  },
} satisfies Meta<typeof DocumentStatus>

export default meta
type Story = StoryObj<typeof meta>

export const All: Story = {
  render: ({ docType }) => (
    <Group>
      {statuses.map((s) => (
        <DocumentStatus key={s} docType={docType} status={s} />
      ))}
    </Group>
  ),
}
