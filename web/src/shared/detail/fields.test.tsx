import { renderToStaticMarkup } from 'react-dom/server'
import { expect, test, vi } from 'vitest'
import { FieldEditProvider, FieldGroups } from './FieldEdit'
import { defineFields } from './fields'
import { kinds } from './kinds'

// Base UI's popover loads the kit's own React in this server render; closed, it renders nothing anyway.
vi.mock('@mmerp/ui', async (original) => ({ ...(await original<typeof import('@mmerp/ui')>()), FieldPopover: () => null }))
// The leave guard needs the app's router.
vi.mock('@/shared/ui/form', async (original) => ({ ...(await original<typeof import('@/shared/ui/form')>()), useLeaveGuard: () => null }))

type Model = { full_name: string; phone: string | null; hire_date: string; headcount: number | null; note: string | null }
const f = defineFields<Model>()

test('a field only compiles with a kind of its value type', () => {
  f.field('phone', kinds.phone(), { label: 'Phone', access: 'editable' })
  f.field('headcount', kinds.number(), { label: 'Headcount', access: 'editable' })
  // @ts-expect-error a number is not edited as a date
  f.field('headcount', kinds.date(), { label: 'Headcount', access: 'editable' })
  // @ts-expect-error not a field of the model
  f.field('nope', kinds.text(), { label: 'Nope', access: 'editable' })
  expect(f.field('phone', kinds.phone(), { label: 'Phone', access: 'readonly' }).toPatch(null)).toEqual({ phone: null })
})

test('text kinds trim and clear, and check what they can', () => {
  const t = ((k: string) => k) as never
  const text = kinds.text<string | null>()
  expect(text.normalize?.('  An ')).toBe('An')
  expect(text.normalize?.('   ')).toBeNull()
  expect(kinds.email<string | null>().check?.('an@example', t)).toBe('shared.detail.invalid_email')
  expect(kinds.email<string | null>().check?.('an@example.com', t)).toBeNull()
  expect(kinds.phone<string | null>().check?.('0912 345 678', t)).toBeNull()
  expect(kinds.phone<string | null>().check?.('abc', t)).toBe('shared.detail.invalid_phone')
})

test('renders each field by its access: hidden left out, read-only without a pencil', () => {
  const model: Model = { full_name: 'An', phone: null, hire_date: '2026-01-05', headcount: 3, note: 'x' }
  const html = renderToStaticMarkup(
    <FieldEditProvider model={model} save={async () => {}} reload={async () => {}}>
      <FieldGroups
        groups={[
          {
            key: 'main',
            title: 'Main',
            column: 'start',
            fields: [
              f.field('full_name', kinds.text(), { label: 'Name', access: 'editable', required: true }),
              f.field('hire_date', kinds.date(), { label: 'Hired', access: 'readonly' }),
              f.field('note', kinds.textarea(), { label: 'Secret note', access: 'hidden' }),
              f.field('phone', kinds.phone(), { label: 'Phone', access: 'editable' }),
            ],
          },
          { key: 'hidden', title: 'Nothing to see', column: 'end', fields: [f.field('note', kinds.text(), { label: 'Note', access: 'hidden' })] },
        ]}
      />
    </FieldEditProvider>,
  )
  expect(html).toContain('Name')
  expect(html).not.toContain('Secret note')
  expect(html).not.toContain('Nothing to see')
  // One pencil per editable field: Name and Phone, not Hired.
  expect(html.match(/<button/g)?.length).toBe(2)
  // An empty value says so.
  expect(html).toContain('shared.field.missing')
})

test('a flag reads its named state, false included, and only compiles over a boolean', () => {
  const g = defineFields<{ active: boolean; note: string | null }>()
  const flag = kinds.flag<boolean>({ on: 'Trading', off: 'Stopped' })
  // @ts-expect-error a flag is not text
  g.field('note', kinds.flag({ on: 'Yes', off: 'No' }), { label: 'Note', access: 'editable' })
  const html = renderToStaticMarkup(
    <FieldEditProvider model={{ active: false, note: null }} save={async () => {}} reload={async () => {}}>
      <FieldGroups groups={[{ key: 'main', title: 'Main', column: 'start', fields: [g.field('active', flag, { label: 'Status', access: 'editable', required: true })] }]} />
    </FieldEditProvider>,
  )
  expect(html).toContain('Stopped')
  expect(flag.options?.choices).toEqual([
    { value: 'true', label: 'Trading' },
    { value: 'false', label: 'Stopped' },
  ])
})

test('a field takes the columns it asks for, its older wide the whole row, or else its kind\'s', () => {
  expect(f.field('note', kinds.textarea(), { label: 'Note', access: 'editable' }).span).toBe('full')
  expect(f.field('phone', kinds.phone(), { label: 'Phone', access: 'editable' }).span).toBeUndefined()
  expect(f.field('phone', kinds.phone(), { label: 'Phone', access: 'editable', wide: true }).span).toBe('full')
  expect(f.field('note', kinds.textarea(), { label: 'Note', access: 'editable', span: 2 }).span).toBe(2)
  expect(f.derived('tenure', { label: 'Tenure', value: '4 years', wide: true }).span).toBe('full')
})

test('in the record layout the groups named are sections, unframed, in the order the groups are given', async () => {
  const { SectionFields } = await import('./FieldEdit')
  const model: Model = { full_name: 'An', phone: '0912', hire_date: '2026-01-05', headcount: null, note: null }
  const groups = [
    { key: 'work', title: 'Work', fields: [f.field('full_name', kinds.text(), { label: 'Name', access: 'editable' as const })] },
    { key: 'relations', title: 'Relations', fields: [f.field('headcount', kinds.number(), { label: 'Headcount', access: 'readonly' as const })] },
    { key: 'personal', title: 'Personal', description: 'Each view is recorded.', fields: [f.field('phone', kinds.phone(), { label: 'Phone', access: 'editable' as const })] },
  ]
  const html = renderToStaticMarkup(
    <FieldEditProvider model={model} save={async () => {}} reload={async () => {}}>
      <SectionFields>
        <FieldGroups groups={groups} keys={['personal', 'work']} />
      </SectionFields>
    </FieldEditProvider>,
  )
  expect(html.indexOf('Work')).toBeLessThan(html.indexOf('Personal'))
  expect(html).not.toContain('Relations')
  expect(html).toContain('Each view is recorded.')
  // Plain panels, not cards.
  expect(html.match(/data-plain/g)?.length).toBe(2)
})
