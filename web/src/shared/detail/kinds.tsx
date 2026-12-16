import { Anchor, Checkbox, Combobox, DateInput, NumberInput, PasswordInput, Select, Textarea, TextInput } from '@mmerp/ui'
import { IconCalendar } from '@tabler/icons-react'
import type { ComponentType } from 'react'
import { useTranslation } from 'react-i18next'
import { calendarLocale, formatDate, formatMoney, formatNumber } from '@/shared/i18n'
import { OrgUnitSelect, SensitiveValue, type Option } from '@/shared/ui/form'
import { parseDate, useClearing } from '@/shared/ui/form/fields'
import { icon } from '@/shared/ui/theme'
import type { EditorProps, FieldKind } from './fields'

type Text = string | null | undefined
type Num = number | null | undefined
type Flag = boolean | null | undefined

// Text is trimmed and '' stored as null, so clearing a value clears it.
const trimmed = <V extends Text>(v: V): V => ((typeof v === 'string' ? v.trim() || null : v) ?? null) as V

function TextEditor({ id, label, value, onChange, error, required, description, options, autoFocus, readOnly, onBlur }: EditorProps<Text>) {
  return (
    <TextInput
      id={id}
      label={label}
      description={description}
      required={required}
      value={value ?? ''}
      error={error}
      type={options.type as 'text' | 'tel' | 'email' | undefined}
      maxLength={options.maxLength as number | undefined}
      autoComplete={(options.autoComplete as string | undefined) ?? 'off'}
      autoFocus={autoFocus}
      readOnly={readOnly}
      onBlur={onBlur}
      onChange={(e) => onChange(e.currentTarget.value)}
    />
  )
}

function TextareaEditor({ id, label, value, onChange, error, required, description, options, autoFocus, readOnly, onBlur }: EditorProps<Text>) {
  return (
    <Textarea
      id={id}
      label={label}
      description={description}
      required={required}
      value={value ?? ''}
      error={error}
      maxLength={options.maxLength as number | undefined}
      autosize
      minRows={3}
      autoFocus={autoFocus}
      readOnly={readOnly}
      onBlur={onBlur}
      onChange={(e) => onChange(e.currentTarget.value)}
    />
  )
}

// DateEditor is the date kind's input, for a module's own kind made of dates (a leave's period).
export function DateEditor({ id, label, value, onChange, error, required, description, autoFocus, readOnly, onBlur }: EditorProps<Text>) {
  const { t } = useTranslation()
  const clearing = useClearing(!required, label)
  return (
    <DateInput
      id={id}
      label={label}
      description={description}
      required={required}
      value={value ?? null}
      error={error}
      onChange={(v) => onChange(v ?? null)}
      parse={parseDate}
      format={formatDate}
      locale={calendarLocale()}
      labels={{ previousMonth: t('shared.form.previous_month'), nextMonth: t('shared.form.next_month') }}
      leftSection={<IconCalendar {...icon.text} />}
      placeholder={t('shared.form.date_placeholder')}
      autoFocus={autoFocus}
      readOnly={readOnly}
      onBlur={onBlur}
      {...clearing}
    />
  )
}

// CheckboxEditor is a yes or no inside a module's own kind (a leave's half days).
export function CheckboxEditor({ id, label, value, onChange, description, disabled }: EditorProps<boolean> & { disabled?: boolean }) {
  return <Checkbox id={id} label={label} description={description} checked={value} onChange={onChange} disabled={disabled} />
}

function SelectEditor({ id, label, value, onChange, error, required, description, options, autoFocus, readOnly, onBlur }: EditorProps<Text | Num | Flag>) {
  const clearing = useClearing(!required, label)
  const data = options.choices as Option[]
  // Choices are strings; a kind over ids or a flag turns them back.
  const back = (v: string) => (options.numeric ? Number(v) : options.flag ? v === 'true' : v)
  const shared = {
    id,
    label,
    description,
    required,
    error,
    data,
    value: value === null || value === undefined ? null : String(value),
    onChange: (v: string | null) => onChange(v === null ? v : back(v)),
    autoFocus,
    readOnly,
    onBlur,
  }
  // Typed into when the list is long, like the form's SelectField.
  if (data.length > 7) return <Combobox {...shared} {...clearing} nothingFound="—" />
  return <Select {...shared} {...clearing} />
}

function NumberEditor({ id, label, value, onChange, error, required, description, options, autoFocus, readOnly, onBlur }: EditorProps<Num>) {
  const { i18n } = useTranslation()
  return (
    <NumberInput
      id={id}
      label={label}
      description={description}
      required={required}
      value={value ?? null}
      error={error}
      onChange={(v) => onChange(v)}
      locale={i18n.language === 'en' ? 'en-US' : 'vi-VN'}
      format={{ maximumFractionDigits: (options.scale as number | undefined) ?? 0 }}
      min={options.min as number | undefined}
      autoFocus={autoFocus}
      readOnly={readOnly}
      onBlur={onBlur}
    />
  )
}

function OrgUnitEditor({ id, label, value, onChange, error, required, options, autoFocus, readOnly, onBlur }: EditorProps<Num>) {
  return (
    <OrgUnitSelect
      id={id}
      label={label}
      required={required}
      error={error}
      autoFocus={autoFocus}
      readOnly={readOnly}
      onBlur={onBlur}
      product={options.product as string}
      permission={options.permission as string}
      value={value === null || value === undefined ? null : String(value)}
      onChange={(v) => onChange(v ? Number(v) : null)}
    />
  )
}

