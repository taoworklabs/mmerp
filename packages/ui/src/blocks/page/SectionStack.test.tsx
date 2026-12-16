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
})
