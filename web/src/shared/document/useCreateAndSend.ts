import { useQuery } from '@tanstack/react-query'
import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api, unwrap } from '@/shared/api/core'
import { isRefusal } from '@/shared/api/error'
import { useOpenCreated } from '@/shared/detail'
import { errorText } from '@/shared/i18n'
import type { CreateSend } from '@/shared/ui/form'
import { documentKeys } from './keys'
import { useSendText } from './send'

// The router state a create page leaves for a document it could not surely send; DocumentScreen shows it.
export type SendErrorState = { sendError?: string } | null

// useCreateAndSend is what a create page does once its draft exists: open it, after sending it when
// the user pressed the send button. A draft that cannot be sent is kept and opened with the reason,
// so trying again never makes a second one.
export function useCreateAndSend(docType: string, created: string, openAt?: (id: number) => string, how?: 'primary' | 'secondary') {
  const { t } = useTranslation()
  const text = useSendText()
  const open = useOpenCreated(docType, created, openAt)
  const armed = useRef(false)
  const chosen = useRef(false)
  // An earlier attempt may have made the draft: the retry then returns that one, with its old values.
  const maybeOld = useRef(false)
  const [sending, setSending] = useState(false)
  const submission = useQuery({
    queryKey: documentKeys.submission(docType),
    queryFn: () => unwrap(api.GET('/documents/{type}/submission', { params: { path: { type: docType } } })),
    enabled: !!how,
    // The page waits for it, and its buttons must not change while the user is on the page.
    retry: false,
    staleTime: Infinity,
    gcTime: 0,
  })

  const openWith = (id: number, sendError: string, message?: null) => open(id, { message, state: { sendError } satisfies SendErrorState })

  async function onCreated(id: number) {
    if (maybeOld.current) return openWith(id, t('shared.document.created_earlier'), null)
    if (!chosen.current) return open(id)
    let out
    try {
      // A new draft is at version 1; any other means someone has changed it since.
      out = await unwrap(api.POST('/documents/{type}/{id}/transitions', { params: { path: { type: docType, id } }, body: { to: 'posted', version: 1 } }))
    } catch (err) {
      if (isRefusal(err)) return openWith(id, t('shared.document.created_not_sent', { reason: errorText(t, err) }))
      return openWith(id, t('shared.document.send_unknown'), null)
    }
    await open(id, { message: text.done(docType, out) })
  }

  const send: CreateSend | null =
    how && submission.data?.allowed
      ? {
          label: text.create(docType, submission.data.approval),
          primary: how === 'primary',
          sending,
          arm: () => {
            armed.current = true
          },
          begin: () => {
            chosen.current = armed.current
            armed.current = false
            setSending(chosen.current)
          },
          lost: () => {
            maybeOld.current = true
          },
        }
      : null
  return { onCreated, send, pending: submission.isLoading }
}
