import { breakpoint, Panel, SectionStack, useMediaQuery } from '@mmerp/ui'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { DocumentForms, UnsavedProvider } from '../form'
import { Notice } from '../Notice'
import { Section } from '../Section'
import { DetailPage } from './DetailPage'
import classes from './DocumentPage.module.css'
import type { PageHeaderProps } from './Page'

// DocumentSection is one more part of a document's side column (attachments, a leave's impact).
export type DocumentSection = { key: string; title: string; content: ReactNode }

type Props = Omit<PageHeaderProps, 'actions' | 'leading' | 'tabs'> & {
  // The document's lifecycle buttons (DocumentActions).
  actions?: ReactNode
  // A document-level error, e.g. period_locked, shown as a banner at the top.
  error?: string | null
  // The document's activity feed (comments and history, ActivityFeed), last.
  activity: ReactNode
  // What the document relates to, first in the side column, as filled cards.
  sections?: DocumentSection[]
  // Its files, before the activity.
  files?: DocumentSection | null
  // A document of a few values, no lines of goods: its files and activity follow them in the main
  // column, which they would leave empty, and the side column keeps what the approver weighs.
  short?: boolean
  // Nothing on it is edited any more: its forms only read.
  locked?: boolean
  children: ReactNode
}

// DocumentPage: one document. Header with number, status and actions; the document's values in
// the main column; the sections and the activity in the side column (DetailPage), under
// the main one below 1024px, where the actions become a bar at the bottom. A wide lines table
// scrolls inside the main column rather than taking the side column's place, so every document
// reads the same way.
// The page knows whether its form holds unsaved edits, so its actions can ask to save first; its
// forms read like a record's values (DocumentForms).
export function DocumentPage({ locked, ...props }: Props) {
  return (
    <UnsavedProvider>
      <DocumentForms locked={locked}>
        <DocumentLayout {...props} />
      </DocumentForms>
    </UnsavedProvider>
  )
}

function DocumentLayout({ actions, error, activity, sections = [], files, short, children, ...header }: Omit<Props, 'locked'>) {
  const { t } = useTranslation()
  const wide = useMediaQuery(`(min-width: ${breakpoint.md})`, true)
  const record: DocumentSection[] = [...(files ? [files] : []), { key: 'activity', title: t('shared.document.tab.activity'), content: activity }]
  // With no section of its own, the side column would be left empty instead.
  const under = short && wide && sections.length > 0
  const panel = (p: DocumentSection) => (
    <Panel key={p.key} plain title={p.title}>
      {p.content}
    </Panel>
  )
  return (
    <DetailPage
      {...header}
      actions={actions}
      narrowActions={actions}
      banner={
        error && (
          <Notice tone="danger">
            {error}
          </Notice>
        )
      }
      side={
        <>
          {sections.length > 0 && <SectionStack filled>{sections.map(panel)}</SectionStack>}
          {!under && record.map(panel)}
        </>
      }
    >
      {under ? (
        <div className={classes.parts}>
          {children}
          {record.map((p) => (
            <Section key={p.key} title={p.title}>
              {p.content}
            </Section>
          ))}
        </div>
      ) : (
        children
      )}
    </DetailPage>
  )
}
