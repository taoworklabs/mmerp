import { render } from 'vitest-browser-react'
import { describe, expect, it } from 'vitest'
import { page } from 'vitest/browser'
import { KeyFacts } from './KeyFacts.tsx'
import '../../styles/index.css'

describe('KeyFacts', () => {
  it('sizes each tile to what it reads rather than sharing the row', async () => {
    await page.viewport(1280, 800)
    const { container } = await render(
      <div style={{ width: 900 }}>
        <KeyFacts facts={[{ label: 'Đã thu', value: '1 ₫' }, { label: 'Còn phải thu', value: '8.500.000 ₫' }]} />
      </div>,
    )
    const tiles = [...container.querySelectorAll('dl > div')].map((t) => t.getBoundingClientRect())
    expect(tiles[0]!.top).toBe(tiles[1]!.top)
    expect(tiles[0]!.width + tiles[1]!.width).toBeLessThan(450)
  })

  it('puts two tiles to a row on a phone', async () => {
    await page.viewport(400, 800)
    const { container } = await render(<KeyFacts facts={[{ label: 'Tồn', value: '1' }, { label: 'Giữ', value: '2' }, { label: 'Khả dụng', value: '3' }]} />)
    const tops = [...container.querySelectorAll('dl > div')].map((t) => t.getBoundingClientRect().top)
    expect(tops[0]).toBe(tops[1])
    expect(tops[2]).toBeGreaterThan(tops[0]!)
  })

  it('opens the link from anywhere on the tile, named by its label', async () => {
    const { container } = await render(<KeyFacts facts={[{ label: 'Khả dụng', value: '-4 cái', tone: 'danger', link: <a href="#stock" /> }]} />)
    const link = container.querySelector('a')!
    expect(link.textContent).toBe('-4 cái')
    expect(document.getElementById(link.getAttribute('aria-describedby')!)!.textContent).toBe('Khả dụng')
    const tile = container.querySelector('dl > div')!.getBoundingClientRect()
    const hit = document.elementFromPoint(tile.left + 4, tile.top + 4)
    expect(hit === link || link.contains(hit)).toBe(true)
    expect(getComputedStyle(container.querySelector('dd')!).color).not.toBe(getComputedStyle(container.querySelector('dt')!).color)
  })
})
