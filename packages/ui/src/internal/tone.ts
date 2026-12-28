import type { tokens } from '../tokens/tokens.ts'

// Colour as meaning. A component offering fewer tones takes a subset of this union.
export type Tone = 'neutral' | 'primary' | 'success' | 'warning' | 'danger' | 'info' | 'discovery'

type ToneRole = keyof typeof tokens.color.toneRole

// toneVar is the colour a tone takes in a role: ('background-bold', 'danger') is a danger button's fill.
export function toneVar(role: ToneRole, tone: Tone): string {
  const [property, ...emphasis] = role.split('-')
  return `var(--mmerp-color-${[property, tone, ...emphasis].join('-')})`
}

// Text colour for a tone: none keeps the fallback, `neutral` is the main text colour, `dimmed`
// reads the dimmed token.
export function toneColor(tone: Tone | 'dimmed' | undefined, fallback: string): string {
  if (tone === undefined) return fallback
  if (tone === 'neutral') return 'var(--mmerp-color-text)'
  if (tone === 'dimmed') return 'var(--mmerp-color-dimmed)'
  return toneVar('text', tone)
}
