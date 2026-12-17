import { describe, expect, it } from 'vitest'
import { arrange } from './arrange'
import { defineFields, type FieldGroup } from './fields'
import { kinds } from './kinds'

type M = { name: string; phone: string | null; dob: string | null }
const f = defineFields<M>()
const groups: FieldGroup<M>[] = [
  {
    key: 'main',
    title: 'Main',
    fields: [
      f.field('name', kinds.text(), { label: 'Name', access: 'editable', required: true }),
      f.field('phone', kinds.phone(), { label: 'Phone', access: 'editable' }),
      f.derived('age', { label: 'Age', value: 30 }),
    ],
  },
  { key: 'personal', title: 'Personal', later: 'Add', fields: [f.field('dob', kinds.date(), { label: 'Born', access: 'editable' })] },
]

describe('arrange', () => {
  it('builds sections from fields by key and keeps a group as it is', () => {
    const out = arrange(groups, [
      { key: 'who', title: 'Who', fields: ['name'] },
      { key: 'contact', title: 'Contact', fields: ['phone'], optional: true },
      { from: 'personal' },
    ])
    expect(out.map((g) => [g.key, g.fields.map((x) => x.key), g.optional ?? false])).toEqual([
      ['who', ['name'], false],
      ['contact', ['phone'], true],
      ['personal', ['dob'], false],
    ])
    expect(out[2]!.later).toBe('Add')
  })
  it('refuses a field asked on creation that no section places', () => {
    expect(() => arrange(groups, [{ key: 'who', title: 'Who', fields: ['name'] }, { from: 'personal' }])).toThrow(/phone/)
  })
  it('refuses a field placed twice or not found', () => {
    expect(() => arrange(groups, [{ key: 'a', title: 'A', fields: ['name', 'phone', 'name'] }, { from: 'personal' }])).toThrow(/twice/)
    expect(() => arrange(groups, [{ key: 'a', title: 'A', fields: ['nope'] }])).toThrow(/nope/)
  })
})
