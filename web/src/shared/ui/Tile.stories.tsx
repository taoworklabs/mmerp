import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconUsersGroup } from '@tabler/icons-react'
import { LinkTile, TileGrid } from './Tile'

const meta: Meta<typeof TileGrid> = {
  title: 'App/UI/Tiles',
  component: TileGrid,
  subcomponents: { LinkTile },
  parameters: {
    docs: {
      description: {
        component: [
          'Tiles for the home page, each opening an area.',
          '**Use when** a page only leads elsewhere.',
          '**Avoid** for figures: use CountList.',
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof TileGrid>

export const Default: Story = {
  render: () => (
    <TileGrid>
      <LinkTile icon={IconUsersGroup} title="Tên" to="/employees" />
    </TileGrid>
  ),
}
