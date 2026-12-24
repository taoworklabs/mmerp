import type { Meta, StoryObj } from '@storybook/react-vite'
import { useForm } from 'react-hook-form'
import { useLocation } from 'react-router'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { submissions } from '@/shared/storybook/api'
import { DateField, Form, FormActions, FormSection, TextField } from '@/shared/ui/form'
import { CreatePage } from './CreatePage'
import { DocumentScreen } from './DocumentScreen'

const docType = 'hrm.leave_request'

function RequestForm({ onCreated }: { onCreated: (id: number) => Promise<void> }) {
  const form = useForm({ defaultValues: { date: '2026-03-10', reason: '' } })
  async function create() {
    if (submissions.lose === 'create') {
      submissions.lose = null
      throw new TypeError('Failed to fetch')
    }
    await onCreated(submissions.draft)
  }
  return (
    <Form form={form} onSubmit={create}>
      <FormSection title="Thông tin nghỉ" compact>
        <DateField name="date" label="Từ ngày" required />
        <TextField name="reason" label="Lý do" required />
      </FormSection>
      <FormActions submitLabel="Tạo bản nháp" cancelTo="/" />
    </Form>
  )
}

// NewRequest is a create page, then the created document's own page, as an area routes them.
function NewRequest({ send }: { send?: 'primary' | 'secondary' }) {
  const { pathname } = useLocation()
  if (pathname === '/created')
    return (
      <DocumentScreen
        docType={docType}
        doc={{ id: submissions.draft, version: 1, number: 'NP-2026-00002', status: 'draft', allowed_actions: ['submit'] }}
        list={{ label: 'Nghỉ phép', to: '/' }}
        subtitle={['Nguyễn Văn An']}
      />
    )
  return (
    <CreatePage
      docType={docType}
      actions={['create']}
      title="Tạo đơn nghỉ phép"
      breadcrumbs={[{ label: 'Nghỉ phép', to: '/' }]}
      description="Tạo bản nháp để kiểm tra lại, hoặc gửi luôn."
      created="Đã tạo bản nháp."
      openAt={() => '/created'}
      send={send}
    >
      {(onCreated) => <RequestForm onCreated={onCreated} />}
    </CreatePage>
  )
}

const meta = {
  title: 'App/Document/CreatePage',
  component: NewRequest,
  parameters: {
    layout: 'fullscreen',
    docs: {
      description: {
        component: [
          "A new document's page: its form, saved as a draft, and where the page offers it (`send`) sent in the same press.",
          '**Use when** creating a document.',
          '**Avoid** `send` where a draft should be read again before it takes effect (a contract, a journal entry).',
        ].join('\n\n'),
      },
    },
  },
  beforeEach: () => submissions.reset(),
} satisfies Meta<typeof NewRequest>

export default meta
type Story = StoryObj<typeof meta>

// Sending is the usual next step, so it is the primary button; it says no one will approve.
export const SendAtOnce: Story = {
  args: { send: 'primary' },
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.type(await page.findByRole('textbox', { name: /^Lý do/ }), 'Khám bệnh')
    await userEvent.click(await page.findByRole('button', { name: 'Tạo và xác nhận' }))
    // A toast is in the page a moment before it starts to fade in.
    const sent = await page.findByText('Đã gửi NP-2026-00002: đã duyệt.')
    await waitFor(() => expect(sent).toBeVisible())
    await expect(submissions.sent).toBe(1)
  },
}

// Enter creates the draft only, even after a press of the send button that a missing field stopped.
export const EnterDrafts: Story = {
  tags: ['!dev', '!autodocs'],
  args: { send: 'secondary' },
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(await page.findByRole('button', { name: 'Tạo và xác nhận' }))
    await expect(await page.findByText('Chưa nhập.')).toBeVisible()
    await userEvent.type(page.getByRole('textbox', { name: /^Lý do/ }), 'Khám bệnh{Enter}')
    await expect(await page.findByRole('heading', { name: 'NP-2026-00002' })).toBeVisible()
    await expect(submissions.sent).toBe(0)
  },
}

// A draft that cannot be sent is kept, and its page says why.
export const NotSent: Story = {
  args: { send: 'primary' },
  play: async ({ canvasElement }) => {
    submissions.refuse = 'no_approver'
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.type(await page.findByRole('textbox', { name: /^Lý do/ }), 'Khám bệnh')
    await userEvent.click(await page.findByRole('button', { name: 'Tạo và xác nhận' }))
    await expect(await page.findByRole('heading', { name: 'NP-2026-00002' })).toBeVisible()
    await expect(await page.findByText(/^Đã tạo bản nháp nhưng chưa gửi được: Không tìm được người duyệt/)).toBeVisible()
  },
}

// The first answer was lost, so trying again may return the draft made then, with its old values: it
// is opened to be checked, never sent.
export const RetryAfterLostCreate: Story = {
  tags: ['!dev', '!autodocs'],
  args: { send: 'primary' },
  play: async ({ canvasElement }) => {
    submissions.lose = 'create'
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.type(await page.findByRole('textbox', { name: /^Lý do/ }), 'Khám bệnh')
    await userEvent.click(await page.findByRole('button', { name: 'Tạo và xác nhận' }))
    await expect(await page.findByText(/^Không kết nối được tới máy chủ/)).toBeVisible()
    await userEvent.click(page.getByRole('button', { name: 'Tạo và xác nhận' }))
    await expect(await page.findByText(/^Lần tạo trước bị mất kết nối/)).toBeVisible()
    await expect(submissions.sent).toBe(0)
  },
}

// The answer to sending was lost: the page must not claim the document was not sent.
export const LostSend: Story = {
  tags: ['!dev', '!autodocs'],
  args: { send: 'primary' },
  play: async ({ canvasElement }) => {
    submissions.lose = 'send'
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.type(await page.findByRole('textbox', { name: /^Lý do/ }), 'Khám bệnh')
    await userEvent.click(await page.findByRole('button', { name: 'Tạo và xác nhận' }))
    await expect(await page.findByText(/^Mất kết nối khi gửi nên chưa rõ kết quả/)).toBeVisible()
    await expect(page.queryByText(/chưa gửi được/)).toBeNull()
  },
}

let answer = () => {}

// The form waits for the send button, so the footer never moves under the pointer.
export const WaitsForTheButtons: Story = {
  tags: ['!dev', '!autodocs'],
  args: { send: 'secondary' },
  beforeEach: () => {
    submissions.ready = new Promise((resolve) => {
      answer = resolve
    })
  },
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await expect(page.queryByRole('button', { name: 'Tạo bản nháp' })).toBeNull()
    answer()
    await expect(await page.findByRole('button', { name: 'Tạo bản nháp' })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Tạo và xác nhận' })).toBeVisible()
  },
}
