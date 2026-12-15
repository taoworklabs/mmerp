import { Group, Text } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconAlertTriangle, IconAt, IconCircleCheck, IconHourglassHigh } from '@tabler/icons-react'
import { Fragment } from 'react'
import { useSearchParams } from 'react-router'
import { expect, userEvent, within } from 'storybook/test'
import { formatNumber } from '@/shared/i18n'
import { rows } from '@/shared/storybook/samples'
import { DataTable } from '@/shared/ui/DataTable'
import { InboxGroup, InboxIcon, InboxList, InboxPage, InboxRow } from '@/shared/ui/page'

// The kinds a feed mixes, each with its tinted icon, as the notifications page shows them.
const looks = [
  { Icon: IconHourglassHigh, tone: 'warning' },
  { Icon: IconCircleCheck, tone: 'success' },
  { Icon: IconAt, tone: 'info' },
  { Icon: IconAlertTriangle, tone: 'danger' },
] as const

// Inbox keeps the selected item on the URL, so Back returns to the list as in the app.
function Inbox() {
  const [search, setSearch] = useSearchParams()
  const item = search.get('item')
  return (
    <InboxPage
      title="Việc cần xử lý"
      list={
        <InboxList label="Danh sách mẫu">
          {rows.map((r, i) => {
            const look = looks[i % looks.length]!
            return (
              <Fragment key={r.id}>
                {i === 0 && <InboxGroup label="Hôm nay" />}
                {i === 2 && <InboxGroup label="Hôm qua" />}
                <InboxRow
                  active={item === String(r.id)}
                  unread={i === 0}
                  onClick={() => setSearch({ item: String(r.id) })}
                  icon={<InboxIcon icon={look.Icon} tone={look.tone} />}
                  label={
                    <Group justify="space-between" wrap={false}>
                      <Text size="sm">{r.code}</Text>
                      <Text size="xs" tone="dimmed">
                        5 phút trước
                      </Text>
                    </Group>
                  }
                  description={r.name}
                />
              </Fragment>
            )
          })}
        </InboxList>
      }
      detail={
        item ? (
          <DataTable
            label="Bảng dữ liệu"
            rows={rows}
            rowKey={(r) => r.id}
            columns={[
              { key: 'code', header: 'Mã', role: 'title', kind: 'code', render: (r) => r.code },
              { key: 'name', header: 'Tên', role: 'meta', render: (r) => r.name },
              { key: 'amount', header: 'Số tiền', role: 'meta', kind: 'number', render: (r) => formatNumber(r.amount) },
            ]}
          />
        ) : null
      }
      onBack={() => setSearch({})}
    />
  )
}

const meta = {
  title: 'App/Templates/Inbox',
  component: Inbox,
  parameters: {
    layout: 'fullscreen',
    docs: {
      description: {
        component: [
          'A list of items to process beside the detail of the selected one.',
          '**Use when** working through pending items one by one: the list beside the selected item\'s detail.',
          '**Avoid** when searching or filtering many records: use ListPage.',
          '**Built from** DocumentPreview, States.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta<typeof Inbox>

export default meta
type Story = StoryObj<typeof meta>

// Nothing picked yet: the detail side asks for a pick.
export const Empty: Story = {}

// Picking an item marks its row and shows its detail beside the list.
export const Selected: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await userEvent.click(page.getByRole('button', { name: /NV002/ }))
    await expect(await page.findByRole('table', { name: 'Bảng dữ liệu' })).toBeVisible()
  },
}
