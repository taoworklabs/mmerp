import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import type { StyleVars } from '../../internal/style.ts'
import { ramp, type Tone } from '../../internal/tone.ts'
import styles from './Badge.module.css'

export interface BadgeProps extends Omit<React.ComponentPropsWithRef<'span'>, 'color'> {
  tone?: Tone
  variant?: 'light' | 'filled' | 'outline'
}

export function Badge({ tone = 'primary', variant = 'light', className, style, ...props }: BadgeProps) {
  // Badge reads raw ramp steps: a tint barely off the page, held by an edge strong enough to carry
  // the colour, and text darker than other tinted surfaces have at this small a size.
  const color = ramp(tone)
  // The gray ramp's third step is no darker than a divider.
  const edgeStep = tone === 'neutral' ? 4 : 3
  const vars: StyleVars = {
    ...style,
    '--mmerp-badge-bg':
      variant === 'filled' ? `var(--mmerp-color-${color}-6)` : variant === 'outline' ? 'transparent' : `var(--mmerp-color-${color}-0)`,
    '--mmerp-badge-color': variant === 'filled' ? 'var(--mmerp-color-on-fill)' : variant === 'outline' ? `var(--mmerp-color-${color}-6)` : `var(--mmerp-color-${color}-8)`,
    '--mmerp-badge-border': variant === 'outline' ? `var(--mmerp-color-${color}-6)` : variant === 'filled' ? 'transparent' : `var(--mmerp-color-${color}-${edgeStep})`,
  }
  return <span className={cx(styles.root, className)} style={vars} data-variant={variant} {...props} />
}
