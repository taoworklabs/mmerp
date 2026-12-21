import { Group } from '@mmerp/ui'
import { Fragment, useState, type ReactNode } from 'react'
import { DetailView, type Fact, type Facts } from '@/shared/detail'
import type { Crumb, DocumentSection } from '@/shared/ui/page'
import { ApprovalDecision, ApprovalPanel, useApprovalFact } from './ApprovalPanel'
import { DocumentActions } from './DocumentActions'
import { DocumentStatus, type DocStatus } from './DocumentStatus'

type Doc = { id: number; version: number; number: string; status: DocStatus; allowed_actions: string[] }

type Props = {
  docType: string
  doc: Doc
  // The document's list: the breadcrumb, and where a deleted draft leaves for.
  list: Crumb
  // The line under the title, joined by "·"; falsy parts are left out.
  subtitle: ReactNode[]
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
  // Values longer than the page (a payroll): files and activity stay beside them.
  tall?: boolean
  // The document's own buttons, before the lifecycle ones; a failure goes to the page's banner.
  extraActions?: (onError: (message: string | null) => void) => ReactNode
  // The lifecycle actions to draw; allowed_actions by default.
  actions?: string[]
  printLabel?: string
  printKind?: string
  children: ReactNode
}

// DocumentScreen is a document's DetailView with its lifecycle: number and status in the header,
// approval decision and lifecycle buttons from allowed_actions, whom an open approval waits on as
// the first key fact, then approval and the page's sections in the side column, attachments and
// activity under the values. Without the edit action its forms only read.
export function DocumentScreen({ docType, doc: d, list, subtitle, badges, facts = [], aside, subject, attachments, tall, extraActions, actions, printLabel, printKind, children }: Props) {
  const [error, setError] = useState<string | null>(null)
  const waiting = useApprovalFact(docType, d.id)
  const shown = [...(waiting ? [waiting] : []), ...facts].slice(0, 4) as Facts
  return (
    <DetailView
      variant="document"
      title={d.number}
      breadcrumbs={[list]}
      status={
        <Group gap="xs" wrap={false}>
          <DocumentStatus docType={docType} status={d.status} />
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
      approval={<ApprovalPanel docType={docType} id={d.id} subject={subject} decideElsewhere />}
      aside={aside}
      attachments={attachments ? { docType, id: d.id } : undefined}
      activity={{ docType, id: d.id }}
      tall={tall}
      locked={!d.allowed_actions.includes('edit')}
      overview={children}
    />
  )
}
