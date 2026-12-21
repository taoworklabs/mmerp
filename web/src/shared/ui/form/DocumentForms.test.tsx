import type { ReactNode } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { FormProvider, useForm } from 'react-hook-form'
import { expect, test } from 'vitest'
// Only the text path renders here: the kit's inputs load their own React in a server render.
import { DocumentForms } from './DocumentForms'
import { DateField, SelectField, TextField } from './fields'

function Fields({ readOnly }: { readOnly: boolean }) {
  const form = useForm({ defaultValues: { note: 'Giao giờ hành chính', date: '2026-12-10', kind: 'b', empty: '' } })
  return (
    <FormProvider {...form}>
      <TextField name="note" label="Ghi chú" readOnly={readOnly} />
      <DateField name="date" label="Ngày" readOnly={readOnly} />
      <SelectField name="kind" label="Loại" readOnly={readOnly} data={[{ value: 'a', label: 'Một' }, { value: 'b', label: 'Hai' }]} />
      <TextField name="empty" label="Trống" readOnly={readOnly} />
    </FormProvider>
  )
}

const render = (node: ReactNode) => renderToStaticMarkup(node)

test("on a document's page a read-only field reads as its value, not an input", () => {
  const html = render(
    <DocumentForms>
      <Fields readOnly />
    </DocumentForms>,
  )
  expect(html).not.toContain('<input')
  expect(html).toContain('Giao giờ hành chính')
  expect(html).toContain('10/12/2026')
  expect(html).toContain('Hai')
  expect(html).toContain('—')
})

test('locked, a value sits beside its label and a note nobody wrote is left out', () => {
  function Notes() {
    const form = useForm({ defaultValues: { written: 'Giao buổi sáng', none: '', handover: '' } })
    return (
      <FormProvider {...form}>
        <TextField name="written" label="Ghi chú" multiline readOnly />
        <TextField name="none" label="Không ghi" multiline readOnly />
        <TextField name="handover" label="Bàn giao" multiline showEmpty readOnly />
      </FormProvider>
    )
  }
  const html = render(
    <DocumentForms locked>
      <Notes />
    </DocumentForms>,
  )
  expect(html).toContain('Giao buổi sáng')
  expect(html).not.toContain('Không ghi')
  expect(html).toMatch(/Bàn giao.*—/)
})
