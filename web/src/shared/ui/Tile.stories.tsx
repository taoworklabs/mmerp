import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconUsersGroup } from '@tabler/icons-react'
import { LinkTile, StatTile, TileGrid } from './Tile'

const meta: Meta<typeof TileGrid> = {
  title: 'App/UI/Tiles',
  component: TileGrid,
  subcomponents: { StatTile, LinkTile },
  parameters: {
    docs: {
      description: {
        component: [
          'Tiles for home and overview pages: a count tile opens a list, a link tile opens a page.',
          "**Use when** entry points to an area's lists and pages.",
          '**Avoid** charts or reports.',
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
      <StatTile label="Tên" value={128} to="/employees" />
      <LinkTile icon={IconUsersGroup} title="Tên" to="/employees" />
    </TileGrid>
  ),
}

// A count tile loaded, loading (no value yet) and failed: a failed count is no link.
export const StatTiles: Story = {
  render: () => (
    <TileGrid>
      <StatTile label="Tên" value={128} to="/employees" />
      <StatTile label="Tên" value={undefined} to="/employees" />
      <StatTile label="Tên" value={undefined} to="/employees" error="Không tải được." />
    </TileGrid>
  ),
}
