import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { DocumentScreen } from '@/shared/document'
import { orgUnit } from '@/shared/master'
import { useLegalEntities } from '@/shared/ui/form'
import { loaded } from '@/shared/ui/loaded'
import { JournalEntryForm } from '../components/JournalEntryForm'
import { legalEntityOf, useJournalEntry } from '../hooks/useAccounting'
import { journalEntryDocType } from '../keys'

const list = '/accounting/journal-entries'

// JournalEntryPage shows a manual journal entry; a draft the user may edit is edited in place.
export function JournalEntryPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const entities = useLegalEntities({}).options
  const state = loaded(useJournalEntry(id), { to: list, label: t('accounting.entries.back') })
  if (!state.ok) return state.fallback
  const d = state.data
  const entity = legalEntityOf(entities, d.legal_entity_id)
  return (
    <DocumentScreen
      docType={journalEntryDocType}
      doc={d}
      list={{ label: t('accounting.entries.title'), to: list }}
      subtitle={[entity && orgUnit.as('reference').render(entity, 'inline')]}
      attachments
    >
      {/* Keyed by version: a reload after a conflict starts from the saved data. */}
      <JournalEntryForm key={d.version} doc={d} />
    </DocumentScreen>
  )
}
