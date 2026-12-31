import { Stack, Text } from '@mmerp/ui'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'
import type { PaySteps } from '@/shared/api/hrm'
import { formatDate, formatDecimal, formatMonthShort, formatNumber } from '@/shared/i18n'
import { Notice } from '@/shared/ui/Notice'
import { Section } from '@/shared/ui/Section'
import { Step, StepList } from '@/shared/ui/StepList'
import { coverageText } from '../coverageText'
import { itemAmount, itemName } from '../payItems'

type Rule = PaySteps['funds'][number]['basis'][number]
type Change = NonNullable<PaySteps['changes']>['items'][number]

const n = formatNumber
const signed = (x: number) => (x > 0 ? `+${n(x)}` : n(x))
const percent = (rate: string) => `${formatDecimal(String(Number((Number(rate) * 100).toFixed(6))), 4)}%`

// basisText names where the values of a step come from; empty when no document is known.
// A remark the policy adds in brackets is for whoever keeps it.
const basisText = (t: TFunction, rules: Rule[], ...of: Rule['of'][]) =>
  [...new Set(rules.filter((r) => of.includes(r.of)).map((r) => (r.own ? t('hrm.steps.own_value') : r.basis?.replace(/ \(.*\)$/, ''))).filter(Boolean))].join('; ')

