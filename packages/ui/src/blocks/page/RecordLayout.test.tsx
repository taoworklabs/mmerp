import { render } from 'vitest-browser-react'
import { page } from 'vitest/browser'
import { describe, expect, it } from 'vitest'
import { AppShell } from '../../primitives/layout/AppShell.tsx'
import { Panel } from './Panel.tsx'
import { ActionBar, RecordColumns } from './RecordLayout.tsx'
import '../../styles/index.css'

describe('RecordColumns', () => {
  it('splits main/side at exactly 1.6:2.6 by default and 62:100 with ratio="document" from 64em, and stacks below it', async () => {
    const { container, rerender } = await render(
      <RecordColumns main={<div data-testid="main">Main</div>} side={<div data-testid="side">Side</div>} />,
    )
    const columns = container.firstElementChild as HTMLElement
    const main = container.querySelector('[data-testid="main"]') as HTMLElement
    const side = container.querySelector('[data-testid="side"]') as HTMLElement

    await page.viewport(1300, 900)
    // The grid's own column-gap, not a hard-coded space token: it still holds if that token changes.
    let gap = parseFloat(getComputedStyle(columns).columnGap)
    let available = columns.getBoundingClientRect().width - gap
    let expectedMain = available * (1.6 / 2.6)
    let expectedSide = available * (1 / 2.6)
    expect(main.getBoundingClientRect().width).toBeGreaterThanOrEqual(expectedMain - 2)
    expect(main.getBoundingClientRect().width).toBeLessThanOrEqual(expectedMain + 2)
    expect(side.getBoundingClientRect().width).toBeGreaterThanOrEqual(expectedSide - 2)
    expect(side.getBoundingClientRect().width).toBeLessThanOrEqual(expectedSide + 2)

    await rerender(<RecordColumns ratio="document" main={<div data-testid="main">Main</div>} side={<div data-testid="side">Side</div>} />)
    gap = parseFloat(getComputedStyle(columns).columnGap)
    available = columns.getBoundingClientRect().width - gap
    expectedMain = available * (62 / 100)
    expectedSide = available * (38 / 100)
    expect(main.getBoundingClientRect().width).toBeGreaterThanOrEqual(expectedMain - 2)
    expect(main.getBoundingClientRect().width).toBeLessThanOrEqual(expectedMain + 2)
    expect(side.getBoundingClientRect().width).toBeGreaterThanOrEqual(expectedSide - 2)
    expect(side.getBoundingClientRect().width).toBeLessThanOrEqual(expectedSide + 2)

    await page.viewport(800, 900)
    await expect.poll(() => side.getBoundingClientRect().top).toBeGreaterThanOrEqual(main.getBoundingClientRect().bottom)
  })
})

describe('RecordColumns context', () => {
  const columns = (
    <RecordColumns ratio="context" main={<div data-testid="main">Main</div>} side={<div data-testid="side">Side</div>} />
  )

  it('keeps the side column at 340px beside values taking the rest, 380px from 1360px of page, and stacks below 64em', async () => {
    await page.viewport(1300, 900)
    const { container } = await render(columns)
    const main = container.querySelector('[data-testid="main"]') as HTMLElement
    const side = container.querySelector('[data-testid="side"]') as HTMLElement
    const width = (el: HTMLElement) => el.parentElement!.getBoundingClientRect().width
    await expect.poll(() => width(side)).toBeCloseTo(340, 0)
    expect(side.getBoundingClientRect().left).toBeGreaterThan(main.getBoundingClientRect().right)

    await page.viewport(1500, 900)
    await expect.poll(() => width(side)).toBeCloseTo(380, 0)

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
