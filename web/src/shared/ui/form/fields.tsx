import { Checkbox, Combobox, DateInput, FileInput, MonthPickerInput, MultiSelect, NumberInput, PasswordInput, RadioGroup, Select, Textarea, TextInput } from '@mmerp/ui'
import { IconCalendar } from '@tabler/icons-react'
import type { ReactElement, ReactNode } from 'react'
import { useController, useFormContext, type RegisterOptions } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { calendarLocale, formatDate, formatDecimal, formatMonthShort, formatNumber } from '@/shared/i18n'
import { icon } from '../theme'
import { ReadValue, useDocumentForms, useLockedForm } from './DocumentForms'
import { fieldId } from './Form'
import classes from './Form.module.css'

// bare drops the visible label (kept as aria-label) and the description, for a field in a table
// cell under a column header that already names it. short takes a third of a FormSection row
// instead of half, for a value that is short whatever it holds (a date, a choice, a phone number).
// error shows a message the form's own validation does not hold (a check made over the whole form).
type Base = { name: string; label: string; required?: boolean; description?: string; readOnly?: boolean; bare?: boolean; short?: boolean; error?: string }

// Every field: label above, * when required, error under the input, checked on blur, on each
// change after that, and on submit.
// A read-only field shows only its value: no *, no description (the kit greys its box); on a
// document's page, the value as text (`text`), unless in a table cell, which has its own look.
function useField({ name, label, required, description, bare, short, readOnly, error }: Base, rules: RegisterOptions = {}) {
  const { t } = useTranslation()
  const onDocument = useDocumentForms()
  const { control } = useFormContext()
  const { field, fieldState } = useController({
    name,
    control,
    rules: { required: required ? t('shared.form.required') : false, ...rules },
  })
  return {
    field,
    common: {
      id: fieldId(name),
      label: bare ? undefined : label,
      'aria-label': bare ? label : undefined,
      required: required && !readOnly,
      description: bare || readOnly ? undefined : description,
      readOnly,
      error: fieldState.error?.message ?? error,
      onBlur: field.onBlur,
      ref: field.ref,
    },
    // short takes a third of a FormSection row through the kit's [data-short] hook.
    place: (el: ReactElement) => (short ? <div data-short="">{el}</div> : el),
    text: !!readOnly && !bare && onDocument,
  }
}

export function TextField(
  props: Base & {
    type?: 'text' | 'email' | 'tel'
    maxLength?: number
    multiline?: boolean
    wide?: boolean
    // Long text a locked document shows as "—" when empty, where having none says something.
    showEmpty?: boolean
    autoComplete?: string
    // An example of the format ("VD: 0912 345 678"), only where the label does not make it plain.
    placeholder?: string
    rules?: RegisterOptions
  },
) {
  const { field, common, place, text } = useField(props, props.rules)
  const locked = useLockedForm()
  const shared = {
    ...common,
    maxLength: props.maxLength,
    // A read-only field shows only its value; a sample there would read as data.
    placeholder: props.readOnly ? undefined : props.placeholder,
    value: field.value ?? '',
  }
  // Long text spans the whole row of a form grid through the kit's [data-full-row] hook.
  const row = (el: ReactElement) => (props.wide || props.multiline ? <div data-full-row="">{el}</div> : place(el))
  // A locked document leaves out a note nobody wrote.
  if (text && locked && props.multiline && !props.showEmpty && !field.value && !common.error) return null
  if (text) return row(<ReadValue id={common.id} label={props.label} error={common.error}>{field.value}</ReadValue>)
  if (props.multiline) return row(<Textarea {...shared} autosize minRows={2} onChange={(e) => field.onChange(e.currentTarget.value)} />)
  return row(<TextInput {...shared} type={props.type} autoComplete={props.autoComplete} onChange={(e) => field.onChange(e.currentTarget.value)} />)
}

// CodeField: an entry's code, typed or left empty to be issued at creation, read-only after.
export function CodeField({ name, label, existing }: { name: string; label: string; existing: boolean }) {
  const { t } = useTranslation()
  if (existing) return <TextField name={name} label={label} readOnly />
  return <TextField name={name} label={label} description={t('shared.form.code_hint')} maxLength={50} />
}

export function PasswordField(props: Base & { autoComplete?: string }) {
  const { t } = useTranslation()
  const { field, common, place } = useField(props)
  return place(
    <PasswordInput
      {...common}
      autoComplete={props.autoComplete ?? 'new-password'}
      value={field.value ?? ''}
      onChange={(e) => field.onChange(e.currentTarget.value)}
      visibilityLabels={{ show: t('shared.form.show_password'), hide: t('shared.form.hide_password') }}
    />,
  )
}

// parseDate reads a typed DD/MM/YYYY date; the default parser would take it as month first.
export function parseDate(input: string): string | null {
  const m = /^(\d{1,2})[/.-](\d{1,2})[/.-](\d{4})$/.exec(input.trim())
  if (!m) return null
  const [, d, mo, y] = m.map(Number) as [number, number, number, number]
  const date = new Date(Date.UTC(y, mo - 1, d))
  if (date.getUTCMonth() !== mo - 1 || date.getUTCDate() !== d) return null
  return date.toISOString().slice(0, 10)
}

