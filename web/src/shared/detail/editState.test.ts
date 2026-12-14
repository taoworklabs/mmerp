import { expect, test } from 'vitest'
import { ApiError } from '@/shared/api/error'
import { edited, editReducer, initialEditState, isConflict, lowerFirst, unchanged, type EditAction, type EditState } from './editState'

const run = (...actions: EditAction[]) => actions.reduce<EditState>(editReducer, initialEditState)

test('keeps one editor open and the draft of one left by a click elsewhere', () => {
  const s = run({ type: 'open', key: 'phone', start: '0912' }, { type: 'change', key: 'phone', value: '0987' }, { type: 'open', key: 'email', start: null })
  expect(s.open).toBe('email')
  expect(s.drafts).toEqual({ phone: '0987', email: null })
  // Back on the phone: the kept draft, not the stored value.
  expect(editReducer(s, { type: 'open', key: 'phone', start: '0912' }).drafts.phone).toBe('0987')
  expect(run({ type: 'open', key: 'phone', start: '0912' }, { type: 'change', key: 'phone', value: '1' }, { type: 'leave' })).toMatchObject({ open: null, drafts: { phone: '1' } })
})

test('drops the draft on cancel and after a save, which notes it', () => {
  const opened: EditAction[] = [{ type: 'open', key: 'phone', start: '0912' }, { type: 'change', key: 'phone', value: '0987' }]
  expect(run(...opened, { type: 'cancel', key: 'phone' })).toMatchObject({ open: null, drafts: {} })
  const saved = run(...opened, { type: 'saving', key: 'phone' }, { type: 'saved', key: 'phone', note: true })
  expect(saved).toMatchObject({ open: null, drafts: {}, saving: null, saved: 'phone' })
  expect(editReducer(saved, { type: 'fade', key: 'phone' }).saved).toBeNull()
  // Applied to a document's draft: nothing is said to be saved.
  expect(run(...opened, { type: 'saving', key: 'phone' }, { type: 'saved', key: 'phone', note: false }).saved).toBeNull()
})

test('keeps the editor and its draft through an error and a conflict, until the user chooses', () => {
  const opened: EditAction[] = [{ type: 'open', key: 'name', start: 'An' }, { type: 'change', key: 'name', value: 'Bình' }, { type: 'saving', key: 'name' }]
  const failed = run(...opened, { type: 'failed', key: 'name', error: 'Chưa nhập.' })
  expect(failed).toMatchObject({ open: 'name', drafts: { name: 'Bình' }, errors: { name: 'Chưa nhập.' } })
  expect(editReducer(failed, { type: 'change', key: 'name', value: 'B' }).errors).toEqual({})
  const conflict = run(...opened, { type: 'conflict', key: 'name' })
  expect(conflict).toMatchObject({ open: 'name', conflict: 'name', drafts: { name: 'Bình' } })
  expect(editReducer(conflict, { type: 'reloaded' })).toMatchObject({ open: 'name', conflict: null, drafts: { name: 'Bình' } })
  // While saving, a click elsewhere does not close it.
  expect(run({ type: 'open', key: 'name', start: 'An' }, { type: 'saving', key: 'name' }, { type: 'leave' }).open).toBe('name')
})

test('counts as edited only a draft that differs from where it started', () => {
  const opened = run({ type: 'open', key: 'phone', start: '0912' }, { type: 'leave' })
  expect(edited(opened)).toEqual([])
  expect(edited(editReducer(opened, { type: 'change', key: 'phone', value: '0987' }))).toEqual(['phone'])
  expect(edited(run({ type: 'open', key: 'phone', start: null }, { type: 'change', key: 'phone', value: '' }))).toEqual([])
})

test('helpers', () => {
  expect(isConflict(new ApiError(409, 'version_conflict'))).toBe(true)
  expect(isConflict(new ApiError(412, 'precondition_failed'))).toBe(true)
  expect(isConflict(new ApiError(422, 'invalid_request'))).toBe(false)
  expect(unchanged('', null)).toBe(true)
  expect(unchanged(5, 5)).toBe(true)
  expect(unchanged('a', 'b')).toBe(false)
  expect(lowerFirst('Điện thoại')).toBe('điện thoại')
  expect(lowerFirst('Số CCCD')).toBe('số CCCD')
  expect(lowerFirst('CCCD')).toBe('CCCD')
})
