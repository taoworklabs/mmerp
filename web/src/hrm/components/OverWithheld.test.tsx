import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderToStaticMarkup } from 'react-dom/server'
import { expect, test, vi } from 'vitest'
import type { OverWithheld as Item, Payroll } from '@/shared/api/hrm'
import { OverWithheld } from './OverWithheld'

vi.mock('react-i18next', () => ({ useTranslation: () => ({ t: (k: string) => k }) }))

const item = (way: Item['way']): Item => ({ employee_id: 1, employee_code: 'E1', employee_name: 'A', element: 'vn.pit', name: 'Thuế TNCN', amount: 5, way, note: way && 'Kế toán xác nhận' })

function shown(items: Item[] | null, onQueued?: () => void) {
  return renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <OverWithheld payroll={{ over_withheld: items } as Payroll} savedFirst={() => true} onQueued={onQueued} />
    </QueryClientProvider>,
  )
}

test('asks for a choice until every amount has one', () => {
  expect(shown([item('refund'), item(null)], () => {})).toContain('hrm.payroll.over.open')
  const settled = shown([item('refund')], () => {})
  expect(settled).toContain('hrm.payroll.over.settled')
  expect(settled).toContain('hrm.payroll.over.way.refund (Kế toán xác nhận)')
})

test('is only to read for who may not choose, and nothing without an amount or the right to see it', () => {
  expect(shown([item(null)], () => {})).toContain('<button')
  expect(shown([item(null)])).not.toContain('<button')
  expect(shown([]) + shown(null)).toBe('')
})