// A date in a form shows a calendar and, while it can be edited, its format; a table cell has no
// room for either.
function dateLook({ bare, readOnly }: Base, format: string) {
  if (bare) return {}
  return { leftSection: <IconCalendar {...icon.text} />, placeholder: readOnly ? undefined : format }
}

// DateField holds a business date as YYYY-MM-DD; shown in the user's format, weeks start on Monday.
export function DateField(props: Base & { clearable?: boolean }) {
  const { t } = useTranslation()
  const { field, common, place, text } = useField(props)
  const clearing = useClearing(props.clearable, props.label)
  if (text) return place(<ReadValue id={common.id} label={props.label} error={common.error}>{field.value && formatDate(field.value)}</ReadValue>)
  return place(
    <DateInput
      {...common}
      {...dateLook(props, t('shared.form.date_placeholder'))}
      value={field.value ?? null}
      onChange={(v) => field.onChange(v ?? null)}
      parse={parseDate}
      format={formatDate}
      locale={calendarLocale()}
      labels={{ previousMonth: t('shared.form.previous_month'), nextMonth: t('shared.form.next_month') }}
      {...clearing}
    />,
  )
}

// MonthField holds a month as YYYY-MM, shown as MM/YYYY.
export function MonthField(props: Base & { clearable?: boolean }) {
  const { t } = useTranslation()
  const { field, common, place, text } = useField(props)
  const clearing = useClearing(props.clearable, props.label)
  if (text) return place(<ReadValue id={common.id} label={props.label} error={common.error}>{field.value && formatMonthShort(field.value)}</ReadValue>)
  return place(
    <MonthPickerInput
      {...common}
      {...dateLook(props, t('shared.form.month_placeholder'))}
      value={field.value ?? null}
      onChange={(v) => field.onChange(v)}
      format={formatMonthShort}
      locale={calendarLocale()}
      labels={{ previousYear: t('shared.form.previous_year'), nextYear: t('shared.form.next_year') }}
      {...clearing}
    />,
  )
}

// FileField holds one chosen file; accept narrows the picker, e.g. ".xlsx".
export function FileField(props: Base & { accept?: string }) {
  const { t } = useTranslation()
  const { field, common, place } = useField(props)
  return place(
    <FileInput
      {...common}
      accept={props.accept}
      value={field.value ?? null}
      onChange={(f) => field.onChange(f)}
      clearLabel={t('shared.form.clear', { field: props.label })}
    />,
  )
}

export type Option = { value: string; label: string }

// useClearing gives a kit select its clear button, named after the field.
export function useClearing(clearable: boolean | undefined, label: string): { clearable: true; clearLabel: string } | { clearable?: false } {
  const { t } = useTranslation()
  return clearable ? { clearable: true, clearLabel: t('shared.form.clear', { field: label }) } : {}
}

// useNothingFound is what a list with nothing to pick says: it has no options at all, or none match.
export function useNothingFound(data: Option[]) {
  const { t } = useTranslation()
  return data.length === 0 ? t('shared.form.no_options') : t('shared.form.nothing_found')
}

// SelectField can be typed into when there are more than seven options, or when onSearch looks
// them up as the user types. onChange runs after the user picks, e.g. to fill other fields from the choice.
// nothingFound replaces what an empty list says, e.g. that it failed to load. The searchable form
// also takes renderOption (an option of more than its label) and loading.
export function SelectField(
  props: Base & {
    data: Option[]
    clearable?: boolean
    onSearch?: (q: string) => void
    // previous is the value before this pick.
    onChange?: (v: string | null, previous: string | null) => void
    renderOption?: (o: Option) => ReactNode
    loading?: boolean
    nothingFound?: ReactNode
    // How the saved value reads once the document is no longer edited, when that is not its option's label.
    read?: ReactNode
  },
) {
  const { t } = useTranslation()
  const clearing = useClearing(props.clearable, props.label)
  const emptyText = useNothingFound(props.data)
  const { field, common, place, text } = useField(props)
  if (text) return place(<ReadValue id={common.id} label={props.label} error={common.error}>{(field.value && props.read) || optionLabel(props.data, field.value)}</ReadValue>)
  const shared = {
    ...common,
    data: props.data,
    nothingFound: props.nothingFound ?? emptyText,
    value: field.value ?? null,
    onChange: (v: string | null) => {
      const previous = field.value as string | null
      field.onChange(v)
      props.onChange?.(v, previous)
    },
  }
  if (props.data.length > 7 || props.onSearch)
    return place(
      <Combobox
        {...shared}
        {...clearing}
        onSearchChange={props.onSearch}
        renderOption={props.renderOption}
        loading={props.loading}
        loadingLabel={props.loading ? t('shared.form.searching') : undefined}
      />,
    )
  return place(<Select {...shared} {...clearing} />)
}

