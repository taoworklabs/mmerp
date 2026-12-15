import { Group } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { PersonAvatar, PersonName } from './avatar'

const meta: Meta<typeof PersonAvatar> = {
  title: 'App/UI/PersonAvatar',
  component: PersonAvatar,
  subcomponents: { PersonName },
  parameters: {
    docs: {
      description: {
        component: [
          'Initials on a colour derived from the name, so a person always looks the same.',
          '**Use when** showing a person: beside the name in lists, headers, activity.',
          '**Avoid** organisations or units: use the name, not an avatar.',
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof PersonAvatar>

// PersonName: the avatar beside the name, as in a table cell.
export const Default: Story = {
  render: () => (
    <Group>
      <PersonName name="Nguyễn Văn An" />
      <PersonName name="Trần Thị Bình" />
      <PersonName name="Lê Văn Cường" />
    </Group>
  ),
}

// The three sizes: lists, headers, a record's page.
export const Sizes: Story = {
  render: () => (
    <Group>
      <PersonAvatar name="Trần Thị Bình" size="sm" />
      <PersonAvatar name="Trần Thị Bình" size="md" />
      <PersonAvatar name="Trần Thị Bình" size="lg" />
    </Group>
  ),
}
