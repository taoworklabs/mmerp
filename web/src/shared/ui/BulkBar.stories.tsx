import { Button, Group } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { expect, userEvent, within } from 'storybook/test'
import { BulkBar } from './BulkBar'

// Selection stands for a list with two rows ticked: clearing them gives the filter bar back.
function Selection() {
  const [count, setCount] = useState(2)
  if (count === 0)
    return (
      <Group>
        <Button variant="default" onClick={() => setCount(2)}>
          Chọn hai dòng
        </Button>
      </Group>
    )
  return (
    <BulkBar count={count} onClear={() => setCount(0)}>
      <Button variant="default">Xuất Excel</Button>
    </BulkBar>
  )
}

const meta = {
  title: 'App/UI/BulkBar',
  component: Selection,
  parameters: {
    docs: {
      description: {
        component:
          'Replaces the filter bar once rows are selected: the count and the bulk actions.\n\n**Use when** a list that lets one action run on many rows.\n\n**Avoid** a single row: its actions sit at the row end.',
      },
    },
  },
} satisfies Meta<typeof Selection>

export default meta
type Story = StoryObj<typeof meta>

export const Selected: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    await expect(canvas.getByText('Đã chọn 2')).toBeVisible()
    await userEvent.click(canvas.getByRole('button', { name: 'Bỏ chọn' }))
    await userEvent.click(await canvas.findByRole('button', { name: 'Chọn hai dòng' }))
    await expect(await canvas.findByText('Đã chọn 2')).toBeVisible()
  },
}
