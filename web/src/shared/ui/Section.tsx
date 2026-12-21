import { Group, Stack, Text, Title } from '@mmerp/ui'
import { useId, type ReactNode } from 'react'
import classes from './Section.module.css'

// Section is a titled region of a page (a table, a group of facts), set off from the section
// before it by a rule; without a title where a tab already names it. Its own buttons sit right of the title, at the one button size.
export function Section({ title, description, actions, children }: { title?: string; description?: ReactNode; actions?: ReactNode; children?: ReactNode }) {
  const id = useId()
  return (
    <Stack render={<section />} gap="sm" data-mmerp-surface="section" className={title ? classes.section : `${classes.section} ${classes.untitled}`} aria-labelledby={title ? id : undefined}>
      {(title || description || actions) && (
        <Group justify="space-between" align="start" wrap={false} gap="md">
          <Stack gap="xxxs" shrink>
            {title && (
              <Title order={2} id={id}>
                {title}
              </Title>
            )}
            {description && (
              <Text size="sm" tone="dimmed" render={<div />}>
                {description}
              </Text>
            )}
          </Stack>
          {actions && (
            <Group gap="xs" wrap={false}>
              {actions}
            </Group>
          )}
        </Group>
      )}
      {children}
    </Stack>
  )
}
