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

const inCurrency = (currency: string) => new Intl.NumberFormat(intlLocale(), { style: 'currency', currency })

// moneyParts is an amount, given in its currency's smallest unit, cut where the symbol starts and
// ends: the language puts it before or after the figure.
export function moneyParts(minor: number, currency = homeCurrency): { text: string; symbol: boolean }[] {
  const format = inCurrency(currency)
  // || 0: Intl writes a negative zero as "-0".
  const major = minor / 10 ** (format.resolvedOptions().maximumFractionDigits ?? 0) || 0
  return format.formatToParts(major).map((p) => (p.type === 'currency' ? { text: symbols[currency]?.[i18n.language || 'vi'] ?? p.value, symbol: true } : { text: p.value, symbol: false }))
}

// currencySymbol is the symbol alone, for a heading or a label: đ in vi, ₫ in en.
export const currencySymbol = (currency = homeCurrency) => moneyParts(0, currency).find((p) => p.symbol)?.text ?? currency

// currencyName is the currency in words, for a sentence.
export const currencyName = (currency = homeCurrency) => new Intl.DisplayNames(intlLocale(), { type: 'currency' }).of(currency) ?? currency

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
