import { expect, test } from 'vitest'
import type { Column } from '@/shared/ui/DataTable'
import { dong } from '@/shared/value'
import { balanceSide, blankOn, entrySide, ruleStateOf, startStateOf } from './values'

test('a line has an amount on one side only', () => {
  expect(entrySide(120)).toEqual(dong(120))
  expect(entrySide(0)).toBeNull()
})

test('a balance shows on its side, the other having none', () => {
  expect(balanceSide(120, 'debit')).toEqual(dong(120))
  expect(balanceSide(120, 'credit')).toBeNull()
  expect(balanceSide(-30, 'debit')).toBeNull()
  expect(balanceSide(-30, 'credit')).toEqual(dong(30))
})

test('a balance of nothing is a zero, not a missing value', () => {
  expect(balanceSide(0, 'debit')).toEqual(dong(0))
  expect(balanceSide(0, 'credit')).toEqual(dong(0))
})

// A totals row of balances on both sides, or of several accounts, would net them.
test('a column can leave the totals row empty', () => {
  const closing: Column<{ total: boolean; closing: number }> = { key: 'closing', header: 'closing', role: 'meta', render: (r) => r.closing }
  const column = blankOn((r) => r.total, closing)
  expect(column.render({ total: true, closing: 25 })).toBe('')
  expect(column.render({ total: false, closing: 25 })).toBe(25)
})

test('a suggested account counts until one is chosen', () => {
  const suggested = { account_id: 1, side: 'debit' } as const
  expect(ruleStateOf({ account_id: 2, suggested })).toBe('set')
  expect(ruleStateOf({ account_id: null, suggested })).toBe('suggested')
  expect(ruleStateOf({ account_id: null })).toBe('unset')
})

test('a start date is fixed once there are entries', () => {
  expect(startStateOf({ fixed: true, start_date: '2026-01-01' })).toBe('fixed')
  expect(startStateOf({ fixed: false, start_date: '2026-01-01' })).toBe('open')
  expect(startStateOf({ fixed: false, start_date: null })).toBe('unset')
})