// PayStepsView tells how one employee's pay came about, a section for each stage of the computation and
// a line for each step, with the sum it stands for.
export function PayStepsView({ steps: p }: { steps: PaySteps }) {
  const { t } = useTranslation()
  const name = (code: string, given?: string | null) => given ?? t(`hrm.payroll.col.${code}`, { defaultValue: code })
  const a = p.amounts
  if (!p.known) {
    return (
      <Stack gap="md">
        <Notice tone="warning" title={t('hrm.steps.unknown')}>
          {t('hrm.steps.unknown_hint')}
        </Notice>
        <StepList label={t('hrm.steps.results')}>
          {p.columns.map((c) => (
            <Step key={`${c.class}:${c.code}`} label={c.class === 'employer' ? t('hrm.payroll.col.employer', { name: itemName(t, 'hrm.payroll.col', c) }) : itemName(t, 'hrm.payroll.col', c)} amount={itemAmount(a, c)} />
          ))}
          <Step label={t('hrm.payroll.col.net')} amount={a.net} strong />
        </StepList>
      </Stack>
    )
  }
  const x = p.tax
  const funds = p.funds.filter((f) => f.employee_rate !== null || (f.coverage && f.employer === 0))
  const employer = p.funds.filter((f) => f.employer_rate !== null)
  // Each row is rounded for reading; the gross rounds what they add up to.
  const rounded = a.gross - [...p.segments, ...p.overtime, ...p.others].reduce((s, x) => s + x.amount, 0)
  const parts = (s: PaySteps['segments'][number]) =>
    s.lines.length > 0 && t('hrm.steps.made_of', { parts: [t('hrm.steps.salary', { amount: n(s.salary) }), ...s.lines.map((l) => `${l.name} ${n(l.amount)}`)].join(', ') })
  return (
    <Stack gap="lg">
      {p.rounding === 'total' && <Text size="sm" tone="dimmed">{t('hrm.steps.rounded_in_total')}</Text>}
      {p.changes && p.changes.items.length > 0 && <Changes changes={p.changes} name={name} />}
      <Section title={t('hrm.payroll.band.income')}>
        <StepList label={t('hrm.payroll.band.income')}>
          {p.segments.map((s) => (
            <Step
              key={s.from}
              label={p.segments.length > 1 ? t('hrm.steps.days_from', { from: formatDate(s.from), to: formatDate(s.to) }) : t('hrm.payroll.col.earned')}
              amount={s.amount}
              how={[t('hrm.steps.days', { monthly: n(s.monthly), paid: formatDecimal(s.paid_days), standard: p.standard_days }), parts(s)]}
            />
          ))}
          {p.overtime.map((o, i) => (
            <Step
              // Two requests may be of one day.
              key={`${i} ${o.date}`}
              label={t(o.night ? 'hrm.steps.overtime_night' : 'hrm.steps.overtime', { date: formatDate(o.date), kind: t(`hrm.overtime.day_kind.${o.day_kind}`) })}
              amount={o.amount}
              how={[t('hrm.steps.overtime_how', { monthly: n(o.monthly), standard: p.standard_days, day: formatDecimal(p.hours_per_day), hours: formatDecimal(o.hours), rate: percent(o.rate) }), o.exempt_hours !== o.hours && t('hrm.steps.exempt_hours', { exempt: formatDecimal(o.exempt_hours), hours: formatDecimal(o.hours) })]}
            />
          ))}
          {p.others.map((o) => (
            <Step
              key={o.code}
              label={name(o.code, o.name)}
              amount={o.amount}
              how={[
                o.days && t('hrm.steps.leave_how', { salary: n(o.salary ?? 0), standard: o.standard_days, days: formatDecimal(o.days) }),
                o.years && t(`hrm.steps.${o.kind === 'job_loss' ? 'job_loss' : 'severance'}_how`, { years: formatDecimal(o.years), average: formatDecimal(o.average ?? '0') }),
                ...(o.reasons ?? []).map((r) => t('hrm.steps.adjusted', { amount: signed(r.amount), month: formatMonthShort(r.source_period), reason: r.reason })),
              ]}
            />
          ))}
          {rounded !== 0 && <Step label={t('hrm.steps.rounded')} amount={rounded} />}
          <Step label={t('hrm.payroll.col.gross')} amount={a.gross} strong />
        </StepList>
      </Section>
      {funds.length > 0 && (
        <Section title={t('hrm.payroll.band.insurance')}>
          <StepList label={t('hrm.payroll.band.insurance')}>
            {funds.map((f) => (
              <Step
                key={f.element}
                label={f.name}
                amount={-f.employee}
                how={[
                  f.employee_rate && t('hrm.steps.rate_of', { base: n(f.paid_on), rate: percent(f.employee_rate) }),
                  f.cap !== null && t('hrm.steps.capped', { salary: n(f.salary), cap: n(f.cap) }),
                  f.coverage && coverageText(t, f.coverage),
                  f.employee_rate && basisText(t, f.basis, 'base', 'employee', 'price'),
                ]}
              />
            ))}
          </StepList>
        </Section>
      )}
      {x && <Tax tax={x} gross={a.gross} name={name} />}
      <Section title={t('hrm.payroll.col.net')}>
        <StepList label={t('hrm.payroll.col.net')}>
          <Step
            label={t('hrm.payroll.col.net')}
            amount={a.net}
            strong
            how={[t((x?.amount ?? 0) < 0 ? 'hrm.steps.net_refund' : 'hrm.steps.net_how', { gross: n(a.gross), insurance: n(p.funds.reduce((s, f) => s + f.employee, 0)), tax: n(Math.abs(x?.amount ?? 0)) })]}
          />
        </StepList>
      </Section>
      {employer.length > 0 && (
        <Section title={t('hrm.payroll.band.employer')}>
          <StepList label={t('hrm.payroll.band.employer')}>
            {employer.map((f) => (
              <Step key={f.element} label={f.name} amount={f.employer} how={[t('hrm.steps.rate_of', { base: n(f.paid_on), rate: percent(f.employer_rate!) }), f.coverage && coverageText(t, f.coverage), basisText(t, f.basis, 'employer', 'price')]} />
            ))}
            <Step label={t('hrm.payroll.col.cost')} amount={a.cost} strong />
          </StepList>
        </Section>
      )}
    </Stack>
  )
}

