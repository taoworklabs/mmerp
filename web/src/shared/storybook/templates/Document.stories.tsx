import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconCalendarEvent } from '@tabler/icons-react'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { defineFields, FieldEditProvider, FieldGroups, kinds, type FieldGroup } from '@/shared/detail'
import { DocumentScreen, type DocStatus } from '@/shared/document'
import { sample, SampleDocument } from '@/shared/storybook/document'

type Leave = { leave_type: string; start_date: string; end_date: string; days: string; reason: string | null }

const leave: Leave = { leave_type: 'Nghỉ ốm', start_date: '2026-03-10', end_date: '2026-03-12', days: '2,5', reason: 'Khám bệnh' }

const f = defineFields<Leave>()

// Waiting for approval, the values are locked: read-only, no pencils.
const groups: FieldGroup<Leave>[] = [
  {
    key: 'leave',
    title: 'Thông tin nghỉ',
    icon: IconCalendarEvent,
    fields: [
      f.field('leave_type', kinds.text(), { label: 'Loại nghỉ phép', access: 'readonly', required: true }),
      f.field('start_date', kinds.date(), { label: 'Từ ngày', access: 'readonly', required: true }),
      f.field('end_date', kinds.date(), { label: 'Đến ngày', access: 'readonly', required: true }),
      f.derived('days', { label: 'Số ngày', value: `${leave.days} ngày` }),
      f.field('reason', kinds.textarea({ maxLength: 1000 }), { label: 'Lý do', access: 'readonly' }),
    ],
  },
]

// LeaveRequest is a document page as an area builds one: DocumentScreen around the document's values,
// its approval, attachments and activity read from the sample document.
function LeaveRequest({ status = 'pending_approval', actions = ['withdraw'] }: { status?: DocStatus; actions?: string[] }) {
  return (
    <SampleDocument>
      <DocumentScreen
        docType={sample.type}
        doc={{ id: sample.id, version: 3, number: 'NP-2026-00001', status, allowed_actions: actions }}
        list={{ label: 'Nghỉ phép', to: '/' }}
        subtitle={['Nguyễn Văn An', 'Kế toán', leave.leave_type]}
        subject="Nguyễn Văn An"
        attachments
      >
        <FieldEditProvider model={leave} save={async () => {}} reload={async () => {}}>
          <FieldGroups groups={groups} />
        </FieldEditProvider>
      </DocumentScreen>
    </SampleDocument>
  )
}

const meta = {
  title: 'App/Templates/Document',
  component: LeaveRequest,
  parameters: {
    layout: 'fullscreen',
    docs: {
      description: {
        component: [
          "A document's page: header, sections, the approval's steps behind the status lozenge, a side column for attachments and activity. It is DocumentScreen, a DetailView with variant \"document\".",
          '**Use when** viewing and editing one document, from draft to posted or cancelled, with its approval.',
          '**Avoid** when the record has no lifecycle: use DetailView as a record page; never split off a separate edit page.',
          '**Built from** DetailView, FieldGroups, LinesTable, DocumentStatus, ApprovalPanel, useAttachmentSection, ActivityFeed.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta<typeof LeaveRequest>

export default meta
type Story = StoryObj<typeof meta>

// The status lozenge opens the sample document's approval steps; the side column lists its files.
export const PendingApproval: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await expect(await page.findByText('giay-kham-benh.pdf')).toBeVisible()
    await userEvent.click(await page.findByRole('button', { name: /^Chờ duyệt/ }))
    // The popover is outside the story's canvas.
    await waitFor(() => expect(within(document.body).getByRole('list', { name: 'Các bước duyệt' })).toBeVisible())
  },
}

// A draft's header keeps Submit in sight; deleting it is in the "…" menu, and asks first.
export const Draft: Story = {
  args: { status: 'draft', actions: ['print', 'delete', 'submit'] },
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await expect(await page.findByRole('button', { name: 'Gửi duyệt' })).toBeVisible()
    await expect(page.queryByRole('button', { name: 'Xóa nháp' })).toBeNull()
    await userEvent.click(page.getByRole('button', { name: 'Thao tác khác' }))
    await userEvent.click(await page.findByRole('menuitem', { name: 'Xóa nháp' }))
    const dialog = await page.findByRole('dialog', { name: 'Xóa nháp' })
    await expect(within(dialog).getByText(/NP-2026-00001/)).toBeVisible()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Quay lại' }))
    await waitFor(() => expect(page.queryByRole('dialog')).toBeNull())
  },
}
