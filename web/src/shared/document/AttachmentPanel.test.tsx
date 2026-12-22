import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderToStaticMarkup } from 'react-dom/server'
import { expect, test, vi } from 'vitest'
import type { AttachmentList } from '@/shared/api/core'
import { useAttachmentSection } from './AttachmentPanel'
import { documentKeys } from './keys'

vi.mock('@/shared/auth/me', () => ({ useMe: () => ({ timezone: 'Asia/Ho_Chi_Minh' }) }))

function Section({ limit }: { limit?: number }) {
  const s = useAttachmentSection('hrm.employee', 7, limit)
  return (
    <div data-blank={s.blank} data-cut={!!s.showAll}>
      {s.content}
    </div>
  )
}

function render(count: number, limit?: number, more: Partial<AttachmentList> = {}) {
  const items = Array.from({ length: count }, (_, i) => ({
    id: i + 1,
    name: `file-${i + 1}.pdf`,
    size: 1000,
    content_type: 'application/pdf',
    uploaded_by_name: 'An',
    uploaded_at: '2026-03-09T08:15:00Z',
    allowed_actions: [],
  }))
  const list: AttachmentList = { hidden: false, max_mb: 20, accept: ['.pdf'], allowed_actions: ['attach'], items, ...more }
  const client = new QueryClient({ defaultOptions: { queries: { staleTime: Infinity } } })
  client.setQueryData(documentKeys.attachments('hrm.employee', 7), list)
  return renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <Section limit={limit} />
    </QueryClientProvider>,
  )
}

test('over the limit only the latest files are listed, with a way to all of them', () => {
  const html = render(7, 5)
  expect(html).toContain('data-cut="true"')
  expect(html).not.toContain('file-2.pdf')
  expect(html).toContain('file-3.pdf')
  expect(html).toContain('file-7.pdf')
})

test('up to the limit, or without one, every file is listed', () => {
  expect(render(5, 5)).toContain('data-cut="false"')
  expect(render(7)).toContain('file-1.pdf')
})

test('the section is blank only when the user can neither see nor add files', () => {
  expect(render(0)).toContain('data-blank="false"')
  expect(render(0, 5, { allowed_actions: [] })).toContain('data-blank="true"')
  expect(render(0, 5, { hidden: true })).toContain('data-blank="true"')
  expect(render(1, 5, { allowed_actions: [] })).toContain('data-blank="false"')
})
