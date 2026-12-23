// Checked by tsc, never run: each @ts-expect-error fails the build once the line under it is accepted.
import type { EmployeeListItem } from '@/shared/api/hrm'
import type { DocListItem } from '@/shared/api/sales'
import { defineEntity, defineState, phone, valueColumn } from './index'

const label = { label: 'x', tone: 'success' } as const
const waiting = { label: 'x', tone: 'warning', waits: true, mine: 'y' } as const

// The unions of the API, whole.
export const employee = defineState<EmployeeListItem['status']>({ active: label, terminated: label })
export const order = defineState<DocListItem['status']>({ draft: label, pending_approval: waiting, posted: label, cancelled: label })

// The API adds a state: the looks written before it no longer cover the union.
type Later = EmployeeListItem['status'] | 'suspended'
// @ts-expect-error suspended has no look
export const added = defineState<Later>({ active: label, terminated: label })

// @ts-expect-error a state the API does not have
export const unknownState = defineState<EmployeeListItem['status']>({ active: label, terminated: label, retired: label })

// @ts-expect-error the union must be named: from the object alone nothing would be missing
export const inferred = defineState({ active: label })

// @ts-expect-error a plain string would let any state be missing
export const widened = defineState<string>({ active: label })

// @ts-expect-error a state that waits says how it reads to who must act
export const wordless = defineState<'open'>({ open: { label: 'x', tone: 'warning', waits: true } })

const person = defineEntity({ identity: 'name-first', nature: 'person' })
// @ts-expect-error only the three roles
person.as('owner')
// @ts-expect-error a page cannot pick the look
person.as('primary').render({ name: 'An' }, 'cell', { avatar: false })

type Row = { phone?: string; tel: string | null }
export const readable = valueColumn(phone, { key: 'a', header: 'a', role: 'meta', value: (r: Row) => r.tel })
// @ts-expect-error undefined does not say why there is no value
export const vague = valueColumn(phone, { key: 'a', header: 'a', role: 'meta', value: (r: Row) => r.phone })
