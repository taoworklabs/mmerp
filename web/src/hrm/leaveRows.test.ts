import i18next from 'i18next'
import { describe, expect, it } from 'vitest'
import en from './i18n/en/meta.json'
import vi from './i18n/vi/meta.json'
import { leavePeriod } from './leaveRows'

// Only the area's meta strings: the inbox reads a request without the rest.
async function translate(lng: 'vi' | 'en') {
  const i18n = i18next.createInstance()
  await i18n.init({ lng, keySeparator: false, nsSeparator: false, resources: { vi: { translation: vi }, en: { translation: en } }, interpolation: { escapeValue: false } })
  return i18n.t
}

const two = { start_date: '2026-10-19', end_date: '2026-10-20', days: '2', start_half: false, end_half: false }
const one = { ...two, end_date: '2026-10-19', days: '1' }

describe('leavePeriod', () => {
  it('reads the dates and the day count together', async () => {
    const t = await translate('vi')
    expect(leavePeriod(t, two)).toBe('19/10/2026 – 20/10/2026 · 2 ngày')
    expect(leavePeriod(t, one)).toBe('19/10/2026 · 1 ngày')
  })
  it('says which day is half taken', async () => {
    const t = await translate('vi')
    expect(leavePeriod(t, { ...two, days: '1.5', start_half: true })).toMatch(/\nNgày đầu chỉ nghỉ buổi chiều$/)
    expect(leavePeriod(t, { ...two, days: '1.5', end_half: true })).toMatch(/\nNgày cuối chỉ nghỉ buổi sáng$/)
    expect(leavePeriod(t, { ...two, days: '1', start_half: true, end_half: true })).toMatch(/\nNgày đầu chỉ nghỉ buổi chiều · Ngày cuối chỉ nghỉ buổi sáng$/)
    expect(leavePeriod(t, { ...one, days: '0.5', start_half: true })).toMatch(/\nNghỉ nửa ngày$/)
  })
  it('counts in English', async () => {
    const t = await translate('en')
    expect(leavePeriod(t, one)).toMatch(/ · 1 day$/)
    expect(leavePeriod(t, two)).toMatch(/ · 2 days$/)
  })
})
