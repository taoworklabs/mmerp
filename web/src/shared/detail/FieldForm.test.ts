import { expect, test } from 'vitest'
import { asked, patchOf } from './FieldForm'
import { defineFields, type FieldGroup } from './fields'
import { kinds } from './kinds'

type Model = { full_name: string; code: string | null; shift: number | null; sensitive?: { national_id?: string; tax_code?: string } }
const f = defineFields<Model>()

const secret = (name: 'national_id' | 'tax_code') =>
  f.custom(name, kinds.text<string | null>(), { label: name, access: 'editable', value: null, toPatch: (v) => (v ? { sensitive: { [name]: v } } : {}) })

const group: FieldGroup<Model> = {
  key: 'main',
  title: 'Main',
  column: 'start',
  fields: [
    f.field('full_name', kinds.text(), { label: 'Name', access: 'editable', required: true }),
    f.field('code', kinds.text(), { label: 'Code', access: 'editable' }),
    f.field('shift', kinds.number(), { label: 'Shift', access: 'editable', create: false }),
    f.derived('tenure', { label: 'Tenure', value: '4 years' }),
    f.field('code', kinds.text(), { label: 'Hidden', access: 'hidden' }),
    secret('national_id'),
    secret('tax_code'),
  ],
}

test('creating asks the fields marked create the user may see, not derived ones', () => {
  expect(asked(group).map((x) => x.label)).toEqual(['Name', 'Code', 'national_id', 'tax_code'])
})

test('the new record is each value normalized, its object parts merged', () => {
  const values = { full_name: '  An ', code: '  ', national_id: ' 0123 ', tax_code: 'T9' }
  expect(patchOf(asked(group), values)).toEqual({ full_name: 'An', code: null, sensitive: { national_id: '0123', tax_code: 'T9' } })
})

test('a part a field leaves out is not sent', () => {
  expect(patchOf(asked(group), { full_name: 'An', code: 'NV1', national_id: '', tax_code: '' })).toEqual({ full_name: 'An', code: 'NV1' })
})
