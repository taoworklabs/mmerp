import { Field as BaseField } from '@base-ui/react/field'
import { Radio as BaseRadio } from '@base-ui/react/radio'
import { RadioGroup as BaseRadioGroup } from '@base-ui/react/radio-group'
import type * as React from 'react'
import { Field, type FieldProps } from './Field.tsx'
import styles from './Radio.module.css'

export interface RadioItem {
  value: string
  label: React.ReactNode
  // What choosing it leads to, read before choosing.
  description?: React.ReactNode
  disabled?: boolean
}

// `className` styles the field root; id and ref go to the radio Tab lands on (the chosen one, else
// the first), so a form can focus the group.
export interface RadioGroupProps extends FieldProps, Omit<React.ComponentPropsWithRef<'span'>, 'children' | 'onChange' | 'defaultValue'> {
  data: readonly RadioItem[]
  // null is nothing chosen yet.
  value?: string | null
  defaultValue?: string | null
  onChange?(value: string): void
  name?: string
}

// RadioGroup asks for one of a few choices, all in sight with what each means. A long list, or
// choices that need no explaining, is a Select.
export function RadioGroup({
  label,
  description,
  error,
  required,
  disabled,
  readOnly,
  data,
  value,
  defaultValue,
  onChange,
  name,
  id,
  ref,
  onBlur,
  className,
  'aria-label': ariaLabel,
  ...props
}: RadioGroupProps) {
  const enabled = data.filter((item) => !item.disabled)
  const target = enabled.find((item) => item.value === value) ?? enabled[0]
  return (
    <Field group label={label} description={description} error={error} required={required} disabled={disabled} readOnly={readOnly} className={className}>
      <BaseRadioGroup<string | null>
        value={value}
        defaultValue={defaultValue}
        onValueChange={(next) => next !== null && onChange?.(next)}
        // A form's touched state is about the group: moving between its radios leaves nothing.
        onBlur={(event) => {
          if (!event.currentTarget.contains(event.relatedTarget)) onBlur?.(event)
        }}
        name={name}
        required={required}
        readOnly={readOnly}
        aria-label={ariaLabel}
        className={styles.group}
      >
        {data.map((item) => (
          <BaseField.Item key={item.value} disabled={item.disabled} className={styles.item}>
            <BaseField.Label className={styles.label} data-disabled={disabled || item.disabled ? '' : undefined}>
              <BaseRadio.Root {...(item === target && { ...props, id, ref })} value={item.value} className={styles.circle}>
                <BaseRadio.Indicator className={styles.dot} />
              </BaseRadio.Root>
              <span className={styles.text}>{item.label}</span>
            </BaseField.Label>
            {item.description !== undefined && <BaseField.Description className={styles.description}>{item.description}</BaseField.Description>}
          </BaseField.Item>
        ))}
      </BaseRadioGroup>
    </Field>
  )
}
