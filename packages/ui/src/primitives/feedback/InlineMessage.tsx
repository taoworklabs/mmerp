import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import { AlertCircleIcon, AlertTriangleIcon, CircleCheckIcon, InfoCircleIcon } from '../../internal/icons.tsx'
import { toneColor, type Tone } from '../../internal/tone.ts'
import styles from './InlineMessage.module.css'

type InlineMessageTone = Extract<Tone, 'info' | 'success' | 'warning' | 'danger'>

const icons = { info: InfoCircleIcon, success: CircleCheckIcon, warning: AlertTriangleIcon, danger: AlertCircleIcon }

export interface InlineMessageProps extends Omit<React.ComponentPropsWithRef<'span'>, 'color'> {
  tone: InlineMessageTone
  size?: 'xs' | 'sm'
  // A short link after the words ("Retry").
  action?: React.ReactNode
  // Quiet by default: most sit in tables, where every row would speak. 'alert' is for what just went
  // wrong, 'polite' for a result.
  announce?: 'alert' | 'polite'
}

// InlineMessage is a line about the one value, cell or button beside it. A whole region's message is
// an Alert, a field's own error the field's `error`. A span, so it may sit in a cell or a list.
export function InlineMessage({ tone, size = 'sm', action, announce, className, style, children, ...props }: InlineMessageProps) {
  const Icon = icons[tone]
  return (
    <span
      role={announce === 'alert' ? 'alert' : undefined}
      aria-live={announce === 'polite' ? 'polite' : undefined}
      className={cx(styles.root, className)}
      data-size={size}
      style={{ ...style, color: toneColor(tone, 'inherit') }}
      {...props}
    >
      <span className={styles.icon}>
        <Icon />
      </span>
      <span className={styles.body}>
        {children}
        {action && <> {action}</>}
      </span>
    </span>
  )
}
