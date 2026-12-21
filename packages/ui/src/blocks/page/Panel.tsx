import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import { Text } from '../../primitives/typography/Text.tsx'
import styles from './Panel.module.css'

export interface PanelProps extends React.ComponentPropsWithRef<'section'> {
  title: string
  // One line under the title on what the panel holds or how it is guarded (each view is recorded).
  description?: React.ReactNode
  icon?: React.ReactNode
  actions?: React.ReactNode
  // Drops the frame for a section of a page or a full-width history feed: flat, unless the theme fills sections.
  plain?: boolean
  children: React.ReactNode
}

// Panel is one titled part of a record or document page: its values, the approval, the attachments,
// the activity; a card, or plain in a SectionStack. The title is a section heading (16px); icon and
// actions sit on its line, dropping under it on a narrow card rather than squeezing the title.
export function Panel({ title, description, icon, actions, plain, children, className, ...props }: PanelProps) {
  return (
    <section aria-label={title} className={cx(styles.root, className)} data-mmerp-surface={plain ? 'section' : 'card'} data-plain={plain ? '' : undefined} {...props}>
      <div className={styles.titleRow}>
        <div className={styles.titleGroup}>
          {icon}
          <Text size="lg" weight={650} render={<span />}>
            {title}
          </Text>
        </div>
        {actions}
      </div>
      {description && (
        <Text size="xs" tone="dimmed" className={styles.description}>
          {description}
        </Text>
      )}
      {children}
    </section>
  )
}
