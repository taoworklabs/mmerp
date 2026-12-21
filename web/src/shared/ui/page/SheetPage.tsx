import { ActionBar, breakpoint, useMediaQuery } from '@mmerp/ui'
import type { ReactNode } from 'react'
import { DocumentForms, UnsavedProvider } from '../form'
import { Notice } from '../Notice'
import type { PageHeaderProps } from './Page'
import { RecordPage, type RecordTab } from './RecordPage'

type Props = Omit<PageHeaderProps, 'leading' | 'tabs' | 'withBack' | 'plain'> & {
  // A document-level error from its last action.
  error?: string | null
  // What must be read whichever tab is open (the figures are out of date).
  notice?: ReactNode
  tabs: RecordTab[]
  // Outside the tabs, e.g. a dialog.
  children?: ReactNode
}

// SheetPage: a document whose content is one table read across many columns (a payroll). The
// table needs the width a DocumentPage gives its side column, so what stood there goes into
// tabs. Below 1024px the actions become a bar at the bottom, as on a DocumentPage.
export function SheetPage({ error, notice, summary, actions, tabs, children, ...header }: Props) {
  const wide = useMediaQuery(`(min-width: ${breakpoint.md})`, true)
  return (
    <UnsavedProvider>
      <DocumentForms>
        <RecordPage
          {...header}
          actions={wide && actions}
          tabs={tabs}
          summary={
            <>
              {error && <Notice tone="danger">{error}</Notice>}
              {summary}
              {notice}
            </>
          }
        >
          {children}
          {!wide && actions && <ActionBar>{actions}</ActionBar>}
        </RecordPage>
      </DocumentForms>
    </UnsavedProvider>
  )
}
