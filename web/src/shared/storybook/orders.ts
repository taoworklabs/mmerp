import type { Middleware } from 'openapi-fetch'
import type { components } from '@/shared/api/schema.gen'
import type { Doc, DocListItem } from '@/shared/api/sales'
import { units } from './employees'

type InboxItem = components['schemas']['InboxItem']
type Progress = [NonNullable<DocListItem['delivery_state']>, NonNullable<DocListItem['invoice_state']>, NonNullable<DocListItem['payment_state']>]

const nothing: Progress = ['none', 'none', 'unpaid']
const done: Progress = ['full', 'full', 'paid']

// Customer code, customer, day of December, unit, total, status, progress.
type Entry = [string, string, number, string, number, DocListItem['status'], Progress?]
const entries: Entry[] = [
  ['KH0012', 'Siêu thị Hòa Bình', 23, 'CN Hà Nội', 48_600_000, 'draft'],
  ['KH0003', 'Công ty TNHH MTV Thương mại và Dịch vụ Minh Phát', 23, 'CN Đà Nẵng', 312_450_000, 'pending_approval'],
  ['KH0027', 'Nhà hàng Sen Việt', 22, 'CN Hà Nội', 18_920_000, 'pending_approval'],
  ['KH0008', 'Khách sạn Biển Xanh', 22, 'CN Đà Nẵng', 96_000_000, 'posted', nothing],
  ['KH0015', 'Cửa hàng tiện lợi An Khang', 21, 'CN Hà Nội', 7_350_000, 'posted', ['partial', 'none', 'unpaid']],
  ['KH0041', 'Trường Tiểu học Nguyễn Du', 21, 'CN Hà Nội', 25_800_000, 'posted', ['full', 'none', 'unpaid']],
  ['KH0012', 'Siêu thị Hòa Bình', 18, 'CN Hà Nội', 154_275_000, 'posted', ['full', 'partial', 'partial']],
  ['KH0033', 'Công ty CP Xây dựng Trường Sơn', 18, 'CN Đà Nẵng', 1_284_600_000, 'posted', ['partial', 'partial', 'partial']],
  ['KH0019', 'Văn phòng Luật Đại Tín', 17, 'CN Hà Nội', 12_000_000, 'posted', ['not_applicable', 'full', 'unpaid']],
  ['KH0008', 'Khách sạn Biển Xanh', 16, 'CN Đà Nẵng', 64_800_000, 'posted', done],
  ['KH0022', 'Quán cà phê Góc Phố', 15, 'CN Hà Nội', 3_180_000, 'cancelled'],
  ['KH0027', 'Nhà hàng Sen Việt', 14, 'CN Hà Nội', 0, 'posted', ['full', 'full', 'paid']],
  ['KH0015', 'Cửa hàng tiện lợi An Khang', 11, 'CN Hà Nội', 9_640_000, 'posted', done],
  ['KH0003', 'Công ty TNHH MTV Thương mại và Dịch vụ Minh Phát', 10, 'CN Đà Nẵng', 208_000_000, 'posted', done],
]

// Orders as their list meets them: every status and stage, one of services alone, one worth nothing.
export const orders: DocListItem[] = entries.map(([customer_code, customer_name, day, org_unit_name, total, status, [delivery_state, invoice_state, payment_state] = nothing], i) => ({
  id: i + 1,
  number: `DH-2026-${String(146 - i).padStart(5, '0')}`,
  customer_id: Number(customer_code.slice(2)),
  customer_code,
  customer_name,
  date: `2026-12-${String(day).padStart(2, '0')}`,
  org_unit_name,
  total,
  status,
  delivery_state,
  invoice_state,
  payment_state,
  valid_until: null,
  expired: false,
  ordered: false,
  from_quote: false,
}))

const asked = (id: number, action: string): InboxItem => {
  const o = orders.find((x) => x.id === id)!
  return { action, date: o.date, doc_id: id, doc_type: 'sales.order', instance_id: id, number: o.number, on_behalf_of_name: null, step: 1, submitted_at: `${o.date}T03:00:00Z`, submitted_by_name: 'Phan Ngọc Lan' }
}

// The viewer is asked to approve the second order and the cancelling of the fourth; fail makes it unreadable.
export const inbox = { items: [asked(2, 'post'), asked(4, 'cancel')], fail: false }

