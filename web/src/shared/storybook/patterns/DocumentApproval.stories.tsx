import { Group, Panel, RecordColumns, Stack } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { ActivityFeed, ApprovalPanel, DocumentStatus } from '@/shared/document'
import { sample, SampleDocument } from '@/shared/storybook/document'

// DocumentApproval is a document waiting for approval: its status, its activity, and the approval
// steps in the side column, where the viewer votes on the steps open to them.
function DocumentApproval() {
  return (
    <SampleDocument>
      <Stack gap="md">
        <Group>
          <DocumentStatus docType={sample.type} status="pending_approval" />
        </Group>
        <RecordColumns
          main={
            <Panel title="Hoạt động">
              <ActivityFeed docType={sample.type} id={sample.id} recent={5} />
            </Panel>
          }
          side={<ApprovalPanel docType={sample.type} id={sample.id} />}
        />
      </Stack>
    </SampleDocument>
  )
}

const meta = {
  title: 'App/Patterns/DocumentApproval',
  component: DocumentApproval,
  parameters: {
    docs: {
      description: {
        component: [
          'A document moves from draft through pending to posted; approvers see their step in the side column.',
          '**Use when** documents with approval.',
          '**Avoid** records without a lifecycle.',
          '**Built from** DocumentStatus, ApprovalPanel, ActivityFeed, DocumentScreen.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta<typeof DocumentApproval>

export default meta
type Story = StoryObj<typeof meta>

// Two parallel steps are open to the viewer, so each carries its own decision. Rejecting asks for
// the reason first; Quay lại leaves the step undecided.
export const Default: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await expect(await page.findByRole('button', { name: 'Duyệt bước 2' })).toBeVisible()
    await userEvent.click(page.getByRole('button', { name: 'Từ chối bước 3' }))
    const dialog = await page.findByRole('dialog', { name: 'Từ chối duyệt' })
    await userEvent.type(within(dialog).getByRole('textbox', { name: /^Lý do/ }), 'Trùng lịch kiểm kê cuối quý.')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Quay lại' }))
    await waitFor(() => expect(page.queryByRole('dialog', { name: 'Từ chối duyệt' })).not.toBeInTheDocument())
  },
}
