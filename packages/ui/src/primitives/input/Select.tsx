import { Select as BaseSelect } from '@base-ui/react/select'
import type * as React from 'react'
import { useId, useRef, useState } from 'react'
import { ClearButton } from '../../internal/ClearButton.tsx'
import { cx } from '../../internal/cx.ts'
import { ChevronDownIcon } from '../../internal/icons.tsx'
import { listName } from '../../internal/listName.ts'
import { mergeRefs } from '../../internal/mergeRefs.ts'
import { useControllable } from '../../internal/useControllable.ts'
import { Field, type FieldProps } from './Field.tsx'
import optionStyles from './options.module.css'
import textInputStyles from './TextInput.module.css'

export interface SelectItem {
  value: string
  label: string
  disabled?: boolean
}

type SelectClearProps = { clearable?: false; clearLabel?: undefined } | { clearable: true; clearLabel: string }

export type SelectProps = FieldProps &
  Omit<React.ComponentPropsWithRef<'button'>, 'value' | 'defaultValue' | 'onChange' | 'children'> &
  SelectClearProps & {
    data: SelectItem[]
    value?: string | null
    defaultValue?: string | null
    onChange?(value: string | null): void
    // What the list says when data is empty; needed wherever the options are not fixed.
    nothingFound?: React.ReactNode
    placeholder?: string
  }

// Basis `auto` (not the `.input` class's `0%`) so an explicit width from an ancestor still
// shrinks the trigger instead of the flex algorithm ignoring it.
const triggerStyle: React.CSSProperties = {
  display: 'flex',
  alignItems: 'center',
  // Keeps the chevron off the value when the box shrinks to its content (as in a FilterBar).
  gap: 'var(--mmerp-space-xs)',
  flex: '1 1 auto',
  minWidth: 0,
  padding: 0,
  textAlign: 'start',
}

const valueStyle: React.CSSProperties = {
  flex: '1 1 auto',
  minWidth: 0,
  overflow: 'hidden',
  textOverflow: 'ellipsis',
  whiteSpace: 'nowrap',
  textAlign: 'start',
}

export function Select({
  label,
  description,
  error,
  required,
  disabled,
  readOnly,
  data,
  value: valueProp,
  defaultValue = null,
  onChange: onChangeProp,
  nothingFound,
  placeholder,
  clearable,
  clearLabel,
  className,
  style,
  ref,
  onBlur,
  ...props
}: SelectProps) {
  const [value, onChange] = useControllable(valueProp, defaultValue, onChangeProp)
  const triggerRef = useRef<HTMLButtonElement>(null)
  // Opening moves focus into the list; that is not leaving the field, so it is no blur.
  const [open, setOpen] = useState(false)
  const labelId = useId()
  // The trigger isn't a Field control, so Base UI never links it to the description/error text itself.
  const descriptionId = useId()
  const errorId = useId()
  const describedBy = cx(description !== undefined && descriptionId, error !== undefined && errorId) || undefined
  return (
    <Field
      label={label}
      description={description}
      error={error}
      required={required}
      disabled={disabled}
      readOnly={readOnly}
      className={className}
      labelId={labelId}
      descriptionId={descriptionId}
      errorId={errorId}
    >
      {/* The visible control box: the trigger (and the clear button, when clearable) are siblings
          inside it, never nested — a <button> cannot contain another interactive descendant. */}
      <div className={textInputStyles.wrapper} data-mmerp-control="" data-error={error ? '' : undefined} data-disabled={disabled ? '' : undefined}>
        {/* Base UI locks only the value of a read-only list; here the list stays shut too. */}
        <BaseSelect.Root<string>
          items={data}
          value={value}
          onValueChange={onChange}
          open={open && !readOnly}
          onOpenChange={(next) => setOpen(next && !readOnly)}
          disabled={disabled}
          readOnly={readOnly}
        >
          <BaseSelect.Trigger
            ref={mergeRefs(triggerRef, ref)}
            className={textInputStyles.input}
            style={{ ...triggerStyle, ...style }}
            aria-describedby={describedBy}
            aria-invalid={error ? true : undefined}
            aria-required={required || undefined}
            onBlur={(event) => {
              if (!open) onBlur?.(event)
            }}
            {...props}
          >
            <BaseSelect.Value placeholder={placeholder} style={valueStyle} />
            {/* A read-only select does not open, so nothing hints that it would. */}
            {!readOnly && (
              <BaseSelect.Icon className={textInputStyles.section}>
                <ChevronDownIcon />
              </BaseSelect.Icon>
            )}
          </BaseSelect.Trigger>
          <BaseSelect.Portal>
            {/* Below the field like every other list, not over it. */}
            <BaseSelect.Positioner sideOffset={4} alignItemWithTrigger={false} className={optionStyles.positioner}>
              <BaseSelect.Popup className={optionStyles.popup}>
                {data.length === 0 && (
                  <div role="status" className={optionStyles.empty}>
                    {nothingFound}
                  </div>
                )}
                <BaseSelect.List className={optionStyles.list} {...listName(label, labelId, props)}>
                  {data.map((item) => (
                    <BaseSelect.Item key={item.value} value={item.value} disabled={item.disabled} className={optionStyles.option}>
                      {item.label}
                    </BaseSelect.Item>
                  ))}
                </BaseSelect.List>
              </BaseSelect.Popup>
            </BaseSelect.Positioner>
          </BaseSelect.Portal>
        </BaseSelect.Root>
        {clearable && value !== null && (
          <ClearButton label={clearLabel} onClear={() => onChange(null)} focusTarget={triggerRef} disabled={disabled} readOnly={readOnly} />
        )}
      </div>
    </Field>
  )
}
