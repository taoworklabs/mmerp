import { Button } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, within } from 'storybook/test'
import { formatMonth, formatNumber } from '@/shared/i18n'
import { orgUnits } from '@/shared/storybook/api'
import { MonthFilter, OrgUnitFilter, SearchInput } from '@/shared/ui/form'
import { ListPage } from '@/shared/ui/page'
import { useListParams } from '@/shared/url/listParams'

const unitName = new Map(orgUnits.map((u) => [u.id, u.name]))
const unitParent = new Map(orgUnits.map((u) => [u.id, u.parent_id]))
// inUnit says whether a unit is the filtered one or below it, as the real lists filter by org unit.
const inUnit = (id: number | null | undefined, filter: number): boolean => id != null && (id === filter || inUnit(unitParent.get(id), filter))

const names = ['Nguyễn Văn An', 'Trần Thị Bình', 'Lê Văn Cường', 'Phạm Thị Dung', 'Hoàng Văn Em', 'Vũ Thị Giang', 'Đặng Văn Hùng']
// Enough rows across three months and the leaf units for the filters and paging to have something to do.
const listRows = Array.from({ length: 60 }, (_, i) => ({
  id: i + 1,
  code: `NV${String(i + 1).padStart(3, '0')}`,
  name: names[i % names.length]!,
  amount: 8_000_000 + ((i * 731_000) % 9_000_000),
  orgUnit: [2, 3, 4][i % 3]!,
  month: `2026-0${7 + Math.floor(i / 20)}`,
}))

const listDefaults = { filters: { q: '', org_unit: '', month: '' }, sort: '', sorts: [] as string[], pageSize: 20 }

// EmployeeList filters and pages its samples in the browser, with the state on the URL as on a real list.
function EmployeeList() {
  const [params, set, filterBar] = useListParams(listDefaults)
  const { q, org_unit, month } = params.filters as typeof listDefaults.filters
  const needle = q.toLowerCase()
  const found = listRows.filter(
    (r) => (!needle || `${r.code} ${r.name}`.toLowerCase().includes(needle)) && (!org_unit || inUnit(r.orgUnit, Number(org_unit))) && (!month || r.month === month),
  )
  const start = (params.page - 1) * params.pageSize
  return (
    <ListPage
      title="Nhân viên"
      action={<Button>Thêm nhân viên</Button>}
      filters={
        <>
          <SearchInput label="Tên" value={q} onSearch={(v) => set({ filters: { q: v } })} />
          <OrgUnitFilter label="Đơn vị" {...filterBar.bind('org_unit')} />
          <MonthFilter label="Tháng" {...filterBar.bind('month')} />
        </>
      }
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      list={{
        query: { isPending: false, isError: false, error: null, refetch: () => undefined, data: { items: found.slice(start, start + params.pageSize), total: found.length } },
        table: {
          label: 'Bảng dữ liệu',
          rowKey: (r) => r.id,
          columns: [
            { key: 'code', header: 'Mã', role: 'title', kind: 'code', render: (r) => r.code },
            { key: 'name', header: 'Tên', role: 'meta', render: (r) => r.name },
            { key: 'unit', header: 'Đơn vị', role: 'meta', render: (r) => unitName.get(r.orgUnit) },
            { key: 'month', header: 'Tháng', role: 'meta', render: (r) => formatMonth(r.month) },
            { key: 'amount', header: 'Số tiền', role: 'meta', kind: 'number', render: (r) => formatNumber(r.amount) },
          ],
        },
        empty: { title: 'Không có kết quả.' },
        noResults: 'Không có kết quả.',
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    />
  )
}

const meta = {
  title: 'App/Templates/List',
  component: EmployeeList,
  parameters: {
    layout: 'fullscreen',
    docs: {
      description: {
        component: [
          'A list with filter bar, table, paging and side panel, its state on the URL.',
          '**Use when** listing documents or master data to find, filter and open; a small configuration list edits each item in a FormModal.',
          '**Avoid** when viewing or editing one record: a record has its own page, the side panel only previews.',
          '**Built from** DataTable, Filters, BulkBar, SidePanel, QueryView.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta<typeof EmployeeList>

export default meta
type Story = StoryObj<typeof meta>

// The search runs on Enter; the list keeps only the matching rows, and the bar offers to clear it.
export const Default: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await userEvent.type(page.getByRole('searchbox', { name: 'Tên' }), 'Bình{Enter}')
    await expect(await page.findByRole('button', { name: 'Xóa bộ lọc' })).toBeVisible()
    await expect(page.queryByText('Nguyễn Văn An')).not.toBeInTheDocument()
    await expect(page.getAllByText('Trần Thị Bình').length).toBeGreaterThan(0)
  },
}
