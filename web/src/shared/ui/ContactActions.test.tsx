import { renderToStaticMarkup } from 'react-dom/server'
import { expect, test, vi } from 'vitest'
import { ContactActions } from './ContactActions'

// Base UI's tooltip loads the kit's own React in this server render; its trigger is all that counts.
vi.mock('@mmerp/ui', async (original) => ({ ...(await original<typeof import('@mmerp/ui')>()), Tooltip: ({ children }: { children: unknown }) => children }))

test('calls and writes through links named in full, and shows nothing without a contact', () => {
  expect(renderToStaticMarkup(<ContactActions phone={null} email="" />)).toBe('')
  const html = renderToStaticMarkup(<ContactActions phone="0912 345 678" email="an@example.com" />)
  expect(html).toContain('href="tel:0912345678"')
  expect(html).toContain('href="mailto:an@example.com"')
  expect(html).toContain('aria-label="shared.contact.call"')
  expect(html).toContain('aria-label="shared.contact.email"')
  expect(renderToStaticMarkup(<ContactActions email="an@example.com" />)).not.toContain('tel:')
})
