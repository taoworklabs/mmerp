import { expect, request, type APIRequestContext } from '@playwright/test'
import { admin, password } from './helpers'

export { password }

// signedInApi is an API client with its own session, for setting up data without the UI.
export async function signedInApi(baseURL: string, login = admin.login, password = admin.password): Promise<APIRequestContext> {
  const api = await request.newContext({ baseURL })
  const res = await api.post('/api/auth/login', { data: { login, password } })
  expect(res.status(), `login ${login}`).toBe(204)
  return api
}

export async function created(res: Promise<{ status(): number; json(): Promise<unknown>; text(): Promise<string> }>): Promise<number> {
  const r = await res
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { id: number }).id
}

// runId tags one spec file's data. Files run in parallel and may start in the same millisecond,
// so the time alone can repeat across them; the random tail keeps names apart.
export const runId = () => Date.now().toString(36) + Math.random().toString(36).slice(2, 6)

export async function ok(res: Promise<{ status(): number; text(): Promise<string> }>) {
  const r = await res
  expect([200, 204], await r.text()).toContain(r.status())
}

export async function createUser(api: APIRequestContext, login: string, grants: { role: string; unit: number | null }[]) {
  const id = await created(api.post('/api/users', { data: { login, name: login, password } }))
  for (const g of grants) {
    const [product, role] = g.role.split('.')
    await created(api.post(`/api/users/${id}/roles`, { data: { product, role, org_unit_id: g.unit } }))
  }
  return id
}

// paidNobodyBefore states that a company paid nobody in the year before month, its first here: asked
// before its first payroll closes.
export async function paidNobodyBefore(api: APIRequestContext, company: number, month = '2026-01') {
  const id = await created(api.post('/api/hrm/payroll-openings', { data: { legal_entity_id: company, first_month: month, nothing_paid: true } }))
  await ok(api.post(`/api/documents/hrm.payroll_opening/${id}/transitions`, { data: { to: 'posted', version: 1 } }))
}

// toFlow turns {approver, condition?} rule steps into a flow: a plain step, or a
// choose-one split of a single branch with no otherwise when there is a condition.
export function toFlow(steps: readonly { approver: unknown; condition?: unknown }[]) {
  return steps.map(({ approver, condition }) =>
    condition
      ? { split: { mode: 'one', branches: [{ condition, body: [{ step: { approver, approvals: 1, rejections: 1 } }] }] } }
      : { step: { approver, approvals: 1, rejections: 1 } },
  )
}

export function employee(code: string, unit: number, extra: Record<string, unknown> = {}) {
  return {
    code,
    full_name: `Nhân viên ${code}`,
    date_of_birth: null,
    gender: null,
    phone: null,
    email: null,
    address: null,
    org_unit_id: unit,
    job_title_id: null,
    national_id_issued_on: null,
    national_id_issued_by: null,
    national_id_expires_on: null,
    bank_name: null,
    emergency_name: null,
    emergency_relation: null,
    emergency_phone: null,
    manager_id: null,
    user_login: null,
    hire_date: '2026-01-05',
    termination_date: null,
    ...extra,
  }
}
