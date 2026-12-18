import type { FieldSpan } from '@mmerp/ui'
import type { Icon as TablerIcon } from '@tabler/icons-react'
import type { TFunction } from 'i18next'
import type { ComponentType, ReactNode } from 'react'

// Who sees a field and who may change it, decided per field by the page's adapter.
export type Access = 'hidden' | 'readonly' | 'editable'

// A kind's settings (a select's choices, a length limit), handed to its Editor.
export type KindOptions = Record<string, unknown>

// What an editor gets: the draft, how to change it, and why it cannot be saved.
export type EditorProps<V> = {
  id: string
  label: string
  value: V
  onChange: (value: V) => void
  error?: string
  required?: boolean
  // A line under the input on what to enter.
  description?: string
  options: KindOptions
  // In a popover the input takes the focus at once; in a form of many fields none does.
  autoFocus?: boolean
  // In a new record's form: shown, not changed (the identity of a partner picked to build on).
  readOnly?: boolean
  // In a new record's form: the field was left, so it is checked now.
  onBlur?: () => void
}

// FieldKind is how one type of value is read, edited and checked. The shared kinds are in kinds.tsx;
// a module adds its own (a lookup of employees) with defineKind.
export type FieldKind<V> = {
  // The value as read; only called for a value that is not empty.
  display: (value: V) => ReactNode
  // A component declared once at module level, so a re-render of the page keeps its input (and
  // the focus in it); what differs between fields goes in options.
  Editor: ComponentType<EditorProps<V>>
  options?: KindOptions
  // Before checking and saving: trims text, turns '' into null.
  normalize?: (value: V) => V
  // A message (translated) when the draft cannot be saved, null when it can.
  check?: (value: V, t: TFunction) => string | null
  // Wider popover for an editor with more in it.
  width?: number
  // Columns a value of this kind takes by default: long text the whole row.
  span?: FieldSpan
  // Creating, its input takes a third of the row: a value short whatever it holds (a date, a choice).
  short?: boolean
}

export function defineKind<V>(kind: FieldKind<V>): FieldKind<V> {
  return kind
}

// Field is one value of a FieldGroup, typed against the model the page edits (M), not against what
// the API reads: its key, the value's type and its editor go together.
export type Field<M> = {
  key: string
  label: string
  access: Access
  required?: boolean
  // Columns of its section's grid it takes beyond one: two, or the whole row (an address).
  span?: FieldSpan
  // Creating, a third of the row for its input instead of half.
  short?: boolean
  // Shown under the input while editing: what to enter, where it is used.
  hint?: string
  kind: FieldKind<unknown>
  read: (model: M) => unknown
  // What saving the draft sends.
  toPatch: (value: unknown) => Partial<M>
  // Shown instead of the kind's display, e.g. a link to the manager.
  display?: (value: unknown, model: M) => ReactNode
  // Beside the value: an action of its own (show a masked value).
  extra?: ReactNode
  // The draft the editor opens with; by default the stored value.
  start?: (model: M) => unknown
  // The pencil's name when it does not "edit" (a masked value is replaced, not edited).
  editLabel?: string
  // Asked when the record is created (FieldForm); a value worked out or kept elsewhere is not.
  create: boolean
}

export type FieldGroup<M> = {
  key: string
  title: string
  icon?: TablerIcon
  // Under the title: what the section holds, or how it is guarded (each view of it is recorded).
  description?: string
  fields: Field<M>[]
  // On the title line: what else the group offers (show all its masked values).
  actions?: ReactNode
  // Creating, a group usually filled later (sensitive details) shows only this "Add …" button
  // until asked for.
  later?: string
  // Creating, the first group not needed to create the record, and those after it, stand apart
  // under a heading saying they can wait.
  optional?: boolean
}

type Options<M, V> = {
  label: string
  access: Access
  required?: boolean
  span?: FieldSpan
  hint?: string
  display?: (value: NonNullable<V>, model: M) => ReactNode
  // Not asked when creating: true by default.
  create?: boolean
}

function NoEditor() {
  return null
}

const isEmpty = (v: unknown) => v === null || v === undefined || v === ''

export function emptyValue(v: unknown): boolean {
  return isEmpty(v)
}

// spanOf is the columns a field asks for: its own, or its kind's.
const spanOf = (opts: { span?: FieldSpan }, kind?: { span?: FieldSpan }) => opts.span ?? kind?.span

// defineFields gives the field builders for a model: field('phone', kinds.phone(), …) only
// compiles when the model's phone holds what the phone kind edits.
export function defineFields<M>() {
  function field<K extends keyof M & string>(key: K, kind: FieldKind<M[K]>, opts: Options<M, M[K]>): Field<M> {
    return {
      key,
      label: opts.label,
      access: opts.access,
      required: opts.required,
      span: spanOf(opts, kind),
      short: kind.short,
      hint: opts.hint,
      kind: kind as FieldKind<unknown>,
      read: (m) => m[key],
      toPatch: (v) => ({ [key]: v }) as Partial<M>,
      display: opts.display && ((v, m) => opts.display!(v as NonNullable<M[K]>, m)),
      create: opts.create ?? true,
    }
  }
  // A value worked out from others (a tenure, a code once issued): shown, never edited.
  function derived(key: string, opts: { label: string; value: ReactNode; access?: Exclude<Access, 'editable'>; span?: FieldSpan }): Field<M> {
    return {
      key,
      label: opts.label,
      access: opts.access ?? 'readonly',
      span: spanOf(opts),
      kind: { display: () => opts.value, Editor: NoEditor },
      read: () => (isEmpty(opts.value) || opts.value === false ? null : opts.value),
      toPatch: () => ({}),
      create: false,
    }
  }
  // A value held outside the model, like a masked one: the page says how it reads, how a new one
  // starts and what saving it sends.
  function custom<V>(
    key: string,
    kind: FieldKind<V>,
    opts: {
      label: string
      access: Access
      value: V
      start?: V
      toPatch: (value: V) => Partial<M>
      extra?: ReactNode
      editLabel?: string
      hint?: string
      span?: FieldSpan
      required?: boolean
      create?: boolean
    },
  ): Field<M> {
    return {
      key,
      label: opts.label,
      access: opts.access,
      span: spanOf(opts, kind),
      short: kind.short,
      required: opts.required,
      hint: opts.hint,
      kind: kind as FieldKind<unknown>,
      read: () => opts.value,
      start: 'start' in opts ? () => opts.start : undefined,
      toPatch: (v) => opts.toPatch(v as V),
      extra: opts.extra,
      editLabel: opts.editLabel,
      create: opts.create ?? true,
    }
  }
  return { field, derived, custom }
}
