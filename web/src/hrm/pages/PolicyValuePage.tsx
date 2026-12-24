import { Button, FieldList } from '@mmerp/ui'
import { IconArrowBackUp, IconPencil } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useState, type ComponentProps } from 'react'
import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { api, unwrap, type PolicyChange, type PolicyValue } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import { formatDate, formatDateTime, today } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { loaded } from '@/shared/ui/loaded'
import { MenuAction } from '@/shared/ui/MenuAction'
import { Page } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { Section } from '@/shared/ui/Section'
import { EmptyState, ErrorState, NotFoundPage } from '@/shared/ui/states'
import { StatusBadge, type StatusTone } from '@/shared/ui/StatusBadge'
import { useAction } from '@/shared/ui/useAction'
import { DecisionModal, ProposeModal, type Decision } from '../components/PolicyModals'
import { PolicyImpact } from '../components/PolicyImpact'
import { PolicySource } from '../components/PolicySource'
import { usePolicy, usePolicyChanged } from '../hooks/usePolicy'
import { hrmKeys } from '../keys'
import { contentText, policyName, policyRows, type PolicyKind } from '../policy'

// PolicyValuePage: one statutory value: the changes waiting for a decision, its versions, and
// what was decided before.
export function PolicyValuePage() {
  const { t } = useTranslation()
  const key = useParams().key ?? ''
  const day = today(useMe().timezone)
  const policy = usePolicy()
  const changed = usePolicyChanged()
  const action = useAction()
  const [proposing, setProposing] = useState<{ value: PolicyValue; fixed?: boolean } | null>(null)
  const back = { to: '/hrm/policy', label: t('hrm.policy.back') }

  const state = loaded(policy, back)
  if (!state.ok) return state.fallback
  const p = state.data
  const row = policyRows(p.values, day).find((r) => r.key === key)
  const latest = row?.current ?? row?.next
  if (!latest) return <NotFoundPage back={back} />
  const waiting = p.waiting.filter((c) => c.key === key)
  const propose = p.allowed_actions.includes('propose')
  const text = (c: PolicyValue['content'] | undefined) => contentText(t, latest.kind, c)

  const giveUp = (v: PolicyValue) =>
    action.run(
      async () => {
        await unwrap(
          api.POST('/hrm/policy/changes', {
            body: { key, effective_from: v.effective_from, kind: 'return', content: { value: null, brackets: null }, document: '', promulgated_on: null, note: '' },
          }),
        )
        await changed()
      },
      {
        confirm: { title: t('hrm.policy.return_title', { date: formatDate(v.effective_from) }), message: t('hrm.policy.return_message'), confirmLabel: t('hrm.policy.send') },
        success: t('hrm.policy.sent'),
      },
    )

  const columns: Column<PolicyValue>[] = [
    { key: 'from', header: t('hrm.policy.effective_from'), role: 'title', kind: 'date', render: (v) => formatDate(v.effective_from) },
    { key: 'value', header: t('hrm.policy.value'), role: 'meta', render: (v) => text(v.content) },
    { key: 'bundle', header: t('hrm.policy.bundle_value'), role: 'meta', render: (v) => (v.source === 'bundle' ? '–' : text(v.bundle)) },
    { key: 'basis', header: t('hrm.policy.basis'), role: 'meta', render: (v) => v.basis ?? '–' },
    { key: 'source', header: t('hrm.policy.source'), role: 'status', kind: 'status', render: (v) => <PolicySource source={v.source} /> },
  ]
  return (
    <Page
      withBack
      title={policyName(t, key)}
      breadcrumbs={[{ label: t('hrm.policy.title'), to: '/hrm/policy' }]}
      actions={
        propose && (
          // Deciding on what waits comes first.
          <Button variant={waiting.some((c) => c.allowed_actions.includes('approve')) ? 'default' : undefined} onClick={() => setProposing({ value: latest })}>
            {t('hrm.policy.propose')}
          </Button>
        )
      }
    >
      {waiting.map((c) => (
        <WaitingChange key={c.id} change={c} kind={latest.kind} />
      ))}
      <Section title={t('hrm.policy.versions')}>
        {action.error && <ErrorState message={action.error} />}
        <DataTable
          label={t('hrm.policy.versions')}
          columns={columns}
          rows={p.values.filter((v) => v.key === key).reverse()}
          rowKey={(v) => v.effective_from}
          menu={
            propose
              ? (v) => (
                  <>
                    <MenuAction icon={IconPencil} onClick={() => setProposing({ value: v, fixed: true })}>
                      {t('hrm.policy.edit_version')}
                    </MenuAction>
                    {v.source !== 'bundle' && (
                      <MenuAction icon={IconArrowBackUp} onClick={() => void giveUp(v)}>
                        {t('hrm.policy.return')}
                      </MenuAction>
                    )}
                  </>
                )
              : undefined
          }
        />
      </Section>
      <History valueKey={key} kind={latest.kind} />
      {action.dialog}
      {proposing && <ProposeModal value={proposing.value} fixed={proposing.fixed} onClose={() => setProposing(null)} />}
    </Page>
  )
}

type FieldRow = ComponentProps<typeof FieldList>['rows'][number]

