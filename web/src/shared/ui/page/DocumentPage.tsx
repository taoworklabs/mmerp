import { breakpoint, Panel, useMediaQuery } from '@mmerp/ui'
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
  approval: ReactNode
  // The document's activity feed (comments and history, ActivityFeed), last.
  activity: ReactNode
  // Shown after the approval: what the document relates to.
  sections?: DocumentSection[]
  // Its files, before the activity.
  files?: DocumentSection | null
  // Its values fill the page and more (a payroll): files and activity stay in the side
  // column, not a long scroll away under them.
  tall?: boolean
  // Nothing on it is edited any more: its forms only read.
  locked?: boolean
  children: ReactNode
}

// DocumentPage: one document. Header with number, status and actions; the document's values in
// the main column, then its files and activity; the approval and the sections, what an approver
// weighs, in the side column (DetailPage). Below 1024px it is one column, the approval before the files, where the actions become a bar at the bottom. A wide lines table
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

function DocumentLayout({ actions, error, approval, activity, sections = [], files, tall, children, ...header }: Omit<Props, 'locked'>) {
  const { t } = useTranslation()
  const wide = useMediaQuery(`(min-width: ${breakpoint.md})`, true)
  const record: DocumentSection[] = [...(files ? [files] : []), { key: 'activity', title: t('shared.document.tab.activity'), content: activity }]
  // In one column the approval still comes before the files and the activity.
  const under = !tall && wide
  const side: DocumentSection[] = [{ key: 'approval', title: t('shared.document.tab.approval'), content: approval }, ...sections, ...(under ? [] : record)]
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
      side={side.map((p) => (
        <Panel key={p.key} plain title={p.title}>
          {p.content}
        </Panel>
      ))}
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
