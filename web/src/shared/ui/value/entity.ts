import type { EntityData, EntityRole, Identity, Place } from './types'

const maxCode = 20

// shortCode cuts a very long code in its middle: its start and its end are what tell codes apart.
export function shortCode(code: string): string {
  const chars = [...code]
  return chars.length <= maxCode ? code : `${chars.slice(0, 10).join('')}…${chars.slice(-9).join('')}`
}

type Part = { text: string; is: 'name' | 'code' }

// identify picks what names a record: its main part, and the one after it where there is room. A part
// the record lacks gives way to the other, whatever the type's identity; null when it has neither.
export function identify({ name, code }: EntityData, identity: Identity, place: Place, role: EntityRole): { main: Part; second?: Part } | null {
  const byName: Part | undefined = name ? { text: name, is: 'name' } : undefined
  const byCode: Part | undefined = code ? { text: code, is: 'code' } : undefined
  const codeLeads = identity === 'code-first' || identity === 'code-only'
  const main = codeLeads ? (byCode ?? byName) : (byName ?? byCode)
  if (!main) return null
  const alone = identity === 'name-only' || identity === 'code-only' || place === 'inline' || role === 'metadata'
  const other = main.is === 'code' ? byName : byCode
  return alone || !other ? { main } : { main, second: other }
}
