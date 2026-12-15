import { Button, Group, Stack } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconCircleDot } from '@tabler/icons-react'
import { useState } from 'react'
import { expect, userEvent, within } from 'storybook/test'
import { formatNumber } from '@/shared/i18n'
import { rows } from '@/shared/storybook/samples'
import { DataTable } from '@/shared/ui/DataTable'
import { FilterChip, SearchInput } from '@/shared/ui/form'
import { EmptyState } from '@/shared/ui/states'

const bands = [
  { value: 'high', label: 'Từ 10 triệu' },
  { value: 'low', label: 'Dưới 10 triệu' },
]

// FilterSearch filters in the browser; a real list sends the filters to the server through the URL.
function FilterSearch() {
  const [q, setQ] = useState('')
  const [band, setBand] = useState<string | null>(null)
  const found = rows.filter((r) => (!q || `${r.code} ${r.name}`.toLowerCase().includes(q.toLowerCase())) && (!band || (band === 'high') === r.amount >= 10_000_000))
  return (
    <Stack gap="md">
      <Group gap="xs">
        <SearchInput label="Tên" value={q} onSearch={setQ} />
        <FilterChip label="Số tiền" icon={IconCircleDot} data={bands} value={band} onChange={setBand} />
      </Group>
      {found.length > 0 ? (
        <DataTable
          label="Bảng dữ liệu"
          rows={found}
          rowKey={(r) => r.id}
          columns={[
            { key: 'code', header: 'Mã', role: 'title', kind: 'code', render: (r) => r.code },
            { key: 'name', header: 'Tên', role: 'meta', render: (r) => r.name },
            { key: 'amount', header: 'Số tiền', role: 'meta', kind: 'number', render: (r) => formatNumber(r.amount) },
          ]}
        />
      ) : (
        <EmptyState
          title="Không có kết quả."
          action={
            <Button
              variant="default"
              onClick={() => {
                setQ('')
                setBand(null)
              }}
            >
              Xóa bộ lọc
            </Button>
          }
        />
      )}
    </Stack>
  )
}

const meta = {
  title: 'App/Patterns/FilterSearch',
  component: FilterSearch,
  parameters: {
    docs: {
      description: {
        component: [
          'Narrowing a long list with a search box and filter chips, values on the URL.',
          '**Use when** a list longer than one page.',
          '**Avoid** filtering a paged list in the browser; a list of a few items: it needs no filter.',
          '**Do** filters live on the URL and go to the server; clearing them restores the full list.',
          "**Don't** filter a paged list in the browser: it only filters the page on screen.",
          '**Built from** Filters, DataTable, States, ListPage.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta<typeof FilterSearch>

export default meta
type Story = StoryObj<typeof meta>

// A search that matches nothing empties the list; clearing the filters brings every row back.
export const Default: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    const search = page.getByRole('searchbox', { name: 'Tên' })
    await userEvent.type(search, 'Bình{Enter}')
    await expect(page.getByText('Trần Thị Bình')).toBeVisible()
    await expect(page.queryByText('Nguyễn Văn An')).not.toBeInTheDocument()
    await userEvent.clear(search)
    await userEvent.type(search, 'không ai{Enter}')
    await expect(await page.findByText('Không có kết quả.')).toBeVisible()
    await userEvent.click(page.getByRole('button', { name: 'Xóa bộ lọc' }))
    await expect(await page.findByText('Nguyễn Văn An')).toBeVisible()
  },
}
