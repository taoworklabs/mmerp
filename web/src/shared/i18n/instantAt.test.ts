import { describe, expect, it } from 'vitest'
import { instantAt } from '.'

describe('instantAt', () => {
  it('reads a wall clock in the given zone', () => {
    expect(instantAt('2026-03-02', '08:00', 'Asia/Ho_Chi_Minh')).toBe('2026-03-02T01:00:00.000Z')
    expect(instantAt('2026-03-02', '00:30', 'Asia/Ho_Chi_Minh')).toBe('2026-03-01T17:30:00.000Z')
    // Across a change of offset (Paris, summer time from 29/03/2026).
    expect(instantAt('2026-03-30', '08:00', 'Europe/Paris')).toBe('2026-03-30T06:00:00.000Z')
  })
})
