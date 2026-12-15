import { Text } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { expect, userEvent, within } from 'storybook/test'
import { DayGrid, PeriodNav } from './DayGrid'

const meta: Meta<typeof DayGrid> = {
  title: 'App/UI/DayGrid',
  component: DayGrid,
  subcomponents: { PeriodNav },
  parameters: {
    docs: {
      description: {
        component: [
          'A calendar by day, seven cells to a row, with a month or week switch; on a phone the days stack in one column.',
          '**Use when** reading a month or a week day by day.',
          '**Avoid** entering values by day: use CellGrid; listing records: use DataTable.',
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof DayGrid>

const weekdays = ['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN']

// A month starting on a Wednesday: two blank cells, Saturdays tinted as rest, Sundays as holidays.
const cells = [null, null, ...Array.from({ length: 12 }, (_, i) => i + 1)].map((d, i) =>
  d === null
    ? null
    : {
        key: String(d),
        day: String(d),
        weekday: weekdays[i % 7]!,
        tone: i % 7 === 5 ? ('rest' as const) : i % 7 === 6 ? ('holiday' as const) : undefined,
        children: <Text size="xs">{`Công: ${d}`}</Text>,
      },
)

function Calendar() {
  const [mode, setMode] = useState('month')
  return (
    <>
      <PeriodNav
        modes={[
          { value: 'month', label: 'Tháng' },
          { value: 'week', label: 'Tuần' },
        ]}
        mode={mode}
        onMode={setMode}
        modeLabel="Chế độ xem"
        title="10/2026"
        onPrev={() => undefined}
        onNext={() => undefined}
        prevLabel="Trước"
        nextLabel="Sau"
      />
      <DayGrid label="Lịch ngày" weekdays={weekdays} cells={cells} />
    </>
  )
}

export const Default: Story = {
  render: () => <Calendar />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const week = canvas.getByRole('button', { name: 'Tuần' })
    await userEvent.click(week)
    await expect(week).toHaveAttribute('aria-pressed', 'true')
  },
}
