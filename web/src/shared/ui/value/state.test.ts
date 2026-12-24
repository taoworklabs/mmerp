import { expect, test } from 'vitest'
import { stateView } from './state'
import type { StateLook } from './types'

const active: StateLook = { label: 'active', tone: 'success' }
const cancelled: StateLook = { label: 'cancelled', tone: 'neutral' }
const pending: StateLook = { label: 'pending', tone: 'warning', mine: 'pending_mine' }
const critical = { severity: 'critical', text: 'Quá hạn' } as const
const warning = { severity: 'warning', text: 'Sắp hết hạn' } as const

test('a notice says it all in a table, and stands beside the state on the record\'s page', () => {
  expect(stateView(active, { state: 's' }, 'cell').heard).toBe(false)
  expect(stateView(active, { state: 's', notice: warning }, 'cell').heard).toBe(true)
  expect(stateView(active, { state: 's', notice: warning }, 'detail').heard).toBe(false)
})

test('the words change only for who must act', () => {
  expect(stateView(pending, { state: 's', action: 'me' }, 'cell').label).toBe('pending_mine')
  expect(stateView(pending, { state: 's', action: 'others' }, 'cell').label).toBe('pending')
  expect(stateView(pending, { state: 's' }, 'detail').label).toBe('pending')
})

// What is critical is not hidden by the action asked of the viewer, nor the other way round.
test.each(['cell', 'inline', 'detail'] as const)('an action of mine and a critical notice both show, %s', (place) => {
  const view = stateView(pending, { state: 's', action: 'me', notice: critical }, place)
  expect(view).toMatchObject({ label: 'pending_mine', heard: false, notice: { text: 'Quá hạn', mark: { tone: 'danger' } } })
})

test('a notice keeps its own severity, whatever the state is', () => {
  expect(stateView(active, { state: 's', notice: warning }, 'cell').notice?.mark.tone).toBe('warning')
  expect(stateView(cancelled, { state: 's', notice: critical }, 'cell').notice?.mark.tone).toBe('danger')
})
