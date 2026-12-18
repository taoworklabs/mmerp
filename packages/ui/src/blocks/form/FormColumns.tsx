import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import styles from './FormColumns.module.css'

export interface FormColumnsProps extends React.ComponentPropsWithRef<'div'> {
  // Beside the form from 1280px, staying on screen while it scrolls (a SectionNav); hidden below.
  nav?: React.ReactNode
  children: React.ReactNode
}

// FormColumns keeps a page's form at the width its fields read best at (two to a row), the
// section list beside it on wide screens, so neither stretches across the page.
export function FormColumns({ nav, children, className, ...props }: FormColumnsProps) {
  return (
    <div className={cx(styles.root, className)} {...props}>
      <div className={styles.main}>{children}</div>
      {nav && <div className={styles.nav}>{nav}</div>}
    </div>
  )
}
