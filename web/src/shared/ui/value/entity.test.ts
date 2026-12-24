import { describe, expect, test } from 'vitest'
import { identify, shortCode } from './entity'
import type { Identity } from './types'

const both = { name: 'Lê Thu Hà', code: 'NV0001' }
const shown = (data: Parameters<typeof identify>[0], identity: Identity, place: 'cell' | 'inline' = 'cell', role: 'reference' | 'metadata' = 'reference') => {
  const named = identify(data, identity, place, role)
  return named && [named.main.text, named.second?.text].filter(Boolean)
}

describe('identify', () => {
  test.each([
    ['name-first', ['Lê Thu Hà', 'NV0001']],
    ['code-first', ['NV0001', 'Lê Thu Hà']],
    ['name-only', ['Lê Thu Hà']],
    ['code-only', ['NV0001']],
  ] as const)('%s', (identity, parts) => expect(shown(both, identity)).toEqual(parts))

  test('a missing part gives way to the other', () => {
    expect(shown({ name: 'Lê Thu Hà', code: null }, 'code-first')).toEqual(['Lê Thu Hà'])
    expect(shown({ name: '', code: 'NV0001' }, 'name-first')).toEqual(['NV0001'])
    expect(shown({ code: 'NV0001' }, 'name-only')).toEqual(['NV0001'])
    expect(shown({ name: null, code: '' }, 'name-first')).toBeNull()
  })

  test('on one line, or in passing, only what names it', () => {
    expect(shown(both, 'name-first', 'inline')).toEqual(['Lê Thu Hà'])
    expect(shown(both, 'code-first', 'cell', 'metadata')).toEqual(['NV0001'])
  })
})

test('a code is whole up to 20 characters, then keeps its two ends', () => {
  expect(shortCode('12345678901234567890')).toBe('12345678901234567890')
  expect(shortCode('HD-2026-DANANG-CHINHANH-000148')).toBe('HD-2026-DA…NH-000148')
  expect(shortCode('HD-2026-DANANG-CHINHANH-000149')).not.toBe(shortCode('HD-2026-DANANG-CHINHANH-000148'))
})
