import type { StyleVars } from '../../internal/style.ts'
import type { ColorName } from '../../tokens/tokens.ts'
import { toneVar, type Tone } from '../../internal/tone.ts'

export interface TableAppearance {
  borders?: 'rows' | 'columns' | 'grid' | 'none'
  withBorder?: boolean
  borderColor?: ColorName
  borderStyle?: 'solid' | 'dashed' | 'dotted'
  borderWidth?: 1 | 2
  headerColor?: ColorName | 'neutral' | 'plain'
  striped?: boolean
  stripeColor?: ColorName
  hoverColor?: ColorName
  density?: 'compact' | 'standard' | 'comfortable'
}

const toneOf = (color: ColorName): Tone => (color === 'gray' ? 'neutral' : color)

export function tableAppearanceVars(appearance: TableAppearance = {}, framed = false): StyleVars {
  const { borders = 'rows', withBorder = framed, borderColor, borderStyle = 'solid', borderWidth = 1,
    headerColor = 'neutral', stripeColor = 'gray', hoverColor } = appearance
  const rule = borderColor ? toneVar('border-subtle', toneOf(borderColor)) : 'var(--mmerp-color-border)'
  const border = `${borderWidth}px ${borderStyle} ${rule}`
  return {
    '--mmerp-table-frame': withBorder ? border : 'none',
    '--mmerp-table-row-rule': borders === 'rows' || borders === 'grid' ? border : 'none',
    '--mmerp-table-column-rule': borders === 'columns' || borders === 'grid' ? border : 'none',
    '--mmerp-table-rule-color': borders === 'none' ? 'transparent' : rule,
    '--mmerp-table-header-bg': headerColor === 'neutral' ? 'var(--mmerp-color-table-header)' : headerColor === 'plain' ? 'var(--mmerp-surface)' : toneVar('background-subtlest', toneOf(headerColor)),
    '--mmerp-table-header-text': headerColor === 'neutral' || headerColor === 'plain' ? 'var(--mmerp-color-dimmed)' : toneVar('text', toneOf(headerColor)),
    '--mmerp-table-stripe-bg': stripeColor === 'gray' ? 'var(--mmerp-color-elevation-surface-sunken)' : toneVar('background-subtlest', stripeColor),
    '--mmerp-table-hover-bg': hoverColor ? hoverColor === 'gray' ? 'var(--mmerp-color-background-hovered)' : toneVar('background-subtler', hoverColor) : 'var(--mmerp-color-elevation-surface-sunken)',
  }
}
