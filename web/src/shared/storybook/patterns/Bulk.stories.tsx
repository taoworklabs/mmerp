import { Button, FieldList, Group, Stack, Text } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { expect, userEvent, within } from 'storybook/test'
import { formatNumber } from '@/shared/i18n'
import { rows, type Row } from '@/shared/storybook/samples'
import { BulkBar } from '@/shared/ui/BulkBar'
import { type Column, DataTable } from '@/shared/ui/DataTable'
import { useListView } from '@/shared/ui/ListView'
import { SidePanel, usePeek } from '@/shared/ui/SidePanel'

const columns: Column<Row>[] = [
  { key: 'code', header: 'Mã', role: 'title', kind: 'code', render: (r) => r.code },
  { key: 'name', header: 'Tên', role: 'meta', render: (r) => r.name },
  { key: 'amount', header: 'Số tiền', role: 'meta', kind: 'number', render: (r) => formatNumber(r.amount) },
]

// Bulk selects rows for one action, and previews the clicked row in a side panel kept on the URL.
function Bulk() {
  const [selected, setSelected] = useState<Set<string | number>>(new Set())
  const peek = usePeek()
  const view = useListView('storybook.bulk', columns)
  const open = rows.find((r) => String(r.id) === peek.id)
  return (
    <Stack gap="md">
      {selected.size > 0 ? (
        <BulkBar count={selected.size} onClear={() => setSelected(new Set())}>
          <Button variant="default">Xuất Excel</Button>
        </BulkBar>
      ) : (
        <Group justify="space-between">
          <Text size="sm" tone="dimmed">
            Chưa chọn dòng nào.
          </Text>
          {view.tools}
        </Group>
      )}
      <DataTable
        label="Chọn nhiều và xem nhanh"
        columns={view.columns}
        rows={rows}
        rowKey={(r) => r.id}
        href={(r) => `?peek=${r.id}`}
        onRowClick={(r) => peek.open(r.id)}
        selection={{ selected, onChange: setSelected }}
        onResize={view.onResize}
      />
      <SidePanel title={open?.name ?? ''} href={`/employees/${open?.id}`} open={!!open} onOpenChange={(o) => !o && peek.close()}>
        {open && (
          <FieldList
            rows={[
              ['Mã', open.code],
              ['Số tiền', formatNumber(open.amount)],
            ]}
          />
        )}
      </SidePanel>
    </Stack>
  )
}

const meta = {
  title: 'App/Patterns/Bulk',
  component: Bulk,
  parameters: {
    docs: {
      description: {
        component: [
          'Selecting many rows for one action; clicking a row to preview it.',
          '**Use when** lists where users often handle many rows at once.',
          '**Avoid** actions that only ever apply to one row.',
          '**Built from** DataTable, BulkBar, SidePanel.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta<typeof Bulk>

export default meta
type Story = StoryObj<typeof meta>

// Ticking rows swaps the hint for the bulk bar with its count; Bỏ chọn clears them.
export const Select: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    const boxes = page.getAllByRole('checkbox', { name: 'Chọn dòng' })
    await userEvent.click(boxes[0]!)
    await userEvent.click(boxes[1]!)
    await expect(await page.findByText('Đã chọn 2')).toBeVisible()
    await userEvent.click(page.getByRole('button', { name: 'Bỏ chọn' }))
    await expect(await page.findByText('Chưa chọn dòng nào.')).toBeVisible()
  },
}

// Clicking a row opens its preview beside the list.
export const Preview: Story = {
  play: async ({ canvasElement }) => {
    const body = within(canvasElement.ownerDocument.body)
    await userEvent.click(within(canvasElement).getByText('Trần Thị Bình'))
    const panel = await body.findByRole('dialog', { name: 'Trần Thị Bình' })
    await expect(within(panel).getByText('NV002')).toBeVisible()
  },
}
