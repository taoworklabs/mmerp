import type { ReactNode } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { beforeEach, expect, test, vi } from 'vitest'
import { DetailView } from './DetailView'

// Base UI loads the kit's own React in this server render: the tabs show only the open one, the
// overview, and a tooltip only its trigger.
vi.mock('@mmerp/ui', async (original) => {
  const kit = await original<typeof import('@mmerp/ui')>()
  const Tabs = Object.assign(({ children }: { children: ReactNode }) => children, {
    List: () => null,
    Tab: () => null,
    Panel: ({ value, children }: { value: string; children: ReactNode }) => (value === 'overview' ? children : null),
  })
  // Marked, to tell whether the values stand beside an aside.
  const RecordColumns = ({ main, side }: { main: ReactNode; side: ReactNode }) => (
    <div data-columns>
      {main}
      {side}
    </div>
  )
  return { ...kit, Tabs, RecordColumns }
})
// The back button's tooltip, which the kit imports from its own file.
vi.mock('../../../../packages/ui/src/primitives/overlay/Tooltip.tsx', () => ({ Tooltip: ({ children }: { children: ReactNode }) => children }))
// The feed and the files read the server; here they only say where they are.
vi.mock('@/shared/document/ActivityFeed', () => ({ ActivityFeed: ({ recent }: { recent?: number }) => <p>{`feed of ${recent ?? 'all'}`}</p> }))
const files = vi.hoisted(() => ({ count: 2 as number | undefined }))
vi.mock('@/shared/document/AttachmentPanel', () => ({
  useAttachmentSection: () => ({ key: 'attachments', title: 'Files', content: <p>{'file list'}</p>, count: files.count }),
}))

beforeEach(() => {
  files.count = 2
})

const doc = { docType: 'hrm.employee', id: 7 }
const render = (props: { aside?: ReactNode; attachments?: boolean; activity?: boolean; untabbed?: boolean }) =>
  renderToStaticMarkup(
    <MemoryRouter>
      <DetailView
        title="Nguyễn Văn An"
        breadcrumbs={[{ label: 'Nhân viên', to: '/hrm/employees' }]}
        subtitle="NV0001 · Phòng Kế toán"
        contact={{ phone: '0912 345 678', email: null }}
        overview={<p>{'values'}</p>}
        aside={props.aside}
        tabs={props.untabbed ? undefined : [{ value: 'contracts', label: 'Hợp đồng', content: null }]}
        attachments={props.attachments ? doc : undefined}
        activity={props.activity ? doc : undefined}
      />
    </MemoryRouter>,
  )

test('the aside holds the page own sections, then the file count, then the recent activity, each leading to its tab', () => {
  const html = render({ aside: <p>{'relations'}</p>, attachments: true, activity: true })
  const at = (text: string) => html.indexOf(text)
  expect(at('values')).toBeGreaterThan(-1)
  expect(at('relations')).toBeGreaterThan(at('values'))
  expect(at('shared.attachments.count')).toBeGreaterThan(at('relations'))
  expect(at('feed of 5')).toBeGreaterThan(at('shared.attachments.count'))
  expect(html).toContain('href="/?tab=attachments"')
  expect(html).toContain('href="/?tab=activity"')
  expect(html).toContain('shared.record.recent_activity')
})

test('a record without files leaves their count out, and with nothing beside them the values take the width', () => {
  files.count = 0
  expect(render({ aside: <p>{'relations'}</p>, attachments: true, activity: true })).not.toContain('shared.attachments.count')
  const alone = render({})
  expect(alone).toContain('values')
  expect(alone).not.toContain('data-columns')
})

test('the subtitle is followed by the contact actions', () => {
  const html = render({})
  expect(html.indexOf('href="tel:0912345678"')).toBeGreaterThan(html.indexOf('NV0001 · Phòng Kế toán'))
  expect(html).not.toContain('mailto:')
})

test('without tabs of its own a record has no tab bar: the aside lists the files and opens the activity in place', () => {
  const html = render({ aside: <p>{'roles'}</p>, attachments: true, activity: true, untabbed: true })
  const at = (text: string) => html.indexOf(text)
  expect(html).not.toContain('role="tablist"')
  expect(at('roles')).toBeGreaterThan(at('values'))
  expect(at('file list')).toBeGreaterThan(at('roles'))
  expect(at('feed of 5')).toBeGreaterThan(at('file list'))
  expect(html).not.toContain('?tab=')
  expect(html).toContain('shared.document.tab.activity')
})
