import { Anchor, Button, Loader, Stack } from '@mmerp/ui'
import { IconCalculator, IconCalendarEvent, IconPrinter } from '@tabler/icons-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams, useSearchParams } from 'react-router'
import { api, unwrap, type Payroll, type PayrollLine } from '@/shared/api/hrm'
import { DocumentScreen, useDocumentMutation } from '@/shared/document'
import { errorText, formatDate, formatDateTime, formatMonth, formatNumber, today } from '@/shared/i18n'
import { ExportButton, finished, jobError, useJobStatus } from '@/shared/jobs'
import { useCan, useMe } from '@/shared/auth/me'
import { Notice } from '@/shared/ui/Notice'
import { FormModal } from '@/shared/ui/page'
import { Section } from '@/shared/ui/Section'
import { usePeek } from '@/shared/ui/SidePanel'
import { icon } from '@/shared/ui/theme'
import { CalendarDate } from '../components/CalendarDate'
import { AdjustmentsSection } from '../components/AdjustmentsSection'
import { EntriesSection } from '../components/EntriesSection'
import { EntityStanding } from '../components/EntityStanding'
import { OpenItems } from '../components/OpenItems'
import { OverWithheld } from '../components/OverWithheld'
import { PayDateModal } from '../components/PayDateModal'
import { loaded } from '@/shared/ui/loaded'
import { ModalFooter } from '@/shared/ui/ModalFooter'
import { PayStepsPanel } from '../components/PayStepsPanel'
import { inOrder, PayrollTable } from '../components/PayrollTable'
import type { Facts } from '@/shared/detail'
import { usePayroll } from '../hooks/usePayroll'
import { useSavedFirst } from '../hooks/useSavedFirst'
import { payrollDocType } from '../keys'
import { policyName } from '../policy'
import { employee, employeeOf } from '../values'

// Payslips print through the export of their template.
const payslipTemplate = 'printing.hrm.payslip'

