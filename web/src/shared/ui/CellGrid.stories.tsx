import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { expect, userEvent, within } from 'storybook/test'
import { rows } from '@/shared/storybook/samples'
import { CellGrid } from './CellGrid'

const meta: Meta<typeof CellGrid> = {
  title: 'App/UI/CellGrid',
  component: CellGrid,
  parameters: {
    docs: {
      description: {
        component: [
          'A grid of inputs along two axes, like a timesheet by person and day.',
          '**Use when** entering many small values of one kind by row and column.',
          '**Avoid** document lines with columns of different kinds: use LinesTable.',
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof CellGrid>

// Days worked per person and day: a cell takes 1 or 0,5, one is off, one carries a warning.
function Timesheet() {
  const [cells, setCells] = useState<Record<string, string>>({ 'NV001:1': '1', 'NV001:2': '0,5', 'NV002:2': '2' })
  return (
    <CellGrid
      label="Lưới ô số"
      corner="Tên"
      rows={rows.map((r) => ({ key: r.code, header: r.name, label: r.name }))}
      columns={Array.from({ length: 10 }, (_, i) => ({ key: String(i + 1), header: i + 1, label: String(i + 1) }))}
      value={(r, c) => cells[`${r}:${c}`] ?? ''}
      onChange={(r, c, v) => setCells({ ...cells, [`${r}:${c}`]: v })}
      invalid={(v) => !['', '1', '0,5', '0.5'].includes(v)}
      off={(r, c) => r === 'NV002' && c === '1'}
      warning={(r, c) => (r === 'NV001' && c === '3' ? 'Chú thích nằm dưới ô nhập.' : undefined)}
      total={{ header: 'Tổng', value: (r) => Object.entries(cells).filter(([k]) => k.startsWith(`${r}:`)).length }}
    />
  )
}

export const Default: Story = {
  render: () => <Timesheet />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    // The third person's first day: empty, then 1, and the arrow key moves to the next day.
    const cell = canvas.getByRole('textbox', { name: 'Lê Văn Cường, 1' })
    await userEvent.type(cell, '1')
    await expect(cell).toHaveValue('1')
    await userEvent.keyboard('{ArrowRight}')
    await expect(canvas.getByRole('textbox', { name: 'Lê Văn Cường, 2' })).toHaveFocus()
  },
}
