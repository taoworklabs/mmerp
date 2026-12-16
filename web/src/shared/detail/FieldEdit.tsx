import { Button, CardColumns, FieldGrid, FieldPopover, FieldValue, Group, Panel, SectionStack, Stack, Text } from '@mmerp/ui'
import { createContext, use, useEffect, useId, useReducer, useRef, useState, type Dispatch, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { errorText } from '@/shared/i18n'
import { useLeaveGuard } from '@/shared/ui/form'
import { Notice } from '@/shared/ui/Notice'
import { icon } from '@/shared/ui/theme'
import { edited, editReducer, initialEditState, isConflict, lowerFirst, unchanged, type EditAction, type EditState } from './editState'
import { emptyValue, type Field, type FieldGroup } from './fields'

// How long "Đã lưu" stays beside a field after its save.
const savedNoteMs = 3000

type Ctx = {
  model: unknown
  state: EditState
  dispatch: Dispatch<EditAction>
  // Typed per page by useEdit; the context itself holds any model.
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  submit: (field: Field<any>) => Promise<void>
  reload: (keepDraft: boolean, key: string) => Promise<void>
  draft: boolean
}

const EditContext = createContext<Ctx | null>(null)

// How FieldGroups lays its groups out: cards in two columns; cards in one beside a side column
// (stacked); or the record layout's sections, unframed and parted by rules, in one column.
type Arrange = 'columns' | 'stacked' | 'sections'
const ArrangeContext = createContext<Arrange>('columns')

export function StackedFields({ children }: { children: ReactNode }) {
  return <ArrangeContext value="stacked">{children}</ArrangeContext>
}

export function SectionFields({ children }: { children: ReactNode }) {
  return <ArrangeContext value="sections">{children}</ArrangeContext>
}

type ProviderProps<M> = {
  // The record as the page edits it, at the version saves are made on.
  model: M
  // Sends one field's change; a version conflict (409 or 412) is shown in the field's editor.
  // The adapter refreshes the record (and whatever else the change touches) before resolving.
  save: (patch: Partial<M>) => Promise<unknown>
  // Loads the newer version after a conflict.
  reload: () => Promise<unknown>
  // A document's draft: a field's change goes into the draft the page saves as a whole, so its
  // button says so and nothing claims to be saved.
  mode?: 'record' | 'draft'
  children: ReactNode
}

// FieldEditProvider runs the field editors of one page: one open at a time, drafts kept when an
// editor is left, the save, its error or conflict, and "Đã lưu" after it.
export function FieldEditProvider<M>({ model, save, reload, mode = 'record', children }: ProviderProps<M>) {
  const { t } = useTranslation()
  const [state, dispatch] = useReducer(editReducer, initialEditState)
  // The latest props, so a save started before a refresh uses the record's new version.
  const latest = useRef({ model, save, reload })
  latest.current = { model, save, reload }
  const fades = useRef<ReturnType<typeof setTimeout>[]>([])
  useEffect(() => () => fades.current.forEach(clearTimeout), [])
  // A draft left in a closed editor is still an unsaved change: leaving asks first.
  const leave = useLeaveGuard(edited(state).length > 0 || state.saving !== null)

  async function submit(field: Field<M>) {
    const kind = field.kind
    const raw = state.drafts[field.key]
    const value = kind.normalize ? kind.normalize(raw) : raw
    const fail = (error: string) => dispatch({ type: 'failed', key: field.key, error })
    if (field.required && emptyValue(value)) return fail(t('shared.form.required'))
    const invalid = kind.check?.(value, t)
    if (invalid) return fail(invalid)
    if (unchanged(value, field.read(latest.current.model))) return dispatch({ type: 'cancel', key: field.key })
    dispatch({ type: 'saving', key: field.key })
    try {
      await latest.current.save(field.toPatch(value))
    } catch (err) {
      if (isConflict(err)) dispatch({ type: 'conflict', key: field.key })
      else fail(errorText(t, err))
      return
    }
    dispatch({ type: 'saved', key: field.key, note: mode === 'record' })
    if (mode === 'record') fades.current.push(setTimeout(() => dispatch({ type: 'fade', key: field.key }), savedNoteMs))
  }

  async function reloadAfterConflict(keepDraft: boolean, key: string) {
    await latest.current.reload()
    dispatch(keepDraft ? { type: 'reloaded' } : { type: 'cancel', key })
  }

  return (
    <EditContext value={{ model, state, dispatch, submit, reload: reloadAfterConflict, draft: mode === 'draft' }}>
      {children}
      {leave}
    </EditContext>
  )
}

function useEdit<M>() {
  const ctx = use(EditContext)
  if (!ctx) throw new Error('FieldGroups needs a FieldEditProvider')
  return ctx as Omit<Ctx, 'model'> & { model: M }
}

// FieldGroups is a record's values: its groups as sections (the record layout: unframed, parted by
// rules, in one column) or as cards (two columns, or one beside a side column), each field read as
// label over value and, where its access says so, edited in a popover anchored to it. A page puts
// some groups beside the values (who manages the employee) by naming the keys each place shows.
// A group whose fields are all hidden is left out.
export function FieldGroups<M>({ groups, keys }: { groups: FieldGroup<M>[]; keys?: string[] }) {
  const arrange = use(ArrangeContext)
  const shown = groups.flatMap((g) => {
    if (keys && !keys.includes(g.key)) return []
    const fields = g.fields.filter((f) => f.access !== 'hidden')
    return fields.length ? [{ group: g, fields }] : []
  })
  const panel = ({ group: g, fields }: (typeof shown)[number]) => {
    const Icon = g.icon
    return (
      <Panel key={g.key} plain={arrange === 'sections'} title={g.title} description={g.description} icon={Icon && <Icon {...icon.text} aria-hidden />} actions={g.actions}>
        <FieldGrid>
          {fields.map((f) => (
            <EditableField key={f.key} field={f} />
          ))}
        </FieldGrid>
      </Panel>
    )
  }
  if (arrange === 'sections') return shown.length > 0 && <SectionStack>{shown.map(panel)}</SectionStack>
  return <CardColumns cards={shown.map((s) => ({ key: s.group.key, column: arrange === 'stacked' ? 'start' : (s.group.column ?? 'start'), content: panel(s) }))} />
}

function EditableField<M>({ field }: { field: Field<M> }) {
  const { t } = useTranslation()
  const { model, state, dispatch, submit, reload, draft: draftMode } = useEdit<M>()
  const anchor = useRef<HTMLDivElement>(null)
  const pencil = useRef<HTMLButtonElement>(null)
  const id = useId()
  const key = field.key
  const value = field.read(model)
  const empty = emptyValue(value)
  const editable = field.access === 'editable'
  const open = state.open === key
  const kept = !open && edited(state).includes(key)
  const saving = state.saving === key
  const Editor = field.kind.Editor
  // A save or a cancel drops the draft while the popover is still closing; until it is gone the
  // editor keeps the last draft, since a kind's editor need not read a missing one.
  const hasDraft = key in state.drafts
  const [lastDraft, setLastDraft] = useState(state.drafts[key])
  if (hasDraft && state.drafts[key] !== lastDraft) setLastDraft(state.drafts[key])
  const cancel = () => dispatch({ type: 'cancel', key })
  const shown = empty ? t('shared.field.missing') : field.display ? field.display(value, model) : field.kind.display(value)
  const note = state.saved === key ? t('shared.detail.saved') : kept ? t('shared.detail.draft_kept') : undefined
  return (
    <>
      <FieldValue
        ref={anchor}
        label={field.label}
        span={field.span}
        empty={empty}
        active={open}
        extra={field.extra}
        note={note}
        editRef={pencil}
        editLabel={field.editLabel ?? t('shared.inline.edit', { label: field.label })}
        onEdit={editable ? () => dispatch({ type: 'open', key, start: field.start ? field.start(model) : value }) : undefined}
      >
        {shown}
      </FieldValue>
      {editable && (
        <FieldPopover
          open={open}
          anchor={anchor}
          finalFocus={pencil}
          width={field.kind.width}
          title={t('shared.detail.edit_title', { label: lowerFirst(field.label) })}
          closeLabel={t('shared.detail.close')}
          onClose={(reason) => (reason === 'escape' ? cancel() : dispatch({ type: 'leave' }))}
          onSubmit={() => void submit(field)}
          actions={
            <>
              <Button variant="default" disabled={saving} onClick={cancel}>
                {t('shared.inline.cancel')}
              </Button>
              <Button type="submit" loading={saving}>
                {draftMode ? t('shared.detail.apply') : t('shared.inline.save')}
              </Button>
            </>
          }
        >
          <Editor
            id={id}
            label={field.label}
            value={hasDraft ? state.drafts[key] : lastDraft}
            onChange={(v) => dispatch({ type: 'change', key, value: v })}
            error={state.errors[key]}
            required={field.required}
            description={field.hint}
            options={field.kind.options ?? {}}
            autoFocus
          />
          {state.conflict === key && (
            <Notice tone="warning">
              <Stack gap="xs">
                <Text size="sm">{t('shared.detail.conflict')}</Text>
                <Group gap="xs">
                  <Button size="xs" variant="default" onClick={() => void reload(true, key)}>
                    {t('shared.detail.conflict_reload')}
                  </Button>
                  <Button size="xs" variant="subtle" onClick={() => void reload(false, key)}>
                    {t('shared.detail.conflict_discard')}
                  </Button>
                </Group>
              </Stack>
            </Notice>
          )}
        </FieldPopover>
      )}
    </>
  )
}
