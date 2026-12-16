import { useTranslation } from 'react-i18next'
import { NewRecordView } from '@/shared/detail'
import { useNewEmployeeFields } from '../components/employeeFields'
import { useEmployeeActions } from '../hooks/useEmployeeActions'
import { employeeDocType } from '../keys'

export function NewEmployeePage() {
  const { t } = useTranslation()
  const actions = useEmployeeActions()
  const fields = useNewEmployeeFields(actions.data)
  return (
    <NewRecordView
      docType={employeeDocType}
      actions={actions}
      title={t('hrm.employees.create')}
      breadcrumbs={[{ label: t('hrm.employees.title'), to: '/hrm/employees' }]}
      created={t('hrm.employee.created')}
      openAt={(id) => `/hrm/employees/${id}`}
      groups={fields.groups}
      initial={fields.initial}
      create={fields.create}
      errorFields={fields.errorFields}
      submitLabel={t('hrm.employees.create')}
    />
  )
}
