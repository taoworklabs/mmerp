import type { ColumnKind } from '@mmerp/ui'
import { CodeValue, ContactValue, EntityValue, MoneyValue, ProgressValue, QuantityValue, StateValue, whenPresent, type EntityData, type EntityLink, type EntityRole, type Identity, type MoneyData, type QuantityData, type Render, type Stage, type StateData, type StateLook } from '@/shared/ui/value'

// ValueDef is what a kind of value is, said once; pages pass it values and never choose a look.
export type ValueDef<V> = {
  // How a table lays its column out.
  kind: ColumnKind
  render: Render<V>
}

export type EntityDef = {
  // The record in the part it plays on the page.
  as: (role: EntityRole) => ValueDef<EntityData>
}

// defineEntity declares a type of record by what tells its records apart. link is the type's own, so
// moving a page to the definition keeps who may open what.
export function defineEntity({ identity, nature, link }: { identity: Identity; nature?: 'person'; link?: EntityLink }): EntityDef {
  return {
    as: (role) => ({
      kind: nature === 'person' ? 'person' : identity === 'code-only' ? 'code' : 'text',
      render: (value, place) => whenPresent(value, (v) => <EntityValue value={v} place={place} role={role} identity={identity} nature={nature} link={link} />),
    }),
  }
}

// Looks asks for every state of S and no other. S must be named: left out it is never, and a plain
// string would let a missing state through, so both are refused.
type Looks<S extends string> = [S] extends [never] ? never : string extends S ? never : Record<S, StateLook>

// defineState<Employee['status']>({ … }) declares how each state of a lifecycle reads. S is the API's
// own union: a state the API adds fails tsc here until it has a look.
export function defineState<S extends string = never>(looks: Looks<NoInfer<S>>): ValueDef<StateData<S>> {
  const all: Record<string, StateLook> = looks
  return {
    kind: 'status',
    render: (value, place) =>
      whenPresent(value, (v) => {
        const look = all[v.state]
        // A server newer than the page: nothing rather than a guess.
        return look ? <StateValue look={look} value={v} place={place} /> : null
      }),
  }
}

// defineActive declares whether a catalogue's record is still in use. labels are i18n keys, the
// type's own words ("Đang giao dịch").
export function defineActive({ on, off }: { on: string; off: string }): ValueDef<boolean> {
  const states = defineState<'on' | 'off'>({ on: { label: on, tone: 'success' }, off: { label: off, tone: 'neutral' } })
  return { kind: states.kind, render: (value, place) => whenPresent(value, (v) => states.render({ state: v ? 'on' : 'off' }, place)) }
}

// defineProgress declares something that comes in stages. what is the i18n key of its name;
// notApplicable the one said of a record that has none of it (an order of services has nothing to deliver).
export function defineProgress({ what, notApplicable }: { what: string; notApplicable?: string }): ValueDef<Stage> {
  return { kind: 'status', render: (value, place) => <ProgressValue value={value} place={place} what={what} notApplicable={notApplicable} /> }
}

// defineMoney declares an amount. unit 'column': the heading names the currency, so a cell leaves it
// out; 'row': it differs by record.
export function defineMoney({ unit }: { unit: 'column' | 'row' }): ValueDef<MoneyData> {
  return { kind: 'number', render: (value, place) => whenPresent(value, (v) => <MoneyValue value={v} bare={unit === 'column' && place === 'cell'} />) }
}

// defineQuantity declares a count or a measure; digits is how many decimals it may have, never rounded
// to fewer. unit as for money: 'column' when the heading names it (hours, days), 'row' when it differs.
export function defineQuantity({ unit, digits = 3 }: { unit: 'column' | 'row'; digits?: number }): ValueDef<QuantityData> {
  return { kind: 'number', render: (value, place) => whenPresent(value, (v) => <QuantityValue value={v} digits={digits} place={place} bare={unit === 'column' && place === 'cell'} />) }
}

export const phone: ValueDef<string> = { kind: 'code', render: (value, place) => whenPresent(value, (v) => <ContactValue kind="phone" value={v} place={place} />) }
export const email: ValueDef<string> = { kind: 'code', render: (value, place) => whenPresent(value, (v) => <ContactValue kind="email" value={v} place={place} />) }
// A code in a column of its own, beside the name it belongs to.
export const code: ValueDef<string> = { kind: 'code', render: (value, place) => whenPresent(value, (v) => <CodeValue value={v} place={place} />) }
