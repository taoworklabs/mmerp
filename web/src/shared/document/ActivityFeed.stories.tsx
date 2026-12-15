import { Panel } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { sample, SampleDocument } from '@/shared/storybook/document'
import { SeeAll } from '@/shared/ui/page'
import { ActivityFeed } from './ActivityFeed'

const meta = {
  title: 'App/Document/ActivityFeed',
  component: ActivityFeed,
  args: { docType: sample.type, id: sample.id },
  decorators: [
    (Story) => (
      <SampleDocument>
        <Story />
      </SampleDocument>
    ),
  ],
  parameters: {
    docs: {
      description: {
        component:
          'Everything that happened to a record on one timeline: comments, changes, status moves, views.\n\n**Use when** a record or document Activity tab, or the latest few items in the side column.\n\n**Avoid** system logs or audit reports.',
      },
    },
  },
} satisfies Meta<typeof ActivityFeed>

export default meta
type Story = StoryObj<typeof meta>

// The whole timeline, as the Activity tab shows it.
export const Full: Story = {}

// A digest on an overview: the latest few, with a link to the whole of it.
export const Recent: Story = {
  args: { recent: 5 },
  render: (args) => (
    <Panel plain title="Hoạt động gần đây" actions={<SeeAll tab="activity" />}>
      <ActivityFeed {...args} />
    </Panel>
  ),
}
