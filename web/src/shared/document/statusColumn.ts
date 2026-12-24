import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'
import type { ListColumn } from '@/shared/ui/listView'
import { valueColumn } from '@/shared/value'
import type { DocStatus } from './DocumentStatus'
import { defineDocumentState, documentStateOf, useAwaitingMe } from './documentState'

// useStatusColumn is the status column of a document type's list: whose move it is, told from the
// viewer's inbox, and the type's own word for posted when it has one.
export function useStatusColumn<T extends { id: number; status: DocStatus }>(docType: string): ListColumn<T> {
  const { t, i18n } = useTranslation()
  const awaiting = useAwaitingMe(docType)
  const own = `${docType}.status.posted`
  const posted = i18n.exists(own) ? own : undefined
  const state = useMemo(() => defineDocumentState({ posted }), [posted])
  return valueColumn(state, { key: 'status', header: t('shared.document.status_filter'), role: 'status', value: (d: T) => documentStateOf(t, d, awaiting) })
}
