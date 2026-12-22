import { render } from 'vitest-browser-react'
import { page } from 'vitest/browser'
import { describe, expect, it } from 'vitest'
import { AppShell } from '../../primitives/layout/AppShell.tsx'
import { Panel } from './Panel.tsx'
import { ActionBar, RecordColumns } from './RecordLayout.tsx'
import { SectionStack } from './SectionStack.tsx'
import '../../styles/index.css'

describe('RecordColumns', () => {
  const columns = (
    <RecordColumns main={<div data-testid="main">Main</div>} side={<div data-testid="side">Side</div>} />
  )

  it('grows the side column with the page from 340px to 560px beside values taking the rest, and stacks below 64em', async () => {
    await page.viewport(1100, 900)
    const { container } = await render(columns)
    const main = container.querySelector('[data-testid="main"]') as HTMLElement
    const side = container.querySelector('[data-testid="side"]') as HTMLElement
    const width = (el: HTMLElement) => el.parentElement!.getBoundingClientRect().width
    const grid = () => side.parentElement!.parentElement!.getBoundingClientRect().width
    await expect.poll(() => width(side)).toBeCloseTo(340, 0)
    expect(side.getBoundingClientRect().left).toBeGreaterThan(main.getBoundingClientRect().right)

    await page.viewport(1500, 900)
    await expect.poll(() => width(side)).toBeCloseTo(grid() * 0.3, 0)

    await page.viewport(2200, 900)
    await expect.poll(() => width(side)).toBeCloseTo(560, 0)

    await page.viewport(800, 900)
    await expect.poll(() => side.getBoundingClientRect().top).toBeGreaterThanOrEqual(main.getBoundingClientRect().bottom)
  })

  it('rules between plain panels in the side column', async () => {
    const { container } = await render(
      <RecordColumns main={<div>Main</div>} side={<><Panel plain title="Đính kèm">a</Panel><Panel plain title="Hoạt động">b</Panel></>} />,
    )
    const [first, second] = [...container.querySelectorAll('section')]
    expect(getComputedStyle(first!).borderTopStyle).toBe('none')
    expect(getComputedStyle(second!).borderTopStyle).toBe('solid')
  })

  it('draws no rule after filled cards, and keeps those between the flat parts under them', async () => {
    const { container } = await render(
      <RecordColumns
        main={<div>Main</div>}
        side={
          <>
            <SectionStack filled>
              <Panel plain title="Quan hệ">a</Panel>
            </SectionStack>
            <Panel plain title="Đính kèm">b</Panel>
            <Panel plain title="Hoạt động">c</Panel>
          </>
        }
      />,
    )
    const parts = [...container.querySelectorAll('section')].map((s) => getComputedStyle(s))
    expect(parts.map((s) => s.borderTopStyle)).toEqual(['none', 'none', 'solid'])
    expect(parts[1]!.backgroundColor).not.toBe(parts[0]!.backgroundColor)
    expect(parts[2]!.backgroundColor).toBe(parts[1]!.backgroundColor)
  })
})

describe('ActionBar', () => {
  it('renders nothing from 64em, and sits fixed at the viewport bottom below it', async () => {
    const { container } = await render(
      <ActionBar>
        <button type="button">Save</button>
      </ActionBar>,
    )
    const bar = (container.querySelector('button') as HTMLElement).parentElement as HTMLElement

    await page.viewport(1300, 900)
    await expect.poll(() => getComputedStyle(bar).display).toBe('none')

    await page.viewport(800, 900)
    await expect.poll(() => getComputedStyle(bar).display).not.toBe('none')
    await expect.poll(() => Math.abs(bar.getBoundingClientRect().bottom - 900)).toBeLessThanOrEqual(1)
  })

  it('stays under AppShell\'s open drawer where the two fixed overlays meet', async () => {
    const { container } = await render(
      <AppShell header={<div>Header</div>} navbar={<div>Navbar</div>} navbarOpen>
        <ActionBar>
          <button type="button">Save</button>
        </ActionBar>
      </AppShell>,
    )
    await page.viewport(800, 900)
    const navbar = container.querySelector('nav') as HTMLElement
    const bar = (container.querySelector('button') as HTMLElement).parentElement as HTMLElement

    // Both are fixed overlays sharing the bottom-left corner: the drawer must paint over the bar.
    const x = navbar.getBoundingClientRect().left + 10
    const y = bar.getBoundingClientRect().top + 5
    await expect.poll(() => navbar.contains(document.elementFromPoint(x, y))).toBe(true)
  })
})
