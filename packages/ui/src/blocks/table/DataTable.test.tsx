import { render } from 'vitest-browser-react'
import { page, userEvent } from 'vitest/browser'
import { describe, expect, it } from 'vitest'
import { Text } from '../../primitives/typography/Text.tsx'
import { Page } from '../page/Page.tsx'
import { DataTable, type Column, type DataTableLabels } from './DataTable.tsx'
import '../../styles/index.css'

type Employee = { id: number; full_name: string; code: string; status: string }

const columns: Column<Employee>[] = [
  { key: 'full_name', header: 'Họ tên', role: 'title', kind: 'person', render: (e) => <span data-testid="title">{e.full_name}</span> },
  { key: 'code', header: 'Mã', role: 'meta', kind: 'code', render: (e) => e.code },
  { key: 'status', header: 'Trạng thái', role: 'status', render: (e) => <span data-testid="status">{e.status}</span> },
]

const rows: Employee[] = [{ id: 1, full_name: 'Nguyễn Văn A', code: 'NV001', status: 'Đang làm' }]

const labels: DataTableLabels = { actions: 'Thao tác khác', selectAll: 'Chọn mọi dòng', selectRow: 'Chọn dòng', resize: (c) => `Đổi độ rộng cột ${c}` }

describe('DataTable', () => {
  it('renders role="list" cards with the title left of the status column below 64em, and a table from it', async () => {
    const { container } = await render(<DataTable columns={columns} rows={rows} rowKey={(e) => e.id} label="Nhân viên" labels={labels} />)

    await page.viewport(800, 900)
    await expect.poll(() => container.querySelector('[role="list"]')).not.toBeNull()
    const title = container.querySelector('[data-testid="title"]') as HTMLElement
    const status = container.querySelector('[data-testid="status"]') as HTMLElement
    expect(title.getBoundingClientRect().left).toBeLessThan(status.getBoundingClientRect().left)

    await page.viewport(1300, 900)
    await expect.poll(() => container.querySelector('table')).not.toBeNull()
    await expect.poll(() => container.querySelector('[role="list"]')).toBeNull()
  })

  it('carries data-table, merges a caller className, and forwards ref to the root div', async () => {
    let rootEl: HTMLDivElement | null = null
    const { container } = await render(
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(e) => e.id}
        label="Nhân viên"
        labels={labels}
        className="extra"
        ref={(el) => {
          rootEl = el
        }}
      />,
    )

    await page.viewport(1300, 900)
    const root = container.firstElementChild as HTMLElement
    await expect.poll(() => root.hasAttribute('data-table')).toBe(true)
    expect(root.classList.contains('extra')).toBe(true)
    expect(rootEl).toBe(root)
  })

  it('keeps the identifier column on one line and scrolls a table too wide for its frame sideways', async () => {
    type Param = { key: string; value: string }
    const params: Column<Param>[] = [
      { key: 'key', header: 'Tham số', role: 'title', render: (p) => <span data-testid="key">{p.key}</span> },
      { key: 'value', header: 'Giá trị', role: 'meta', kind: 'number', render: (p) => p.value },
    ]
    // Only the identifier is too wide for the frame: the table overflows only if it stays on one line.
    const key = Array.from({ length: 6 }, () => 'Biểu thuế thu nhập cá nhân lũy tiến').join(' ')
    const { container } = await render(
      <div style={{ width: 600 }}>
        <DataTable columns={params} rows={[{ key, value: '5%' }]} rowKey={(p) => p.key} label="Tham số" labels={labels} />
      </div>,
    )

    await page.viewport(1300, 900)
    await expect.poll(() => container.querySelector('[data-testid="key"]')).not.toBeNull()
    const cell = container.querySelector('[data-testid="key"]') as HTMLElement
    const lineHeight = parseFloat(getComputedStyle(cell).lineHeight)
    expect(cell.getBoundingClientRect().height).toBeLessThanOrEqual(lineHeight)
    const viewport = container.querySelector('[data-scroll-area-viewport]') as HTMLElement
    expect(viewport.scrollWidth).toBeGreaterThan(viewport.clientWidth + 600)
  })

  it('renders card lines as blocks below 64em, so a column that renders a block stays valid HTML', async () => {
    const blocky: Column<Employee>[] = [
      { key: 'full_name', header: 'Họ tên', role: 'title', render: (e) => <div>{e.full_name}</div> },
      { key: 'code', header: 'Mã', role: 'meta', render: (e) => <div>{e.code}</div> },
      { key: 'status', header: 'Trạng thái', role: 'status', render: (e) => <div>{e.status}</div> },
    ]
    const { container } = await render(<DataTable columns={blocky} rows={rows} rowKey={(e) => e.id} label="Nhân viên" labels={labels} />)

    await page.viewport(375, 800)
    await expect.poll(() => container.querySelector('[role="list"]')).not.toBeNull()
    expect(container.querySelectorAll('p div')).toHaveLength(0)
  })

  it('opens a card through onRowClick with a keyboard-operable title button', async () => {
    const opened: Employee[] = []
    await render(<DataTable columns={columns} rows={rows} rowKey={(e) => e.id} label="Nhân viên" labels={labels} cards onRowClick={(e) => opened.push(e)} />)
    const button = page.getByRole('button', { name: 'Nguyễn Văn A' })
    await button.click()
    expect(opened).toEqual([rows[0]])
    ;(button.element() as HTMLElement).focus()
    await userEvent.keyboard('{Enter}')
    expect(opened).toHaveLength(2)
  })

  it('selects a card for a bulk action without opening it', async () => {
    const opened: Employee[] = []
    let selected: Set<string | number> | undefined
    await render(
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(e) => e.id}
        label="Nhân viên"
        labels={labels}
        cards
        onRowClick={(e) => opened.push(e)}
        selection={{ selected: new Set(), onChange: (next) => (selected = next) }}
      />,
    )
    await page.getByRole('checkbox', { name: 'Chọn dòng' }).click()
    expect(selected).toEqual(new Set([1]))
    expect(opened).toHaveLength(0)
  })

  it('leaves a disabled row out of selecting all', async () => {
    await page.viewport(1300, 900)
    const two = [rows[0]!, { ...rows[0]!, id: 2 }]
    let selected: Set<string | number> | undefined
    await render(
      <DataTable columns={columns} rows={two} rowKey={(e) => e.id} label="Nhân viên" labels={labels} selection={{ selected: new Set(), onChange: (next) => (selected = next), disabled: new Set([2]) }} />,
    )
    await expect.element(page.getByRole('checkbox', { name: 'Chọn dòng' }).nth(1)).toHaveAttribute('aria-disabled', 'true')
    await page.getByRole('checkbox', { name: labels.selectAll }).click()
    expect(selected).toEqual(new Set([1]))
  })

  // The parent applies a sort a render later; a second click before then must still toggle.
  it('toggles from the sort it last asked for, not the one still rendered', async () => {
    const asked: string[] = []
    const sortable = columns.map((c) => ({ ...c, sortable: true }))
    await render(<DataTable columns={sortable} rows={rows} rowKey={(e) => e.id} label="Nhân viên" labels={labels} onSort={(s) => asked.push(s)} />)
    await page.viewport(1300, 900)
    const button = page.getByRole('button', { name: 'Họ tên' })
    await button.click()
    await button.click()
    expect(asked).toEqual(['full_name', '-full_name'])
  })

  it('draws each rule once: the frame closes the last row, one rule under the header', async () => {
    await page.viewport(1300, 900)
    const { container } = await render(<DataTable columns={columns} rows={rows} rowKey={(e) => e.id} label="Nhân viên" labels={labels} />)
    const lastCell = container.querySelector('tbody tr:last-child td')!
    expect(getComputedStyle(lastCell).borderBottomStyle).toBe('none')
    const th = container.querySelector('th')!
    expect(getComputedStyle(th).borderBottomStyle).toBe('none')
    expect(getComputedStyle(th, '::after').borderBottomStyle).toBe('solid')
  })

  it('keeps the last row rule on a list page, where the table has no frame', async () => {
    await page.viewport(1300, 900)
    const { container } = await render(
      <Page variant="list" header={null}>
        <DataTable columns={columns} rows={rows} rowKey={(e) => e.id} label="Nhân viên" labels={labels} />
      </Page>,
    )
    expect(getComputedStyle(container.querySelector('[data-table]')!).borderBottomStyle).toBe('none')
    expect(getComputedStyle(container.querySelector('tbody tr:last-child td')!).borderBottomStyle).toBe('solid')
  })

  it('keeps the rule between the identifier and a band that opens right after it', async () => {
    await page.viewport(1300, 900)
    const banded = columns.map((c) => (c.key === 'full_name' ? c : { ...c, band: 'Hồ sơ' }))
    const { container } = await render(<DataTable columns={banded} rows={rows} rowKey={(e) => e.id} label="Nhân viên" labels={labels} />)
    for (const cell of container.querySelectorAll('[data-sticky]')) expect(getComputedStyle(cell).boxShadow).not.toBe('none')
  })

  it('steps a muted row back, the text its cells colour themselves included', async () => {
    await page.viewport(1300, 900)
    const two = [...rows, { id: 2, full_name: 'Trần Văn B', code: 'NV002', status: 'Đã nghỉ việc' }]
    const named = columns.map((c) => (c.key === 'full_name' ? { ...c, render: (e: Employee) => <Text render={<span />}>{e.full_name}</Text> } : c))
    const { container } = await render(<DataTable columns={named} rows={two} rowKey={(e) => e.id} muted={(e) => e.id === 2} label="Nhân viên" labels={labels} />)
    await expect.poll(() => container.querySelectorAll('tbody tr').length).toBe(2)
    const [here, left] = [...container.querySelectorAll('tbody tr')].map((tr) => [...tr.querySelectorAll('td')].slice(0, 2).map((td) => getComputedStyle(td.querySelector('span') ?? td).color))
    expect(left![0]).not.toBe(here![0])
    // The name and the code, otherwise in two colours, share the muted one.
    expect(here![0]).not.toBe(here![1])
    expect(left![0]).toBe(left![1])
  })

  it('opens a row on a click, but not on the click that ends selecting its text', async () => {
    await page.viewport(1300, 900)
    let opened = 0
    const { container } = await render(<DataTable columns={columns} rows={rows} rowKey={(e) => e.id} onRowClick={() => opened++} label="Nhân viên" labels={labels} />)
    await expect.poll(() => container.querySelector('tbody tr')).not.toBeNull()
    const code = container.querySelectorAll('tbody td')[1] as HTMLElement
    window.getSelection()!.selectAllChildren(code)
    code.click()
    expect(opened).toBe(0)
    window.getSelection()!.removeAllRanges()
    code.click()
    expect(opened).toBe(1)
  })
})
