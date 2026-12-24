import { Anchor, Button } from '@mmerp/ui'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type PolicyDiff, type PolicyUpdate, type PolicyValue } from '@/shared/api/hrm'
import { formatDate } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { Notice } from '@/shared/ui/Notice'
import { Section } from '@/shared/ui/Section'
import { ErrorState } from '@/shared/ui/states'
import { StatusBadge } from '@/shared/ui/StatusBadge'
import { useAction } from '@/shared/ui/useAction'
import { usePolicyChanged } from '../hooks/usePolicy'
import { contentText, kindOf, policyName } from '../policy'
import { DecisionModal } from './PolicyModals'
import { PolicyImpact } from './PolicyImpact'

// PolicyUpdateSection: the bundle this version of the app brings, what it changes, and the
// decision to put it in force.
export function PolicyUpdateSection({ update, values, approve }: { update: PolicyUpdate; values: PolicyValue[]; approve: boolean }) {
  const { t } = useTranslation()
  const changed = usePolicyChanged()
  const action = useAction()
  const [deferring, setDeferring] = useState(false)
  const decide = (body: { decision: 'approve' | 'defer'; reason: string; until: string | null }) =>
    unwrap(api.POST('/hrm/policy/update/decision', { body: { ...body, digest: update.digest } }))
  const conflict = (d: PolicyDiff) => update.conflicts.some((c) => c.key === d.key && c.effective_from === d.effective_from)
  const kind = (d: PolicyDiff) => kindOf(values, d.key)
  const columns: Column<PolicyDiff>[] = [
    {
      key: 'key',
      header: t('hrm.policy.key'),
      role: 'title',
      // An element has a name and no page of its own; a value only the new bundle has, none yet.
      render: (d) =>
        d.question ? t(`hrm.question.${d.key}`, { defaultValue: d.key }) : d.fact ? t(`hrm.fact.${d.key}`, { defaultValue: d.name ?? d.key }) : d.name ?? (values.some((v) => v.key === d.key) ? <Anchor render={<Link to={`/hrm/policy/${d.key}`} />}>{policyName(t, d.key)}</Anchor> : policyName(t, d.key)),
    },
    { key: 'from', header: t('hrm.policy.effective_from'), role: 'meta', kind: 'date', render: (d) => formatDate(d.effective_from) },
    { key: 'old', header: t('hrm.policy.old_value'), role: 'meta', render: (d) => (d.name || d.question ? '–' : contentText(t, kind(d), d.old)) },
    {
      key: 'new',
      header: t('hrm.policy.new_value'),
      role: 'meta',
      render: (d) => (d.question ? t('hrm.policy.update_question') : d.fact ? t('hrm.policy.update_fact') : d.name ? t('hrm.policy.update_rule') : d.new ? contentText(t, kind(d), d.new) : t('hrm.policy.update_removed')),
    },
    {
      key: 'conflict',
      header: t('hrm.policy.status'),
      role: 'status',
      kind: 'status',
      render: (d) => conflict(d) && <StatusBadge tone="warning">{t('hrm.policy.update_conflict')}</StatusBadge>,
    },
  ]
  const put = () =>
    action.run(
      async () => {
        await decide({ decision: 'approve', reason: '', until: null })
        await changed()
      },
      {
        confirm: {
          title: t('hrm.policy.update_approve_title', { revision: update.revision }),
          message: t('hrm.policy.update_approve_message'),
          confirmLabel: t('hrm.policy.approve_action'),
        },
        success: t('hrm.policy.approved'),
      },
    )
  return (
    <Section
      title={t('hrm.policy.update', { revision: update.revision })}
      description={update.deferred_until ? t('hrm.policy.update_deferred', { date: formatDate(update.deferred_until), reason: update.defer_reason }) : t('hrm.policy.update_hint')}
      actions={
        approve && (
          <>
            <Button variant="default" onClick={() => setDeferring(true)}>
              {t('hrm.policy.defer')}
            </Button>
            <Button onClick={() => void put()}>{t('hrm.policy.approve_action')}</Button>
          </>
        )
      }
    >
      {action.error && <ErrorState message={action.error} />}
      {update.conflicts.length > 0 && (
        <Notice tone="warning" title={t('hrm.policy.update_conflicts', { count: update.conflicts.length })}>
          {t('hrm.policy.update_conflicts_hint')}
        </Notice>
      )}
      {update.changes.length === 0 ? (
        t('hrm.policy.update_same')
      ) : (
        <DataTable label={t('hrm.policy.update', { revision: update.revision })} columns={columns} rows={update.changes} rowKey={(d) => `${d.key}:${d.effective_from}`} />
      )}
      <PolicyImpact of={{ digest: update.digest }} />
      {action.dialog}
      {deferring && <DecisionModal decision="defer" send={(d) => decide({ ...d, decision: 'defer' })} onClose={() => setDeferring(false)} />}
    </Section>
  )
}
