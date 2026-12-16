import { useRef, useState } from 'react'
import { render } from 'vitest-browser-react'
import { page, userEvent } from 'vitest/browser'
import { describe, expect, it, vi } from 'vitest'
import { Button } from '../../primitives/input/Button.tsx'
import { Select } from '../../primitives/input/Select.tsx'
import { DateInput } from '../../primitives/dates/DateInput.tsx'
import { viLocale } from '../../primitives/dates/storySamples.ts'
import { TextInput } from '../../primitives/input/TextInput.tsx'
import { CardColumns } from './CardColumns.tsx'
import { FieldCell, FieldGrid } from './FieldGrid.tsx'
import { FieldPopover, type FieldPopoverCloseReason } from './FieldPopover.tsx'
import { FieldValue } from './FieldValue.tsx'
import '../../styles/index.css'

const card = (id: string, height: number) => (
  <div data-testid={id} style={{ minHeight: height, border: '1px solid' }}>
    {id}
  </div>
)

describe('CardColumns', () => {
  it('ends both columns on one line from 64em and keeps the given order in one column below it', async () => {
    const cards = [
      { key: 'a', column: 'start' as const, content: card('a', 300) },
      { key: 'b', column: 'end' as const, content: card('b', 100) },
      { key: 'c', column: 'start' as const, content: card('c', 100) },
      { key: 'd', column: 'end' as const, content: card('d', 80) },
    ]
    await page.viewport(1300, 900)
    const { container } = await render(<CardColumns cards={cards} />)
    const box = (id: string) => (container.querySelector(`[data-testid="${id}"]`) as HTMLElement).getBoundingClientRect()
    expect(box('b').left).toBeGreaterThan(box('a').right)
    expect(box('c').top).toBeGreaterThan(box('a').bottom)
    expect(Math.abs(box('d').bottom - box('c').bottom)).toBeLessThanOrEqual(1)

    await page.viewport(800, 900)
    await expect.poll(() => box('b').top).toBeGreaterThan(box('a').bottom)
    expect(box('c').top).toBeGreaterThan(box('b').bottom)
    expect(box('d').top).toBeGreaterThan(box('c').bottom)
  })

  it('gives cards all in one column the whole width', async () => {
    await page.viewport(1300, 900)
    const cards = [
      { key: 'a', column: 'start' as const, content: card('a', 100) },
      { key: 'b', column: 'start' as const, content: card('b', 100) },
    ]
    const { container } = await render(<CardColumns cards={cards} />)
    const root = (container.firstElementChild as HTMLElement).getBoundingClientRect()
    const a = (container.querySelector('[data-testid="a"]') as HTMLElement).getBoundingClientRect()
    expect(Math.abs(a.width - root.width)).toBeLessThanOrEqual(1)
  })
})

