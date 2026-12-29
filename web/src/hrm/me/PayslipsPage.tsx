import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { api, unwrap } from '@/shared/api/hrm'
import { formatDate, formatMonth } from '@/shared/i18n'
import { orgUnit } from '@/shared/master'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { Page } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { EmptyState } from '@/shared/ui/states'
import { amount, dong, valueColumn } from '@/shared/value'
import { hrmKeys } from '../keys'

type Row = { payroll_id: number; employee_id: number; employer_name: string; kind: 'monthly' | 'separate' | 'leaving'; period_start: string; pay_date: string; net: number }

// Someone rehired in the month they left has two payslips on one payroll.
const href = (r: Row, rows: Row[]) =>
  `/me/payslips/${r.payroll_id}${rows.filter((o) => o.payroll_id === r.payroll_id).length > 1 ? `?employee=${r.employee_id}` : ''}`

// PayslipsPage lists the user's payslips, newest month first; a row opens the payslip. Who paid
// shows once more than one legal entity has.
export function PayslipsPage() {
  const { t } = useTranslation()
  const list = useQuery({ queryKey: hrmKeys.me.payslips(), queryFn: async () => (await unwrap(api.GET('/hrm/me/payslips'))) ?? [] })
  const columns = (rows: Row[]): Column<Row>[] => [
    { key: 'month', header: t('hrm.me.payslips.month'), role: 'title', render: (r) => (r.kind === 'separate' ? t('hrm.me.payslips.separate', { date: formatDate(r.pay_date) }) : `${formatMonth(r.period_start.slice(0, 7))}${r.kind === 'leaving' ? ` · ${t('hrm.me.payslips.leaving')}` : ''}`) },
    ...(new Set(rows.map((r) => r.employer_name)).size > 1 ? [valueColumn(orgUnit.as('reference'), { key: 'employer', header: t('hrm.me.payslips.employer'), role: 'meta', value: (r: Row) => ({ name: r.employer_name }) })] : []),
    valueColumn(amount, { key: 'net', header: t('hrm.me.payslips.net'), role: 'meta', value: (r) => dong(r.net) }),
  ]
  return (
    <Page title={t('hrm.me.payslips.title')} description={t('hrm.me.payslips.description')}>
      <QueryView
        query={list}
        select={(rows) => [...rows].sort((a, b) => b.period_start.localeCompare(a.period_start))}
        empty={<EmptyState title={t('hrm.me.payslips.empty')} description={t('hrm.me.payslips.empty_description')} />}
      >
        {(rows) => <DataTable label={t('hrm.me.payslips.title')} columns={columns(rows)} rows={rows} rowKey={(r) => `${r.payroll_id}-${r.employee_id}`} href={(r) => href(r, rows)} />}
      </QueryView>
    </Page>
  )
}
