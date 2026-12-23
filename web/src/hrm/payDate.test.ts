import { describe, expect, it } from 'vitest'
import { suggestPayDate } from './payDate'

const paid = (month: string, pay_date: string, status = 'posted') => ({ period_start: `${month}-01`, pay_date, status })

describe('suggestPayDate', () => {
  it('is the last day of the month for the first payroll', () => {
    expect(suggestPayDate('2026-02', [])).toBe('2026-02-28')
  })
  it('keeps the day and the delay of the last payroll before it', () => {
    expect(suggestPayDate('2026-04', [paid('2026-02', '2026-02-28'), paid('2026-03', '2026-04-05')])).toBe('2026-05-05')
    expect(suggestPayDate('2026-12', [paid('2026-11', '2026-12-10')])).toBe('2027-01-10')
    expect(suggestPayDate('2026-04', [paid('2026-03', '2026-03-28')])).toBe('2026-04-28')
  })
  it('goes on paying on the last day of the month', () => {
    expect(suggestPayDate('2026-03', [paid('2026-02', '2026-02-28')])).toBe('2026-03-31')
    expect(suggestPayDate('2026-02', [paid('2026-01', '2026-01-31')])).toBe('2026-02-28')
  })
  it('stays within a shorter month', () => {
    expect(suggestPayDate('2026-01', [paid('2025-12', '2026-01-30')])).toBe('2026-02-28')
  })
  it('counts neither a cancelled payroll nor a later one', () => {
    expect(suggestPayDate('2026-04', [paid('2026-05', '2026-06-07'), paid('2026-03', '2026-04-05', 'cancelled'), paid('2026-02', '2026-02-28')])).toBe('2026-04-30')
  })
})
