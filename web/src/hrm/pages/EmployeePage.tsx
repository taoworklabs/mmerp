import { IconArrowsExchange, IconBriefcase, IconLink, IconUnlink, IconUserOff, IconUserPlus } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate, useParams } from 'react-router'
import { api, unwrap, type Employee } from '@/shared/api/hrm'
import { DetailView, FieldEditProvider, FieldGroups } from '@/shared/detail'
import { PersonAvatar } from '@/shared/ui/avatar'
import { loaded } from '@/shared/ui/loaded'
import { MenuAction } from '@/shared/ui/MenuAction'
import { ErrorState } from '@/shared/ui/states'
import { useAction } from '@/shared/ui/useAction'
import { BalancesTab } from '../components/BalancesTab'
import { ContractsTab } from '../components/ContractsTab'
import { DependentsTab } from '../components/DependentsTab'
import { EmployeeFactsTab } from '../components/EmployeeFactsTab'
import { useEmployeeFields } from '../components/EmployeeOverview'
import { useEmployeeFacts } from '../components/EmployeeSummary'
import { JoinPersonModal } from '../components/JoinPersonModal'
import { SameNationalID } from '../components/SameNationalID'
import { WorkHistoryTab } from '../components/WorkHistoryTab'
import { useEmployeeContracts } from '../hooks/useEmployeeRecords'
import { employeeDocType, hrmKeys } from '../keys'
import { employeeState } from '../values'

export function EmployeePage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const employee = useQuery({
    queryKey: hrmKeys.employees.detail(id),
    queryFn: () => unwrap(api.GET('/hrm/employees/{id}', { params: { path: { id } } })),
  })
  const state = loaded(employee, { to: '/hrm/employees', label: t('hrm.employees.back') })
  if (!state.ok) return state.fallback
  // Keyed, so the drafts of one employee never carry over to the next.
  return <EmployeeView key={state.data.id} employee={state.data} />
}

function EmployeeView({ employee: e }: { employee: Employee }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const overview = useEmployeeFields(e)
  const facts = useEmployeeFacts(e)
  const contracts = useEmployeeContracts(e)
  const contractCount = contracts.data?.length
  const canTransfer = e.allowed_actions.includes('create_transfer')
  const canTerminate = e.allowed_actions.includes('create_termination')
  const canRehire = e.allowed_actions.includes('rehire')
  const canAddJob = e.allowed_actions.includes('add_job')
  const canJoin = e.allowed_actions.includes('join_person')
  const canSplit = e.allowed_actions.includes('split_person')
  // Joining another profile: one found by its national ID, or one still to pick.
  const [joining, setJoining] = useState<{ found?: { id: number; code: string; name: string } } | null>(null)
  const action = useAction()
  const split = async () => {
    await action.run(() => unwrap(api.DELETE('/hrm/employees/{id}/person', { params: { path: { id: e.id } } })), {
      confirm: { title: t('hrm.employee.split_title', { code: e.code }), message: t('hrm.employee.split_message'), confirmLabel: t('hrm.employee.split'), danger: true },
      success: t('hrm.employee.split_done'),
    })
    await overview.reload()
  }
  return (
    <FieldEditProvider model={overview.model} save={overview.save} reload={overview.reload}>
      <DetailView
        title={e.full_name}
        breadcrumbs={[{ label: t('hrm.employees.title'), to: '/hrm/employees' }]}
        leading={<PersonAvatar name={e.full_name} size="lg" />}
        status={employeeState.render({ state: e.status }, 'detail')}
        // Who the employee is; their contacts are in the profile, called or written to from here.
        subtitle={[e.code, e.org_unit_name].join(' · ')}
        contact={{ phone: e.phone, email: e.email }}
        warning={
          <>
            {action.error && <ErrorState message={action.error} />}
            <SameNationalID employee={e} onJoin={(found) => setJoining({ found })} />
          </>
        }
        facts={facts}
        more={
          // Moving and leaving are documents; the profile only links to them.
          (canTransfer || canTerminate || canRehire || canAddJob || canJoin || canSplit) && (
            <>
              {canTransfer && (
                <MenuAction icon={IconArrowsExchange} onClick={() => void navigate(`/hrm/transfers/new?employee=${e.id}`)}>
                  {t('hrm.employee.transfer')}
                </MenuAction>
              )}
              {canRehire && (
                <MenuAction icon={IconUserPlus} onClick={() => void navigate(`/hrm/employees/new?previous=${e.id}`)}>
                  {t('hrm.employee.rehire')}
                </MenuAction>
              )}
              {canAddJob && (
                <MenuAction icon={IconBriefcase} onClick={() => void navigate(`/hrm/employees/new?beside=${e.id}`)}>
                  {t('hrm.employee.add_job')}
                </MenuAction>
              )}
              {canJoin && (
                <MenuAction icon={IconLink} onClick={() => setJoining({})}>
                  {t('hrm.employee.join')}
                </MenuAction>
              )}
              {canSplit && (
                <MenuAction icon={IconUnlink} danger onClick={() => void split()}>
                  {t('hrm.employee.split')}
                </MenuAction>
              )}
              {canTerminate && (
                <MenuAction icon={IconUserOff} danger onClick={() => void navigate(`/hrm/terminations/new?employee=${e.id}`)}>
                  {t('hrm.employee.terminate')}
                </MenuAction>
              )}
            </>
          )
        }
        overview={<FieldGroups groups={overview.groups} keys={['work', 'personal', 'emergency', 'attendance', 'papers']} />}
        aside={<FieldGroups groups={overview.groups} keys={['relations']} />}
        tabs={[
          ...(e.allowed_actions.includes('view_contracts')
            ? [{ value: 'contracts', label: contractCount ? t('hrm.employee.tab.contracts_count', { count: contractCount }) : t('hrm.employee.tab.contracts'), content: <ContractsTab employee={e} /> }]
            : []),
          { value: 'work-history', label: t('hrm.employee.tab.work_history'), content: <WorkHistoryTab employee={e} /> },
          { value: 'balances', label: t('hrm.employee.tab.leave'), content: <BalancesTab employee={e} /> },
          { value: 'dependents', label: t('hrm.employee.tab.dependents'), content: <DependentsTab employee={e} /> },
          { value: 'facts', label: t('hrm.employee.tab.facts'), content: <EmployeeFactsTab employee={e} /> },
        ]}
        attachments={{ docType: employeeDocType, id: e.id }}
        activity={{ docType: employeeDocType, id: e.id }}
        // The activity was a card beside the profile; its old links land on the history.
        aliases={{ history: 'activity', discussion: 'activity' }}
      >
        {joining && <JoinPersonModal employee={e} found={joining.found} onClose={() => setJoining(null)} />}
        {action.dialog}
      </DetailView>
    </FieldEditProvider>
  )
}
