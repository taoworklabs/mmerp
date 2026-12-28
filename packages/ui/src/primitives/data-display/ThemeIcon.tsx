import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import type { StyleVars } from '../../internal/style.ts'
import { toneVar, type Tone } from '../../internal/tone.ts'
import styles from './ThemeIcon.module.css'

export interface ThemeIconProps extends Omit<React.ComponentPropsWithRef<'div'>, 'color'> {
  tone?: Tone
  variant?: 'light' | 'filled'
  size?: number
  circle?: boolean
}

export function ThemeIcon({ tone = 'primary', variant = 'light', size = 30, circle, className, style, children, ...props }: ThemeIconProps) {
  const vars: StyleVars = {
    ...style,
    '--mmerp-theme-icon-size': `${size}px`,
    '--mmerp-theme-icon-bg': toneVar(variant === 'filled' ? 'background-bold' : 'background-subtlest', tone),
    '--mmerp-theme-icon-color': variant === 'filled' ? 'var(--mmerp-color-on-fill)' : toneVar('text', tone),
  }
  return (
    <div className={cx(styles.root, className)} style={vars} data-circle={circle ? '' : undefined} {...props}>
      {children}
    </div>
  )
}
