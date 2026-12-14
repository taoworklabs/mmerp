import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import styles from './FieldGrid.module.css'

export type FieldGridProps = React.ComponentPropsWithRef<'dl'>

// FieldGrid holds a card's FieldValues, two to a row from 48em (one on a phone); a wide one takes
// the row. Each keeps its own height, so an editor opens right under its value.
export function FieldGrid({ className, ...props }: FieldGridProps) {
  return <dl className={cx(styles.root, className)} {...props} />
}
