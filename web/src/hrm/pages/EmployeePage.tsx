import { Anchor, Group } from '@mmerp/ui'
import { IconUserOff } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { useNavigate, useParams } from 'react-router'
import { api, unwrap, type Employee } from '@/shared/api/hrm'
import { DetailView, FieldEditProvider, FieldGroups } from '@/shared/detail'
import { PersonAvatar } from '@/shared/ui/avatar'
import { loaded } from '@/shared/ui/loaded'
import { MenuAction } from '@/shared/ui/MenuAction'
import { BalancesTab } from '../components/BalancesTab'
import { ContractsTab } from '../components/ContractsTab'
import { DependentsTab } from '../components/DependentsTab'
import { useEmployeeOverview } from '../components/EmployeeOverview'
import { EmployeeStatus } from '../components/EmployeeStatus'
import { useEmployeeFacts } from '../components/EmployeeSummary'
import { useEmployeeContracts } from '../hooks/useEmployeeRecords'
import { employeeDocType, hrmKeys } from '../keys'

export function EmployeePage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const employee = useQuery({
    queryKey: hrmKeys.employees.detail(id),
    queryFn: () => unwrap(api.GET('/hrm/employees/{id}', { params: { path: { id } } })),
  })
  const state = loaded(employee, t, { to: '/hrm/employees', label: t('hrm.employees.back') })
  if (!state.ok) return state.fallback
  // Keyed, so the drafts of one employee never carry over to the next.
  return <EmployeeView key={state.data.id} employee={state.data} />
}

function EmployeeView({ employee: e }: { employee: Employee }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const overview = useEmployeeOverview(e)
  const facts = useEmployeeFacts(e)
  const contracts = useEmployeeContracts(e)
  const contractCount = contracts.data?.length
  return (
    <FieldEditProvider model={overview.model} save={overview.save} reload={overview.reload}>
      <DetailView
        title={e.full_name}
        breadcrumbs={[{ label: t('hrm.employees.title'), to: '/hrm/employees' }]}
        leading={<PersonAvatar name={e.full_name} size="lg" />}
        status={<EmployeeStatus status={e.status} />}
        subtitle={
          <Group gap="xs" render={<span />}>
            {[e.code, e.org_unit_name, e.user_login].filter(Boolean).join(' · ')}
            {e.phone && <Anchor href={`tel:${e.phone.replace(/\s/g, '')}`}>{e.phone}</Anchor>}
            {e.email && <Anchor href={`mailto:${e.email}`}>{e.email}</Anchor>}
          </Group>
        }
        facts={facts}
        more={
          // Leaving is a termination document; the profile only links to it.
          e.allowed_actions.includes('create_termination') && (
            <MenuAction icon={IconUserOff} danger onClick={() => void navigate(`/hrm/terminations/new?employee=${e.id}`)}>
              {t('hrm.employee.terminate')}
            </MenuAction>
          )
        }
        overview={<FieldGroups groups={overview.groups} />}
        tabs={[
          ...(e.allowed_actions.includes('view_contracts')
            ? [{ value: 'contracts', label: contractCount ? t('hrm.employee.tab.contracts_count', { count: contractCount }) : t('hrm.employee.tab.contracts'), content: <ContractsTab employee={e} /> }]
            : []),
          { value: 'balances', label: t('hrm.employee.tab.leave'), content: <BalancesTab employee={e} /> },
          { value: 'dependents', label: t('hrm.employee.tab.dependents'), content: <DependentsTab employee={e} /> },
        ]}
        attachments={{ docType: employeeDocType, id: e.id }}
        activity={{ docType: employeeDocType, id: e.id }}
        // The activity was a card beside the profile; its old links land on the history.
        aliases={{ history: 'activity', discussion: 'activity' }}
      />
    </FieldEditProvider>
  )
}
