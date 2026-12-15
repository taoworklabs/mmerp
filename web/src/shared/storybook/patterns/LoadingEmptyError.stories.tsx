import { Button } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { formatNumber } from '@/shared/i18n'
import { fakeQuery, type QueryCase, queryStates } from '@/shared/storybook/samples'
import { DataTable } from '@/shared/ui/DataTable'
import { QueryView } from '@/shared/ui/QueryView'
import { EmptyState } from '@/shared/ui/states'

// Region is one region that reads data, in the state its query is in.
function Region({ state }: { state: QueryCase }) {
  return (
    <QueryView
      query={fakeQuery(state)}
      select={(data) => (state === 'no_results' ? [] : data)}
      empty={<EmptyState title="Chưa có dữ liệu." />}
      noResults={<EmptyState title="Không có kết quả." action={<Button variant="default">Xóa bộ lọc</Button>} />}
      notFound={<EmptyState title="Đường dẫn không tồn tại hoặc đã bị đổi." />}
    >
      {(data) => (
        <DataTable
          label="Bảng dữ liệu"
          rows={data}
          rowKey={(r) => r.id}
          columns={[
            { key: 'code', header: 'Mã', role: 'title', kind: 'code', render: (r) => r.code },
            { key: 'name', header: 'Tên', role: 'meta', render: (r) => r.name },
            { key: 'amount', header: 'Số tiền', role: 'meta', kind: 'number', render: (r) => formatNumber(r.amount) },
          ]}
        />
      )}
    </QueryView>
  )
}

const meta = {
  title: 'App/Patterns/LoadingEmptyError',
  component: Region,
  argTypes: { state: { control: 'inline-radio', options: queryStates } },
  parameters: {
    docs: {
      description: {
        component: [
          'A region that reads data goes through loading, error, empty or no results before it has data.',
          '**Use when** every region that reads from the server.',
          '**Avoid** a blank page or a spinner that says nothing.',
          '**Built from** QueryView, States.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta<typeof Region>

export default meta
type Story = StoryObj<typeof meta>

export const Loading: Story = { args: { state: 'loading' } }

export const Failed: Story = { args: { state: 'error' } }

// Nothing yet, as opposed to nothing left after filtering.
export const Empty: Story = { args: { state: 'empty' } }

// Filtered down to nothing: offer to clear the filters.
export const NoResults: Story = { args: { state: 'no_results' } }

export const NotFound: Story = { args: { state: 'not_found' } }

export const Data: Story = { args: { state: 'data' } }
