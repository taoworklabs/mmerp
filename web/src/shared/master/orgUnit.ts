import type { OrgUnit } from '@/shared/api/core'
import { defineEntity } from '@/shared/value'

// orgUnit: a unit is its name alone; it has no code.
export const orgUnit = defineEntity({ identity: 'name-only' })

// sharedNames gives, for each unit whose name another unit in sight has too, the parent that tells
// them apart. Units whose parent the user may not see keep their name alone.
export function sharedNames(units: OrgUnit[]): Map<number, string> {
  const nameOf = new Map(units.map((u) => [u.id, u.name]))
  const seen = new Map<string, OrgUnit[]>()
  for (const u of units) {
    const key = u.name.trim().toLocaleLowerCase()
    seen.set(key, [...(seen.get(key) ?? []), u])
  }
  const out = new Map<number, string>()
  for (const group of seen.values()) {
    if (group.length < 2) continue
    for (const u of group) {
      const parent = u.parent_id === null ? undefined : nameOf.get(u.parent_id)
      if (parent) out.set(u.id, parent)
    }
  }
  return out
}
