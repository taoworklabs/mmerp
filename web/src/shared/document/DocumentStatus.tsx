import { IconBan } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'
import { StatusLozenge, type StatusTone } from '@/shared/ui/StatusLozenge'

export type DocStatus = 'draft' | 'pending_approval' | 'posted' | 'cancelled'

// Colours are fixed for every document type; only the label may be overridden. Cancelled asks nothing
// of anyone, so it is as quiet as a draft, and its icon tells the two apart: red is for what went wrong.
export const tone: Record<DocStatus, StatusTone> = { draft: 'neutral', pending_approval: 'warning', posted: 'success', cancelled: 'neutral' }
export const cancelledIcon = IconBan

// statusLabel is <doc_type>.status.<status> when the area defines it, else the default label.
export function useStatusLabel() {
  const { t } = useTranslation()
  return (docType: string, status: string) => t(`${docType}.status.${status}`, { defaultValue: t(`shared.document.status.${status}`) })
}

// DocumentStatus is a status by itself, of no document in particular (one an entry of the history
// names). A document's own is DocumentState, which knows whose move it is.
export function DocumentStatus({ docType, status }: { docType: string; status: DocStatus }) {
  const label = useStatusLabel()
  return <StatusLozenge tone={tone[status]} icon={status === 'cancelled' ? cancelledIcon : undefined}>{label(docType, status)}</StatusLozenge>
}
