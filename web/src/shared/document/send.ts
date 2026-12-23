import { useTranslation } from 'react-i18next'
import type { DocumentSubmission, TransitionResult } from '@/shared/api/core'
import { useStatusLabel } from './DocumentStatus'

const lowerFirst = (s: string) => s.charAt(0).toLowerCase() + s.slice(1)

// useSendText words sending a document by what it does: ask for approval, or take effect at once
// under the type's own verb (<doc_type>.action.post when the area defines it).
export function useSendText() {
  const { t } = useTranslation()
  const status = useStatusLabel()
  const post = (docType: string) => t(`${docType}.action.post`, { defaultValue: t('shared.document.action.post') })
  return {
    // Neutral while it is not known whether the draft needs approval.
    action: (docType: string, needsApproval: boolean | undefined) =>
      needsApproval === undefined ? t('shared.document.action.send') : needsApproval ? t('shared.document.action.submit') : post(docType),
    create: (docType: string, approval: DocumentSubmission['approval']) =>
      t('shared.document.create_and', {
        action: lowerFirst(approval === 'never' ? post(docType) : t(approval === 'always' ? 'shared.document.action.submit' : 'shared.document.action.send')),
      }),
    // What the server did, not what the button expected.
    done: (docType: string, out: TransitionResult) =>
      out.status === 'pending_approval'
        ? t('shared.document.sent_for_approval', { number: out.number })
        : t('shared.document.done.sent', { number: out.number, status: lowerFirst(status(docType, out.status)) }),
  }
}
