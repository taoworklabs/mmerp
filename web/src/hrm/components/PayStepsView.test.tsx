import { renderToStaticMarkup } from 'react-dom/server'
import { expect, test, vi } from 'vitest'
import type { PaySteps } from '@/shared/api/hrm'
import { PayStepsView } from './PayStepsView'

vi.mock('react-i18next', () => ({ useTranslation: () => ({ t: (k: string, o?: object) => (o ? `${k} ${JSON.stringify(o)}` : k) }) }))

// The schema does not say which objects may be null.
const steps = {
  employee_id: 1,
  employee_code: 'NV1',
  employee_name: 'Hùng',
  rounding: 'line',
  known: true,
  standard_days: 21,
  paid_days: '21',
  unpaid_days: '0',
  segments: [{ from: '2026-08-01', to: '2026-08-31', salary: 30_000_000, lines: [], monthly: 30_000_000, paid_days: '21', amount: 30_000_000 }],
  hours_per_day: '8',
  overtime: [],
  others: [],
  funds: [
    { element: 'vn.si', name: 'BHXH', coverage: { element: 'vn.si', name: 'BHXH', coverage: 'not_covered', by: null, reason: null, open: false }, salary: 0, cap: null, paid_on: 0, employee_rate: null, employee: 0, employer_rate: null, employer: 0, basis: [] },
  ],
  tax: {
    element: 'vn.pit',
    name: 'Thuế TNCN',
    coverage: null,
    reason_withheld: false,
    reason: null,
    exempt: [],
    income: 30_000_000,
    insurance: 0,
    earlier: { income: 1, insurance: 0, withheld: 0 },
    deductions: [],
    elsewhere: [],
    base: 0,
    slices: [],
    rate: null,
    due: 0,
    carried: 0,
    set_aside: 0,
    amount: -40_000,
    basis: [],
  },
  amounts: { items: [], gross: 30_000_000, net: 30_040_000, cost: 0 },
  columns: [],
  changes: null,
} as unknown as PaySteps

const shown = (p: Partial<PaySteps>) => renderToStaticMarkup(<PayStepsView steps={{ ...steps, ...p }} />)

test('what takes off nothing reads 0, and tax handed back is added', () => {
  const html = shown({})
  expect(html).not.toMatch(/>-0</)
  expect(html).toContain('hrm.steps.net_refund')
  expect(html).not.toContain('hrm.steps.rounded')
})

test('rows that round to less than the gross say so', () => {
  const o = { date: '2026-08-12', day_kind: 'weekday', night: false, monthly: 30_000_000, hours: '3', exempt_hours: '1', rate: '1.5', amount: 100 } as const
  const html = shown({ overtime: [o, o], amounts: { ...steps.amounts, gross: 30_000_201 } })
  expect(html).toContain('hrm.steps.rounded')
  expect(html.match(/hrm\.steps\.exempt_hours/g)).toHaveLength(2)
})

test('steps that are not known show the results alone', () => {
  const html = shown({ known: false, funds: [], segments: [] })
  expect(html).toContain('hrm.steps.unknown')
  expect(html).not.toContain('hrm.payroll.band.income')
})
