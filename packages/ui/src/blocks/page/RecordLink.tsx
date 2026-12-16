import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import styles from './RecordLink.module.css'

export interface RecordLinkProps extends Omit<React.ComponentPropsWithRef<'span'>, 'title'> {
  // An avatar or the record type's icon.
  leading?: React.ReactNode
  // What names the record, usually a link to its page (a person, a document number).
  title: React.ReactNode
  // Beside the title, at the end of the line: its status.
  badge?: React.ReactNode
  // The second line: a code, a unit, a date.
  meta?: React.ReactNode
  // At the end of the second line, in tabular figures: an amount, a quantity.
  value?: React.ReactNode
}

// RecordLink is one other record as a record page shows it beside its own values: who manages the
// employee, the partner a customer is made over, a recent order. Two short lines, so a column of
// them reads down the page. A span, so it may stand inside a field's value.
export function RecordLink({ leading, title, badge, meta, value, className, ...props }: RecordLinkProps) {
  return (
    <span className={cx(styles.root, className)} data-leading={leading ? '' : undefined} {...props}>
      {leading && <span className={styles.leading}>{leading}</span>}
      <span className={styles.title}>{title}</span>
      {badge && <span className={styles.badge}>{badge}</span>}
      {(meta || value) && (
        <span className={styles.second}>
          <span className={styles.meta}>{meta}</span>
          {value && <span className={styles.value}>{value}</span>}
        </span>
      )}
    </span>
  )
}
