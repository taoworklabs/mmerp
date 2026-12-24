import i18next from 'i18next'
import { afterAll, beforeAll, expect, test, vi } from 'vitest'
import { currencyVariables, formatMoney } from './currency'

const text = { total: 'Total ({{currency}})', hint: 'In {{currency_name}}.' }
beforeAll(() => i18next.init({ lng: 'vi', resources: { vi: { translation: text }, en: { translation: text } }, interpolation: { escapeValue: false, defaultVariables: currencyVariables } }))
afterAll(() => i18next.changeLanguage('vi'))

// Intl keeps the figure and its symbol together with a no-break space.
const plain = (s: string) => s.replace(/\u00a0/g, ' ')

test.each([
  ['vi', 'VND', 1234567, '1.234.567 đ'],
  ['en', 'VND', 1234567, '₫1,234,567'],
  ['vi', 'VND', -1500, '-1.500 đ'],
  ['vi', 'VND', -0, '0 đ'],
  ['en', 'EUR', 125050, '€1,250.50'],
  ['vi', 'EUR', 125050, '1.250,50 €'],
  ['en', 'JPY', 1250, 'JP¥1,250'],
])('%s %s %d', async (language, currency, minor, shown) => {
  await i18next.changeLanguage(language)
  expect(plain(formatMoney(minor, currency))).toBe(shown)
})

test('a text names the currency in the language it is read in', async () => {
  await i18next.changeLanguage('vi')
  expect(i18next.t('total')).toBe('Total (đ)')
  expect(i18next.t('hint')).toBe('In Đồng Việt Nam.')
  await i18next.changeLanguage('en')
  expect(i18next.t('total')).toBe('Total (₫)')
  expect(i18next.t('hint')).toBe('In Vietnamese Dong.')
})

// Every text asks for the currency, whether it names one or not.
test('texts and amounts build nothing new once a language has been read', async () => {
  await i18next.changeLanguage('vi')
  i18next.t('hint')
  const built = [vi.spyOn(Intl, 'NumberFormat'), vi.spyOn(Intl, 'DisplayNames')]
  i18next.t('total')
  i18next.t('hint')
  formatMoney(1500)
  for (const b of built) {
    expect(b).not.toHaveBeenCalled()
    b.mockRestore()
  }
})
