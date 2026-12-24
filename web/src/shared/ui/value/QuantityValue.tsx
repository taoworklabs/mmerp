import { formatDecimal } from '@/shared/i18n'
import type { Place, QuantityData } from './types'
import classes from './value.module.css'

const zero = /^-?0*(\.0*)?$/

// QuantityValue is a count or a measure with its unit. In a column whose rows differ in unit, the
// units take one width after the figures, so the digits line up.
export function QuantityValue({ value: { value, unit }, digits, place, bare }: { value: QuantityData; digits: number; place: Place; bare: boolean }) {
  const shown = !bare && unit
  return (
    <span className={`${classes.figure} ${zero.test(value) ? classes.quiet : ''}`}>
      {formatDecimal(value, digits)}
      {shown && (shown === '%' ? '%' : <span className={place === 'cell' ? classes.unit : classes.quiet}> {unit}</span>)}
    </span>
  )
}
