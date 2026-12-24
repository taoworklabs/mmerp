import { expect, test } from 'vitest'
import { orderProgress, paidStage, quoteStateOf } from './values'

test('a confirmed order says how far it has come', () => {
  expect(orderProgress({ status: 'posted', delivery_state: 'full', invoice_state: 'partial', payment_state: 'unpaid' })).toEqual({ delivery: 'full', invoicing: 'partial', payment: 'none' })
})

test('an order of services alone has nothing to deliver', () => {
  expect(orderProgress({ status: 'posted', delivery_state: 'not_applicable', invoice_state: 'none', payment_state: 'unpaid' }).delivery).toEqual({ missing: 'notApplicable' })
})

test.each(['draft', 'pending_approval', 'cancelled'] as const)('nothing is owed on a %s order', (status) => {
  expect(orderProgress({ status, delivery_state: 'none', invoice_state: 'none', payment_state: 'unpaid' })).toEqual({ delivery: null, invoicing: null, payment: null })
})

test('an invoice says how much of it is paid once posted', () => {
  expect(paidStage({ status: 'posted', payment_state: 'partial' })).toBe('partial')
  expect(paidStage({ status: 'draft', payment_state: 'unpaid' })).toBeNull()
})

test('a confirmed quotation goes on to be ordered or to run out', () => {
  expect(quoteStateOf({ state: 'posted' }, { ordered: true, expired: true })).toEqual({ state: 'ordered' })
  expect(quoteStateOf({ state: 'posted' }, { ordered: false, expired: true })).toEqual({ state: 'expired' })
  expect(quoteStateOf({ state: 'posted' }, { ordered: false, expired: false })).toEqual({ state: 'posted' })
  expect(quoteStateOf({ state: 'draft' }, { ordered: false, expired: true })).toEqual({ state: 'draft' })
})

test('a cancellation waiting for the viewer is not hidden by what the quotation became', () => {
  const asked = { state: 'posted', notice: { severity: 'warning', text: 'x' } } as const
  expect(quoteStateOf(asked, { ordered: true, expired: false })).toEqual({ ...asked, state: 'ordered' })
})
