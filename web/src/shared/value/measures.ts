import { homeCurrency } from '@/shared/i18n'
import type { MoneyData, QuantityData } from '@/shared/ui/value'
import { defineMoney, defineQuantity } from './define'

// The measures every area has. A table's heading names the currency; a quantity carries its unit.
export const amount = defineMoney({ unit: 'column' })
export const quantity = defineQuantity({ unit: 'row' })
// A figure whose unit the heading or the row already said.
export const figure = defineQuantity({ unit: 'column' })
export const percent = defineQuantity({ unit: 'row' })
export const percentOf = (value: string): QuantityData => ({ value, unit: '%' })

// An amount in the currency the books are kept in, the only one so far.
export const dong = (minor: number): MoneyData => ({ minor, currency: homeCurrency })
