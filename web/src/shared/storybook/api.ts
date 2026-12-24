import type { Middleware } from 'openapi-fetch'
import { client } from '@/shared/api/client'
import type { Me, Role, TypeRule } from '@/shared/api/core'
import type { components } from '@/shared/api/schema.gen'

type OrgUnit = components['schemas']['OrgUnit']
type ListSettings = components['schemas']['ListSettings']

// The signed-in user samples pretend to be: components such as the activity feed read it.
export const me: Me = { authz_version: '0', id: 1, locale: 'vi', login: 'an.nguyen', name: 'Nguyễn Văn An', permissions: {}, products: [], products_with_data: [], must_change_password: false, timezone: 'Asia/Ho_Chi_Minh' }

export const orgUnits: OrgUnit[] = [
  { id: 1, kind: 'company', name: 'Công ty CP Demo', parent_id: null },
  { id: 2, kind: 'department', name: 'Kế toán', parent_id: 1 },
  { id: 3, kind: 'branch', name: 'Chi nhánh Hà Nội', parent_id: 1 },
  { id: 4, kind: 'department', name: 'Kinh doanh', parent_id: 3 },
]

// Saved columns and views live only as long as the tab.
const lists = new Map<string, ListSettings>()

const roles: Role[] = [{ product: 'hrm', role: 'hr', permissions: null, tenant_wide: false }]

const approvers = [
  { id: 2, login: 'binh.tran', name: 'Trần Thị Bình' },
  { id: 3, login: 'lan.nguyen', name: 'Nguyễn Thị Lan' },
]

const step = (approver: { kind: 'module' } | { kind: 'user'; user_ids: number[] }) => ({ step: { approver, approvals: 1, rejections: 1 } })

// More than three days go to both approvers in parallel, the rest to the direct manager.
const leaveRule = (): TypeRule => ({
  doc_type: 'hrm.leave_request',
  action: 'post',
  product: 'hrm',
  module_approvers: true,
  allowed_actions: ['save', 'delete'],
  fields: [{ key: 'days', kind: 'number', label: 'hrm.leave_request.field.days', ops: ['gt', 'lte'], searchable: false }],
  rule: {
    flow: [
      {
        split: {
          mode: 'one',
          branches: [
            {
              condition: { field: 'days', op: 'gt', value: '3' },
              body: [{ split: { mode: 'all', branches: [{ body: [step({ kind: 'user', user_ids: [2] })] }, { body: [step({ kind: 'user', user_ids: [3] })] }] } }],
            },
          ],
          otherwise: [step({ kind: 'module' })],
        },
      },
    ],
    max_levels: 3,
    fallback_product: 'hrm',
    fallback_role: 'hr',
  },
})

// The sample approval rule as last saved; a story that saves resets it first and reads it after.
export const approvalRule = {
  current: leaveRule(),
  reset() {
    this.current = leaveRule()
  },
}

// The sample draft a create page makes: how often it was sent, the code its sending is refused with,
// whether the answer to creating or sending it is lost, and what the submission query waits for.
export const submissions = {
  draft: 2,
  sent: 0,
  refuse: null as string | null,
  lose: null as 'create' | 'send' | null,
  ready: Promise.resolve(),
  reset() {
    this.sent = 0
    this.refuse = null
    this.lose = null
    this.ready = Promise.resolve()
  },
}

const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

// offline answers every API call of the stories and the catalogue in the browser, so it never reaches a server:
// the reads its components make come from samples, anything else fails as if offline.
export const offline: Middleware = {
  async onRequest({ request, schemaPath }) {
    if (schemaPath === '/org-units') return json(orgUnits)
    if (schemaPath === '/me/lists/{key}') {
      const key = new URL(request.url).pathname.split('/').pop() ?? ''
      if (request.method === 'PUT') lists.set(key, await request.json())
      return json(lists.get(key) ?? { columns: [], views: [] })
    }
    if (schemaPath === '/roles') return json(roles)
    if (schemaPath === '/approval-rules/users') return json(approvers)
    if (schemaPath === '/approval-rules') return json([approvalRule.current])
    if (schemaPath === '/approval-rules/{doc_type}' && request.method === 'PUT') {
      approvalRule.current = { ...approvalRule.current, rule: await request.json() }
      return new Response(null, { status: 204 })
    }
    if (schemaPath === '/documents/{type}/submission') {
      await submissions.ready
      return json({ allowed: true, approval: 'never' })
    }
    if (schemaPath === '/documents/{type}/{id}/approval') return json({ send_needs_approval: false })
    if (schemaPath === '/documents/{type}/{id}/transitions') {
      if (submissions.refuse) return json({ code: submissions.refuse }, 422)
      submissions.sent++
      if (submissions.lose === 'send') throw new TypeError('Failed to fetch')
      return json({ held: false, number: 'NP-2026-00002', status: 'posted' })
    }
    return json({ code: 'network_error' }, 503)
  },
}

// answering is a story's beforeEach giving a whole page its own reads: samples answers first, and
// what it returns nothing for falls to offline, which would otherwise answer everything.
export function answering(samples: Middleware) {
  return () => {
    client.eject(offline)
    client.use(samples, offline)
    return () => client.eject(samples)
  }
}
