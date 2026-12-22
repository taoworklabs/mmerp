import { RecordColumns, SectionStack } from '@mmerp/ui'
import type { ReactNode } from 'react'
import { Page, type PageHeaderProps } from './Page'
import classes from './DashboardPage.module.css'

type Props = Pick<PageHeaderProps, 'title' | 'description' | 'actions'> & {
  // Beside the main part from 1024px, under it below: Panels (`plain`), each filled as a card.
  // Without it the main part takes the width.
  side?: ReactNode
  // What to act on first, as Sections.
  children: ReactNode
}

// DashboardPage: an area's entry page, the work that waits and what is good to know beside it.
export function DashboardPage({ side, children, ...header }: Props) {
  const main = <div>{children}</div>
  return <Page {...header}>{side ? <RecordColumns main={main} side={<SectionStack className={classes.side}>{side}</SectionStack>} /> : main}</Page>
}
