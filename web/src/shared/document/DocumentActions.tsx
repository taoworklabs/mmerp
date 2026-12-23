import { Button, Group } from '@mmerp/ui'
import { IconArrowBackUp, IconPrinter, IconSend, IconTrash, IconX } from '@tabler/icons-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'
import { api, unwrap, type TransitionResult } from '@/shared/api/core'
import { errorText } from '@/shared/i18n'
import { ExportButton } from '@/shared/jobs'
import { useConfirm } from '@/shared/ui/confirm'
import { useUnsaved } from '@/shared/ui/form'
import { MenuAction } from '@/shared/ui/MenuAction'
import { MoreActions } from '@/shared/ui/MoreActions'
import { notifySuccess } from '@/shared/ui/notify'
import { icon } from '@/shared/ui/theme'
import { useApproval } from './ApprovalPanel'
import { useSendText } from './send'
import { useDocumentMutation } from './useDocumentMutation'

type Props = {
  docType: string
  id: number
  version: number
  number: string
  // The document's allowed_actions; only these buttons show.
  actions: string[]
  // The list the page leaves for once its draft is deleted.
  listPath: string
  // Where the page shows a failed action: a banner at its top.
  onError: (message: string | null) => void
  // The print button, shown when print is allowed: its label, and the template's export
  // kind when it is not printing.<docType>.
  printLabel?: string
  printKind?: string
}

type Outcome = TransitionResult & { held?: boolean }

// DocumentActions draws the lifecycle buttons from allowed_actions and runs them: Submit is the
// primary button, Delete and Cancel sit in the "…" menu, last as on a record, and ask before acting.
// Print starts the print of the document's template.
export function DocumentActions({ docType, id, version, number, actions, listPath, onError, printLabel, printKind }: Props) {
  const { t } = useTranslation()
  const { run, dialog } = useDocumentMutation(docType, id, version)
  const [ask, confirm] = useConfirm()
  const [busy, setBusy] = useState(false)
  const unsaved = useUnsaved()
  const navigate = useNavigate()
  const send = useSendText()
  const approval = useApproval(docType, id)

  // A call answers held when an approval rule makes its action wait for approval instead.
  async function act(action: string, call: (version: number) => Promise<Outcome | void>) {
    // Moving on would reload the form at the new version and drop what is not saved yet.
    if (unsaved && (action === 'submit' || action === 'withdraw')) return onError(t('shared.document.save_first'))
    onError(null)
    setBusy(true)
    try {
      const out = await run(call)
      if (out?.held) notifySuccess(t('shared.document.sent_for_approval', { number }))
      else notifySuccess(action === 'submit' && out ? send.done(docType, out) : t(`shared.document.done.${action}`, { number }))
    } catch (err) {
      onError(errorText(t, err))
    } finally {
      setBusy(false)
    }
  }

  const transition = (to: 'posted' | 'draft' | 'cancelled') => (v: number) =>
    unwrap(api.POST('/documents/{type}/{id}/transitions', { params: { path: { type: docType, id } }, body: { to, version: v } }))

  // Leaves the page before the refresh, so nothing reloads the deleted draft.
  const remove = async (v: number) => {
    await unwrap(api.DELETE('/documents/{type}/{id}', { params: { path: { type: docType, id }, query: { version: v } } }))
    navigate(listPath, { replace: true })
  }

  const destructive = async (action: 'cancel' | 'delete', call: (v: number) => Promise<Outcome | void>) => {
    const label = t(`shared.document.action.${action}`)
    if (await ask({ title: label, message: t(`shared.document.confirm.${action}`, { number }), confirmLabel: label, danger: true })) await act(action, call)
  }

  // Withdrawing undoes the approvals given so far, so it asks first, though nothing is lost for good.
  const withdraw = async () => {
    const label = t('shared.document.action.withdraw')
    if (await ask({ title: label, message: t('shared.document.confirm.withdraw', { number }), confirmLabel: label })) await act('withdraw', transition('draft'))
  }

  const has = (a: string) => actions.includes(a)
  return (
    <Group gap="xs" justify="end">
      {has('print') && (
        <ExportButton kind={printKind ?? `printing.${docType}`} params={{ id }} label={printLabel ?? t('shared.document.action.print')} icon={IconPrinter} />
      )}
      {has('withdraw') && (
        <Button variant="default" leftSection={<IconArrowBackUp {...icon.button} />} disabled={busy} onClick={() => void withdraw()}>
          {t('shared.document.action.withdraw')}
        </Button>
      )}
      {has('submit') && (
        // Sending on is the next step of a draft, so it is the page's primary button. It waits for
        // its label, so nobody presses it before it says whether anyone will approve.
        <Button leftSection={<IconSend {...icon.button} />} disabled={busy || approval.isPending} onClick={() => void act('submit', transition('posted'))}>
          {send.action(docType, approval.data?.send_needs_approval)}
        </Button>
      )}
      {(has('delete') || has('cancel')) && (
        <MoreActions place="page">
          {has('delete') && (
            <MenuAction icon={IconTrash} danger disabled={busy} onClick={() => void destructive('delete', remove)}>
              {t('shared.document.action.delete')}
            </MenuAction>
          )}
          {has('cancel') && (
            <MenuAction icon={IconX} danger disabled={busy} onClick={() => void destructive('cancel', transition('cancelled'))}>
              {t('shared.document.action.cancel')}
            </MenuAction>
          )}
        </MoreActions>
      )}
      {confirm}
      {dialog}
    </Group>
  )
}
