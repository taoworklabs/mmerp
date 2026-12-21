import { useRender } from '@base-ui/react/use-render'
import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import { spaceVar } from '../../internal/space.ts'
import type { RenderProp } from '../../internal/render.ts'
import type { StyleVars } from '../../internal/style.ts'
import type { Space } from '../../tokens/tokens.ts'
import styles from './Paper.module.css'

export interface PaperProps extends React.ComponentPropsWithRef<'div'> {
  withBorder?: boolean
  padding?: Space | 0
  shadow?: 'xs' | 'sm'
  render?: RenderProp
}

export function Paper({ withBorder, padding = 0, shadow, className, style, render, ...props }: PaperProps) {
  const vars: StyleVars = { ...style, '--mmerp-padding': spaceVar(padding, 'md') }
  return useRender({
    defaultTagName: 'div',
    render,
    props: {
      className: cx(styles.root, className),
      style: vars,
      'data-mmerp-surface': 'card',
      'data-with-border': withBorder ? '' : undefined,
      'data-shadow': shadow,
      ...props,
    },
  })
}
