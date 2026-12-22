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

// NewEmployeePage adds an employee; with ?previous= it takes on someone who left that profile.
export function NewEmployeePage() {
  const id = Number(useSearchParams()[0].get('previous'))
  return id ? <Rehire key={id} id={id} /> : <NewEmployee />
}

function Rehire({ id }: { id: number }) {
  const { t } = useTranslation()
  const previous = useQuery({
    queryKey: hrmKeys.employees.detail(id),
    queryFn: () => unwrap(api.GET('/hrm/employees/{id}', { params: { path: { id } } })),
  })
  const state = loaded(previous, { to: '/hrm/employees', label: t('hrm.employees.back') })
  if (!state.ok) return state.fallback
  if (!state.data.allowed_actions.includes('rehire')) return <ForbiddenPage />
  return <NewEmployee previous={state.data} />
}

function NewEmployee({ previous }: { previous?: Employee }) {
  const { t } = useTranslation()
  const actions = useEmployeeActions()
  const fields = useNewEmployeeFields(actions.data, previous)
  const list = { label: t('hrm.employees.title'), to: '/hrm/employees' }
  return (
    <NewRecordView
      docType={employeeDocType}
      actions={actions}
      title={previous ? t('hrm.employee.rehire_title', { name: previous.full_name }) : t('hrm.employees.create')}
      breadcrumbs={previous ? [list, { label: previous.full_name, to: `/hrm/employees/${previous.id}` }] : [list]}
      created={t('hrm.employee.created')}
      openAt={(id) => `/hrm/employees/${id}`}
      groups={fields.groups}
      initial={fields.initial}
      create={fields.create}
      errorFields={fields.errorFields}
      submitLabel={t('hrm.employees.create')}
    >
      {previous && <Notice tone="info">{t('hrm.employee.rehire_note', { code: previous.code })}</Notice>}
    </NewRecordView>
  )
}
