import { Avatar as BaseAvatar } from '@base-ui/react/avatar'
import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import type { StyleVars } from '../../internal/style.ts'
import { toneVar } from '../../internal/tone.ts'
import type { DecorativeColor } from '../../tokens/tokens.ts'
import styles from './Avatar.module.css'

export interface AvatarProps extends Omit<React.ComponentPropsWithRef<'span'>, 'color'> {
  src?: string
  alt: string
  size?: number
  // Decorative only (tells people apart, carries no meaning); none is gray.
  accent?: DecorativeColor
}

export function Avatar({ src, alt, size = 30, accent, className, style, children, ...props }: AvatarProps) {
  const vars: StyleVars = {
    ...style,
    '--mmerp-avatar-size': `${size}px`,
    '--mmerp-avatar-bg': accent ? `var(--mmerp-color-${accent}-light)` : toneVar('background-subtlest', 'neutral'),
    '--mmerp-avatar-color': accent ? `var(--mmerp-color-${accent}-light-color)` : toneVar('text', 'neutral'),
  }
  return (
    <BaseAvatar.Root className={cx(styles.root, className)} style={vars} {...props}>
      {src && <BaseAvatar.Image src={src} alt={alt} className={styles.image} />}
      <BaseAvatar.Fallback className={styles.fallback}>{children}</BaseAvatar.Fallback>
    </BaseAvatar.Root>
  )
}
