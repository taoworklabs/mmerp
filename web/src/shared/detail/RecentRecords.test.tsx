import type { UseQueryResult } from '@tanstack/react-query'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { expect, test } from 'vitest'
import { RecentRecords } from './RecentRecords'

type Order = { id: number; number: string }
const orders = (n: number): Order[] => Array.from({ length: n }, (_, i) => ({ id: i + 1, number: `DH-${i + 1}` }))
const query = (q: Partial<UseQueryResult<{ items: Order[] }>>) => q as UseQueryResult<{ items: Order[] }>

const render = (q: Partial<UseQueryResult<{ items: Order[] }>>) =>
  renderToStaticMarkup(
    <MemoryRouter>
      <RecentRecords title="Đơn hàng gần đây" seeAll={{ to: "/sales/orders?customer_id=7" }} query={query(q)} row={(o) => ({ key: o.id, href: `/sales/orders/${o.id}`, title: o.number })} />
    </MemoryRouter>,
  )

test('lists the latest three, each opening its page, and leads to the filtered list', () => {
  const html = render({ isPending: false, isError: false, data: { items: orders(5) } })
  expect(html).toContain('href="/sales/orders/1"')
  expect(html).toContain('href="/sales/orders/3"')
  expect(html).not.toContain('DH-4')
  expect(html).toContain('href="/sales/orders?customer_id=7"')
})

test('leaves no trace with none, or none the user may read', () => {
  expect(render({ isPending: false, isError: false, data: { items: [] } })).toBe('')
  expect(render({ isPending: false, isError: true })).toBe('')
})

test('holds its place while loading', () => {
  const html = render({ isPending: true, isError: false })
  expect(html).toContain('Đơn hàng gần đây')
  expect(html).not.toContain('href=')
})
