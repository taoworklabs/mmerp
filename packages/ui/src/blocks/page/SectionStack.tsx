import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import styles from './SectionStack.module.css'

export interface SectionStackProps extends React.ComponentPropsWithRef<'div'> {
  // Each section a card on the sunken surface, spaced instead of ruled: what a record's aside says of it.
  filled?: boolean
}

// SectionStack lays plain Panels one under the other, parted by a rule and no frame: the sections of
// a record's values, and the parts of its aside.
export function SectionStack({ filled, className, ...props }: SectionStackProps) {
  return <div className={cx(styles.root, className)} data-filled={filled ? '' : undefined} {...props} />
}
