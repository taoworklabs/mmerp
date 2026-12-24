import { useTranslation } from 'react-i18next'
import type { PolicyChange } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import { formatDate, today } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { ListPage } from '@/shared/ui/page'
import { Notice } from '@/shared/ui/Notice'
import { QueryView } from '@/shared/ui/QueryView'
import { Section } from '@/shared/ui/Section'
import { valueColumn } from '@/shared/value'
import { LegalEntityQuestions } from '../components/LegalEntityQuestions'
import { PolicyUpdateSection } from '../components/PolicyUpdateSection'
import { usePolicy } from '../hooks/usePolicy'
import { contentText, deferred, kindOf, policyName, policyRows, type PolicyRow } from '../policy'
import { employee, policyChangeState, policySource } from '../values'

// PolicyPage: the statutory values payrolls use today and what waits for a decision; each value
// has a page with its versions, where changes are proposed and decided.
export function PolicyPage() {
  const { t } = useTranslation()
  const day = today(useMe().timezone)
  const policy = usePolicy()
  const link = (x: { key: string }) => `/hrm/policy/${x.key}`

  return (
    <ListPage title={t('hrm.policy.title')} description={t('hrm.policy.description')}>
      <QueryView query={policy}>
        {(p) => {
          const unknown = [...new Set(p.values.filter((v) => v.source === 'legacy_unknown').map((v) => v.key))]
          const waiting: Column<PolicyChange>[] = [
            { key: 'key', header: t('hrm.policy.key'), role: 'title', render: (c) => policyName(t, c.key) },
            { key: 'from', header: t('hrm.policy.effective_from'), role: 'meta', kind: 'date', render: (c) => formatDate(c.effective_from) },
            { key: 'old', header: t('hrm.policy.in_force'), role: 'meta', render: (c) => contentText(t, kindOf(p.values, c.key), c.current) },
            {
              key: 'new',
              header: t('hrm.policy.new_value'),
              role: 'meta',
              render: (c) => (c.content ? contentText(t, kindOf(p.values, c.key), c.content) : t('hrm.policy.return_value')),
            },
            { key: 'by', header: t('hrm.policy.proposed_by'), role: 'meta', render: (c) => employee.as('metadata').render({ name: c.created_by ?? t('hrm.policy.unknown_person') }, 'cell') },
            {
              key: 'status',
              header: t('hrm.policy.status'),
              role: 'status',
              kind: 'status',
              render: (c) =>
                deferred(c, day) ? (
                  <>
                    {policyChangeState.render({ state: 'deferred' }, 'cell')} {formatDate(c.deferred_until)}
                  </>
                ) : (
                  policyChangeState.render({ state: 'pending', action: c.allowed_actions.includes('approve') ? 'me' : 'others' }, 'cell')
                ),
            },
          ]
          const columns: Column<PolicyRow>[] = [
            { key: 'key', header: t('hrm.policy.key'), role: 'title', render: (r) => policyName(t, r.key) },
            {
              key: 'value',
              header: t('hrm.policy.in_force'),
              role: 'meta',
              render: (r) => (r.current ? contentText(t, r.current.kind, r.current.content) : t('hrm.policy.none_in_force')),
            },
            { key: 'since', header: t('hrm.policy.since'), role: 'meta', kind: 'date', render: (r) => formatDate(r.current?.effective_from) },
            {
              key: 'next',
              header: t('hrm.policy.next'),
              role: 'meta',
              render: (r) => (r.next ? t('hrm.policy.next_value', { value: contentText(t, r.next.kind, r.next.content), date: formatDate(r.next.effective_from) }) : '–'),
            },
            valueColumn(policySource, { key: 'source', header: t('hrm.policy.source'), role: 'status', value: (r) => (r.current ? { state: r.current.source } : null) }),
          ]
          return (
            <>
              {p.update && <PolicyUpdateSection update={p.update} values={p.values} approve={p.allowed_actions.includes('approve')} />}
              {p.waiting.length > 0 && (
                <Section title={t('hrm.policy.waiting')} description={t('hrm.policy.waiting_hint')}>
                  <DataTable label={t('hrm.policy.waiting')} columns={waiting} rows={p.waiting} rowKey={(c) => c.id} href={link} />
                </Section>
              )}
              <LegalEntityQuestions />
              <Section title={t('hrm.policy.in_force')} description={t('hrm.policy.bundle', { publisher: p.publisher, revision: p.revision })}>
                {unknown.length > 0 && (
                  <Notice tone="warning" title={t('hrm.policy.unknown_title', { count: unknown.length })}>
                    {t('hrm.policy.unknown_hint', { names: unknown.map((k) => policyName(t, k)).join(', ') })}
                  </Notice>
                )}
                <DataTable
                  label={t('hrm.policy.in_force')}
                  columns={columns}
                  rows={policyRows(p.values, day)}
                  rowKey={(r) => r.key}
                  href={link}
                  group={{ of: (r) => t(`hrm.policy.group.${r.group}`) }}
                />
              </Section>
            </>
          )
        }}
      </QueryView>
    </ListPage>
  )
}
