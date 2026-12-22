import type { Meta, StoryObj } from '@storybook/react-vite'
import { CountList, CountRow } from './CountList'

const meta: Meta<typeof CountList> = {
  title: 'App/UI/CountList',
  component: CountList,
  subcomponents: { CountRow },
  parameters: {
    docs: {
      description: {
        component: [
          'Figures a row each, every row opening the list it counts.',
          '**Use when** an overview page says what waits.',
          '**Avoid** for the values of a record: use FieldList.',
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof CountList>

// Loaded, loading (no value yet) and failed: a failed count is no link.
export const Default: Story = {
  render: () => (
    <CountList label="Cần xử lý">
      <CountRow label="Đơn nghỉ phép chờ duyệt" value={3} to="/leaves" />
      <CountRow label="Đơn tăng ca chờ duyệt" value={undefined} to="/overtimes" />
      <CountRow label="Hợp đồng chờ duyệt" value={undefined} to="/contracts" onRetry={() => {}} />
    </CountList>
  ),
}
