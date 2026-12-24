import { expect, test } from 'vitest'
import { formatDecimal } from '.'

test.each([
  ['2.5', 2, '2,5'],
  ['1200', 3, '1.200'],
  ['0.125', 3, '0,125'],
  ['2.500', 3, '2,5'],
  ['0', 3, '0'],
  ['-0', 3, '0'],
  ['-0.001', 2, '0'],
  ['-15', 3, '-15'],
  // A float would end this one in …992.
  ['9007199254740993.125', 3, '9.007.199.254.740.993,125'],
])('%s, at most %d decimals', (value, digits, shown) => expect(formatDecimal(value, digits)).toBe(shown))
test.each([null, undefined, ''])('nothing for %s', (v) => expect(formatDecimal(v)).toBe(''))
