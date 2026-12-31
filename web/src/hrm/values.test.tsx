import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import type { ReactNode } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { describe, expect, test, vi } from 'vitest'
import { hrmKeys } from './keys'
import { answerStateOf, employee, employeeOf, employeeState, employeeStateOf, policyChangeState } from './values'

vi.mock('react-i18next', () => ({ useTranslation: () => ({ t: (k: string) => k }) }))

const t = ((k: string, o?: { date?: string }) => (o?.date ? `${k} ${o.date}` : k)) as TFunction

// at renders where a page would be, the user being employee 7 as the personal space knows them.
function at(url: string, node: ReactNode) {
  const client = new QueryClient()
  client.setQueryData(hrmKeys.leaves.actions(), { allowed_actions: [], has_reports: true, self_employee_id: 7, self_employee_name: 'Tôi', self_jobs: [] })
  const fetched = vi.spyOn(globalThis, 'fetch')
  const html = renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={[url]}>{node}</MemoryRouter>
    </QueryClientProvider>,
  )
  expect(fetched).not.toHaveBeenCalled()
  fetched.mockRestore()
  return html
}
const named = (id: number) => ({ id, name: 'Lê Thu Hà', code: 'NV0001' })

describe('an employee named on a page', () => {
  const reference = employee.as('reference')
  test('leads to the profile in HRM', () => {
    expect(at('/hrm/leaves/1', reference.render(named(3), 'detail'))).toContain('href="/hrm/employees/3"')
  })
  test('in the personal space leads anywhere only for the user, to their own profile', () => {
    expect(at('/me/requests', reference.render(named(3), 'detail'))).not.toContain('href')
    expect(at('/me/requests', reference.render(named(7), 'detail'))).toContain('href="/me/profile"')
  })
  test('has no link of its own in a table, nor where the page is about them', () => {
    expect(at('/hrm/contracts', reference.render(named(3), 'cell'))).not.toContain('href')
    expect(at('/hrm/employees/3', employee.as('primary').render(named(3), 'detail'))).not.toContain('href')
  })
  test('without an id is a name, never a broken link', () => {
    expect(at('/hrm/leaves/1', reference.render({ name: 'Lê Thu Hà' }, 'detail'))).not.toContain('href')
  })
  test('on a document has a code but no link: its approver may not open the profile', () => {
    const html = at('/hrm/leaves/1', reference.render(employeeOf({ employee_code: 'NV0001', employee_name: 'Lê Thu Hà' }), 'detail'))
    expect(html).toContain('NV0001')
    expect(html).not.toContain('href')
  })
})

describe('who is about to leave', () => {
  test('is warned of only when the API says the day', () => {
    expect(employeeStateOf(t, { status: 'active', termination_date: null })).toEqual({ state: 'active' })
    expect(employeeStateOf(t, { status: 'active', termination_date: '2026-12-31' }).notice).toMatchObject({ severity: 'warning', text: expect.stringContaining('2026') })
    expect(employeeStateOf(t, { status: 'terminated', termination_date: '2026-01-31' })).toEqual({ state: 'terminated' })
  })
  test('still reads as active to a screen reader', () => {
    const html = at('/hrm/employees', employeeState.render(employeeStateOf(t, { status: 'active', termination_date: '2026-12-31' }), 'cell'))
    expect(html).toContain('hrm.employee.status.active')
    expect(html).toContain('hrm.employee.status.leaving')
  })
})

describe('where a legal entity stands on a question', () => {
  type Answer = Parameters<typeof answerStateOf>[0]['answers'][number]
  const stands = (...answers: Pick<Answer, 'outdated' | 'unserved_from'>[]) => answerStateOf({ answers: answers as Answer[] }).state
  test('is unconfirmed until someone answers', () => {
    expect(stands()).toBe('unconfirmed')
  })
  test('follows the latest answer', () => {
    expect(stands({ outdated: false, unserved_from: null }, { outdated: true, unserved_from: null })).toBe('confirmed')
    expect(stands({ outdated: false, unserved_from: '2027-02' })).toBe('held')
  })
  test('an answer that no longer counts comes before the payrolls it holds back', () => {
    expect(stands({ outdated: true, unserved_from: '2027-02' })).toBe('outdated')
  })
})

test('a proposed change says so to who may approve it, and only to them', () => {
  const pending = (action: 'me' | 'others') => at('/hrm/policy', policyChangeState.render({ state: 'pending', action }, 'cell'))
  expect(pending('me')).toContain('shared.document.status.awaiting_me')
  expect(pending('others')).toContain('hrm.policy.undecided')
  expect(pending('others')).not.toContain('awaiting_me')
})

test('a value that is not there says why', () => {
  const orgless = employee.as('reference')
  expect(at('/', orgless.render(null, 'cell'))).toContain('shared.value.absent')
  expect(at('/', orgless.render({ missing: 'restricted' }, 'cell'))).toContain('shared.sensitive.no_permission')
  expect(at('/', orgless.render({ missing: 'notApplicable' }, 'cell'))).toContain('shared.value.not_applicable')
})