// detail is an order's own page, its figures those of its row in the list.
function detail(o: DocListItem): Doc {
  const posted = o.status === 'posted'
  const moved = (state: 'none' | 'partial' | 'full' | 'not_applicable' | undefined, quantity: string, first: boolean) => (!posted || state === 'not_applicable' ? undefined : state === 'full' || (state === 'partial' && first) ? quantity : '0')
  const line = (i: number, item_code: string, description: string, quantity: string, unit: string, unit_price: number): Doc['lines'][number] => ({
    item_id: i + 1,
    item_code,
    description,
    quantity,
    unit,
    unit_price,
    amount: Math.round(Number(quantity) * unit_price),
    discount: 0,
    discount_percent: '0',
    vat: 0,
    vat_rate: '0',
    delivered: moved(o.delivery_state, quantity, i === 0),
    invoiced: moved(o.invoice_state, quantity, i === 0),
  })
  const ref = (prefix: string) => [{ id: o.id, number: `${prefix}-2026-${String(60 + o.id).padStart(5, '0')}`, status: 'posted' as const }]
  return {
    id: o.id,
    kind: 'order',
    version: 1,
    number: o.number,
    status: o.status,
    date: o.date,
    delivery_date: '2026-12-28',
    valid_until: null,
    org_unit_id: o.org_unit_name === 'CN Hà Nội' ? 2 : 3,
    org_unit_name: o.org_unit_name,
    customer: { id: o.customer_id, code: o.customer_code, name: o.customer_name, address: '12 Trần Phú', contact_name: null, email: null, phone: '0905 123 456', tax_code: '0401234567' },
    lines:
      o.delivery_state === 'not_applicable'
        ? [line(0, 'DV-TV', 'Tư vấn hợp đồng', '20', 'giờ', o.total / 20)]
        : [line(0, 'SP0107', 'Gạo ST25 túi 5kg', '20', 'thùng', Math.round(o.total * 0.03)), line(1, 'SP0231', 'Hạt điều rang muối', '2.5', 'tạ', Math.round(o.total * 0.16))],
    subtotal: o.total,
    discount_total: 0,
    max_discount: '0',
    vat_total: 0,
    total: o.total,
    payment_terms: 'Chuyển khoản trong 30 ngày',
    delivery_terms: 'Giao tại kho khách hàng',
    note: null,
    delivery_state: o.delivery_state,
    invoice_state: o.invoice_state,
    payment_state: o.payment_state,
    paid: o.payment_state === 'paid' ? o.total : o.payment_state === 'partial' ? Math.round(o.total * 0.4) : 0,
    deliveries: posted && (o.delivery_state === 'partial' || o.delivery_state === 'full') ? ref('GH') : [],
    invoices: posted && o.invoice_state !== 'none' ? ref('HB') : [],
    expired: false,
    ordered: false,
    // Null for an order entered directly, though the schema does not say so.
    order: null as unknown as Doc['order'],
    quote: null as unknown as Doc['quote'],
    allowed_actions: posted ? ['print', 'cancel'] : ['print'],
  }
}

// pick is the list the API would answer.
function pick(query: URLSearchParams) {
  const q = (query.get('q') ?? '').toLowerCase()
  const sort = query.get('sort') ?? '-date'
  const key = sort.replace('-', '') as 'date' | 'number' | 'total'
  const items = orders
    .filter((o) => `${o.number} ${o.customer_code} ${o.customer_name}`.toLowerCase().includes(q) && (['status', 'delivery_state', 'invoice_state', 'payment_state'] as const).every((k) => !query.get(k) || o[k] === query.get(k)))
    .sort((a, b) => (key === 'total' ? a.total - b.total : a[key].localeCompare(b[key])) * (sort.startsWith('-') ? -1 : 1))
  return { items, total: items.length }
}

const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

// ordersApi answers the reads of the order list, an order's page and the app shell.
export const ordersApi = (waiting: typeof inbox): Middleware => ({
  onRequest({ request, schemaPath }) {
    const url = new URL(request.url)
    if (schemaPath === '/approvals/inbox') return waiting.fail ? json({ code: 'unexpected_error' }, 500) : json({ items: waiting.items })
    if (schemaPath === '/sales/orders') return json(pick(url.searchParams))
    if (schemaPath === '/sales/orders/actions') return json({ allowed_actions: ['create'] })
    if (schemaPath === '/sales/orders/{id}') {
      const found = orders.find((o) => o.id === Number(url.pathname.split('/').pop()))
      return found ? json(detail(found)) : json({ code: 'not_found' }, 404)
    }
    if (schemaPath === '/org-units') return json(units)
    if (schemaPath === '/vat-rates') return json({ rates: [{ code: '0', valid_from: null, valid_to: null }] })
    if (schemaPath === '/documents/{type}/{id}/history') return json([])
    if (schemaPath === '/records/{type}/{id}/comments') return json({ max_length: 4000, allowed_actions: ['comment'], items: [] })
    if (schemaPath === '/records/{type}/{id}/attachments') return json({ hidden: false, max_mb: 20, accept: ['.pdf'], allowed_actions: ['attach'], items: [] })
    if (schemaPath === '/notifications/unread-count') return json({ count: 3 })
    return undefined
  },
})
