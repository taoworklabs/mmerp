import type { TFunction } from 'i18next'
import { expect, test } from 'vitest'
import { documentStateOf } from './documentState'

const t = ((key: string) => key) as unknown as TFunction
const inbox = new Map([[1, 'post'], [2, 'cancel']])

test('a pending document is the move of whoever has it in their inbox', () => {
  expect(documentStateOf(t, { id: 1, status: 'pending_approval' }, inbox)).toEqual({ state: 'pending_approval', action: 'me' })
  expect(documentStateOf(t, { id: 9, status: 'pending_approval' }, inbox)).toEqual({ state: 'pending_approval', action: 'others' })
})

test('until the inbox is read, nobody is said to be waited for', () => {
  expect(documentStateOf(t, { id: 1, status: 'pending_approval' }, undefined).action).toBeUndefined()
})

test('a posted document whose cancellation waits for the viewer says so', () => {
  expect(documentStateOf(t, { id: 2, status: 'posted' }, inbox).notice?.text).toBe('shared.document.status.cancel_awaiting_me')
  expect(documentStateOf(t, { id: 9, status: 'posted' }, inbox)).toEqual({ state: 'posted' })
})
