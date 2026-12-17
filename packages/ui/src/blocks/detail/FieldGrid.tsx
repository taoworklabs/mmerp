import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import styles from './FieldGrid.module.css'

// How many of a grid's columns a field takes: two (a name with a long title), or the whole row (an
// address, a note). A grid of fewer columns gives it what it has.
export type FieldSpan = 2 | 'full'

export interface FieldGridProps extends React.ComponentPropsWithRef<'dl'> {
  // The inputs of a record being created, in the same columns as its values afterwards.
  inputs?: boolean
}

// FieldGrid holds a section's values in one, two or three columns by the width it has itself (below
// 520px, then up to 900px, then wider), not by the window's; inputs in one column, then six from
// 520px (half a row each, a third when short), so a section in a narrow column and one
// across the page each fill their place; every section on a page keeps the same columns. Values
// (FieldValue) or inputs (FieldCell) keep their own height, so an editor opens right under its value.
export function FieldGrid({ inputs, className, ...props }: FieldGridProps) {
  return (
    <div className={styles.container}>
      {inputs ? (
        <div className={cx(styles.root, className)} data-inputs="" {...(props as React.ComponentPropsWithRef<'div'>)} />
      ) : (
        <dl className={cx(styles.root, className)} {...props} />
      )}
    </div>
  )
}

export interface FieldCellProps extends React.ComponentPropsWithRef<'div'> {
  span?: FieldSpan
  // A third of the row instead of half: a value short whatever it holds (a date, a choice).
  size?: 'short'
}

// FieldCell is one input's place in a FieldGrid of inputs.
export function FieldCell({ span, size, className, ...props }: FieldCellProps) {
  return <div className={cx(styles.cell, className)} data-span={span} data-size={size} {...props} />
}