function Tax({ tax: x, gross, name }: { tax: NonNullable<PaySteps['tax']>; gross: number; name: (code: string, given?: string | null) => string }) {
  const { t } = useTranslation()
  const e = x.earlier
  const basis = basisText(t, x.basis, 'base', 'price')
  const taxed = x.coverage === null || x.coverage.coverage === 'covered'
  return (
    <Section title={t('hrm.payroll.band.tax')}>
      <StepList label={t('hrm.payroll.band.tax')}>
        <Step label={t('hrm.payroll.col.gross')} amount={gross} />
        {x.exempt.map((i) => (
          <Step key={i.code} label={t('hrm.steps.exempt', { name: i.code === 'benefits' ? t('hrm.steps.benefits') : name(i.code, i.name) })} amount={-i.amount} />
        ))}
        {x.insurance !== 0 && <Step label={t('hrm.payroll.band.insurance')} amount={-x.insurance} />}
        {e && <Step label={t('hrm.steps.earlier')} amount={e.income - e.insurance} how={[t('hrm.steps.earlier_how', { income: n(e.income), insurance: n(e.insurance) })]} />}
        {x.deductions.map((d) => (
          <Step
            key={d.per}
            label={t(d.per === 'dependents' ? 'hrm.payroll.col.dependent_deduction' : 'hrm.payroll.col.personal_deduction')}
            amount={-d.amount}
            how={[d.per === 'dependents' && t('hrm.steps.dependents_how', { count: Math.round(d.amount / d.each), each: n(d.each) })]}
          />
        ))}
        {x.elsewhere.map((per) => (
          <Step key={per} label={t(`hrm.steps.elsewhere.${per}`)} />
        ))}
        {taxed && <Step label={t('hrm.payroll.col.taxable')} amount={x.base} strong />}
        {x.reason_withheld && <Step label={t('hrm.steps.reason_withheld')} />}
        {x.coverage && <Step label={coverageText(t, x.coverage)} />}
        {x.slices.map((s) => (
          <Step key={s.rate} label={t('hrm.steps.slice', { rate: percent(s.rate) })} amount={s.amount} how={[t('hrm.steps.rate_of', { base: n(s.on), rate: percent(s.rate) })]} />
        ))}
        {x.rate !== null && <Step label={x.reason ?? t('hrm.steps.flat')} amount={x.due} how={[t('hrm.steps.rate_of', { base: n(x.base), rate: percent(x.rate) })]} />}
        {e && <Step label={t('hrm.steps.withheld_before')} amount={-e.withheld} />}
        {x.carried !== 0 && <Step label={t('hrm.steps.carried')} amount={x.carried} />}
        {x.set_aside !== 0 && <Step label={t('hrm.steps.set_aside')} amount={x.set_aside} />}
        <Step label={x.name} amount={x.amount} strong how={[basis]} />
      </StepList>
    </Section>
  )
}

const moneyReasons = ['monthly', 'insured_on', 'cap', 'taxed_on', 'deduction', 'dependents', 'earlier']

function Changes({ changes: c, name }: { changes: NonNullable<PaySteps['changes']>; name: (code: string, given?: string | null) => string }) {
  const { t } = useTranslation()
  const value = (what: string, v: string) =>
    moneyReasons.includes(what)
      ? v.split(';').map((m) => n(Number(m))).join(t('hrm.steps.then'))
      : what === 'rate'
        ? percent(v || '0')
        : what === 'schedule'
          ? v ? percent(v) : t('hrm.steps.by_schedule')
          : what === 'coverage'
            ? t(`hrm.payroll.coverage.${v}`)
            : what === 'hours'
              ? formatDecimal(v)
              : v.split('/').map((d) => formatDecimal(d)).join('/')
  const why = (x: Change) => x.reasons.map((r) => t(`hrm.steps.change.${r.what}`, { was: value(r.what, r.was), now: value(r.what, r.now) }))
  return (
    <Section title={t('hrm.steps.changes', { month: formatMonthShort(c.month) })} description={t('hrm.steps.changes_hint')}>
      <StepList label={t('hrm.steps.changes', { month: formatMonthShort(c.month) })}>
        {c.items.map((x) => (
          <Step key={`${x.class}:${x.code}`} label={name(x.code, x.name)} amount={x.amount} signed how={why(x)} />
        ))}
        <Step label={t('hrm.payroll.col.net')} amount={c.net} signed strong />
      </StepList>
    </Section>
  )
}
