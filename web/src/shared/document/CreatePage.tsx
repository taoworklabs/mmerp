import type { UseQueryResult } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { createGate } from '@/shared/detail'
import { CreateSendContext, DocumentForms } from '@/shared/ui/form'
import { Page, type Crumb } from '@/shared/ui/page'
import { ErrorPage, ForbiddenPage, PageSkeleton } from '@/shared/ui/states'
import { useCreateAndSend } from './useCreateAndSend'

type Props = {
  docType: string
  // The type's actions before a record exists, as a query or already loaded.
  actions: UseQueryResult<string[]> | string[]
  // The action that opens the form; create by default.
  action?: string
  title: string
  breadcrumbs: Crumb[]
  description: string
  // The success toast once created.
  created: string
  // Where to go once created, when not the area's page for the record.
  openAt?: (id: number) => string
  // Offers to send the document as soon as it is created, as the primary or a secondary button.
  // Left out where a draft should be read again before it takes effect.
  send?: 'primary' | 'secondary'
  // The form, given what to do once it created a record, and the allowed actions.
  children: (onCreated: (id: number) => Promise<void>, actions: string[]) => ReactNode
}

// CreatePage is the page of a new document: forbidden without the action, then the form; once
// created it refreshes the record, says so and opens it. The form is laid out as on the document's
// page, so it does not move once created.
export function CreatePage({ docType, actions, action = 'create', title, breadcrumbs, description, created, openAt, send: how, children }: Props) {
  const { onCreated, send, pending } = useCreateAndSend(docType, created, openAt, how)
  const gate = createGate(actions, action)
  if (gate === 'pending') return <PageSkeleton />
  if (gate === 'error' && !Array.isArray(actions)) return <ErrorPage queries={[actions]} />
  if (gate !== 'ok') return <ForbiddenPage />
  // The footer must not gain a button under the pointer once the form shows.
  if (pending) return <PageSkeleton />
  const allowed = Array.isArray(actions) ? actions : actions.data!
  return (
    <Page centered title={title} breadcrumbs={breadcrumbs} description={description}>
      <CreateSendContext value={send}>
        <DocumentForms>{children(onCreated, allowed)}</DocumentForms>
      </CreateSendContext>
    </Page>
  )
}
