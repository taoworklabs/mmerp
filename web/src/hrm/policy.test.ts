import { describe, expect, test } from 'vitest'
import type { Policy, PolicyChange, PolicyValue } from '@/shared/api/hrm'
import { fromForm, policyRows, shift, toDecide, toForm } from './policy'

test('shift moves the point without a float in between', () => {
  for (const [fraction, percent] of [
    ['0.07', '7'],
    ['0.175', '17.5'],
    ['0.0825', '8.25'],
    ['1', '100'],
    ['0', '0'],
    ['0.005', '0.5'],
  ] as const) {
    expect(shift(fraction, 2)).toBe(percent)
    expect(shift(percent, -2)).toBe(fraction)
  }
  expect(shift('', 2)).toBe('')
  expect(shift('.5', 2)).toBe('50')
  expect(shift('1e9', 2)).toBe('')
})

describe('the form', () => {
  test('a rate is edited as a percentage and sent as a fraction', () => {
    expect(toForm('rate', { value: '0.08', brackets: null }).value).toBe('8')
    expect(fromForm('rate', { value: 8.5, brackets: [] })).toEqual({ value: '0.085', brackets: null })
    expect(fromForm('amount', { value: 2530000, brackets: [] })).toEqual({ value: '2530000', brackets: null })
  })
  test('a schedule keeps its open last step', () => {
    const content = { value: null, brackets: [{ upper: '10000000', rate: '0.05' }, { upper: null, rate: '0.1' }] }
    expect(fromForm('brackets', toForm('brackets', content))).toEqual(content)
    expect(fromForm('brackets', { value: '', brackets: [{ upper: '', rate: 35 }] }).brackets).toEqual([{ upper: null, rate: '0.35' }])
  })
})

const version = (key: string, effective_from: string): PolicyValue => ({ key, effective_from, kind: 'amount', content: { value: '1', brackets: null }, source: 'bundle', basis: null })

test('a row has the version in force and the first to come', () => {
  const rows = policyRows([version('later', '2027-01-01'), version('base_salary', '2027-01-01'), version('base_salary', '2026-07-01'), version('base_salary', '2026-01-01'), version('base_salary', '2028-01-01')], '2026-12-31')
  expect(rows.map((r) => [r.key, r.group, r.current?.effective_from, r.next?.effective_from])).toEqual([
    ['base_salary', 'wages', '2026-07-01', '2027-01-01'],
    ['later', 'other', undefined, '2027-01-01'],
  ])
  // In force from its very day.
  expect(policyRows([version('base_salary', '2027-01-01')], '2027-01-01')[0]?.current).toBeDefined()
})

test('only what this user can decide and has not put off counts', () => {
  const change = (allowed_actions: string[], deferred_until: string | null = null) => ({ allowed_actions, deferred_until }) as PolicyChange
  const p = { waiting: [change(['approve']), change(['withdraw']), change(['approve'], '2026-12-31'), change(['approve'], '2026-12-30')], update: { deferred_until: null }, allowed_actions: ['approve'] } as unknown as Policy
  expect(toDecide(p, '2026-12-31')).toBe(3)
  expect(toDecide({ ...p, allowed_actions: ['propose'] }, '2026-12-31')).toBe(2)
})
