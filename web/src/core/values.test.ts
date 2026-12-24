import { expect, test } from 'vitest'
import { userStateOf } from './values'

test('an account says only what sets it apart', () => {
  expect(userStateOf({ root: false, locked: false })).toBeNull()
  expect(userStateOf({ root: true, locked: false })).toEqual({ state: 'root' })
  expect(userStateOf({ root: false, locked: true })).toEqual({ state: 'locked' })
})
