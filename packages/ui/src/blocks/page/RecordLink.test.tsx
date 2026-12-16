import { render } from 'vitest-browser-react'
import { describe, expect, it } from 'vitest'
import { RecordLink } from './RecordLink.tsx'
import '../../styles/index.css'

describe('RecordLink', () => {
  it('reads title and badge on one line, meta and value on the next', async () => {
    const { container } = await render(
      <div style={{ width: 340 }}>
        <RecordLink leading={<span data-testid="avatar">TB</span>} title={<a href="/x">DH-2026-00012</a>} badge={<span>Đã ghi sổ</span>} meta="15/12/2026" value="12.000.000 ₫" />
      </div>,
    )
    const box = (text: string) => [...container.querySelectorAll('*')].find((el) => el.textContent === text && el.children.length === 0)!.getBoundingClientRect()
    expect(Math.abs(box('DH-2026-00012').top - box('Đã ghi sổ').top)).toBeLessThanOrEqual(4)
    expect(box('15/12/2026').top).toBeGreaterThan(box('DH-2026-00012').top)
    expect(box('12.000.000 ₫').right).toBeGreaterThan(box('15/12/2026').right)
    expect(box('15/12/2026').left).toBeGreaterThan(box('TB').right)
  })

  it('leaves out a second line it has nothing for', async () => {
    const { container } = await render(<RecordLink title="an.nguyen" />)
    expect(container.textContent).toBe('an.nguyen')
    expect(container.firstElementChild!.children).toHaveLength(1)
  })
})
