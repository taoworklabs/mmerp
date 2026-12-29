import { Button } from '@mmerp/ui'
import { IconFileImport } from '@tabler/icons-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { Payroll } from '@/shared/api/hrm'
import { ExportButton, ImportDialog } from '@/shared/jobs'
import { icon } from '@/shared/ui/theme'
import { useSavedFirst } from '../hooks/useSavedFirst'
import { payrollDocType } from '../keys'

const entriesIO = 'hrm.payroll_entries'

// EntriesExcel takes a payroll's bonuses and other pay to a file and back. The file replaces them
// all, so edits not yet saved must be saved first; onQueued follows the computation it queues. It
// stays mounted while the import writes: its dialog tells how that ended.
export function EntriesExcel({ payroll, editable, onQueued, onError }: { payroll: Payroll; editable: boolean; onQueued: (job: number) => void; onError: (e: string | null) => void }) {
  const { t } = useTranslation()
  // The version the file will replace, as seen when the dialog opened.
  const [importing, setImporting] = useState<{ version: number; count: number } | null>(null)
  const savedFirst = useSavedFirst(onError)
  const count = payroll.entries?.length ?? 0
  const params = { payroll_id: payroll.id }
  return (
    <>
      {editable && (
        <Button variant="default" leftSection={<IconFileImport {...icon.button} />} onClick={() => savedFirst() && setImporting({ version: payroll.version, count })}>
          {t('hrm.payroll.entries_import')}
        </Button>
      )}
      {count > 0 && <ExportButton key={payroll.version} kind={entriesIO} params={params} label={t('hrm.payroll.entries_export')} />}
      {importing && (
        <ImportDialog
          kind={entriesIO}
          params={{ ...params, version: importing.version }}
          title={t('hrm.payroll.entries_import_title', { number: payroll.number })}
          description={`${t('hrm.payroll.entries_import_hint')} ${importing.count > 0 ? t('hrm.payroll.entries_import_replaces', { count: importing.count }) : ''}`.trim()}
          writes={{ docType: payrollDocType, id: payroll.id }}
          onNext={onQueued}
          onClose={() => setImporting(null)}
        />
      )}
    </>
  )
}
