import type { Icon } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import type { StatusTone } from '../StatusBadge'

// Where a value shows; its definition decides its look there, never the page.
// cell: a table's cell, its column naming it. detail: beside its label on a record's page or preview.
// inline: among others on one line, under a title.
export type Place = 'cell' | 'detail' | 'inline'

// What a record named on a page is to it. primary: what the row or page is about. reference: one it
// points to (a contract's employee). metadata: said in passing (who created it).
export type EntityRole = 'primary' | 'reference' | 'metadata'

// What tells records of a type apart: the name with the code after it, the code with the name after
// it, or either alone.
export type Identity = 'name-first' | 'code-first' | 'name-only' | 'code-only'

export type EntityData = {
  id?: number
  name?: string | null
  code?: string | null
  // Set only when the name alone would not tell it apart (the parent of a department another shares its name with).
  qualifier?: string
}

// Why there is no value to show. Zero and false are values, never one of these.
export type Missing = { missing: 'absent' | 'notApplicable' | 'restricted' }

// null and '' are absent. undefined is left out on purpose: whoever reads the record says which case it is.
export type Maybe<V> = V | null | Missing

export type Severity = 'warning' | 'critical'

// StateLook is how one state of a lifecycle reads. One that waits for someone also says how it reads
// to who must act.
export type StateLook = { label: string; tone: StatusTone; icon?: Icon } & ({ waits?: undefined; mine?: undefined } | { waits: true; mine: string })

// StateData is a record's state, and what is true of it for this record and this viewer.
export type StateData<S extends string> = {
  state: S
  // Whose move it is, as the API says; left out when not known, so a state that waits still stands out.
  action?: 'me' | 'others'
  // Something wrong or due, judged and worded by the module.
  notice?: { severity: Severity; text: string; icon?: Icon }
}

export type Render<V> = (value: Maybe<V>, place: Place) => ReactNode

// How far something has come, as the server works it out; never told from figures here.
export type Stage = 'none' | 'partial' | 'full'

// An amount in the currency's smallest unit, as the API sends it.
export type MoneyData = { minor: number; currency: string }

// A decimal as the API sends it, a string, so no digit is lost on the way.
export type QuantityData = { value: string; unit?: string }
