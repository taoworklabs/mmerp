import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'
import { api, unwrap, type Employee } from '@/shared/api/hrm'
import { NewRecordView } from '@/shared/detail'
import { loaded } from '@/shared/ui/loaded'
import { Notice } from '@/shared/ui/Notice'
import { ForbiddenPage } from '@/shared/ui/states'
import { useNewEmployeeFields } from '../components/employeeFields'
import { useEmployeeActions } from '../hooks/useEmployeeActions'
import { employeeDocType, hrmKeys } from '../keys'

// NewEmployeePage adds an employee; with ?previous= it takes on someone who left that profile, with
// ?beside= it gives them another job while they keep that one.
export function NewEmployeePage() {
  const params = useSearchParams()[0]
  const beside = Number(params.get('beside'))
  const id = beside || Number(params.get('previous'))
  return id ? <Known key={id} id={id} beside={!!beside} /> : <NewEmployee />
}

function Known({ id, beside }: { id: number; beside: boolean }) {
  const { t } = useTranslation()
  const from = useQuery({
    queryKey: hrmKeys.employees.detail(id),
    queryFn: () => unwrap(api.GET('/hrm/employees/{id}', { params: { path: { id } } })),
  })
  const state = loaded(from, { to: '/hrm/employees', label: t('hrm.employees.back') })
  if (!state.ok) return state.fallback
  if (!state.data.allowed_actions.includes(beside ? 'add_job' : 'rehire')) return <ForbiddenPage />
  return <NewEmployee from={state.data} beside={beside} />
}

function NewEmployee({ from, beside }: { from?: Employee; beside?: boolean }) {
  const { t } = useTranslation()
  const actions = useEmployeeActions()
  const fields = useNewEmployeeFields(actions.data, from, beside)
  const list = { label: t('hrm.employees.title'), to: '/hrm/employees' }
  return (
    <NewRecordView
      docType={employeeDocType}
      actions={actions}
      title={from ? t(beside ? 'hrm.employee.add_job_title' : 'hrm.employee.rehire_title', { name: from.full_name }) : t('hrm.employees.create')}
      breadcrumbs={from ? [list, { label: from.full_name, to: `/hrm/employees/${from.id}` }] : [list]}
      created={t('hrm.employee.created')}
      openAt={(id) => `/hrm/employees/${id}`}
      groups={fields.groups}
      initial={fields.initial}
      create={fields.create}
      errorFields={fields.errorFields}
      submitLabel={t('hrm.employees.create')}
    >
      {from && <Notice tone="info">{t(beside ? 'hrm.employee.add_job_note' : 'hrm.employee.rehire_note', { code: from.code })}</Notice>}
    </NewRecordView>
  )
}
