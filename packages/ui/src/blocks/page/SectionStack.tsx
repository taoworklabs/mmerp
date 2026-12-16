import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import styles from './SectionStack.module.css'

export type SectionStackProps = React.ComponentPropsWithRef<'div'>

// SectionStack lays plain Panels one under the other, parted by a rule and no frame: the sections of
// a record's values, and the parts of its aside.
export function SectionStack({ className, ...props }: SectionStackProps) {
  return <div className={cx(styles.root, className)} {...props} />
}