export function PayrollPage() {
  const { t } = useTranslation()
  const me = useMe()
  const id = Number(useParams().id)
  const [search, setSearch] = useSearchParams()
  const job = Number(search.get('job')) || null
  const payroll = usePayroll(id)
  const status = useJobStatus(job, { docType: payrollDocType, id })
  const [payslipOf, setPayslipOf] = useState<PayrollLine | null>(null)
  // Whose pay is explained beside the table.
  const peek = usePeek()
  // The computing job is on the URL, so a reload keeps following it.
  const follow = (jobId: number) => setSearch({ job: String(jobId) }, { replace: true })

  const state = loaded(payroll, { to: '/hrm/payrolls', label: t('hrm.payrolls.back') })
  if (!state.ok) return state.fallback
  const p = state.data
  const can = (a: string) => p.allowed_actions.includes(a)
  const separate = p.kind === 'separate'
  const adjustments = p.adjustments?.length ?? 0
  const entries = p.entries?.length ?? 0
  const computing = job !== null && !finished(status.data) && !status.isError
  // What an approver reads first: what is paid out, what it costs, and for how many.
  const totals = (x: Payroll): Facts => {
    const of = (k: 'net' | 'cost' | 'employees') => formatNumber(x.totals.reduce((n, r) => n + r[k], 0))
    const tax = x.totals.reduce((n, r) => n + r.items.reduce((m, i) => (i.class === 'tax' ? m + i.amount : m), 0), 0)
    return [
      { label: t('hrm.payroll.col.net'), value: of('net') },
      { label: t('hrm.payroll.col.cost'), value: of('cost') },
      { label: t('hrm.payroll.band.tax'), value: formatNumber(tax) },
      { label: t('hrm.payroll.employees'), value: of('employees') },
    ]
  }
  return (
    <DocumentScreen
      docType={payrollDocType}
      doc={p}
      list={{ label: t('hrm.payrolls.title'), to: '/hrm/payrolls' }}
      subtitle={[
        ...(p.employee ? [`${p.employee.code} · ${p.employee.full_name}`] : []),
        p.legal_entity_name,
        ...(p.kind === 'monthly' ? [] : [t(`hrm.payroll.kind.${p.kind}`)]),
        ...(separate ? [] : [formatMonth(p.period_start.slice(0, 7))]),
        t('hrm.payroll.paid_on', { date: formatDate(p.pay_date) })]}
      extraActions={(onError) => (
        <>
          {can('compute') && <PayDateButton payroll={p} busy={computing} onQueued={follow} onError={onError} />}
          {can('compute') && !(separate && entries === 0) && <ComputeButton payroll={p} busy={computing} onQueued={follow} onError={onError} />}
          {can('export') && <ExportButton kind={payrollDocType} params={{ payroll_id: p.id }} label={t('hrm.payroll.export')} />}
        </>
      )}
      actions={computing ? [] : p.allowed_actions}
      printLabel={t('hrm.payroll.print_payslips')}
      printKind={payslipTemplate}
      facts={p.computed_at && p.totals.length > 0 ? totals(p) : []}
      notice={<PayrollState payroll={p} computing={computing} onQueued={can('adjust') ? follow : undefined} failed={status.data?.state === 'failed' ? jobError(t, status.data) : status.isError ? errorText(t, status.error) : null} />}
      tabs={[
        {
          value: 'lines',
          label: t('hrm.payroll.tab.lines'),
          content: (
            <Section description={p.computed_at ? t('hrm.payroll.computed_at', { at: formatDateTime(p.computed_at, me.timezone) }) : t('hrm.payroll.no_lines')}>
              {p.computed_at && <PayrollTable payroll={p} onOpen={peek.open} onPrint={can('print') ? setPayslipOf : undefined} />}
            </Section>
          ),
        },
        ...(can('adjust') || entries > 0
          ? [
              {
                value: 'entries',
                label: entries ? `${t('hrm.payroll.entries')} (${entries})` : t('hrm.payroll.entries'),
                content: <EntriesSection payroll={p} editable={can('adjust') && !computing} onQueued={follow} />,
              },
            ]
          : []),
        ...(!separate && (can('adjust') || adjustments > 0)
          ? [
              {
                value: 'adjustments',
                label: adjustments ? `${t('hrm.payroll.adjustments')} (${adjustments})` : t('hrm.payroll.adjustments'),
                content: <AdjustmentsSection payroll={p} editable={can('adjust') && !computing} onQueued={follow} />,
              },
            ]
          : []),
      ]}
    >
      <PayStepsPanel payroll={p.id} version={p.version} lines={p.computed_at ? inOrder(p) : []} employee={Number(peek.id) || null} onOpen={peek.open} onClose={peek.close} />
      {payslipOf && (
        <FormModal open title={t('hrm.payroll.print_payslip')} onOpenChange={() => setPayslipOf(null)}>
          <Stack gap="md">
            {employee.as('reference').render(employeeOf(payslipOf), 'detail')}
            <ModalFooter>
              <ExportButton kind={payslipTemplate} params={{ id: p.id, parts: [payslipOf.employee_id] }} label={t('hrm.payroll.print_payslip')} icon={IconPrinter} />
            </ModalFooter>
          </Stack>
        </FormModal>
      )}
    </DocumentScreen>
  )
}

function PayDateButton({ payroll, busy, onQueued, onError }: { payroll: Payroll; busy: boolean; onQueued: (job: number) => void; onError: (e: string | null) => void }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const savedFirst = useSavedFirst(onError)
  return (
    <>
      <Button variant="default" leftSection={<IconCalendarEvent {...icon.button} />} disabled={busy} onClick={() => savedFirst() && setOpen(true)}>
        {t('hrm.payroll.change_pay_date')}
      </Button>
      {open && <PayDateModal payroll={payroll} onQueued={onQueued} onClose={() => setOpen(false)} />}
    </>
  )
}

