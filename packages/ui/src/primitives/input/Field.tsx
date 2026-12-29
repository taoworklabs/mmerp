import { Field as BaseField } from '@base-ui/react/field'
import * as React from 'react'
import { cx } from '../../internal/cx.ts'
import styles from './Field.module.css'

export interface FieldProps {
  label?: React.ReactNode
  description?: React.ReactNode
  error?: React.ReactNode
  required?: boolean
  disabled?: boolean
  readOnly?: boolean
}

// Inside a grid of inputs (a document's lines) a message under the input would make its row taller
// than the others. CellErrors keeps the message for screen readers, through the input's
// aria-describedby, and leaves showing it to the grid (on focus or hover).
const ErrorShown = React.createContext(true)

export function CellErrors({ children }: { children: React.ReactNode }) {
  return <ErrorShown.Provider value={false}>{children}</ErrorShown.Provider>
}

interface FieldComponentProps extends FieldProps, Omit<React.ComponentPropsWithRef<'div'>, 'children'> {
  children: React.ReactNode
  // Lets a control that Base UI doesn't auto-wire (NumberField.Input, a custom trigger) point its
  // own `aria-describedby` at these, instead of the id Base UI would otherwise generate internally.
  descriptionId?: string
  errorId?: string
  // Names the label's text alone: an open popup hides the page behind it, and a name read from a
  // hidden label takes in the required mark.
  labelId?: string
  controlId?: string
  // The label names a set of controls (radios) rather than one, so clicking it chooses nothing.
  group?: boolean
}

export function Field({
  label,
  description,
  error,
  required,
  disabled,
  readOnly,
  className,
  children,
  descriptionId,
  errorId,
  labelId,
  controlId,
  group,
  onPointerDown,
  onBlur,
  ...props
}: FieldComponentProps) {
  const errorShown = React.useContext(ErrorShown)
  // CSS cannot tell a clicked input from a tabbed one: :focus-visible matches both.
  const [pointerFocus, setPointerFocus] = React.useState(false)
  return (
    <BaseField.Root
      invalid={!!error}
      disabled={disabled}
      data-read-only={readOnly ? '' : undefined}
      data-pointer-focus={readOnly && pointerFocus ? '' : undefined}
      onPointerDown={(event) => {
        onPointerDown?.(event)
        if (readOnly) setPointerFocus(true)
      }}
      onBlur={(event) => {
        onBlur?.(event)
        setPointerFocus(false)
      }}
      className={cx(styles.root, className)}
      {...props}
    >
      {label !== undefined && (
        <BaseField.Label {...(group ? { nativeLabel: false, render: <div /> } : { htmlFor: controlId })} className={styles.label}>
          <span id={labelId}>{label}</span>
          {required && (
            <span aria-hidden="true" className={styles.required}>
              *
            </span>
          )}
        </BaseField.Label>
      )}
      {children}
      {description !== undefined && (
        <BaseField.Description id={descriptionId} className={styles.description}>
          {description}
        </BaseField.Description>
      )}
      {error !== undefined && (
        // `match` forces the message to render from our own `error` prop instead of native validity.
        <BaseField.Error id={errorId} match className={errorShown ? styles.error : styles.hidden}>
          {error}
        </BaseField.Error>
      )}
    </BaseField.Root>
  )
}
