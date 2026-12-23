import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'
import { api, unwrap } from '@/shared/api/hrm'
import { CreatePage } from '@/shared/document'
import { ErrorPage, NotFoundPage, PageSkeleton } from '@/shared/ui/states'
import { TransferForm } from '../components/TransferForm'
import { useWorkHistory } from '../hooks/useTransfer'
import { hrmKeys, transferDocType } from '../keys'

// NewTransferPage starts the transfer of ?employee=, as the employee's actions allow.
export function NewTransferPage() {
  const { t } = useTranslation()
  const [params] = useSearchParams()
  const employeeId = Number(params.get('employee'))
  const employee = useQuery({
    queryKey: hrmKeys.employees.detail(employeeId),
    queryFn: () => unwrap(api.GET('/hrm/employees/{id}', { params: { path: { id: employeeId } } })),
    enabled: employeeId > 0,
  })
  const history = useWorkHistory(employeeId)

  if (!employeeId) return <NotFoundPage back={{ to: '/hrm/employees', label: t('hrm.employees.back') }} />
  if (employee.isPending || history.isPending) return <PageSkeleton />
  if (employee.isError || history.isError) return <ErrorPage queries={[employee, history]} />
  const e = employee.data
  return (
    <CreatePage
      docType={transferDocType}
      actions={e.allowed_actions}
      action="create_transfer"
      title={t('hrm.transfer.create')}
      breadcrumbs={[
        { label: t('hrm.employees.title'), to: '/hrm/employees' },
        { label: e.full_name, to: `/hrm/employees/${e.id}` },
      ]}
      description={t('hrm.transfer.create_description', { name: e.full_name })}
      created={t('hrm.transfer.created')}
      send="secondary"
    >
      {/* The last move, which may still be ahead, is what this one follows. */}
      {(onCreated) => <TransferForm employeeId={e.id} from={history.data[0]} onCreated={onCreated} />}
    </CreatePage>
  )
}
