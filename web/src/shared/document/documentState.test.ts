import type { TFunction } from 'i18next'
import { describe, expect, test } from 'vitest'
import { documentStateOf, waitsBeside } from './documentState'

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

test('an action of the module on a posted document waits for the viewer too', () => {
  expect(documentStateOf(t, { id: 3, status: 'posted' }, new Map([[3, 'convert']])).notice?.text).toBe('shared.document.status.awaiting_me')
})

test.each(['draft', 'posted', 'cancelled'] as const)('an inbox read before someone else decided asks nothing on a %s document', (status) => {
  expect(documentStateOf(t, { id: 1, status }, inbox)).toEqual({ state: status })
})

describe('beside the status of a posted document whose cancellation waits', () => {
  const beside = (asked?: string) => waitsBeside({ id: 7, status: 'posted' }, { action: 'cancel', status: 'open' }, new Map(asked ? [[7, asked]] : []))
  test('others read that it waits', () => {
    expect(beside()).toBe('shared.document.status.cancel_pending')
  })
  test('to whom it is asked of, the status itself says so', () => {
    expect(beside('cancel')).toBeNull()
  })
  test('an older request still in the inbox does not hide it', () => {
    expect(beside('post')).toBe('shared.document.status.cancel_pending')
  })
  test('nothing once it is decided', () => {
    expect(waitsBeside({ id: 7, status: 'posted' }, { action: 'cancel', status: 'rejected' }, undefined)).toBeNull()
  })
})