// A masked value is never shown in its editor: the input starts empty and a new value replaces it.
function SensitiveEditor({ id, label, value, onChange, error, required, description, autoFocus, readOnly, onBlur }: EditorProps<Text>) {
  return <TextInput id={id} label={label} description={description} required={required} value={value ?? ''} error={error} autoComplete="off" autoFocus={autoFocus} readOnly={readOnly} onBlur={onBlur} onChange={(e) => onChange(e.currentTarget.value)} />
}

// A password is typed for a new record only and never shown back.
function PasswordEditor({ id, label, value, onChange, error, required, description, autoFocus, readOnly, onBlur }: EditorProps<Text>) {
  const { t } = useTranslation()
  return (
    <PasswordInput
      id={id}
      label={label}
      description={description}
      required={required}
      value={value ?? ''}
      error={error}
      autoComplete="new-password"
      autoFocus={autoFocus}
      readOnly={readOnly}
      onBlur={onBlur}
      onChange={(e) => onChange(e.currentTarget.value)}
      visibilityLabels={{ show: t('shared.form.show_password'), hide: t('shared.form.hide_password') }}
    />
  )
}

// The editors take any text (or number) value; the kind's type parameter is what the model holds.
const editor = <V,>(Editor: ComponentType<EditorProps<Text>> | ComponentType<EditorProps<Num>> | ComponentType<EditorProps<Text | Num | Flag>>) => Editor as unknown as ComponentType<EditorProps<V>>

const email = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
const phone = /^\+?[\d\s().-]{6,}$/

// kinds is the registry of shared field kinds. Each is generic in the model's value, so a field of
// the wrong type does not compile: field('hire_date', kinds.date(), …) needs a string there.
export const kinds = {
  text: <V extends Text>(o: { maxLength?: number } = {}): FieldKind<V> => ({
    display: (v) => v,
    Editor: editor<V>(TextEditor),
    options: o,
    normalize: trimmed,
  }),
  // Not trimmed: every character of a password counts.
  password: <V extends Text>(): FieldKind<V> => ({
    display: () => '••••••••',
    Editor: editor<V>(PasswordEditor),
    options: {},
  }),
  textarea: <V extends Text>(o: { maxLength?: number } = {}): FieldKind<V> => ({
    display: (v) => v,
    Editor: editor<V>(TextareaEditor),
    options: o,
    normalize: trimmed,
    width: 440,
    // Long text reads across the section.
    span: 'full',
  }),
  phone: <V extends Text>(): FieldKind<V> => ({
    display: (v) => <Anchor href={`tel:${String(v).replace(/\s/g, '')}`}>{v}</Anchor>,
    Editor: editor<V>(TextEditor),
    options: { type: 'tel', maxLength: 50, autoComplete: 'tel' },
    normalize: trimmed,
    check: (v, t) => (v && !phone.test(v) ? t('shared.detail.invalid_phone') : null),
  }),
  email: <V extends Text>(): FieldKind<V> => ({
    display: (v) => <Anchor href={`mailto:${v}`}>{v}</Anchor>,
    Editor: editor<V>(TextEditor),
    options: { type: 'email', maxLength: 200, autoComplete: 'email' },
    normalize: trimmed,
    check: (v, t) => (v && !email.test(v) ? t('shared.detail.invalid_email') : null),
  }),
  date: <V extends Text>(): FieldKind<V> => ({
    display: (v) => formatDate(v),
    Editor: editor<V>(DateEditor),
  }),
  select: <V extends Text>(choices: Option[]): FieldKind<V> => ({
    display: (v) => choices.find((c) => c.value === v)?.label ?? v,
    Editor: editor<V>(SelectEditor),
    options: { choices },
  }),
  // A choice of records by id (a shift type).
  selectId: <V extends Num>(choices: { value: number; label: string }[]): FieldKind<V> => ({
    display: (v) => choices.find((c) => c.value === v)?.label ?? v,
    Editor: editor<V>(SelectEditor),
    options: { choices: choices.map((c) => ({ value: String(c.value), label: c.label })), numeric: true },
  }),
  // Yes or no, chosen between two named states (Đang giao dịch, Ngừng giao dịch); a required field.
  flag: <V extends Flag>(o: { on: string; off: string }): FieldKind<V> => ({
    display: (v) => (v ? o.on : o.off),
    Editor: editor<V>(SelectEditor),
    options: {
      choices: [
        { value: 'true', label: o.on },
        { value: 'false', label: o.off },
      ],
      flag: true,
    },
  }),
  number: <V extends Num>(o: { scale?: number; min?: number } = {}): FieldKind<V> => ({
    display: (v) => formatNumber(v as number),
    Editor: editor<V>(NumberEditor),
    options: o,
  }),
  // An org unit among those where the user holds permission; the page shows its name.
  orgUnit: <V extends Num>(o: { product: string; permission: string }): FieldKind<V> => ({
    display: (v) => String(v),
    Editor: editor<V>(OrgUnitEditor),
    options: o,
    width: 420,
  }),
  // Money in the currency's minor unit (đồng), a whole number.
  money: <V extends Num>(): FieldKind<V> => ({
    display: (v) => formatMoney(v as number),
    Editor: editor<V>(NumberEditor),
    options: { scale: 0, min: 0 },
  }),
  // A masked value (a national ID): read as its presence and last digits, shown on request (an
  // audited read), replaced by typing a new one; '' clears it.
  // key remounts the value, masking it again (after a save, or "Ẩn tất cả").
  sensitive: (o: { label: string; present: boolean; tail?: string | null; canView: boolean; revealAll?: boolean; key?: string; reveal: () => Promise<string | null> }): FieldKind<string | null> => ({
    display: () => <SensitiveValue key={o.key} label={o.label} present={o.present} tail={o.tail} canView={o.canView} revealAll={o.revealAll} reveal={o.reveal} />,
    Editor: editor<string | null>(SensitiveEditor),
    normalize: (v) => (v ?? '').trim(),
  }),
}
