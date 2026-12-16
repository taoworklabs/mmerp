import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import { Stack } from '../../primitives/layout/Stack.tsx'
import styles from './RecordLayout.module.css'

export interface RecordColumnsProps extends React.ComponentPropsWithRef<'div'> {
  main: React.ReactNode
  side: React.ReactNode
  // 'context' gives the side column a fixed width (340px, 380px on a wide page) and the values the
  // rest; 'document' about 62/38; 'record' about 1.6/1 for a record's digest cards.
  ratio?: 'record' | 'document' | 'context'
}

// RecordColumns lays out a record's or document's overview: its values on the left, its relations,
// files and activity on the right; one column below 64em, the side column under the main one.
export function RecordColumns({ main, side, ratio = 'record', className, ...props }: RecordColumnsProps) {
  const columns = (
    <>
      <Stack gap="md" className={styles.main}>
        {main}
      </Stack>
      <Stack gap={0} className={styles.side}>
        {side}
      </Stack>
    </>
  )
  if (ratio !== 'context')
    return (
      <div className={cx(styles.columns, className)} data-ratio={ratio} {...props}>
        {columns}
      </div>
    )
  // The side column widens with the page, which only a container around the columns can measure.
  return (
    <div className={cx(styles.frame, className)} {...props}>
      <div className={styles.columns} data-ratio={ratio}>
        {columns}
      </div>
    </div>
  )
}

export type ActionBarProps = React.ComponentPropsWithRef<'div'>

// ActionBar keeps a record or document's actions reachable at the bottom of the screen below 64em,
// where the page header no longer has room to row them; above it, it renders nothing.
export function ActionBar({ children, className, ...props }: ActionBarProps) {
  return (
    <>
      <div className={styles.spacer} />
      <div className={cx(styles.bar, className)} {...props}>
        {children}
      </div>
    </>
  )
}
