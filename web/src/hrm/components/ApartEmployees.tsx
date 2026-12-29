import { Anchor, Button } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import type { Timesheet } from '@/shared/api/hrm'
import { Notice } from '@/shared/ui/Notice'
import { useAction } from '@/shared/ui/useAction'
import { useOwnTimesheet } from '../hooks/useOwnTimesheet'
import { useTimesheetActions } from '../hooks/useTimesheet'

// ApartEmployees names whom a unit's timesheet leaves out, with their own one, or starts another where
// none stands: until it is posted nobody can pay them.
export function ApartEmployees({ timesheet: ts }: { timesheet: Timesheet }) {
  const { t } = useTranslation()
  const canCreate = useTimesheetActions().data?.includes('create') ?? false
  const create = useOwnTimesheet()
  const action = useAction()
  if (ts.apart.length === 0) return null
  return (
    <Notice tone={ts.apart.some((x) => !x.timesheet) ? 'warning' : 'info'} title={t('hrm.timesheet.apart')}>
      {t('hrm.timesheet.apart_hint')}
      {ts.apart.map((x) => (
        <div key={x.employee.id}>
          {`${x.employee.code} · ${x.employee.full_name}: `}
          {x.timesheet ? (
            <>
              <Anchor render={<Link to={`/hrm/timesheets/${x.timesheet.id}`} />}>{x.timesheet.number}</Anchor>
              {` · ${t(`hrm.timesheet.status.${x.timesheet.status}`, { defaultValue: t(`shared.document.status.${x.timesheet.status}`) })}`}
            </>
          ) : (
            <>
              {t('hrm.timesheet.apart_missing')}{' '}
              {canCreate && (
                <Button variant="subtle" onClick={() => action.run(() => create(x.employee.id, ts.period_start.slice(0, 7)))}>
                  {t('hrm.timesheet.apart_again')}
                </Button>
              )}
            </>
          )}
        </div>
      ))}
      {action.error && <div>{action.error}</div>}
    </Notice>
  )
}