describe('FieldGrid', () => {
  // Columns by the grid's own width, not the window's: 1 below 520px, 2 to 900px, then 3.
  const grid = (width: number) => (
    <div style={{ width }}>
      <FieldGrid>
        <FieldValue label="Họ tên">An</FieldValue>
        <FieldValue label="Mã">NV1</FieldValue>
        <FieldValue label="Ngày vào làm">01/10/2022</FieldValue>
        <FieldValue label="Chức danh" span={2}>
          Kế toán trưởng
        </FieldValue>
        <FieldValue label="Địa chỉ" span="full">
          12 Lê Lợi
        </FieldValue>
      </FieldGrid>
    </div>
  )
  const columns = (container: HTMLElement) => getComputedStyle(container.querySelector('dl')!).gridTemplateColumns.split(' ').length
  const spanOf = (container: HTMLElement, label: string) => {
    const field = [...container.querySelectorAll('dt')].find((dt) => dt.textContent === label)!.parentElement!
    return Math.round(field.getBoundingClientRect().width)
  }

  it('lays its fields out in one, two or three columns by the width it is given', async () => {
    await page.viewport(1300, 900)
    for (const [width, count] of [
      [500, 1],
      [520, 2],
      [899, 2],
      [900, 3],
    ] as const) {
      const { container, unmount } = await render(grid(width))
      await expect.poll(() => columns(container)).toBe(count)
      await unmount()
    }
  })

  it('gives a span what the grid has: two of three columns, the whole row, one of one', async () => {
    await page.viewport(1300, 900)
    const wide = await render(grid(1000))
    const one = spanOf(wide.container, 'Họ tên')
    expect(spanOf(wide.container, 'Chức danh')).toBeGreaterThan(one * 1.9)
    expect(spanOf(wide.container, 'Chức danh')).toBeLessThan(one * 2.3)
    expect(spanOf(wide.container, 'Địa chỉ')).toBeGreaterThan(one * 2.9)
    await wide.unmount()

    const narrow = await render(grid(400))
    expect(spanOf(narrow.container, 'Chức danh')).toBe(spanOf(narrow.container, 'Họ tên'))
    expect(getComputedStyle(narrow.container.querySelector('dl')!).gridTemplateColumns.split(' ')).toHaveLength(1)
  })

  it('holds inputs in the same columns', async () => {
    await page.viewport(1300, 900)
    const { container } = await render(
      <div style={{ width: 1000 }}>
        <FieldGrid inputs>
          <FieldCell>
            <TextInput label="Họ tên" />
          </FieldCell>
          <FieldCell span="full">
            <TextInput label="Địa chỉ" />
          </FieldCell>
        </FieldGrid>
      </div>,
    )
    const grid = container.querySelector('[data-inputs]') as HTMLElement
    expect(grid.tagName).toBe('DIV')
    expect(getComputedStyle(grid).gridTemplateColumns.split(' ')).toHaveLength(3)
    const cells = grid.children
    expect(cells[1]!.getBoundingClientRect().width).toBeGreaterThan(cells[0]!.getBoundingClientRect().width * 2.9)
  })
})

function Harness({ onClose, onSubmit }: { onClose: (r: FieldPopoverCloseReason) => void; onSubmit: (v: string) => void }) {
  const [open, setOpen] = useState(false)
  const [draft, setDraft] = useState('0912')
  const field = useRef<HTMLDivElement>(null)
  const pencil = useRef<HTMLButtonElement>(null)
  return (
    <FieldGrid>
      <FieldValue ref={field} label="Điện thoại" editLabel="Sửa Điện thoại" editRef={pencil} active={open} onEdit={() => setOpen(true)}>
        <a href="tel:0912">0912</a> <span>nhà riêng</span>
      </FieldValue>
      <FieldValue label="Mã">NV1</FieldValue>
      <FieldPopover
        open={open}
        anchor={field}
        finalFocus={pencil}
        title="Sửa điện thoại"
        closeLabel="Đóng"
        onClose={(r) => {
          setOpen(false)
          onClose(r)
        }}
        onSubmit={() => {
          setOpen(false)
          onSubmit(draft)
        }}
        actions={
          <>
            <Button variant="default" onClick={() => setOpen(false)}>
              Huỷ
            </Button>
            <Button type="submit">Lưu</Button>
          </>
        }
      >
        <TextInput label="Điện thoại" value={draft} onChange={(e) => setDraft(e.currentTarget.value)} />
      </FieldPopover>
    </FieldGrid>
  )
}

