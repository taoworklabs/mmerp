import type { Field, FieldGroup } from './fields'

// One section of a new record's form: a group of its page as it is (from), or one made of fields
// taken by key from any of them, for a form ordered by what is asked first.
export type CreateSection =
  | { from: string; optional?: boolean }
  | { key: string; title: string; description?: string; fields: string[]; later?: string; optional?: boolean }

// arrange lays a record's groups out for its create page without touching how its own page shows
// them: the same fields, values and permissions in other sections. Every field a new record asks
// must be placed exactly once, so a field added to a group later is not silently left out.
export function arrange<M>(groups: FieldGroup<M>[], sections: CreateSection[]): FieldGroup<M>[] {
  const byKey = new Map(groups.flatMap((g) => g.fields.map((f) => [f.key, f] as const)))
  const placed = new Set<string>()
  const take = (f: Field<M>) => {
    if (placed.has(f.key)) throw new Error(`arrange: field ${f.key} placed twice`)
    placed.add(f.key)
    return f
  }
  const out = sections.map((s): FieldGroup<M> => {
    if ('from' in s) {
      const g = groups.find((x) => x.key === s.from)
      if (!g) throw new Error(`arrange: no group ${s.from}`)
      return { ...g, fields: g.fields.filter((f) => f.create).map(take), optional: s.optional }
    }
    const fields = s.fields.map((key) => {
      const f = byKey.get(key)
      if (!f) throw new Error(`arrange: no field ${key}`)
      return take(f)
    })
    return { key: s.key, title: s.title, description: s.description, later: s.later, optional: s.optional, fields }
  })
  const missed = [...byKey.values()].filter((f) => f.create && !placed.has(f.key)).map((f) => f.key)
  if (missed.length) throw new Error(`arrange: fields not placed: ${missed.join(', ')}`)
  return out
}
