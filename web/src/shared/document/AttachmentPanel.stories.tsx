import { Panel } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { sample, SampleDocument } from '@/shared/storybook/document'
import { useAttachmentSection } from './AttachmentPanel'

// Attachments puts the section in a panel, as a document page's side column does.
function Attachments({ docType, id }: { docType: string; id: number }) {
  const section = useAttachmentSection(docType, id)
  return <Panel title={section.title}>{section.content}</Panel>
}

const meta = {
  title: 'App/Document/AttachmentPanel',
  component: Attachments,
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
          "A record's attachments: upload, download, delete.\n\n**Use when** a record or document that carries papers.\n\n**Avoid** importing data from a file: use ImportDialog.",
      },
    },
  },
} satisfies Meta<typeof Attachments>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}