// WaitingChange: one proposal, what it changes and on what basis, and the decision on it.
function WaitingChange({ change: c, kind }: { change: PolicyChange; kind: PolicyKind }) {
  const { t } = useTranslation()
  const me = useMe()
  const changed = usePolicyChanged()
  const action = useAction()
  const [asking, setAsking] = useState<Decision['decision'] | null>(null)
  const can = (a: string) => c.allowed_actions.includes(a)
  const value = c.content ? contentText(t, kind, c.content) : t('hrm.policy.return_value')
  const send = (body: { decision: 'approve' | 'reject' | 'defer'; reason: string; until: string | null }) =>
    unwrap(api.POST('/hrm/policy/changes/{id}/decision', { params: { path: { id: c.id } }, body }))
  const approve = () =>
    action.run(
      async () => {
        await send({ decision: 'approve', reason: '', until: null })
        await changed()
      },
      {
        confirm: {
          title: t('hrm.policy.approve_title'),
          message: t('hrm.policy.approve_message', { name: policyName(t, c.key), date: formatDate(c.effective_from), value }),
          confirmLabel: t('hrm.policy.approve_action'),
        },
        success: t('hrm.policy.approved'),
      },
    )
  const withdraw = () =>
    action.run(
      async () => {
        await unwrap(api.DELETE('/hrm/policy/changes/{id}', { params: { path: { id: c.id } } }))
        await changed()
      },
      {
        confirm: { title: t('hrm.policy.withdraw_title'), message: t('hrm.policy.withdraw_message'), confirmLabel: t('hrm.policy.withdraw'), danger: true },
        success: t('hrm.policy.withdrawn'),
      },
    )
  const rows: FieldRow[] = [
    [t('hrm.policy.kind'), t(`hrm.policy.kind.${c.kind ?? 'none'}`)],
    [t('hrm.policy.effective_from'), formatDate(c.effective_from)],
    [t('hrm.policy.in_force'), contentText(t, kind, c.current)],
    [t('hrm.policy.new_value'), value],
    ...(c.document ? [[t('hrm.policy.document'), c.document] as FieldRow] : []),
    ...(c.promulgated_on ? [[t('hrm.policy.promulgated_on'), formatDate(c.promulgated_on)] as FieldRow] : []),
    ...(c.note ? [[t('hrm.policy.note'), c.note] as FieldRow] : []),
    [t('hrm.policy.proposed_by'), t('hrm.policy.by_at', { name: c.created_by ?? t('hrm.policy.unknown_person'), at: formatDateTime(c.created_at, me.timezone) })],
    ...(c.deferred_until ? [[t('hrm.policy.deferred_until'), `${formatDate(c.deferred_until)} · ${c.defer_reason ?? ''}`] as FieldRow] : []),
  ]
  return (
    <Section
      title={t('hrm.policy.waiting')}
      description={t(can('withdraw') ? 'hrm.policy.waiting_own' : 'hrm.policy.waiting_hint')}
      actions={
        <>
          {can('withdraw') && (
            <Button variant="default" onClick={() => void withdraw()}>
              {t('hrm.policy.withdraw')}
            </Button>
          )}
          {can('defer') && (
            <Button variant="default" onClick={() => setAsking('defer')}>
              {t('hrm.policy.defer')}
            </Button>
          )}
          {can('reject') && (
            <Button variant="default" onClick={() => setAsking('reject')}>
              {t('hrm.policy.reject')}
            </Button>
          )}
          {can('approve') && <Button onClick={() => void approve()}>{t('hrm.policy.approve_action')}</Button>}
        </>
      }
    >
      {action.error && <ErrorState message={action.error} />}
      <FieldList rows={rows} />
      <PolicyImpact of={{ change: c.id }} />
      {action.dialog}
      {asking && <DecisionModal decision={asking} send={send} onClose={() => setAsking(null)} />}
    </Section>
  )
}

const tones: Record<PolicyChange['status'], StatusTone> = { pending: 'warning', approved: 'success', replaced: 'neutral', rejected: 'danger' }

function History({ valueKey, kind }: { valueKey: string; kind: PolicyKind }) {
  const { t } = useTranslation()
  const me = useMe()
  const history = useQuery({
    queryKey: hrmKeys.policy.history(valueKey),
    queryFn: async () => (await unwrap(api.GET('/hrm/policy/values/{key}/history', { params: { path: { key: valueKey } } }))).items,
  })
  const who = (name: string | null, at: string | null) => (at ? t('hrm.policy.by_at', { name: name ?? t('hrm.policy.unknown_person'), at: formatDateTime(at, me.timezone) }) : '–')
  const columns: Column<PolicyChange>[] = [
    { key: 'from', header: t('hrm.policy.effective_from'), role: 'title', kind: 'date', render: (c) => formatDate(c.effective_from) },
    { key: 'kind', header: t('hrm.policy.kind'), role: 'meta', render: (c) => t(`hrm.policy.kind.${c.kind ?? 'none'}`) },
    { key: 'value', header: t('hrm.policy.value'), role: 'meta', render: (c) => (c.content ? contentText(t, kind, c.content) : t('hrm.policy.return_value')) },
    { key: 'document', header: t('hrm.policy.basis'), role: 'meta', render: (c) => c.document ?? '–' },
    { key: 'by', header: t('hrm.policy.proposed_by'), role: 'meta', render: (c) => who(c.created_by, c.created_at) },
    { key: 'decided', header: t('hrm.policy.decided_by'), role: 'meta', render: (c) => who(c.decided_by, c.decided_at) },
    { key: 'note', header: t('hrm.policy.reason'), role: 'meta', render: (c) => c.decision_note ?? c.note ?? '–' },
    { key: 'status', header: t('hrm.policy.status'), role: 'status', kind: 'status', render: (c) => <StatusBadge tone={tones[c.status]}>{t(`hrm.policy.status.${c.status}`)}</StatusBadge> },
  ]
  return (
    <Section title={t('hrm.policy.history')}>
      <QueryView query={history} empty={<EmptyState title={t('hrm.policy.history_empty')} />}>
        {(rows) => <DataTable label={t('hrm.policy.history')} columns={columns} rows={rows} rowKey={(c) => c.id} />}
      </QueryView>
    </Section>
  )
}
