import { Group } from '@mmerp/ui'
import { Fragment, useEffect, useState, type ReactNode } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { DetailView, type Fact, type Facts } from '@/shared/detail'
import type { Crumb, DocumentSection, RecordTab } from '@/shared/ui/page'
import { ApprovalDecision, ApprovalStatus, useApprovalFact } from './ApprovalPanel'
import { DocumentActions } from './DocumentActions'
import type { DocStatus } from './DocumentStatus'
import { DocumentState } from './statusColumn'
import type { SendErrorState } from './useCreateAndSend'

type Doc = { id: number; version: number; number: string; status: DocStatus; allowed_actions: string[] }

type Props = {
  docType: string
  doc: Doc
  // The document's list: the breadcrumb, and where a deleted draft leaves for.
  list: Crumb
  // The line under the title, joined by "·"; falsy parts are left out.
  subtitle: ReactNode[]
  // The status, for a type whose documents go on after being posted (a quotation ordered).
  state?: ReactNode
  // Shown after the status (progress, a linked document).
  badges?: ReactNode
  // Figures read from other documents (received so far), after whom the approval waits on.
  facts?: Fact[]
  // Beside the values, after the approval: what the document relates to.
  aside?: DocumentSection[]
  // Whom the approval is about, when it is a person.
  subject?: string
  // The record type takes attachments.
  attachments?: boolean
  // A document of a few values: files and activity go under them, not in the side column.
  short?: boolean
  // The document's own buttons, before the lifecycle ones; a failure goes to the page's banner.
  extraActions?: (onError: (message: string | null) => void) => ReactNode
  // The lifecycle actions to draw; allowed_actions by default.
  actions?: string[]
  printLabel?: string
  printKind?: string
  // A sheet: the document's parts as tabs over the full width; the children then sit outside the tabs (a dialog).
  tabs?: RecordTab[]
  // With tabs: what must be read whichever tab is open.
  notice?: ReactNode
  children?: ReactNode
}

// DocumentScreen is a document's DetailView with its lifecycle: number and status in the header,
// approval decision and lifecycle buttons from allowed_actions, whom an open approval waits on as
// the first key fact, its steps behind the status lozenge, then the page's sections, attachments and
// activity in the side column. Without the edit action its forms only read.
export function DocumentScreen({ docType, doc: d, list, subtitle, state, badges, facts = [], aside, subject, attachments, short, extraActions, actions, printLabel, printKind, tabs, notice, children }: Props) {
  const location = useLocation()
  const navigate = useNavigate()
  const sendError = (location.state as SendErrorState)?.sendError
  const [error, setError] = useState<string | null>(sendError ?? null)
  // Shown once: reloading the page must not bring back the reason of an old attempt.
  useEffect(() => {
    if (sendError) void navigate({ search: location.search, hash: location.hash }, { replace: true, state: null })
  }, [sendError, navigate, location.search, location.hash])
  const waiting = useApprovalFact(docType, d.id)
  // A sheet keeps whom it waits on behind its status lozenge.
  const shown = [...(waiting && !tabs ? [waiting] : []), ...facts].slice(0, 4) as Facts
  return (
    <DetailView
      variant="document"
      title={d.number}
      breadcrumbs={[list]}
      status={
        <Group gap="xs" wrap={false}>
          <ApprovalStatus docType={docType} id={d.id} subject={subject} status={d.status}>
            {state ?? <DocumentState docType={docType} doc={d} place="detail" />}
          </ApprovalStatus>
          {badges}
        </Group>
      }
      subtitle={
        <Group gap="xs" render={<span />}>
          {subtitle
            .filter((f) => f !== null && f !== undefined && f !== false && f !== '')
            .map((f, i) => (
              <Fragment key={i}>
                {i > 0 && <span aria-hidden>·</span>}
                {typeof f === 'string' ? <span>{f}</span> : f}
              </Fragment>
            ))}
        </Group>
      }
      facts={shown}
      error={error}
      actions={
        <Group gap="xs" justify="end">
          <ApprovalDecision docType={docType} id={d.id} onError={setError} />
          {extraActions?.(setError)}
          <DocumentActions
            docType={docType}
            id={d.id}
            version={d.version}
            number={d.number}
            actions={actions ?? d.allowed_actions}
            onError={setError}
            listPath={list.to}
            printLabel={printLabel}
            printKind={printKind}
          />
        </Group>
      }
      tabs={tabs}
      notice={notice}
      aside={aside}
      attachments={attachments ? { docType, id: d.id } : undefined}
      activity={{ docType, id: d.id }}
      short={short}
      locked={!d.allowed_actions.includes('edit')}
      overview={children}
    />
  )
}
