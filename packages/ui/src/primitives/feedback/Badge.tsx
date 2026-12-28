import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import type { StyleVars } from '../../internal/style.ts'
import { toneVar, type Tone } from '../../internal/tone.ts'
import styles from './Badge.module.css'

export interface BadgeProps extends Omit<React.ComponentPropsWithRef<'span'>, 'color' | 'children'> {
  tone?: Tone
  children: number
}

// Badge is a count (fields still to fix). A state in words is a Lozenge; a count on the corner of an
// icon is an Indicator. aria-label says what is counted.
export function Badge({ tone = 'neutral', className, style, ...props }: BadgeProps) {
  const vars: StyleVars = {
    ...style,
    '--mmerp-badge-bg': toneVar('background-subtler', tone),
    '--mmerp-badge-color': toneVar('text-bolder', tone),
  }
  return <span className={cx(styles.root, className)} style={vars} {...props} />
}
