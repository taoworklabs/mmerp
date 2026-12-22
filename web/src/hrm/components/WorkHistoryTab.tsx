import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Employee, type WorkHistoryItem } from '@/shared/api/hrm'
import { formatDate } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { TabContent } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { hrmKeys } from '../keys'

// WorkHistoryTab: where the employee worked, as what and under whom, the latest first.
export function WorkHistoryTab({ employee }: { employee: Employee }) {
  const { t } = useTranslation()
  const list = useQuery({
    queryKey: hrmKeys.employees.workHistory(employee.id),
    queryFn: async () => (await unwrap(api.GET('/hrm/employees/{id}/work-history', { params: { path: { id: employee.id } } }))) ?? [],
  })
  const columns: Column<WorkHistoryItem>[] = [
    { key: 'org_unit', header: t('hrm.employee.org_unit'), role: 'title', render: (h) => h.org_unit_name },
    { key: 'job_title', header: t('hrm.employee.job_title'), role: 'meta', render: (h) => h.job_title_name },
    { key: 'manager', header: t('hrm.employee.manager'), role: 'meta', render: (h) => h.manager_name && [h.manager_code, h.manager_name].join(' · ') },
    { key: 'from_date', header: t('hrm.work_history.from_date'), role: 'meta', kind: 'date', render: (h) => formatDate(h.from_date) },
    { key: 'to_date', header: t('hrm.work_history.to_date'), role: 'meta', kind: 'date', render: (h) => (h.to_date ? formatDate(h.to_date) : t('hrm.work_history.now')) },
  ]
  return (
    <TabContent>
      <QueryView query={list}>{(data) => <DataTable label={t('hrm.employee.tab.work_history')} columns={columns} rows={data} rowKey={(h) => h.id} />}</QueryView>
    </TabContent>
  )
}
