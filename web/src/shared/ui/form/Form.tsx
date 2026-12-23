import { Anchor, Badge, Button, FormBar, FormSection as KitFormSection, Group, Stack, Text } from '@mmerp/ui'
import { IconAlertCircle, type Icon as TablerIcon } from '@tabler/icons-react'
import { createContext, useContext, useEffect, useRef, useState, type FormEvent, type ReactNode, type RefObject } from 'react'
import { FormProvider, useFormContext, useFormState, type FieldErrors, type FieldValues, type UseFormReturn } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link, useBlocker } from 'react-router'
import { ApiError, isRefusal } from '@/shared/api/error'
import { errorText } from '@/shared/i18n'
import { useConfirm } from '../confirm'
import { ModalFooter } from '../ModalFooter'
import { Notice } from '../Notice'
import { icon } from '../theme'
import { CreateSendContext } from './createSend'
import { useDocumentForms, useLockedForm } from './DocumentForms'
import { fieldOfError, type ErrorFields } from './errorFields'
import classes from './Form.module.css'

export const fieldId = (name: string) => `field-${name.replaceAll('.', '-')}`

// Unsaved tells a page whether a form inside it holds edits not yet saved, so the page's own
// actions (Submit for approval) can ask to save first instead of dropping them.
type Unsaved = { dirty: boolean; set: (dirty: boolean) => void }
const UnsavedContext = createContext<Unsaved | null>(null)

export function UnsavedProvider({ children }: { children: ReactNode }) {
  const [dirty, set] = useState(false)
  return <UnsavedContext.Provider value={{ dirty, set }}>{children}</UnsavedContext.Provider>
}

// useLeaveGuard asks before leaving the page (in the app, or closing the tab) while dirty; render
// the dialog it returns.
export function useLeaveGuard(dirty: boolean): ReactNode {
  const { t } = useTranslation()
  const blocker = useBlocker(({ currentLocation, nextLocation }) => dirty && currentLocation.pathname + currentLocation.search !== nextLocation.pathname + nextLocation.search)
  const [ask, dialog] = useConfirm()
  useEffect(() => {
    if (blocker.state !== 'blocked') return
    void ask({ title: t('shared.form.leave_title'), message: t('shared.form.leave_unsaved'), confirmLabel: t('shared.form.leave'), danger: true }).then((ok) =>
      ok ? blocker.proceed() : blocker.reset(),
    )
  }, [blocker, ask, t])
  useEffect(() => {
    if (!dirty) return
    const onUnload = (e: BeforeUnloadEvent) => e.preventDefault()
    window.addEventListener('beforeunload', onUnload)
    return () => window.removeEventListener('beforeunload', onUnload)
  }, [dirty])
  return dialog
}

// useUnsaved is true while a form of the page has unsaved edits; false outside a provider.
export function useUnsaved() {
  return useContext(UnsavedContext)?.dirty ?? false
}

// errorNames lists the dotted names of every field with an error, lines of a list included.
function errorNames(errors: FieldErrors, prefix = ''): string[] {
  return Object.entries(errors).flatMap(([key, e]) => {
    if (!e || typeof e !== 'object') return []
    const name = prefix + key
    return typeof e.message === 'string' ? [name] : errorNames(e as FieldErrors, `${name}.`)
  })
}

// invalidInputs are the inputs of the fields with an error, in reading order.
function invalidInputs(errors: FieldErrors): HTMLElement[] {
  return errorNames(errors)
    .map((n) => document.getElementById(fieldId(n)))
    .filter((el): el is HTMLElement => el !== null)
    .sort((a, b) => (a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING ? -1 : 1))
}

// focusInvalid focuses the first invalid input after `after` (from the top when null, wrapping
// round at the end) and brings it to the middle of the screen. It returns the focused input.
function focusInvalid(errors: FieldErrors, after: HTMLElement | null): HTMLElement | undefined {
  const inputs = invalidInputs(errors)
  const next = (after && inputs.find((el) => after.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING)) || inputs[0]
  next?.focus({ preventScroll: true })
  // Scroll what took the focus: a checkbox's id is on a hidden input that hands focus to its box.
  const focused = document.activeElement instanceof HTMLElement ? document.activeElement : next
  focused?.scrollIntoView({ block: 'center' })
  return next
}

type Props<T extends FieldValues> = {
  form: UseFormReturn<T>
  // Returning false means onSubmit handled a failure itself (set errors on fields): the form keeps its edits.
  onSubmit: (values: T) => Promise<unknown>
  // API error codes shown at a field; other errors show as a banner.
  errorFields?: ErrorFields<T>
  id?: string
  children: ReactNode
}

