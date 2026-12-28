import { describe, expect, it } from 'vitest'
import generated from './tokens.css?raw'
import { renderTokensCss } from './render'

// WCAG contrast of two #RRGGBB colours.
function contrast(a: string, b: string): number {
  const [low, high] = [a, b]
    .map((hex) => {
      const [r, g, bl] = [1, 3, 5].map((i) => {
        const c = parseInt(hex.slice(i, i + 2), 16) / 255
        return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
      })
      return 0.2126 * r! + 0.7152 * g! + 0.0722 * bl!
    })
    .sort((x, y) => x - y)
  return (high! + 0.05) / (low! + 0.05)
}

describe('role contrast', () => {
  const css = renderTokensCss()
  const value = (name: string) => new RegExp(`--mmerp-color-${name}: (#[0-9A-F]{6});`).exec(css)![1]!
  for (const tone of ['neutral', 'primary', 'info', 'success', 'warning', 'danger', 'discovery']) {
    it(`${tone} text and icons can be read where they are used`, () => {
      expect(contrast(value('on-fill'), value(`background-${tone}-bold`))).toBeGreaterThanOrEqual(4.5)
      for (const text of [`text-${tone}`, `text-${tone}-bolder`])
        for (const ground of ['body', `background-${tone}-subtlest`, `background-${tone}-subtler`])
          expect(contrast(value(text), value(ground)), `${text} on ${ground}`).toBeGreaterThanOrEqual(4.5)
      expect(contrast(value(`icon-${tone}`), value('body'))).toBeGreaterThanOrEqual(3)
    })
  }
})

describe('renderTokensCss', () => {
  const css = renderTokensCss()
  it('emits semantic colours and a colour per tone and role', () => {
    expect(css).toContain('--mmerp-color-background-primary-bold: #1868DB;')
    expect(css).toContain('--mmerp-color-background-danger-bold-hovered: #AE2E24;')
    expect(css).toContain('--mmerp-color-border-focused: #1868DB;')
    expect(css).toContain('--mmerp-color-text: #292A2E;')
    expect(css).toContain('--mmerp-color-dimmed: #505258;')
    expect(css).toContain('--mmerp-color-border: #0000001A;')
    expect(css).toContain('--mmerp-color-error: #AE2E24;')
    expect(css).toContain('--mmerp-color-background-danger-subtlest: #FFECEB;')
    expect(css).toContain('--mmerp-color-text-danger: #AE2E24;')
    expect(css).toContain('--mmerp-color-background-neutral-subtlest: #F0F1F2;') // neutral tint starts one step darker
  })
  it('keeps ramp steps out of CSS, where a name must say what the colour is for', () => {
    expect(css).not.toMatch(/--mmerp-color-(primary|success|warning|danger|info|discovery|gray)-/)
  })
  it('gives cards and sections colours of their own, following the page until a theme sets them', () => {
    expect(css).toContain('--mmerp-color-card: var(--mmerp-color-elevation-surface);')
    expect(css).toContain('--mmerp-color-section: var(--mmerp-color-body);')
    expect(css).toContain('--mmerp-section-padding: 1rem;')
    expect(css).toContain('--mmerp-section-rule: 1px solid var(--mmerp-color-border);')
  })
  it('emits decorative colours', () => {
    expect(css).toContain('--mmerp-color-teal-light: #E6FCF5;')
    expect(css).toContain('--mmerp-color-teal-light-color: #087F5B;')
  })
  it('emits sizes in rem from px', () => {
    expect(css).toContain('--mmerp-control-height: 1.875rem;')
    expect(css).toContain('--mmerp-control-height-lg: 2.5rem;')
    expect(css).toContain('--mmerp-space-md: 1rem;')
    expect(css).toContain('--mmerp-radius-lg: 0.5rem;')
    expect(css).toContain('--mmerp-font-size-xl: 1.25rem;')
    expect(css).toContain('--mmerp-content-width: 75rem;')
    expect(css).toContain('--mmerp-context-width: 21.25rem;')
    expect(css).toContain('--mmerp-context-width-max: 35rem;')
    expect(css).toContain('--mmerp-control-height-xs: 1.5rem;')
    expect(css).toContain('--mmerp-table-row-height: 2.5rem;')
    expect(css).toContain('--mmerp-table-header-height-compact: 1.75rem;')
  })
  it('keeps the full radius in px and names the stacking order in kebab case', () => {
    expect(css).toContain('--mmerp-radius-full: 9999px;')
    expect(css).toContain('--mmerp-z-index-action-bar: 100;')
    expect(css).toContain('--mmerp-z-index-popup: 300;')
  })
  it('keeps breakpoints and icon sizes out of CSS', () => {
    expect(css).not.toContain('breakpoint')
    expect(css).not.toContain('--mmerp-icon')
  })
  it('matches the committed tokens.css', () => {
    expect(generated).toBe(css)
  })
})
