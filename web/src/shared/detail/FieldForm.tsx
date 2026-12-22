import { Button, FieldCell, FieldGrid, FormColumns, Panel, SectionNav, SectionStack, Text } from '@mmerp/ui'
import { IconPlus } from '@tabler/icons-react'
import { useEffect, useRef, useState, type ReactNode } from 'react'
import { useController, useForm, useFormState, type UseFormReturn } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { fieldId, Form, FormActions, useInvalidBadge, type ErrorFields } from '@/shared/ui/form'
import { icon } from '@/shared/ui/theme'
import classes from './FieldForm.module.css'
import { emptyValue, type Field, type FieldGroup } from './fields'

// RecordValues is a new record's form: each asked field's draft under its key.
export type RecordValues = Record<string, unknown>
export type RecordForm = UseFormReturn<RecordValues>

const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v)

const normalized = <M,>(f: Field<M>, v: unknown) => (f.kind.normalize ? f.kind.normalize(v) : v)

// asked is what creating a record asks of a group: its fields marked create the user may see.
export const asked = <M,>(g: FieldGroup<M>) => g.fields.filter((f) => f.create && f.access !== 'hidden')

// patchOf is the new record as its fields send it: each value normalized and turned into its part
// of the model. Parts that are objects (the sensitive values) are merged, not replaced.
export function patchOf<M>(fields: Field<M>[], values: RecordValues): Partial<M> {
  const patch: RecordValues = {}
  for (const f of fields) {
    for (const [k, v] of Object.entries(f.toPatch(normalized(f, values[f.key])))) {
      const had = patch[k]
      patch[k] = isObject(had) && isObject(v) ? { ...had, ...v } : v
    }
  }
  return patch as Partial<M>
}

// useRecordForm is the form of a new record, starting from its blank model. An adapter makes it
// itself when its fields hang on each other (a picked partner fills the identity and locks it).
export function useRecordForm<M>(initial: M): RecordForm {
  return useForm<RecordValues>({ mode: 'onTouched', defaultValues: { ...(initial as RecordValues) } })
}

type Props<M> = {
  groups: FieldGroup<M>[]
  // What a new record starts from.
  initial: M
  // The adapter's own form (useRecordForm), when its fields depend on each other.
  form?: RecordForm
  // Creates the record, resolving with its id: the blank model with each asked field's value.
  // Returning undefined means create handled a failure itself (it offers the page something else).
  create: (record: M) => Promise<number | undefined>
  onCreated: (id: number) => Promise<void> | void
  // API error codes shown at a field, by the field's key; other errors show as the form's banner.
  errorFields?: Record<string, string>
  submitLabel: string
  // The list the form's Cancel goes back to.
  cancelTo: string
  // Above the sections: what the page has to say about the record being made (the company its tax
  // code already belongs to).
  children?: ReactNode
}

// FieldForm creates a record from the FieldGroups its page reads and edits it with (or the same
// fields arranged for creating): the sections in the order given, one under the other at the
// form's width, two inputs to a row (three when short), the ones that can wait under a heading of
// their own, a list of the sections beside them on a wide screen; all saved at once. A value that is
// worked out or kept elsewhere is not asked; a group filled later waits behind its "Add …" button.
// A field is checked when left; after a failed save each section counts its fields to fix.
export function FieldForm<M>({ groups, initial, form: given, create, onCreated, errorFields, submitLabel, cancelTo, children }: Props<M>) {
  const own = useRecordForm(initial)
  const form = given ?? own
  const fields = groups.flatMap(asked)
  async function save(values: RecordValues) {
    const id = await create({ ...initial, ...patchOf(fields, values) })
    if (id === undefined) return false
    await onCreated(id)
  }
  const shown = groups.flatMap((g) => {
    const fields = asked(g)
    return fields.length ? [{ group: g, fields }] : []
  })
  const section = ({ group: g, fields }: (typeof shown)[number]) => <Section key={g.key} group={g} fields={fields} initial={initial} />
  // The groups that can wait stand apart, after those the record needs.
  const split = shown.findIndex((s) => s.group.optional)
  const needed = split < 0 ? shown : shown.slice(0, split)
  const later = split < 0 ? [] : shown.slice(split)
  return (
    <Form form={form} onSubmit={save} errorFields={errorFields as ErrorFields<RecordValues>}>
      <FormColumns nav={shown.length >= navFrom && <Nav sections={shown} />}>
        {children}
        <SectionStack>{needed.map(section)}</SectionStack>
        {later.length > 0 && <Later>{later.map(section)}</Later>}
        <FormActions submitLabel={submitLabel} cancelTo={cancelTo} />
      </FormColumns>
    </Form>
  )
}

