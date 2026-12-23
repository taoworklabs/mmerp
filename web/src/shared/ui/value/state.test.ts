import { describe, expect, test } from 'vitest'
import { stateView } from './state'
import type { StateLook } from './types'

const active: StateLook = { label: 'active', tone: 'success' }
const cancelled: StateLook = { label: 'cancelled', tone: 'danger' }
const pending: StateLook = { label: 'pending', tone: 'warning', waits: true, mine: 'pending_mine' }
const critical = { severity: 'critical', text: 'Quá hạn' } as const
const warning = { severity: 'warning', text: 'Sắp hết hạn' } as const

describe('how much a state stands out', () => {
  test.each([
    ['an ordinary state is a dot', active, {}, 'dot'],
    ['one that ended is a dot too: nobody has to act', cancelled, {}, 'dot'],
    ['waiting for someone else is a dot', pending, { action: 'others' as const }, 'dot'],
    ['waiting for the viewer is a badge', pending, { action: 'me' as const }, 'badge'],
    ['waiting for who knows whom stays a badge', pending, {}, 'badge'],
    ['a notice says it all to the eye', active, { notice: warning }, 'heard'],
  ])('%s', (_, look, data, emphasis) => {
    expect(stateView(look, { state: 's', ...data }, 'cell').emphasis).toBe(emphasis)
  })
  test('on its own page every state is a badge', () => {
    expect(stateView(active, { state: 's' }, 'detail').emphasis).toBe('badge')
    expect(stateView(active, { state: 's', notice: warning }, 'detail').emphasis).toBe('badge')
  })
})

test('the words change only for who must act', () => {
  expect(stateView(pending, { state: 's', action: 'me' }, 'cell').label).toBe('pending_mine')
  expect(stateView(pending, { state: 's', action: 'others' }, 'cell').label).toBe('pending')
  expect(stateView(pending, { state: 's' }, 'detail').label).toBe('pending')
})

// What is critical is not hidden by the action asked of the viewer, nor the other way round.
test.each(['cell', 'inline', 'detail'] as const)('an action of mine and a critical notice both show, %s', (place) => {
  const view = stateView(pending, { state: 's', action: 'me', notice: critical }, place)
  expect(view).toMatchObject({ label: 'pending_mine', emphasis: 'badge', notice: { text: 'Quá hạn', mark: { tone: 'danger' } } })
})

test('a notice keeps its own severity, whatever the state is', () => {
  expect(stateView(active, { state: 's', notice: warning }, 'cell').notice?.mark.tone).toBe('warning')
  expect(stateView(cancelled, { state: 's', notice: critical }, 'cell').notice?.mark.tone).toBe('danger')
})