// Form wires a React Hook Form to the rules every form follows: a failed submit focuses the
// first invalid field, API errors at their field, Ctrl+S to save, and a confirmation before
// leaving with unsaved changes.
export function Form<T extends FieldValues>({ form, onSubmit, errorFields, id, children }: Props<T>) {
  const { t } = useTranslation()
  const [banner, setBanner] = useState<string | null>(null)
  const ref = useRef<HTMLFormElement>(null)
  // dirtyFields, not isDirty: a field registered without a default value (an untouched
  // SensitiveField) makes isDirty true although nothing was edited.
  const { dirtyFields, isSubmitting } = form.formState

  const createSend = useContext(CreateSendContext)
  const save = form.handleSubmit(
    async (values) => {
      setBanner(null)
      try {
        if ((await onSubmit(values)) !== false) form.reset(values)
      } catch (err) {
        if (!isRefusal(err)) createSend?.lost()
        const field = err instanceof ApiError ? fieldOfError(errorFields, err) : undefined
        if (field) form.setError(field, { message: errorText(t, err) }, { shouldFocus: true })
        else setBanner(errorText(t, err))
      }
    },
    // After React Hook Form's own focus, which follows registration order rather than the page.
    (errors) => void requestAnimationFrame(() => focusInvalid(errors, null)),
  )
  const submit = (e?: FormEvent) => {
    // Ctrl+S while the draft is being created and sent would send it a second time.
    if (createSend && isSubmitting) return e?.preventDefault()
    createSend?.begin()
    return save(e)
  }

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key === 's' && ref.current?.contains(document.activeElement)) {
        e.preventDefault()
        void submit()
      }
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [submit])

  const dirty = Object.keys(dirtyFields).length > 0 && !isSubmitting
  // A save in flight still counts as unsaved for the page: if it fails, the edits and the error
  // must still be there (a modal must not have closed on an outside click meanwhile).
  const unsaved = dirty || isSubmitting
  const report = useContext(UnsavedContext)?.set
  useEffect(() => {
    report?.(unsaved)
    return () => report?.(false)
  }, [report, unsaved])
  const dialog = useLeaveGuard(dirty)

  return (
    <FormProvider {...form}>
      <form ref={ref} id={id} onSubmit={submit} noValidate>
        <Stack gap="md">
          {banner && (
            <Notice tone="danger">
              {banner}
            </Notice>
          )}
          {children}
        </Stack>
      </form>
      {dialog}
    </FormProvider>
  )
}

// useInvalidBadge is, after a failed submit, the number of fields still to fix inside `within` (a
// section, a card), as a badge for its title; nothing while there are none.
export function useInvalidBadge(within: RefObject<HTMLElement | null>): ReactNode {
  const { t } = useTranslation()
  const { errors, submitCount } = useFormState()
  const [count, setCount] = useState(0)
  // Which fields are inside is known only from the page, so count after rendering.
  useEffect(() => setCount(submitCount > 0 ? invalidInputs(errors).filter((el) => within.current?.contains(el)).length : 0))
  return (
    count > 0 && (
      <Badge tone="danger" className={classes.count} aria-label={t('shared.form.section_invalid', { count })}>
        {count}
      </Badge>
    )
  )
}

// FormSection groups fields under a title. From 1280px the title and description sit in a
// left column and the fields on six columns on the right: half a row each, a third when short,
// the whole row when wide; below that, everything is one column.
// wide puts the title on top and gives the content the whole width, for a table of lines.
// compact puts the title on top too, with four fields to a row, for a short request of a few fields.
// On a document's page (DocumentForms) the title is always on top, two fields to a row however
// short the request: the column beside the context column has no room for four.
// Once the document is locked the fields are one list, label left, without the icon and the hint on
// filling them in; a wide section keeps its own.
// After a failed submit its title carries the number of its fields still to fix.
export function FormSection({ title, description, icon: Icon, wide, compact, children }: { title: string; description?: string; icon?: TablerIcon; wide?: boolean; compact?: boolean; children: ReactNode }) {
  const ref = useRef<HTMLFieldSetElement>(null)
  const badge = useInvalidBadge(ref)
  // A document's page reads like a record's: the title over the fields, no column beside them.
  const onDocument = useDocumentForms()
  const locked = useLockedForm()
  return (
    <KitFormSection
      ref={ref}
      title={title}
      description={locked && !wide ? undefined : description}
      layout={wide ? 'wide' : locked ? 'list' : onDocument ? 'top' : compact ? 'compact' : 'side'}
      icon={Icon && !locked && <Icon {...icon.text} aria-hidden />}
      badge={badge}
    >
      {children}
    </KitFormSection>
  )
}

