import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import type { StyleVars } from '../../internal/style.ts'
import { ramp, type Tone } from '../../internal/tone.ts'
import styles from './Badge.module.css'

export interface BadgeProps extends Omit<React.ComponentPropsWithRef<'span'>, 'color' | 'children'> {
  tone?: Tone
  children: number
}

// Badge is a count (fields still to fix). A state in words is a Lozenge; a count on the corner of an
// icon is an Indicator. aria-label says what is counted.
export function Badge({ tone = 'neutral', className, style, ...props }: BadgeProps) {
  const color = ramp(tone)
  const vars: StyleVars = {
    ...style,
    '--mmerp-badge-bg': `var(--mmerp-color-${color}-${tone === 'neutral' ? 2 : 1})`,
    '--mmerp-badge-color': `var(--mmerp-color-${color}-8)`,
  }
  return <span className={cx(styles.root, className)} style={vars} {...props} />
}
