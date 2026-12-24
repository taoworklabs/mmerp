import { expect, test } from 'vitest'
import { userStateOf } from './values'

test('an account is active unless locked, and the root account says it is that', () => {
  expect(userStateOf({ root: false, locked: false })).toEqual({ state: 'active' })
  expect(userStateOf({ root: true, locked: false })).toEqual({ state: 'root' })
  expect(userStateOf({ root: false, locked: true })).toEqual({ state: 'locked' })
})
