import { expect, test } from 'vitest'
import { orderProgress } from './values'

test('a confirmed order says how far it has come', () => {
  expect(orderProgress({ status: 'posted', delivery_state: 'full', invoice_state: 'partial', payment_state: 'unpaid' })).toEqual({ delivery: 'full', invoicing: 'partial', payment: 'none' })
})

test('an order of services alone has nothing to deliver', () => {
  expect(orderProgress({ status: 'posted', delivery_state: 'not_applicable', invoice_state: 'none', payment_state: 'unpaid' }).delivery).toEqual({ missing: 'notApplicable' })
})

test.each(['draft', 'pending_approval', 'cancelled'] as const)('nothing is owed on a %s order', (status) => {
  expect(orderProgress({ status, delivery_state: 'none', invoice_state: 'none', payment_state: 'unpaid' })).toEqual({ delivery: null, invoicing: null, payment: null })
})
