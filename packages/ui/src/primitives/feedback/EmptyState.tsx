import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import { ThemeIcon } from '../data-display/ThemeIcon.tsx'
import { Paper } from '../layout/Paper.tsx'
import { Stack } from '../layout/Stack.tsx'
import { Text } from '../typography/Text.tsx'
import styles from './EmptyState.module.css'

export interface EmptyStateProps extends Omit<React.ComponentPropsWithRef<'div'>, 'title' | 'children'> {
  title: React.ReactNode
  description?: React.ReactNode
  // A 24px glyph (`icon.empty`), drawn in a neutral circle.
  icon: React.ReactNode
  // The one next step.
  action?: React.ReactNode
}

// EmptyState takes the place of content there is none of, says why and offers the next step.
export function EmptyState({ title, description, icon, action, className, ...props }: EmptyStateProps) {
  return (
    <Paper withBorder padding="xl" className={cx(styles.root, className)} {...props}>
      <Stack align="center" gap="xs">
        <ThemeIcon variant="light" tone="neutral" size={48} circle aria-hidden>
          {icon}
        </ThemeIcon>
        <Text weight={600}>{title}</Text>
        {description && (
          <Text tone="dimmed" size="sm" align="center" className={styles.description}>
            {description}
          </Text>
        )}
        {action}
      </Stack>
    </Paper>
  )
}
