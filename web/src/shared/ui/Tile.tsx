import { Group, Paper, SimpleGrid, Text, ThemeIcon } from '@mmerp/ui'
import type { ComponentType, ReactNode } from 'react'
import { Link } from 'react-router'
import { icon } from './theme'
import classes from './Tile.module.css'

// TileGrid lays tiles out: one column on phones, up to three on wide screens.
export function TileGrid({ children }: { children: ReactNode }) {
  return <SimpleGrid cols={{ base: 1, sm: 2, lg: 3 }} spacing="md">{children}</SimpleGrid>
}

// LinkTile is a destination: an icon and a name, e.g. a product on the home page.
export function LinkTile({ icon: Icon, title, to }: { icon: ComponentType<{ size?: number; stroke?: number }>; title: string; to: string }) {
  return (
    <Paper withBorder padding="md" render={<Link to={to} />} className={classes.tile}>
      <Group gap="sm" wrap={false}>
        <ThemeIcon variant="light" size={36} aria-hidden>
          <Icon {...icon.button} />
        </ThemeIcon>
        <Text weight={600}>{title}</Text>
      </Group>
    </Paper>
  )
}
