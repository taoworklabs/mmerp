import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'
import type { ListColumn } from '@/shared/ui/listView'
import type { Place } from '@/shared/ui/value'
import { valueColumn } from '@/shared/value'
import type { DocStatus } from './DocumentStatus'
import { defineDocumentState, documentStateOf, useAwaitingMe } from './documentState'

type Doc = { id: number; status: DocStatus }

// useDocumentState reads a document type's states: whose move each is, told from the viewer's inbox,
// and the type's own word for posted when it has one.
function useDocumentState(docType: string) {
  const { t, i18n } = useTranslation()
  const awaiting = useAwaitingMe(docType)
  const own = `${docType}.status.posted`
  const posted = i18n.exists(own) ? own : undefined
  const state = useMemo(() => defineDocumentState({ posted }), [posted])
  return { state, of: (d: Doc) => documentStateOf(t, d, awaiting) }
}

// useStatusColumn is the status column of a document type's list.
export function useStatusColumn<T extends Doc>(docType: string): ListColumn<T> {
  const { t } = useTranslation()
  const { state, of } = useDocumentState(docType)
  return valueColumn(state, { key: 'status', header: t('shared.document.status_filter'), role: 'status', value: of })
}

// DocumentState is one document's status, the same on its page (detail), in its preview and where
// another record names it.
export function DocumentState({ docType, doc, place = 'inline' }: { docType: string; doc: Doc; place?: Place }) {
  const { state, of } = useDocumentState(docType)
  return state.render(of(doc), place)
}
