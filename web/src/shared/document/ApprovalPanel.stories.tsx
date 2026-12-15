import type { Meta, StoryObj } from '@storybook/react-vite'
import { sample, SampleDocument } from '@/shared/storybook/document'
import { ApprovalPanel } from './ApprovalPanel'

const meta = {
  title: 'App/Document/ApprovalPanel',
  component: ApprovalPanel,
  args: { docType: sample.type, id: sample.id },
  decorators: [
    (Story) => (
      <SampleDocument>
        <Story />
      </SampleDocument>
    ),
  ],
  parameters: {
    docs: {
      description: {
        component:
          'Who approves a document and which step it is at, with approve or reject for whoever is next.\n\n**Use when** the side column of a document page with approval.\n\n**Avoid** records without a lifecycle: there is nothing to approve.',
      },
    },
  },
} satisfies Meta<typeof ApprovalPanel>

export default meta
type Story = StoryObj<typeof meta>

// A decided first step, then two parallel steps the viewer may vote on, one of them overdue.
export const Default: Story = {}
