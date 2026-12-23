import { expect, it } from 'vitest'
import type { PayColumn } from '@/shared/api/hrm'
import { itemAmount, shown, sumAmounts, type Amounts } from './payItems'

const columns: PayColumn[] = [
  { code: 'earned', class: 'earning', name: null },
  { code: 'vn.si', class: 'contribution', name: 'BHXH' },
  { code: 'vn.si', class: 'employer', name: 'BHXH' },
  { code: 'severance', class: 'earning', name: null },
]
const pay = (earned: number, own: number, employer: number, severance = 0): Amounts => ({
  items: [
    { code: 'earned', class: 'earning', amount: earned },
    { code: 'vn.si', class: 'contribution', amount: own },
    { code: 'vn.si', class: 'employer', amount: employer },
    { code: 'severance', class: 'earning', amount: severance },
  ],
  gross: earned + severance,
  net: earned + severance - own,
  cost: earned + severance + employer,
})

it('keeps the two sides of a contribution apart when summing', () => {
  const total = sumAmounts(columns, [pay(100, 8, 17), pay(200, 16, 35)])
  expect(columns.map((c) => itemAmount(total, c))).toEqual([300, 24, 52, 0])
  expect([total.gross, total.net, total.cost]).toEqual([300, 276, 352])
})

it('shows the allowance on leaving only when someone gets one', () => {
  expect(shown(columns, pay(100, 8, 17))).toHaveLength(3)
  expect(shown(columns, pay(100, 8, 17, 50))).toHaveLength(4)
})
