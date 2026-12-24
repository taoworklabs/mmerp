import { defineEntity } from '@/shared/value'

// The records more than one area names. A customer or a supplier is a partner in its role, told
// apart the same way.
export const partner = defineEntity({ identity: 'name-first' })
export const item = defineEntity({ identity: 'code-first' })
export const warehouse = defineEntity({ identity: 'name-first' })
// A document named in another's list or lines: its number is all that tells it apart.
export const docNumber = defineEntity({ identity: 'code-only' })
