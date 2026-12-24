import { FieldList, Stack, Text } from '@mmerp/ui'
import { IconPrinter } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { useParams, useSearchParams } from 'react-router'
import { api, unwrap, type PayColumn } from '@/shared/api/hrm'
import { formatDate, formatDecimal, formatMoney, formatMonth, formatMonthShort } from '@/shared/i18n'
import { ExportButton } from '@/shared/jobs'
import { loaded } from '@/shared/ui/loaded'
import { Page } from '@/shared/ui/page'
import { Section } from '@/shared/ui/Section'
import { coverageText } from '../coverageText'
import { hrmKeys } from '../keys'
import { itemAmount, itemName, shown } from '../payItems'

// PayslipPage shows one payslip with the sections of the printed one, and its PDF.
export function PayslipPage() {
  const { t } = useTranslation()
  const id = Number(useParams().payrollId)
  const employee = Number(useSearchParams()[0].get('employee')) || undefined
  const q = useQuery({ queryKey: hrmKeys.me.payslip(id, employee), queryFn: () => unwrap(api.GET('/hrm/me/payslips/{payroll_id}', { params: { path: { payroll_id: id }, query: { employee_id: employee } } })) })
  const list = { to: '/me/payslips', label: t('hrm.me.payslips.title') }
  const state = loaded(q, { to: list.to, label: t('hrm.me.payslips.back') })
  if (!state.ok) return state.fallback
  const s = state.data
  const a = s.amounts
  const p = (k: string) => t(`hrm.print.payslip.${k}`)
  const of = (...classes: PayColumn['class'][]) =>
    classes.flatMap((k) =>
      shown(s.columns, a)
        .filter((c) => c.class === k)
        .map((c) => [itemName(t, 'hrm.print.payslip', c), formatMoney(itemAmount(a, c))] as [string, string]),
    )
  return (
    <Page
      centered
      withBack
      title={t('hrm.me.payslip.title', { month: formatMonthShort(s.period_start.slice(0, 7)) })}
      breadcrumbs={[list]}
      description={`${s.employer_name} · ${t('hrm.print.payslip.payroll', { number: s.number })}`}
      actions={<ExportButton kind="printing.hrm.payslip" params={{ id, parts: [s.employee_id] }} label={t('hrm.me.payslips.print')} icon={IconPrinter} />}
    >
      <Stack gap="lg">
        <Section>
          <FieldList
            rows={[
              [p('pay_date'), formatDate(s.pay_date)],
              [p('paid_days'), t('hrm.print.payslip.days_of', { paid: formatDecimal(s.paid_days), standard: s.standard_days })],
              [p('overtime_hours'), formatDecimal(s.overtime_hours)],
            ]}
          />
        </Section>
        <Section title={p('income')}>
          <FieldList rows={[...of('earning'), [p('gross'), formatMoney(a.gross)]]} />
        </Section>
        <Section title={p('deductions')}>
          <FieldList rows={[...of('contribution', 'tax'), [p('total_deductions'), formatMoney(a.gross - a.net)]]} />
        </Section>
        <Section title={p('tax')}>
          <FieldList rows={of('contribution_base', 'tax_base')} />
        </Section>
        {s.coverage.length > 0 && (
          <Section title={t('hrm.payroll.coverage')}>
            {s.coverage.map((c) => (
              <Text key={c.element}>{coverageText(t, c)}</Text>
            ))}
          </Section>
        )}
        {s.adjustments.length > 0 && (
          <Section title={p('adjustments')}>
            <FieldList rows={s.adjustments.map((x) => [formatMonth(x.source_period), `${formatMoney(x.amount)} · ${x.reason}`])} />
          </Section>
        )}
        <Section title={p('net')}>
          <FieldList rows={[[p('net'), formatMoney(a.net)]]} />
        </Section>
      </Stack>
    </Page>
  )
}
