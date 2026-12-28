import * as React from 'react'
import { cx } from '../../internal/cx.ts'
import type { StyleVars } from '../../internal/style.ts'
import { toneVar, type Tone } from '../../internal/tone.ts'
import styles from './Lozenge.module.css'

export interface LozengeProps extends Omit<React.ComponentPropsWithRef<'span'>, 'color'> {
  tone?: Tone
  variant?: 'light' | 'filled' | 'outline'
}

function lozengeVars(variant: 'light' | 'filled' | 'outline', tone: Tone): StyleVars {
  switch (variant) {
    case 'filled':
      return {
        '--mmerp-lozenge-bg': toneVar('background-bold', tone),
        '--mmerp-lozenge-color': 'var(--mmerp-color-on-fill)',
        '--mmerp-lozenge-border': 'transparent',
      }
    case 'outline':
      return {
        '--mmerp-lozenge-bg': 'transparent',
        '--mmerp-lozenge-color': toneVar('text', tone),
        '--mmerp-lozenge-border': toneVar('border', tone),
      }
    case 'light':
      return {
        '--mmerp-lozenge-bg': toneVar('background-subtlest', tone),
        '--mmerp-lozenge-color': toneVar('text-bolder', tone),
        '--mmerp-lozenge-border': toneVar('border-subtle', tone),
      }
  }
}

// Lozenge is a state or another short label that matters ("Chờ duyệt"). A count is a Badge.
export function Lozenge({ tone = 'primary', variant = 'light', className, style, children, ...props }: LozengeProps) {
  const vars: StyleVars = { ...style, ...lozengeVars(variant, tone) }
  return (
    <span className={cx(styles.root, className)} style={vars} data-variant={variant} {...props}>
      {React.Children.map(children, (child) => (typeof child === 'string' || typeof child === 'number' ? <span className={styles.label}>{child}</span> : child))}
    </span>
  )
}
