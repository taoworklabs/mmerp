import * as React from 'react'
import { cx } from '../../internal/cx.ts'
import type { StyleVars } from '../../internal/style.ts'
import { ramp, type Tone } from '../../internal/tone.ts'
import styles from './Lozenge.module.css'

export interface LozengeProps extends Omit<React.ComponentPropsWithRef<'span'>, 'color'> {
  tone?: Tone
  variant?: 'light' | 'filled' | 'outline'
}

// Lozenge is a state or another short label that matters ("Chờ duyệt"). A count is a Badge.
export function Lozenge({ tone = 'primary', variant = 'light', className, style, children, ...props }: LozengeProps) {
  // Lozenge reads raw ramp steps rather than the shared "-light"/"-light-color" tokens: it needs more
  // contrast than other tinted surfaces at this small a size.
  const color = ramp(tone)
  // The gray ramp starts paler, so its tint and edge sit deeper.
  const [tint, edge] = tone === 'neutral' ? [1, 4] : [0, 2]
  const vars: StyleVars = {
    ...style,
    '--mmerp-lozenge-bg':
      variant === 'filled' ? `var(--mmerp-color-${color}-6)` : variant === 'outline' ? 'transparent' : `var(--mmerp-color-${color}-${tint})`,
    '--mmerp-lozenge-color': variant === 'filled' ? 'var(--mmerp-color-on-fill)' : variant === 'outline' ? `var(--mmerp-color-${color}-6)` : `var(--mmerp-color-${color}-8)`,
    '--mmerp-lozenge-border': variant === 'outline' ? `var(--mmerp-color-${color}-6)` : variant === 'filled' ? 'transparent' : `var(--mmerp-color-${color}-${edge})`,
  }
  return (
    <span className={cx(styles.root, className)} style={vars} data-variant={variant} {...props}>
      {React.Children.map(children, (child) => (typeof child === 'string' || typeof child === 'number' ? <span className={styles.label}>{child}</span> : child))}
    </span>
  )
}
