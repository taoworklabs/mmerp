import { expect, test } from 'vitest'
import { formatAmount } from '.'

test.each([
  [1250000, 'VND', '1.250.000'],
  [125050, 'USD', '1.250,50'],
  [5, 'USD', '0,05'],
  [0, 'VND', '0'],
  [-0, 'VND', '0'],
  [-1500, 'VND', '-1.500'],
  // The largest amount JSON carries exactly.
  [Number.MAX_SAFE_INTEGER, 'VND', '9.007.199.254.740.991'],
])('%d %s', (minor, currency, shown) => expect(formatAmount(minor, currency)).toBe(shown))
