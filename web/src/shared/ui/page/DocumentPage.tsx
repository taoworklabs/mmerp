import { Panel } from '@mmerp/ui'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { DocumentForms, UnsavedProvider } from '../form'
import { Notice } from '../Notice'
import { DetailPage } from './DetailPage'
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
  // Shown between approval and the activity (attachments).
  sections?: DocumentSection[]
  children: ReactNode
}

// DocumentPage: one document. Header with number, status and actions; the document's values in
// the main column; approval, the sections and the activity in the side column (DetailPage), under
// the main one below 1024px, where the actions become a bar at the bottom. A wide lines table
// scrolls inside the main column rather than taking the side column's place, so every document
// reads the same way.
// The page knows whether its form holds unsaved edits, so its actions can ask to save first; its
// forms read like a record's values (DocumentForms).
export function DocumentPage(props: Props) {
  return (
    <UnsavedProvider>
      <DocumentForms>
        <DocumentLayout {...props} />
      </DocumentForms>
    </UnsavedProvider>
  )
}

function DocumentLayout({ actions, error, approval, activity, sections = [], children, ...header }: Props) {
  const { t } = useTranslation()
  const side: DocumentSection[] = [
    { key: 'approval', title: t('shared.document.tab.approval'), content: approval },
    ...sections,
    { key: 'activity', title: t('shared.document.tab.activity'), content: activity },
  ]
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
      {children}
    </DetailPage>
  )
}
