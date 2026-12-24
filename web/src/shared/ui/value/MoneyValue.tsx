import { formatAmount } from '@/shared/i18n'
import type { MoneyData } from './types'
import classes from './value.module.css'

// MoneyValue is an amount as the server worked it out; bare leaves the currency to the column's heading.
export function MoneyValue({ value: { minor, currency }, bare }: { value: MoneyData; bare: boolean }) {
  return (
    <span className={`${classes.figure} ${minor === 0 ? classes.quiet : ''}`}>
      {formatAmount(minor, currency)}
      {!bare && <span className={classes.quiet}> {currency === 'VND' ? 'đ' : currency}</span>}
    </span>
  )
}
