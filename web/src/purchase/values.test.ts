import { expect, test } from 'vitest'
import { orderProgress, paidStage } from './values'

test('a confirmed order says how far it has come', () => {
  expect(orderProgress({ status: 'posted', receipt_state: 'full', invoice_state: 'partial', payment_state: 'unpaid' })).toEqual({ receiving: 'full', invoicing: 'partial', payment: 'none' })
})

test('an order of services alone has nothing to receive', () => {
  expect(orderProgress({ status: 'posted', receipt_state: 'not_applicable', invoice_state: 'full', payment_state: 'paid' })).toEqual({ receiving: { missing: 'notApplicable' }, invoicing: 'full', payment: 'full' })
})

test.each(['draft', 'pending_approval', 'cancelled'] as const)('nothing is due on a %s order', (status) => {
  expect(orderProgress({ status, receipt_state: 'none', invoice_state: 'none', payment_state: 'unpaid' })).toEqual({ receiving: null, invoicing: null, payment: null })
})

test('an invoice says how much of it is paid once posted', () => {
  expect(paidStage({ status: 'posted', payment_state: 'partial' })).toBe('partial')
  expect(paidStage({ status: 'draft', payment_state: 'unpaid' })).toBeNull()
})
