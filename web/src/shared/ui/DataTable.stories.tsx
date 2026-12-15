import { Group } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconPencil } from '@tabler/icons-react'
import { useState } from 'react'
import { expect, userEvent, within } from 'storybook/test'
import { formatNumber } from '@/shared/i18n'
import { rows, type Row } from '@/shared/storybook/samples'
import { type Column, DataTable, type Selection } from './DataTable'
import { useListView } from './ListView'
import { MenuAction } from './MenuAction'

const columns = (sortable = false): Column<Row>[] => [
  { key: 'code', header: 'Mã', role: 'title', kind: 'code', sortable, render: (r) => r.code },
  { key: 'name', header: 'Tên', role: 'meta', sortable, render: (r) => r.name },
  { key: 'amount', header: 'Số tiền', role: 'meta', kind: 'number', render: (r) => formatNumber(r.amount) },
]

// A group's or the table's total, as a row of its own.
const total = (name: string, of: Row[]): Row => ({ id: 0, code: '', name: name ? `Tổng ${name}` : 'Tổng', amount: of.reduce((s, r) => s + r.amount, 0) })

const meta: Meta<typeof DataTable> = {
  title: 'App/UI/DataTable',
  component: DataTable,
  parameters: {
    docs: {
      description: {
        component: [
          'A read-only table for a list of records; columns have a role and kind, with sort, groups and selection.',
          '**Use when** listing records to find and open each one.',
          '**Avoid** entering lines: use LinesTable; entering a grid: use CellGrid.',
          '**Do** numbers and money use kind "number": right-aligned, locale-formatted.',
          "**Don't** hand-write a `<Table>` in an area: lint blocks it; every list goes through DataTable.",
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof DataTable>

function Sorted() {
  const [sort, setSort] = useState('code')
  const sorted = [...rows].sort((a, b) => {
    const key = sort.replace(/^-/, '') as 'code' | 'name'
    return a[key].localeCompare(b[key], 'vi') * (sort.startsWith('-') ? -1 : 1)
  })
  return (
    <DataTable
      label="Bảng dữ liệu"
      rows={sorted}
      rowKey={(r) => r.id}
      href={(r) => `/employees/${r.id}`}
      menu={() => (
        <MenuAction icon={IconPencil} onClick={() => {}}>
          Sửa
        </MenuAction>
      )}
      sort={sort}
      onSort={setSort}
      columns={columns(true)}
    />
  )
}

// Rows link to their record, each has a "…" menu, and sortable headers toggle the order.
export const Default: Story = {
  render: () => <Sorted />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const header = canvas.getByRole('columnheader', { name: 'Mã' })
    await expect(header).toHaveAttribute('aria-sort', 'ascending')
    await userEvent.click(within(header).getByRole('button'))
    await expect(header).toHaveAttribute('aria-sort', 'descending')
    await expect(canvas.getAllByRole('link')[0]).toHaveTextContent('NV003')
  },
}

// Rows in groups, each with its total, and the table's total at the foot.
export const Grouped: Story = {
  render: () => (
    <DataTable
      label="Bảng nhóm có dòng tổng"
      rows={rows}
      rowKey={(r) => r.id}
      group={{ of: (r) => (r.id === 1 ? 'A' : 'B'), total: (g, name) => total(name, g) }}
      footer={total('', rows)}
      columns={columns()}
    />
  ),
}

function WithTools() {
  const view = useListView('storybook.data_table', columns())
  return (
    <>
      <Group justify="end">{view.tools}</Group>
      <DataTable label="Bảng dữ liệu" columns={view.columns} rows={rows} rowKey={(r) => r.id} onResize={view.onResize} />
    </>
  )
}

// The user picks the columns and drags their widths; both are kept per list.
export const ColumnTools: Story = { render: () => <WithTools /> }

function SelectableTable() {
  const [selected, setSelected] = useState<ReadonlySet<string | number>>(new Set())
  const selection: Selection = { selected, onChange: setSelected }
  return <DataTable label="Bảng dữ liệu" rows={rows} rowKey={(r) => r.id} selection={selection} columns={columns()} />
}

// Rows picked for a bulk action; the header box picks the whole page.
export const Selectable: Story = {
  render: () => <SelectableTable />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const all = canvas.getByRole('checkbox', { name: 'Chọn mọi dòng trên trang' })
    await userEvent.click(canvas.getAllByRole('checkbox', { name: 'Chọn dòng' })[0]!)
    await expect(all).toHaveAttribute('aria-checked', 'mixed')
    await userEvent.click(all)
    for (const box of canvas.getAllByRole('checkbox', { name: 'Chọn dòng' })) await expect(box).toHaveAttribute('aria-checked', 'true')
  },
}