// FormRow spans the whole row of a FormSection, for what is not one field (a table, totals).
export function FormRow({ children }: { children: ReactNode }) {
  return <KitFormSection.Row>{children}</KitFormSection.Row>
}

// InputRow puts controls (a checkbox, a remove button) on one line level with the inputs beside
// it in a FormSection, rather than with their labels.
export function InputRow({ children }: { children: ReactNode }) {
  return <KitFormSection.InputRow>{children}</KitFormSection.InputRow>
}

// FormActions is a form's footer: its buttons on the right. The submit button shows its busy
// state only after 300ms, so quick saves do not flicker. After a failed submit a line beside
// the buttons counts the fields still to fix and steps through them. On a page (no onCancel,
// which only modals pass) the footer sticks to the bottom of the screen, its rule across the
// page. Editing a record, it shows only once something is edited or a
// submit failed, says so and offers to discard the changes; creating one (cancelTo, the list to
// go back to) it shows from the start, with Cancel, and with "create and send" where the page offers
// it; noSend hides that while what is being created cannot be sent yet.
export function FormActions({ submitLabel, onCancel, cancelLabel, cancelTo, noSend }: { submitLabel: string; onCancel?: () => void; cancelLabel?: string; cancelTo?: string; noSend?: boolean }) {
  const { t } = useTranslation()
  const { formState, reset } = useFormContext()
  const { errors, submitCount, dirtyFields } = useFormState()
  const offered = useContext(CreateSendContext)
  const [slow, setSlow] = useState(false)
  const last = useRef<HTMLElement | null>(null)
  const [ask, dialog] = useConfirm()
  const invalid = submitCount > 0 ? errorNames(errors).length : 0
  const page = !onCancel
  const dirty = page && !cancelTo && Object.keys(dirtyFields).length > 0
  useEffect(() => {
    if (!formState.isSubmitting) return setSlow(false)
    const timer = setTimeout(() => setSlow(true), 300)
    return () => clearTimeout(timer)
  }, [formState.isSubmitting])
  async function discard() {
    if (await ask({ title: t('shared.form.discard_title'), message: t('shared.form.discard_message'), confirmLabel: t('shared.form.discard'), danger: true })) reset()
  }
  const send = page && cancelTo && !noSend ? offered : null
  const sendButton = send && (
    // Not a submit button: Enter in a field presses the form's first one, which must stay the draft's.
    <Button
      variant={send.primary ? undefined : 'default'}
      loading={slow && send.sending}
      disabled={formState.isSubmitting}
      onClick={(e) => {
        send.arm()
        e.currentTarget.form?.requestSubmit()
      }}
    >
      {send.label}
    </Button>
  )
  // Cancel is quiet beside the primary button; the buttons keep together, the error line wraps first.
  const alert = invalid > 0 && (
    <Group gap="xxs" role="alert" wrap={false} className={classes.alert}>
      <IconAlertCircle {...icon.text} aria-hidden />
      <Text size="sm" tone="danger">
        {t('shared.form.invalid', { count: invalid })} ·
      </Text>
      <Anchor render={<button />} type="button" size="sm" onClick={() => (last.current = focusInvalid(errors, last.current) ?? null)}>
        {t('shared.form.next_invalid')}
      </Anchor>
    </Group>
  )
  const actions = (
    <Group gap="sm" justify="end" wrap={!!send}>
      {dirty && (
        <Button variant="default" onClick={() => void discard()}>
          {t('shared.form.discard')}
        </Button>
      )}
      {onCancel && (
        <Button variant="subtle" tone="neutral" onClick={onCancel}>
          {cancelLabel}
        </Button>
      )}
      {page && cancelTo && (
        <Button variant="subtle" tone="neutral" render={<Link to={cancelTo} />}>
          {t('shared.form.cancel')}
        </Button>
      )}
      {!send?.primary && sendButton}
      <Button type="submit" variant={send?.primary ? 'default' : undefined} loading={slow && !send?.sending} disabled={formState.isSubmitting}>
        {submitLabel}
      </Button>
      {send?.primary && sendButton}
    </Group>
  )
  if (!page)
    return (
      <ModalFooter>
        {alert}
        {actions}
      </ModalFooter>
    )
  if (!cancelTo && !dirty && invalid === 0) return null
  // The state sits beside the buttons it is about; the error line, when shown, says more.
  return (
    <>
      <FormBar
        status={
          <>
            {dirty && invalid === 0 && (
              <Group gap="xs" wrap={false} role="status">
                <FormBar.UnsavedDot />
                <Text size="sm">{t('shared.form.unsaved')}</Text>
              </Group>
            )}
            {alert}
          </>
        }
      >
        {actions}
      </FormBar>
      {dialog}
    </>
  )
}
