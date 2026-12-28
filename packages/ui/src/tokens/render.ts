import { tokens, type ColorName } from './tokens.ts'

const toneRamps: Record<string, ColorName> = { neutral: 'gray', primary: 'primary', info: 'info', success: 'success', warning: 'warning', danger: 'danger', discovery: 'discovery' }

// Every px size becomes rem relative to a 16px root, except touch-target (stays px).
function rem(px: number): string {
  return `${px / 16}rem`
}

// Keys like searchMin or actionBar need a CSS-friendly name.
function kebab(key: string): string {
  return key.replace(/[A-Z]/g, (letter) => `-${letter.toLowerCase()}`)
}

function colorLines(): string[] {
  const lines: string[] = []
  for (const [tone, ramp] of Object.entries(toneRamps)) {
    for (const [role, at] of Object.entries(tokens.color.toneRole)) {
      const [property, ...emphasis] = role.split('-')
      const step = tone === 'neutral' && 'neutral' in at ? at.neutral : at.step
      lines.push(`--mmerp-color-${[property, tone, ...emphasis].join('-')}: ${tokens.color.ramp[ramp][step]};`)
    }
  }
  for (const [key, value] of Object.entries(tokens.color.semantic)) {
    lines.push(`--mmerp-color-${key}: ${value};`)
  }
  for (const [name, { bg, text }] of Object.entries(tokens.color.decorative)) {
    lines.push(`--mmerp-color-${name}-light: ${bg};`)
    lines.push(`--mmerp-color-${name}-light-color: ${text};`)
  }
  return lines
}

function sizeLines(): string[] {
  const lines: string[] = []
  lines.push(`--mmerp-font-family: ${tokens.fontFamily};`)
  for (const [key, px] of Object.entries(tokens.fontSize)) {
    lines.push(`--mmerp-font-size-${key}: ${rem(px)};`)
  }
  for (const [key, value] of Object.entries(tokens.lineHeight)) {
    lines.push(`--mmerp-line-height-${key}: ${value};`)
  }
  for (const [key, value] of Object.entries(tokens.fontWeight)) {
    lines.push(`--mmerp-font-weight-${key}: ${value};`)
  }
  for (const [key, heading] of Object.entries(tokens.heading)) {
    lines.push(`--mmerp-heading-${key}-size: ${rem(heading.size)};`)
    lines.push(`--mmerp-heading-${key}-line-height: ${heading.lineHeight};`)
  }
  for (const [key, px] of Object.entries(tokens.space)) {
    lines.push(`--mmerp-space-${key}: ${rem(px)};`)
  }
  for (const [key, value] of Object.entries(tokens.radius)) {
    lines.push(`--mmerp-radius-${key}: ${typeof value === 'number' ? rem(value) : value};`)
  }
  for (const [key, value] of Object.entries(tokens.section)) {
    lines.push(`--mmerp-section-${key}: ${typeof value === 'number' ? rem(value) : value};`)
  }
  for (const [key, value] of Object.entries(tokens.shadow)) {
    lines.push(`--mmerp-shadow-${key}: ${value};`)
  }
  lines.push(`--mmerp-control-height: ${rem(tokens.controlHeight.sm)};`)
  for (const [key, px] of Object.entries(tokens.controlHeight)) {
    lines.push(`--mmerp-control-height-${key}: ${rem(px)};`)
  }
  // The standard density takes the bare name.
  for (const [key, px] of Object.entries(tokens.tableRowHeight)) {
    lines.push(`--mmerp-table-row-height${key === 'standard' ? '' : `-${key}`}: ${rem(px)};`)
  }
  for (const [key, px] of Object.entries(tokens.tableHeaderHeight)) {
    lines.push(`--mmerp-table-header-height${key === 'standard' ? '' : `-${key}`}: ${rem(px)};`)
  }
  lines.push(`--mmerp-content-width: ${rem(tokens.layoutWidth.content)};`)
  lines.push(`--mmerp-form-width: ${rem(tokens.layoutWidth.form)};`)
  lines.push(`--mmerp-form-nav-width: ${rem(tokens.layoutWidth.formNav)};`)
  lines.push(`--mmerp-side-width: ${rem(tokens.layoutWidth.side)};`)
  lines.push(`--mmerp-aside-width: ${rem(tokens.layoutWidth.aside)};`)
  lines.push(`--mmerp-context-width: ${rem(tokens.layoutWidth.context)};`)
  lines.push(`--mmerp-context-width-max: ${rem(tokens.layoutWidth.contextMax)};`)
  for (const [key, px] of Object.entries(tokens.filterWidth)) {
    lines.push(`--mmerp-filter-width-${kebab(key)}: ${rem(px)};`)
  }
  lines.push(`--mmerp-header-height: ${rem(tokens.headerHeight)};`)
  lines.push(`--mmerp-motion-duration: ${tokens.motionDuration}ms;`)
  lines.push(`--mmerp-touch-target: ${tokens.touchTarget}px;`)
  for (const [key, value] of Object.entries(tokens.zIndex)) {
    lines.push(`--mmerp-z-index-${kebab(key)}: ${value};`)
  }
  return lines
}

export function renderTokensCss(): string {
  const lines = [...colorLines(), ...sizeLines()].map((line) => `  ${line}`).join('\n')
  return `/* Generated from tokens.ts by scripts/gen-tokens.ts. Do not edit. */\n:root {\n${lines}\n}\n`
}
