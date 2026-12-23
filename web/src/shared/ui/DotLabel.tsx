import type { ReactNode } from 'react'
import classes from './DotLabel.module.css'
import type { StatusTone } from './StatusBadge'

// DotLabel is a state as a coloured dot and its name, quieter than a badge.
export function DotLabel({ tone, children }: { tone: StatusTone; children: ReactNode }) {
  return (
    <span className={classes.root}>
      <span className={classes.dot} style={{ background: `var(--mmerp-color-${tone === 'neutral' ? 'gray' : tone}-5)` }} aria-hidden />
      <span className={classes.text}>{children}</span>
    </span>
  )
}
