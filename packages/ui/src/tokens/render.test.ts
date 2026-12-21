import { describe, expect, it } from 'vitest'
import generated from './tokens.css?raw'
import { renderTokensCss } from './render'

describe('renderTokensCss', () => {
  const css = renderTokensCss()
  it('emits ramps, semantic colours and tints', () => {
    expect(css).toContain('--mmerp-color-primary-6: #1868DB;')
    expect(css).toContain('--mmerp-color-gray-0: #F8F8F8;')
    expect(css).toContain('--mmerp-color-text: #292A2E;')
    expect(css).toContain('--mmerp-color-dimmed: #505258;')
    expect(css).toContain('--mmerp-color-border: #0000001A;')
    expect(css).toContain('--mmerp-color-error: #AE2E24;')
    expect(css).toContain('--mmerp-color-danger-light: #FFECEB;')
    expect(css).toContain('--mmerp-color-danger-light-color: #AE2E24;')
    expect(css).toContain('--mmerp-color-gray-light: #F0F1F2;') // neutral tint starts one step darker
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
