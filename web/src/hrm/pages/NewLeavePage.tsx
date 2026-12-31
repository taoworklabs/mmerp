import { useTranslation } from 'react-i18next'
import { CreatePage } from '@/shared/document'
import { LeaveForm } from '../components/LeaveForm'
import { useLeaveActions, useLeaveSelf } from '../hooks/useLeave'
import { leaveDocType } from '../keys'
import { useJobsToFileFor } from '../hooks/useJobsToFileFor'
import { useRequestPaths } from '../requestPaths'

export function NewLeavePage() {
  const { t } = useTranslation()
  const actions = useLeaveActions()
  // The same query as the actions, so it loads and fails with them.
  const self = useLeaveSelf()
  const jobs = useJobsToFileFor()
  const paths = useRequestPaths('leave')
  return (
    <CreatePage
      docType={leaveDocType}
      actions={actions}
      title={t('hrm.leaves.create')}
      breadcrumbs={[{ label: t('hrm.leaves.title'), to: paths.list }]}
      openAt={paths.open}
      description={t('hrm.leaves.create_description')}
      created={t('hrm.leave.created')}
      send="primary"
    >
      {(onCreated, allowed) => (
        // The employee picker shows only when the API allows filing for others; it still checks each choice.
        <LeaveForm self={self.data ?? null} {...jobs(allowed.includes('create_for_others'))} onCreated={onCreated} />
      )}
    </CreatePage>
  )
}
