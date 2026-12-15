import { Button, CardColumns, Panel } from '@mmerp/ui'
import { IconPlus } from '@tabler/icons-react'
import { useState } from 'react'
import { useController, useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { fieldId, Form, FormActions, type ErrorFields } from '@/shared/ui/form'
import { icon } from '@/shared/ui/theme'
import { emptyValue, type Field, type FieldGroup } from './fields'
import classes from './FieldForm.module.css'

type Values = Record<string, unknown>

const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v)

const normalized = <M,>(f: Field<M>, v: unknown) => (f.kind.normalize ? f.kind.normalize(v) : v)

// asked is what creating a record asks of a group: its fields marked create the user may see.
export const asked = <M,>(g: FieldGroup<M>) => g.fields.filter((f) => f.create && f.access !== 'hidden')

// patchOf is the new record as its fields send it: each value normalized and turned into its part
// of the model. Parts that are objects (the sensitive values) are merged, not replaced.
export function patchOf<M>(fields: Field<M>[], values: Values): Partial<M> {
  const patch: Values = {}
  for (const f of fields) {
    for (const [k, v] of Object.entries(f.toPatch(normalized(f, values[f.key])))) {
      const had = patch[k]
      patch[k] = isObject(had) && isObject(v) ? { ...had, ...v } : v
    }
  }
  return patch as Partial<M>
}

type Props<M> = {
  groups: FieldGroup<M>[]
  // What a new record starts from.
  initial: M
  // Creates the record from the values asked, resolving with its id.
  create: (values: Partial<M>) => Promise<number>
  onCreated: (id: number) => Promise<void> | void
  // API error codes shown at a field, by the field's key; other errors show as the form's banner.
  errorFields?: Record<string, string>
  submitLabel: string
  // The list the form's Cancel goes back to.
  cancelTo: string
}

// FieldForm creates a record from the FieldGroups its page reads and edits it with: the same cards
// in the same places, each field it asks as its kind's input, all saved at once. A value that is
// worked out or kept elsewhere is not asked; a group filled later waits behind its "Add …" button.
export function FieldForm<M>({ groups, initial, create, onCreated, errorFields, submitLabel, cancelTo }: Props<M>) {
  const fields = groups.flatMap(asked)
  const form = useForm<Values>({ defaultValues: Object.fromEntries(fields.map((f) => [f.key, f.start ? f.start(initial) : f.read(initial)])) })
  async function save(values: Values) {
    await onCreated(await create(patchOf(fields, values)))
  }
  const cards = groups.flatMap((g) => {
    const shown = asked(g)
    if (!shown.length) return []
    const Icon = g.icon
    return [
      {
        key: g.key,
        column: g.column,
        content: (
          <Panel title={g.title} icon={Icon && <Icon {...icon.text} aria-hidden />}>
            <GroupInputs fields={shown} later={g.later} />
          </Panel>
        ),
      },
    ]
  })
  return (
    <Form form={form} onSubmit={save} errorFields={errorFields as ErrorFields<Values>}>
      <CardColumns cards={cards} />
      <FormActions submitLabel={submitLabel} cancelTo={cancelTo} />
    </Form>
  )
}

function GroupInputs<M>({ fields, later }: { fields: Field<M>[]; later?: string }) {
  const [open, setOpen] = useState(!later)
  if (!open)
    return (
      // Where the fields will appear, so the card keeps its place on the page.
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
    <div className={classes.grid}>
      {fields.map((f) => (
        <div key={f.key} className={f.wide ? classes.wide : undefined}>
          <FieldInput field={f} />
        </div>
      ))}
    </div>
  )
}

function FieldInput<M>({ field: f }: { field: Field<M> }) {
  const { t } = useTranslation()
  const { field, fieldState } = useController({
    name: f.key,
    rules: {
      validate: (v) => {
        const value = normalized(f, v)
        if (f.required && emptyValue(value)) return t('shared.form.required')
        return f.kind.check?.(value, t) ?? true
      },
    },
  })
  const Editor = f.kind.Editor
  return (
    <Editor
      id={fieldId(f.key)}
      label={f.label}
      value={field.value}
      onChange={field.onChange}
      error={fieldState.error?.message}
      required={f.required}
      description={f.hint}
      options={f.kind.options ?? {}}
      autoFocus={false}
    />
  )
}