// ComputeButton queues a computation from the current sources, at the version on screen. It reloads
// the payroll, so edits not yet saved must be saved first.
function ComputeButton({ payroll, busy, onQueued, onError }: { payroll: Payroll; busy: boolean; onQueued: (job: number) => void; onError: (e: string | null) => void }) {
  const { t } = useTranslation()
  const mutation = useDocumentMutation(payrollDocType, payroll.id, payroll.version)
  const [starting, setStarting] = useState(false)
  const savedFirst = useSavedFirst(onError)
  async function compute() {
    if (!savedFirst()) return
    setStarting(true)
    onError(null)
    try {
      const out = await mutation.run((version) => unwrap(api.POST('/hrm/payrolls/{id}/compute', { params: { path: { id: payroll.id } }, body: { version } })))
      onQueued(out.job_id)
    } catch (err) {
      onError(errorText(t, err))
    } finally {
      setStarting(false)
    }
  }
  return (
    <>
      <Button variant="default" leftSection={<IconCalculator {...icon.button} />} loading={starting || busy} onClick={() => void compute()}>
        {t('hrm.payroll.compute')}
      </Button>
      {mutation.dialog}
    </>
  )
}

// PayrollState says where the computation is: running, failed, not done or out of date, and what is
// left to settle or check in its amounts.
function PayrollState({ payroll: p, computing, failed, onQueued }: { payroll: Payroll; computing: boolean; failed: string | null; onQueued?: (job: number) => void }) {
  const { t } = useTranslation()
  const [error, setError] = useState<string | null>(null)
  const savedFirst = useSavedFirst(setError)
  const me = useMe()
  const canPolicy = useCan(['hrm.policy.edit', 'hrm.policy.approve'])
  if (computing)
    return (
      <Notice tone="info" icon={<Loader size="sm" label={t('shared.state.loading')} />} announce="polite">
        {t('hrm.payroll.computing')}
      </Notice>
    )
  const waiting = p.policy_updates.map((u) =>
    u.key ? t('hrm.payroll.policy_updates_from', { name: policyName(t, u.key), date: formatDate(u.effective_from) }) : t('hrm.payroll.policy_updates_bundle', { revision: u.revision }),
  )
  const warned = (p.lines ?? []).filter((l) => l.warnings.length > 0)
  return (
    <>
      {failed && (
        <Notice tone="danger" title={t('hrm.payroll.compute_failed')}>
          {failed}
        </Notice>
      )}
      {!p.computed_at && !failed && (
        <Notice tone="warning">{t(p.kind === 'separate' && p.entries?.length === 0 ? 'hrm.payroll.separate_empty' : 'hrm.payroll.not_computed')}</Notice>
      )}
      <CalendarDate payroll={p} ready={savedFirst} onQueued={p.allowed_actions.includes('edit') ? onQueued : undefined} />
      {p.opening_missing && (
        <Notice tone="warning" title={t('hrm.payroll.opening_missing')}>
          {t('hrm.payroll.opening_missing_hint')} <Anchor render={<Link to={`/hrm/payroll-openings?legal_entity_id=${p.legal_entity_id}`} />}>{t('hrm.openings.title')}</Anchor>
        </Notice>
      )}
      {p.not_joined.length > 0 && (
        <Notice tone="warning" title={t('hrm.payroll.not_joined')}>
          {t('hrm.payroll.not_joined_hint', { codes: p.not_joined.join(', ') })}
        </Notice>
      )}
      {p.settled.length > 0 && (
        <Notice tone="info" title={t('hrm.payroll.settled')}>
          {t('hrm.payroll.settled_hint')}
          {p.settled.map((x) => (
            <div key={x.payroll_id}>
              {t('hrm.payroll.settled_item', { who: `${x.employee.code} · ${x.employee.full_name}`, date: formatDate(x.last_day), paid: formatDate(x.pay_date) })}{' '}
              <Anchor render={<Link to={`/hrm/payrolls/${x.payroll_id}`} />}>{x.number}</Anchor>
              {x.other_rate && ` · ${t('hrm.payroll.settled_other_rate')}`}
            </div>
          ))}
        </Notice>
      )}
      {(p.leaving ?? []).length > 0 && (
        <Notice tone="warning" title={t('hrm.payroll.leaving')}>
          {t('hrm.payroll.leaving_hint')}
          {p.leaving?.map((x) => (
            <div key={x.employee_id}>{t('hrm.payroll.leaving_item', { who: `${x.employee_code} · ${x.employee_name}`, date: formatDate(x.last_day) })}</div>
          ))}
        </Notice>
      )}
      {p.sources_changed && (
        <Notice tone="warning" announce="alert" title={t('hrm.payroll.sources_changed')}>
          {t(p.kind === 'separate' ? 'hrm.payroll.separate_sources_hint' : 'hrm.payroll.sources_changed_hint')}
        </Notice>
      )}
      {waiting.length > 0 && (
        <Notice tone="warning" title={t('hrm.payroll.policy_updates')}>
          {t('hrm.payroll.policy_updates_hint', { names: waiting.join('; ') })}{' '}
          {canPolicy && <Anchor render={<Link to="/hrm/policy" />}>{t('hrm.payroll.policy_updates_open')}</Anchor>}
        </Notice>
      )}
      {p.open_questions.map((q) => (
        <Notice key={q.key} tone="warning" title={t(`hrm.payroll.question.${q.status}`, { name: p.legal_entity_name })}>
          {t(`hrm.payroll.question.${q.status}_hint`, {
            question: t(`hrm.question.${q.key}`, { defaultValue: q.key }),
            option: q.option && t(`hrm.question.${q.key}.${q.option}`, { defaultValue: q.option }),
          })}{' '}
          {canPolicy && <Anchor render={<Link to="/hrm/policy" />}>{t('hrm.payroll.policy_updates_open')}</Anchor>}
        </Notice>
      ))}
      {p.legal_entity && <EntityStanding payroll={p} standing={p.legal_entity} link={canPolicy} />}
      <OpenItems items={p.open_items} />
      {(p.unadded ?? []).length > 0 && (
        <Notice tone="warning" title={t('hrm.payroll.unadded')}>
          {t('hrm.payroll.unadded_hint')}
          {p.unadded?.map((u) => (
            <div key={u.employee_id}>{t('hrm.payroll.unadded_item', { who: `${u.employee_code} · ${u.employee_name}`, payrolls: u.payrolls.join(', ') })}</div>
          ))}
        </Notice>
      )}
      {error && <Notice tone="danger">{error}</Notice>}
      <OverWithheld payroll={p} savedFirst={savedFirst} onQueued={onQueued} />
      {p.paid_same_month.length > 0 && (
        <Notice tone="warning" title={t('hrm.payroll.paid_same_month', { month: formatMonth(p.pay_date.slice(0, 7)) })}>
          {t('hrm.payroll.paid_same_month_hint', { payrolls: p.paid_same_month.map((o) => `${o.number} (${formatMonth(o.period_start.slice(0, 7))})`).join(', ') })}
        </Notice>
      )}
      {(p.paid_on_other_facts ?? []).length > 0 && (
        <Notice tone="warning" title={t('hrm.payroll.since')}>
          {t(p.pay_date < today(me.timezone) ? 'hrm.payroll.since_paid' : 'hrm.payroll.since_unpaid')}
          {p.paid_on_other_facts?.map((x) => (
            <div key={x.employee_id}>
              {t('hrm.payroll.since_item', {
                who: `${x.employee_code} · ${x.employee_name}`,
                what: x.changed.map((c) => t(`hrm.payroll.since.${c}`)).join(', '),
                withheld: formatNumber(x.withheld),
              })}
              {x.now != null && ` ${t('hrm.payroll.since_now', { now: formatNumber(x.now) })}`}
            </div>
          ))}
        </Notice>
      )}
      {warned.length > 0 && (
        <Notice tone="warning" title={t('hrm.payroll.warnings')}>
          {warned.map((l) => `${l.employee_code} · ${l.employee_name}: ${l.warnings.map((w) => t(`hrm.payroll.warning.${w}`)).join(', ')}`).join('; ')}
        </Notice>
      )}
    </>
  )
}