// From this many sections the form lists them beside it.
const navFrom = 4

const sectionId = (key: string) => `section-${key}`

function Later({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  return (
    <div className={classes.later}>
      <div className={classes.laterHead}>
        <Text size="sm" weight={600}>
          {t('shared.detail.optional_title')}
        </Text>
        <Text size="xs" tone="dimmed">
          {t('shared.detail.optional_hint')}
        </Text>
      </div>
      <SectionStack>{children}</SectionStack>
    </div>
  )
}

// Nav lists the sections; after a failed save each one says how many of its fields to fix.
function Nav<M>({ sections }: { sections: { group: FieldGroup<M>; fields: Field<M>[] }[] }) {
  const { t } = useTranslation()
  const { errors, submitCount } = useFormState()
  return (
    <SectionNav
      aria-label={t('shared.detail.sections')}
      items={sections.map(({ group: g, fields }) => {
        const invalid = submitCount > 0 ? fields.filter((f) => errors[f.key]).length : 0
        return { id: sectionId(g.key), label: g.title, invalid, invalidLabel: t('shared.form.section_invalid', { count: invalid }) }
      })}
    />
  )
}

function Section<M>({ group: g, fields, initial }: { group: FieldGroup<M>; fields: Field<M>[]; initial: M }) {
  const ref = useRef<HTMLElement>(null)
  const badge = useInvalidBadge(ref)
  // No icon: on a form the title says enough. Focusable, for the section list to move to.
  return (
    <Panel ref={ref} id={sectionId(g.key)} tabIndex={-1} className={classes.section} plain title={g.title} description={g.description} actions={badge}>
      <GroupInputs fields={fields} later={g.later} initial={initial} />
    </Panel>
  )
}

function GroupInputs<M>({ fields, later, initial }: { fields: Field<M>[]; later?: string; initial: M }) {
  const [open, setOpen] = useState(!later)
  const { errors } = useFormState({ name: fields.map((f) => f.key) })
  const failed = fields.find((f) => errors[f.key])
  // An error at a field behind the button (the server refused its value): show it and go there.
  useEffect(() => {
    if (!failed || open) return
    setOpen(true)
    requestAnimationFrame(() => document.getElementById(fieldId(failed.key))?.focus())
  }, [failed, open])
  if (!open)
    return (
      // Where the fields will appear, so the section keeps its place on the page.
      <div>
        <Button
          variant="light"
          leftSection={<IconPlus {...icon.button} />}
          onClick={() => {
            setOpen(true)
            // The button goes away; the keyboard carries on in the first field it opened.
            requestAnimationFrame(() => document.getElementById(fieldId(fields[0]!.key))?.focus())
          }}
        >
          {later}
        </Button>
      </div>
    )
  return (
    <FieldGrid inputs>
      {fields.map((f) => (
        <FieldCell key={f.key} span={f.span} size={f.short ? 'short' : undefined}>
          <FieldInput field={f} initial={initial} />
        </FieldCell>
      ))}
    </FieldGrid>
  )
}

function FieldInput<M>({ field: f, initial }: { field: Field<M>; initial: M }) {
  const { t } = useTranslation()
  const id = fieldId(f.key)
  // Shown, not asked: nothing to check.
  const readOnly = f.access === 'readonly'
  const { field, fieldState } = useController({
    name: f.key,
    // A value kept outside the model (a masked one) starts where the field says.
    defaultValue: f.start ? f.start(initial) : f.read(initial),
    rules: {
      validate: (v) => {
        if (readOnly) return true
        const value = normalized(f, v)
        if (f.required && emptyValue(value)) return t('shared.form.required')
        return f.kind.check?.(value, t) ?? true
      },
    },
  })
  const { ref } = field
  // A server error at the field focuses its input, found by id whatever the editor.
  useEffect(() => ref({ focus: () => document.getElementById(id)?.focus() }), [ref, id])
  const Editor = f.kind.Editor
  return (
    <Editor
      id={id}
      label={f.label}
      value={field.value}
      onChange={field.onChange}
      onBlur={field.onBlur}
      error={fieldState.error?.message}
      required={f.required && !readOnly}
      readOnly={readOnly}
      description={readOnly ? undefined : f.hint}
      options={f.kind.options ?? {}}
      autoFocus={false}
    />
  )
}
