import { Anchor } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { type Employee, type WorkHistoryItem } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import { formatDate, today } from '@/shared/i18n'
import { docNumber, orgUnit } from '@/shared/master'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { TabContent } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { valueColumn } from '@/shared/value'
import { useWorkHistory } from '../hooks/useTransfer'
import { employee as person } from '../values'

// WorkHistoryTab: where the employee worked, as what and under whom, the latest first.
export function WorkHistoryTab({ employee }: { employee: Employee }) {
  const { t } = useTranslation()
  const now = today(useMe().timezone)
  const list = useWorkHistory(employee.id)
  const columns: Column<WorkHistoryItem>[] = [
    valueColumn(orgUnit.as('reference'), { key: 'org_unit', header: t('hrm.employee.org_unit'), role: 'title', value: (h) => ({ id: h.org_unit_id, name: h.org_unit_name }) }),
    { key: 'job_title', header: t('hrm.employee.job_title'), role: 'meta', render: (h) => h.job_title_name },
    valueColumn(person.as('reference'), {
      key: 'manager',
      header: t('hrm.employee.manager'),
      role: 'meta',
      value: (h) => (h.manager_name ? { id: h.manager_id ?? undefined, name: h.manager_name, code: h.manager_code } : null),
    }),
    { key: 'from_date', header: t('hrm.work_history.from_date'), role: 'meta', kind: 'date', render: (h) => formatDate(h.from_date) },
    { key: 'to_date', header: t('hrm.work_history.to_date'), role: 'meta', kind: 'date', render: (h) => (h.to_date ? formatDate(h.to_date) : h.from_date <= now ? t('hrm.work_history.now') : '') },
    { key: 'transfer', header: t('hrm.work_history.transfer'), role: 'meta', kind: 'code', render: (h) => h.transfer && <Anchor render={<Link to={`/hrm/transfers/${h.transfer.id}`} />}>{docNumber.as('reference').render({ code: h.transfer.number }, 'cell')}</Anchor> },
  ]
  return (
    <TabContent>
      <QueryView query={list}>{(data) => <DataTable label={t('hrm.employee.tab.work_history')} columns={columns} rows={data} rowKey={(h) => h.id} />}</QueryView>
    </TabContent>
  )
}
