import { useQuery } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import { api, unwrap } from '@/shared/api/core'
import type { StateData } from '@/shared/ui/value'
import { defineState } from '@/shared/value'
import { tone, type DocStatus } from './DocumentStatus'
import { documentKeys } from './keys'

// defineDocumentState declares a document type's status for its lists; posted is the i18n key of the
// type's own word for it ("Đã xác nhận").
export const defineDocumentState = ({ posted = 'shared.document.status.posted' }: { posted?: string } = {}) =>
  defineState<DocStatus>({
    draft: { label: 'shared.document.status.draft', tone: tone.draft },
    pending_approval: { label: 'shared.document.status.pending_approval', tone: tone.pending_approval, waits: true, mine: 'shared.document.status.awaiting_me' },
    posted: { label: posted, tone: tone.posted },
    cancelled: { label: 'shared.document.status.cancelled', tone: tone.cancelled },
  })

// What each document waiting for the viewer asks of them, by document id.
export type Awaiting = ReadonlyMap<number, string>

// useAwaitingMe reads the viewer's approvals inbox, the shell's own query, for one document type;
// undefined while it is not known.
export function useAwaitingMe(docType: string): Awaiting | undefined {
  const inbox = useQuery({ queryKey: documentKeys.inbox(), queryFn: () => unwrap(api.GET('/approvals/inbox')) })
  if (!inbox.data || inbox.isError) return undefined
  return new Map(inbox.data.items.filter((i) => i.doc_type === docType).map((i) => [i.doc_id, i.action]))
}

// documentStateOf is a document's status as its list shows it to the viewer. A request to cancel
// leaves the document posted, so only the inbox tells that it waits for them.
export function documentStateOf(t: TFunction, { id, status }: { id: number; status: DocStatus }, awaiting: Awaiting | undefined): StateData<DocStatus> {
  if (status === 'pending_approval') return { state: status, action: awaiting && (awaiting.has(id) ? 'me' : 'others') }
  const asked = awaiting?.get(id)
  if (!asked) return { state: status }
  return { state: status, notice: { severity: 'warning', text: t(asked === 'cancel' ? 'shared.document.status.cancel_awaiting_me' : 'shared.document.status.awaiting_me') } }
}
