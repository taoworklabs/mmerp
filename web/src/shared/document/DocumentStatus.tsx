import { useTranslation } from 'react-i18next'
import { DotLabel } from '@/shared/ui/DotLabel'
import { StatusBadge, type StatusTone } from '@/shared/ui/StatusBadge'

export type DocStatus = 'draft' | 'pending_approval' | 'posted' | 'cancelled'

// Colours are fixed for every document type; only the label may be overridden.
export const tone: Record<DocStatus, StatusTone> = { draft: 'neutral', pending_approval: 'warning', posted: 'success', cancelled: 'danger' }

// statusLabel is <doc_type>.status.<status> when the area defines it, else the default label.
export function useStatusLabel() {
  const { t } = useTranslation()
  return (docType: string, status: string) => t(`${docType}.status.${status}`, { defaultValue: t(`shared.document.status.${status}`) })
}

// DocumentStatus is a document's status on its own page; where another record names it, among others,
// brief shows a badge only while it waits for someone.
export function DocumentStatus({ docType, status, brief }: { docType: string; status: DocStatus; brief?: boolean }) {
  const label = useStatusLabel()
  if (brief && status !== 'pending_approval') return <DotLabel tone={tone[status]}>{label(docType, status)}</DotLabel>
  return <StatusBadge tone={tone[status]}>{label(docType, status)}</StatusBadge>
}
