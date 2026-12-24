import type { Meta, StoryObj } from '@storybook/react-vite'
import type { UseQueryResult } from '@tanstack/react-query'
import { sample } from '@/shared/storybook/document'
import { DocumentPreview } from './DocumentPreview'
import type { DocStatus } from './DocumentStatus'

// A leave request as an inbox or side panel previews it; the note is left out when empty.
type Leave = { id: number; status: DocStatus; employee: string; period: string; note: string }
const leave = { isPending: false, isError: false, data: { id: 1, status: 'pending_approval', employee: 'NV001 · Nguyễn Văn An', period: '12/10/2026 – 16/10/2026', note: '' } } as UseQueryResult<Leave>

function LeavePreview() {
  return <DocumentPreview docType={sample.type} query={leave} rows={(d) => [['Nhân viên', d.employee], ['Thời gian nghỉ', d.period], d.note && ['Ghi chú', d.note]]} />
}

const meta = {
  title: 'App/Document/DocumentPreview',
  component: LeavePreview,
  parameters: {
    docs: {
      description: {
        component:
          'A document at a glance: status and a few key values, in an inbox or side panel.\n\n**Use when** previewing a document without leaving the list.\n\n**Avoid** the full view or editing: open the document page.',
      },
    },
  },
} satisfies Meta<typeof LeavePreview>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}
