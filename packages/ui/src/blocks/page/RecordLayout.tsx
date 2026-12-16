import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import { Stack } from '../../primitives/layout/Stack.tsx'
import styles from './RecordLayout.module.css'

export interface RecordColumnsProps extends React.ComponentPropsWithRef<'div'> {
  main: React.ReactNode
  side: React.ReactNode
}

// RecordColumns lays out a record's or document's overview: its values on the left, taking the
// rest, and its relations, files and activity in a side column of fixed width (340px, 380px on a
// wide page); one column below 64em, the side column under the main one.
export function RecordColumns({ main, side, className, ...props }: RecordColumnsProps) {
  // The side column widens with the page, which only a container around the columns can measure.
  return (
    <div className={cx(styles.frame, className)} {...props}>
      <div className={styles.columns}>
        <Stack gap="md" className={styles.main}>
          {main}
        </Stack>
        <Stack gap={0} className={styles.side}>
          {side}
        </Stack>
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