// RadioField asks for one of two to five fixed choices whose meaning has to be read before choosing;
// the rest is a SelectField. Nothing is chosen for the user where money, tax or access follows from it.
export function RadioField(props: Omit<Base, 'short' | 'bare'> & { data: readonly (Option & { description?: string })[] }) {
  const { field, common, place, text } = useField(props)
  if (text) return place(<ReadValue id={common.id} label={props.label} error={common.error}>{optionLabel([...props.data], field.value)}</ReadValue>)
  return <div data-full-row="">
      <RadioGroup {...common} data={props.data} value={field.value ?? null} onChange={field.onChange} />
    </div>
}

// optionLabel is what a chosen value reads as; a value missing from the options reads as itself.
const optionLabel = (data: Option[], value: string | null | undefined): ReactNode => (value ? (data.find((o) => o.value === value)?.label ?? value) : null)

// MultiSelectField holds several values from a list (e.g. several approvers), typed into to narrow it.
export function MultiSelectField(props: Base & { data: Option[]; max?: number }) {
  const { t } = useTranslation()
  const nothingFound = useNothingFound(props.data)
  const { field, common, place, text } = useField(props)
  if (text) return place(<ReadValue id={common.id} label={props.label} error={common.error}>{((field.value ?? []) as string[]).map((v) => optionLabel(props.data, v)).join(', ')}</ReadValue>)
  return place(
    <MultiSelect
      {...common}
      data={props.data}
      value={field.value ?? []}
      // Past max a pick is ignored.
      onChange={(v) => (props.max !== undefined && v.length > props.max ? undefined : field.onChange(v))}
      nothingFound={nothingFound}
      removeLabel={(item) => t('shared.form.remove_item', { item })}
    />,
  )
}

// A number field's form value may be a number, a numeric string or empty ('' or null).
const toNumber = (v: unknown) => (v === '' || v == null ? null : Number(v))

// separators of numbers follow the user's language: 1.234,5 in vi, 1,234.5 in en.
function useNumberLocale() {
  return useTranslation().i18n.language === 'en' ? 'en-US' : 'vi-VN'
}

// DecimalField holds a fractional quantity as a decimal string (e.g. "2.5"), never a float
// sent to the API; `scale` is the number of decimals the field allows.
// unit goes after the number inside the box (a line's "cái").
export function DecimalField(props: Base & { scale: number; step?: number; min?: number; allowNegative?: boolean; unit?: ReactNode }) {
  const locale = useNumberLocale()
  const { field, common, place, text } = useField(props)
  if (text) return place(<ReadValue id={common.id} label={props.label} error={common.error}>{formatDecimal(field.value, props.scale)}</ReadValue>)
  return place(
    <NumberInput
      {...common}
      // In a table column of figures the digits line up on the right.
      className={props.bare ? classes.money : undefined}
      value={toNumber(field.value)}
      onChange={(v) => field.onChange(v === null ? '' : String(v))}
      locale={locale}
      format={{ maximumFractionDigits: props.scale }}
      step={props.step}
      min={props.min ?? (props.allowNegative ? undefined : 0)}
      rightSection={props.unit}
    />,
  )
}

export function CheckboxField(props: Omit<Base, 'required'>) {
  const { t } = useTranslation()
  const { field, common, place, text } = useField(props)
  if (text) return place(<ReadValue id={common.id} label={props.label} error={common.error}>{t(field.value ? 'shared.form.yes' : 'shared.form.no')}</ReadValue>)
  return place(
    <Checkbox
      id={common.id}
      ref={common.ref}
      label={common.label}
      aria-label={common['aria-label']}
      description={common.description}
      error={common.error}
      checked={!!field.value}
      disabled={props.readOnly}
      onChange={field.onChange}
      onBlur={common.onBlur}
    />,
  )
}

// MoneyField holds an amount in minor units (đồng: whole numbers) with grouped digits.
export function MoneyField(props: Base & { min?: number }) {
  const locale = useNumberLocale()
  const { field, common, place, text } = useField(props)
  if (text) return place(<ReadValue id={common.id} label={props.label} error={common.error}>{toNumber(field.value) === null ? null : formatNumber(toNumber(field.value)!)}</ReadValue>)
  return place(
    <NumberInput
      {...common}
      className={classes.money}
      value={toNumber(field.value)}
      onChange={field.onChange}
      locale={locale}
      format={{ maximumFractionDigits: 0 }}
      min={props.min ?? 0}
    />,
  )
}

// IntegerField holds a whole number (a port, a year, a count of levels) without digit grouping,
// so 8080 and 2026 read as typed.
export function IntegerField(props: Base & { min?: number; max?: number; rules?: RegisterOptions }) {
  const { field, common, place, text } = useField(props, props.rules)
  if (text) return place(<ReadValue id={common.id} label={props.label} error={common.error}>{field.value == null ? null : String(field.value)}</ReadValue>)
  return place(
    <NumberInput
      {...common}
      value={toNumber(field.value)}
      onChange={field.onChange}
      format={{ maximumFractionDigits: 0, useGrouping: false }}
      min={props.min ?? 0}
      max={props.max}
    />,
  )
}
