import { Text } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { fakeQuery, type QueryCase } from '@/shared/storybook/samples'
import { QueryView } from './QueryView'
import { EmptyState } from './states'

// Region is a region fed by one query, shown in the state the query is in.
function Region({ state }: { state: QueryCase }) {
  return (
    <QueryView query={fakeQuery(state)} empty={<EmptyState title="Chưa có dữ liệu." />}>
      {(data) => <Text size="sm">{data.map((r) => r.code).join(', ')}</Text>}
    </QueryView>
  )
}

const meta = {
  title: 'App/UI/QueryView',
  component: Region,
  parameters: {
    docs: {
      description: {
        component:
          'Picks what a region fed by one query shows: loading, error, empty, no results, data.\n\n**Use when** every region that reads from the server.\n\n**Avoid** writing loading, error and empty branches by hand.',
      },
    },
  },
} satisfies Meta<typeof Region>

export default meta
type Story = StoryObj<typeof meta>

export const Data: Story = { args: { state: 'data' } }

export const Loading: Story = { args: { state: 'loading' } }

export const Empty: Story = { args: { state: 'empty' } }

export const Error: Story = { args: { state: 'error' } }
