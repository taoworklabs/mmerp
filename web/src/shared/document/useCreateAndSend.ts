import { useQuery } from '@tanstack/react-query'
import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api, unwrap } from '@/shared/api/core'
import { useOpenCreated } from '@/shared/detail'
import { errorText } from '@/shared/i18n'
import type { CreateSend } from '@/shared/ui/form'
import { documentKeys } from './keys'
import { useSendText } from './send'

// The router state a create page leaves for the draft it could not send; DocumentScreen shows it.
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
  const [sending, setSending] = useState(false)
  const submission = useQuery({
    queryKey: documentKeys.submission(docType),
    queryFn: () => unwrap(api.GET('/documents/{type}/submission', { params: { path: { type: docType } } })),
    enabled: !!how,
  })

  async function onCreated(id: number) {
    if (!chosen.current) return open(id)
    try {
      // A new draft is at version 1; any other means someone has changed it since.
      const out = await unwrap(api.POST('/documents/{type}/{id}/transitions', { params: { path: { type: docType, id } }, body: { to: 'posted', version: 1 } }))
      await open(id, { message: text.done(docType, out) })
    } catch (err) {
      await open(id, { state: { sendError: t('shared.document.created_not_sent', { reason: errorText(t, err) }) } satisfies SendErrorState })
    }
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
        }
      : null
  return { onCreated, send }
}