describe('FieldValue and FieldPopover', () => {
  it('opens under the value without moving it, saves on Enter and keeps a read-only value plain', async () => {
    await page.viewport(1300, 900)
    const onSubmit = vi.fn()
    await render(<Harness onClose={() => {}} onSubmit={onSubmit} />)
    expect(page.getByRole('button', { name: 'Sửa Mã' }).query()).toBeNull()
    const value = page.getByText('nhà riêng').element()
    const before = value.getBoundingClientRect()
    await userEvent.click(page.getByRole('button', { name: 'Sửa Điện thoại' }))
    const input = page.getByRole('dialog', { name: 'Sửa điện thoại' }).getByRole('textbox', { name: 'Điện thoại' })
    await expect.element(input).toHaveFocus()
    expect(value.getBoundingClientRect().top).toBe(before.top)
    expect(value.getBoundingClientRect().height).toBe(before.height)
    const popup = input.element().closest('form')!.parentElement!.getBoundingClientRect()
    const field = value.closest('dd')!.parentElement!.getBoundingClientRect()
    expect(popup.top - field.bottom).toBeGreaterThanOrEqual(0)
    expect(popup.top - field.bottom).toBeLessThanOrEqual(8)
    await userEvent.fill(input, '0987')
    await userEvent.keyboard('{Enter}')
    expect(onSubmit).toHaveBeenCalledWith('0987')
  })

  it('tells Escape from a click outside, returns focus to the pencil and keeps Tab inside', async () => {
    await page.viewport(1300, 900)
    const onClose = vi.fn()
    await render(<Harness onClose={onClose} onSubmit={() => {}} />)
    const pencil = page.getByRole('button', { name: 'Sửa Điện thoại' })
    await userEvent.click(pencil)
    for (let i = 0; i < 5; i++) await userEvent.tab()
    const popup = page.getByRole('textbox', { name: 'Điện thoại' }).element().closest('form')!.parentElement!
    expect(popup.contains(document.activeElement)).toBe(true)
    await userEvent.keyboard('{Escape}')
    expect(onClose).toHaveBeenLastCalledWith('escape')
    await expect.element(pencil).toHaveFocus()

    await userEvent.click(page.getByText('nhà riêng'))
    await expect.element(page.getByRole('textbox', { name: 'Điện thoại' })).toBeVisible()
    await userEvent.click(page.getByText('NV1'))
    expect(onClose).toHaveBeenLastCalledWith('outside')
  })

  it('leaves a link inside the value to the link', async () => {
    await page.viewport(1300, 900)
    await render(<Harness onClose={() => {}} onSubmit={() => {}} />)
    const link = page.getByRole('link', { name: '0912' }).element() as HTMLAnchorElement
    link.addEventListener('click', (e) => e.preventDefault())
    link.click()
    expect(page.getByRole('textbox', { name: 'Điện thoại' }).query()).toBeNull()
  })

  it('becomes a sheet at the bottom of the screen on a phone', async () => {
    await page.viewport(375, 740)
    await render(<Harness onClose={() => {}} onSubmit={() => {}} />)
    const pencilHeight = page.getByRole('button', { name: 'Sửa Điện thoại' }).element().getBoundingClientRect().height
    await userEvent.click(page.getByRole('button', { name: 'Sửa Điện thoại' }))
    const sheet = page.getByRole('dialog')
    await expect.element(sheet).toBeVisible()
    await expect.poll(() => Math.round(sheet.element().getBoundingClientRect().bottom)).toBe(740)
    expect(pencilHeight).toBeGreaterThanOrEqual(44)
  })
})

describe('FieldPopover with a nested popup', () => {
  it('stays open while an option of a select or a day of a calendar inside it is picked', async () => {
    await page.viewport(1300, 900)
    const onClose = vi.fn()
    function Picker() {
      const [gender, setGender] = useState<string | null>(null)
      const [day, setDay] = useState<string | null>(null)
      const field = useRef<HTMLDivElement>(null)
      return (
        <FieldGrid>
          <FieldValue ref={field} label="Giới tính" onEdit={() => {}}>
            {gender ?? '—'} {day ?? '—'}
          </FieldValue>
          <FieldPopover open anchor={field} title="Sửa" closeLabel="Đóng" onClose={onClose} onSubmit={() => {}} actions={<Button type="submit">Lưu</Button>}>
            <Select label="Giới tính" data={[{ value: 'male', label: 'Nam' }, { value: 'female', label: 'Nữ' }]} value={gender} onChange={setGender} />
            <DateInput label="Ngày" value={day} onChange={setDay} parse={() => null} format={(v) => v} locale={viLocale} labels={{ previousMonth: 'Trước', nextMonth: 'Sau' }} />
          </FieldPopover>
        </FieldGrid>
      )
    }
    await render(<Picker />)
    await userEvent.click(page.getByRole('combobox', { name: 'Giới tính' }))
    await userEvent.click(page.getByRole('option', { name: 'Nữ' }))
    await expect.element(page.getByText('female —')).toBeVisible()
    await userEvent.click(page.getByRole('textbox', { name: 'Ngày' }))
    const days = page.getByRole('grid').getByRole('gridcell').filter({ hasText: '15' })
    await userEvent.click(days.first())
    await expect.element(page.getByText(/^female \d{4}-\d{2}-\d{2}$/)).toBeVisible()
    expect(onClose).not.toHaveBeenCalled()
  })
})
