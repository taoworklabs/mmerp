import { Button } from '@mmerp/ui'
import { IconFileImport, IconFingerprint } from '@tabler/icons-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { api, unwrap } from '@/shared/api/hrm'
import { useDocumentMutation } from '@/shared/document'
import { ErrorState } from '@/shared/ui/states'
import { useAction } from '@/shared/ui/useAction'
import { DocumentScreen } from '@/shared/document'
import { formatMonth } from '@/shared/i18n'
import { ExportButton, ImportDialog } from '@/shared/jobs'
import { icon } from '@/shared/ui/theme'
import { loaded } from '@/shared/ui/loaded'
import { ApartEmployees } from '../components/ApartEmployees'
import { TimesheetGrid } from '../components/TimesheetGrid'
import { useTimesheet } from '../hooks/useTimesheet'
import { timesheetDocType } from '../keys'

export function TimesheetPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const timesheet = useTimesheet(id)
  const [importing, setImporting] = useState(false)
  const action = useAction()
  const fill = useDocumentMutation(timesheetDocType, id, timesheet.data?.version ?? 0)

  const state = loaded(timesheet, { to: '/hrm/timesheets', label: t('hrm.timesheets.back') })
  if (!state.ok) return state.fallback
  const ts = state.data
  const can = (a: string) => ts.allowed_actions.includes(a)
  const params = { timesheet_id: ts.id }
  return (
    <DocumentScreen
      docType={timesheetDocType}
      doc={ts}
      list={{ label: t('hrm.timesheets.title'), to: '/hrm/timesheets' }}
      subtitle={[...(ts.employee ? [`${ts.employee.code} · ${ts.employee.full_name}`] : []), ts.org_unit_name, formatMonth(ts.period_start.slice(0, 7))]}
      extraActions={() => (
        <>
          {can('fill') && (
            <Button
              variant="default"
              leftSection={<IconFingerprint {...icon.button} />}
              onClick={() =>
                action.run(() => fill.run((version) => unwrap(api.POST('/hrm/timesheets/{id}/fill', { params: { path: { id: ts.id } }, body: { version } }))), {
                  confirm: { title: t('hrm.timesheet.fill_title'), message: t('hrm.timesheet.fill_message'), confirmLabel: t('hrm.timesheet.fill') },
                  success: t('hrm.timesheet.filled'),
                })
              }
            >
              {t('hrm.timesheet.fill')}
            </Button>
          )}
          {can('import') && (
            <Button variant="default" leftSection={<IconFileImport {...icon.button} />} onClick={() => setImporting(true)}>
              {t('hrm.timesheet.import')}
            </Button>
          )}
          {can('export') && <ExportButton kind={timesheetDocType} params={params} label={t('hrm.timesheet.export')} />}
        </>
      )}
    >
      {action.error && <ErrorState message={action.error} />}
      <ApartEmployees timesheet={ts} />
      {/* Keyed by version: an import or a reload after a conflict starts from the saved data. */}
      <TimesheetGrid key={ts.version} timesheet={ts} />
      {action.dialog}
      {fill.dialog}
      {importing && (
        <ImportDialog
          kind={timesheetDocType}
          params={params}
          title={t('hrm.timesheet.import_title', { number: ts.number })}
          description={t('hrm.timesheet.import_hint')}
          writes={{ docType: timesheetDocType, id: ts.id }}
          onClose={() => setImporting(false)}
        />
      )}
    </DocumentScreen>
  )
}
