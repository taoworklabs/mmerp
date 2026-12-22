import { render } from 'vitest-browser-react'
import { describe, expect, it } from 'vitest'
import { Panel } from './Panel.tsx'
import { SectionStack } from './SectionStack.tsx'
import '../../styles/index.css'

describe('SectionStack', () => {
  it('rules between plain panels, not above the first', async () => {
    const { container } = await render(
      <SectionStack>
        <Panel plain title="Công việc">a</Panel>
        <Panel plain title="Cá nhân">b</Panel>
      </SectionStack>,
    )
    const [first, second] = [...container.querySelectorAll('section')]
    expect(getComputedStyle(first!).borderTopStyle).toBe('none')
    expect(getComputedStyle(second!).borderTopStyle).toBe('solid')
    expect(getComputedStyle(second!).borderTopWidth).toBe('1px')
  })

  it('fills its sections as spaced cards, those of a stack inside it too', async () => {
    const { container } = await render(
      <SectionStack filled>
        <SectionStack>
          <Panel plain title="Quan hệ">a</Panel>
        </SectionStack>
        <Panel plain title="Đơn gần đây">b</Panel>
        <i style={{ backgroundColor: 'var(--mmerp-color-elevation-surface-sunken)' }} />
      </SectionStack>,
    )
    const [first, second] = [...container.querySelectorAll('section')]
    const sunken = getComputedStyle(container.querySelector('i')!).backgroundColor
    for (const card of [first!, second!]) {
      expect(getComputedStyle(card).backgroundColor).toBe(sunken)
      expect(getComputedStyle(card).borderTopLeftRadius).not.toBe('0px')
    }
    expect(getComputedStyle(second!).borderTopStyle).toBe('none')
    expect(second!.getBoundingClientRect().top).toBeGreaterThan(first!.getBoundingClientRect().bottom)
  })
})
