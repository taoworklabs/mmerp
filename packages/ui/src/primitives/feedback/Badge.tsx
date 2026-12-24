import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import type { StyleVars } from '../../internal/style.ts'
import { ramp, type Tone } from '../../internal/tone.ts'
import styles from './Badge.module.css'

export interface BadgeProps extends Omit<React.ComponentPropsWithRef<'span'>, 'color'> {
  tone?: Tone
  variant?: 'deep' | 'filled' | 'outline'
}

export function Badge({ tone = 'primary', variant = 'deep', className, style, ...props }: BadgeProps) {
  // Badge reads raw ramp steps: pale text on the ramp's deep end, one step lighter at the edge, so a
  // small mark carries its colour on any ground.
  const color = ramp(tone)
  const vars: StyleVars = {
    ...style,
    '--mmerp-badge-bg':
      variant === 'filled' ? `var(--mmerp-color-${color}-6)` : variant === 'outline' ? 'transparent' : `var(--mmerp-color-${color}-8)`,
    '--mmerp-badge-color': variant === 'filled' ? 'var(--mmerp-color-on-fill)' : variant === 'outline' ? `var(--mmerp-color-${color}-6)` : `var(--mmerp-color-${color}-1)`,
    '--mmerp-badge-border': variant === 'outline' ? `var(--mmerp-color-${color}-6)` : variant === 'filled' ? 'transparent' : `var(--mmerp-color-${color}-7)`,
  }
  return <span className={cx(styles.root, className)} style={vars} data-variant={variant} {...props} />
}
