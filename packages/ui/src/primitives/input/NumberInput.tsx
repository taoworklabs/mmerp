import { NumberField } from '@base-ui/react/number-field'
import type * as React from 'react'
import { useId } from 'react'
import { cx } from '../../internal/cx.ts'
import { Field, type FieldProps } from './Field.tsx'
import styles from './NumberInput.module.css'

export interface NumberInputProps extends FieldProps, Omit<React.ComponentPropsWithRef<'input'>, 'onChange' | 'value' | 'defaultValue' | 'size' | 'min' | 'max' | 'step' | 'type'> {
  value?: number | null
  defaultValue?: number | null
  onChange?(value: number | null): void
  min?: number
  max?: number
  step?: number
  locale?: string
  format?: Intl.NumberFormatOptions
  placeholder?: string
  // Text after the number inside the box, such as its unit ("cái", "kg"); read out with the value.
  rightSection?: React.ReactNode
}

export function NumberInput({
  label,
  description,
  error,
  required,
  disabled,
  readOnly,
  value,
  defaultValue,
  onChange,
  min,
  max,
  step,
  locale,
  format,
  placeholder,
  rightSection,
  className,
  ...props
}: NumberInputProps) {
  // NumberField.Input never registers description ids with Field, so the describedby link is wired by hand.
  const descriptionId = useId()
  const errorId = useId()
  const sectionId = useId()
  const describedBy = cx(rightSection !== undefined && sectionId, description !== undefined && descriptionId, error !== undefined && errorId) || undefined
  return (
    <Field
      label={label}
      description={description}
      error={error}
      required={required}
      disabled={disabled}
      readOnly={readOnly}
      className={className}
      descriptionId={descriptionId}
      errorId={errorId}
    >
      {/* No Increment/Decrement parts rendered: arrow-key stepping on the input is Base UI's native behaviour. */}
      <NumberField.Root
        value={value}
        defaultValue={defaultValue ?? undefined}
        onValueChange={(next) => onChange?.(next)}
        min={min}
        max={max}
        step={step}
        locale={locale}
        format={format}
        disabled={disabled}
        readOnly={readOnly}
        className={styles.wrapper}
        data-mmerp-control=""
        data-error={error ? '' : undefined}
        data-disabled={disabled ? '' : undefined}
      >
        <NumberField.Input
          placeholder={placeholder}
          className={styles.input}
          aria-describedby={describedBy}
          aria-invalid={error ? true : undefined}
          aria-required={required || undefined}
          {...props}
        />
        {rightSection !== undefined && (
          <span id={sectionId} className={styles.section}>
            {rightSection}
          </span>
        )}
      </NumberField.Root>
    </Field>
  )
}
