import { Anchor } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { type Employee, type WorkHistoryItem } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import { formatDate, today } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { TabContent } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { useWorkHistory } from '../hooks/useTransfer'

// WorkHistoryTab: where the employee worked, as what and under whom, the latest first.
export function WorkHistoryTab({ employee }: { employee: Employee }) {
  const { t } = useTranslation()
  const now = today(useMe().timezone)
  const list = useWorkHistory(employee.id)
  const columns: Column<WorkHistoryItem>[] = [
    { key: 'org_unit', header: t('hrm.employee.org_unit'), role: 'title', render: (h) => h.org_unit_name },
    { key: 'job_title', header: t('hrm.employee.job_title'), role: 'meta', render: (h) => h.job_title_name },
    { key: 'manager', header: t('hrm.employee.manager'), role: 'meta', render: (h) => h.manager_name && [h.manager_code, h.manager_name].join(' · ') },
    { key: 'from_date', header: t('hrm.work_history.from_date'), role: 'meta', kind: 'date', render: (h) => formatDate(h.from_date) },
    { key: 'to_date', header: t('hrm.work_history.to_date'), role: 'meta', kind: 'date', render: (h) => (h.to_date ? formatDate(h.to_date) : h.from_date <= now ? t('hrm.work_history.now') : '') },
    { key: 'transfer', header: t('hrm.work_history.transfer'), role: 'meta', kind: 'code', render: (h) => h.transfer && <Anchor render={<Link to={`/hrm/transfers/${h.transfer.id}`} />}>{h.transfer.number}</Anchor> },
  ]
  return (
    <TabContent>
      <QueryView query={list}>{(data) => <DataTable label={t('hrm.employee.tab.work_history')} columns={columns} rows={data} rowKey={(h) => h.id} />}</QueryView>
    </TabContent>
  )
}
