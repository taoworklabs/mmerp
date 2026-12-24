import { useQuery } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import { api, unwrap, type ApprovalInstance } from '@/shared/api/core'
import type { StateData, StateLook } from '@/shared/ui/value'
import { defineState } from '@/shared/value'
import { cancelledIcon, tone, type DocStatus } from './DocumentStatus'
import { documentKeys } from './keys'

// documentLooks is how each status of a document reads; posted is the i18n key of the type's own word
// for it ("Đã xác nhận"). A type whose posted documents go further adds those states to them.
export const documentLooks = (posted = 'shared.document.status.posted'): Record<DocStatus, StateLook> => ({
  draft: { label: 'shared.document.status.draft', tone: tone.draft },
  pending_approval: { label: 'shared.document.status.pending_approval', tone: tone.pending_approval, mine: 'shared.document.status.awaiting_me' },
  posted: { label: posted, tone: tone.posted },
  cancelled: { label: 'shared.document.status.cancelled', tone: tone.cancelled, icon: cancelledIcon },
})

// defineDocumentState declares a document type's status for its lists.
export const defineDocumentState = ({ posted }: { posted?: string } = {}) => defineState<DocStatus>(documentLooks(posted))

// What each document waiting for the viewer asks of them, by document id.
export type Awaiting = ReadonlyMap<number, string>

// useAwaitingMe reads the viewer's approvals inbox, the shell's own query, for one document type;
// undefined while it is not known.
export function useAwaitingMe(docType: string): Awaiting | undefined {
  const inbox = useQuery({ queryKey: documentKeys.inbox(), queryFn: () => unwrap(api.GET('/approvals/inbox')) })
  if (!inbox.data || inbox.isError) return undefined
  return new Map(inbox.data.items.filter((i) => i.doc_type === docType).map((i) => [i.doc_id, i.action]))
}

// documentStateOf is a document's status as the viewer sees it, in a list or on its page. A request to cancel
// leaves the document posted, so only the inbox tells that it waits for them.
export function documentStateOf(t: TFunction, { id, status }: { id: number; status: DocStatus }, awaiting: Awaiting | undefined): StateData<DocStatus> {
  if (status === 'pending_approval') return { state: status, action: awaiting && (awaiting.has(id) ? 'me' : 'others') }
  const asked = awaiting?.get(id)
  // Asked to post what no longer waits: the inbox was read before someone else decided.
  if (!asked || asked === 'post') return { state: status }
  return { state: status, notice: { severity: 'warning', text: t(asked === 'cancel' ? 'shared.document.status.cancel_awaiting_me' : 'shared.document.status.awaiting_me') } }
}

// waitsBeside is what a document's page adds beside its status, as an i18n key: another action (to
// cancel it) waits for approval. Asked of the viewer, the status itself says so; an older request
// still in their inbox does not count.
export function waitsBeside({ id, status }: { id: number; status: DocStatus }, inst: Pick<ApprovalInstance, 'action' | 'status'>, awaiting: Awaiting | undefined): string | null {
  if (inst.status !== 'open' || status === 'pending_approval' || awaiting?.get(id) === inst.action) return null
  return inst.action === 'cancel' ? 'shared.document.status.cancel_pending' : 'shared.document.status.pending_approval'
}
