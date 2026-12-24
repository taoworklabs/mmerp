import i18n from 'i18next'
import { intlLocale } from './locale'

// The currency configuration: the one place that says what money is kept in and how it is written.

// The currency amounts are in when the API names none.
export const homeCurrency = 'VND'

// The symbol a language uses where Intl's is not the usual one. A currency or a language left out is
// written as Intl does, so a new currency needs no line here.
const symbols: Record<string, Record<string, string>> = {
  VND: { vi: 'đ' },
}

// perLanguage keeps what make gives for each language and currency: Intl is slow to build, and the
// currency is asked for with every text and every amount on the page.
function perLanguage<T>(make: (currency: string) => T) {
  const kept = new Map<string, T>()
  return (currency = homeCurrency): T => {
    const key = `${i18n.language} ${currency}`
    let made = kept.get(key)
    if (made === undefined) kept.set(key, (made = make(currency)))
    return made
  }
}

const inCurrency = perLanguage((currency) => {
  const format = new Intl.NumberFormat(intlLocale(), { style: 'currency', currency })
  return { format, unit: 10 ** (format.resolvedOptions().maximumFractionDigits ?? 0) }
})

// moneyParts is an amount, given in its currency's smallest unit, cut where the symbol starts and
// ends: the language puts it before or after the figure.
export function moneyParts(minor: number, currency = homeCurrency): { text: string; symbol: boolean }[] {
  const { format, unit } = inCurrency(currency)
  // || 0: Intl writes a negative zero as "-0".
  const major = minor / unit || 0
  return format.formatToParts(major).map((p) => (p.type === 'currency' ? { text: symbols[currency]?.[i18n.language || 'vi'] ?? p.value, symbol: true } : { text: p.value, symbol: false }))
}

// currencySymbol is the symbol alone, for a heading or a label: đ in vi, ₫ in en.
export const currencySymbol = perLanguage((currency) => moneyParts(0, currency).find((p) => p.symbol)?.text ?? currency)

// currencyName is the currency in words, for a sentence.
export const currencyName = perLanguage((currency) => new Intl.DisplayNames(intlLocale(), { type: 'currency' }).of(currency) ?? currency)

// formatMoney shows an amount on its own, with its symbol: 1.234.567 đ in vi, ₫1,234,567 in en.
export const formatMoney = (minor: number, currency = homeCurrency) =>
  moneyParts(minor, currency)
    .map((p) => p.text)
    .join('')

// formatAmount leaves the symbol to a heading: 1.250,50 for 125050 US cents, 1.250 for 1250 đồng.
export const formatAmount = (minor: number, currency = homeCurrency) =>
  moneyParts(minor, currency)
    .map((p) => (p.symbol ? '' : p.text))
    .join('')
    .trim()

// What every text may name without being given it: {{currency}} and {{currency_name}}. Read as each
// text is written, so they follow the language.
export const currencyVariables = {
  get currency() {
    return currencySymbol()
  },
  get currency_name() {
    return currencyName()
  },
}
