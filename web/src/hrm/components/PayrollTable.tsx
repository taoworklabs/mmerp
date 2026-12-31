import { Text } from '@mmerp/ui'
import { IconPrinter } from '@tabler/icons-react'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'
import type { PayColumn, Payroll, PayrollLine, PayrollTotal } from '@/shared/api/hrm'
import { formatDecimal } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { MenuAction } from '@/shared/ui/MenuAction'
import { amount, dong, figure } from '@/shared/value'
import { coverageText } from '../coverageText'
import { itemAmount, itemName, shown, sumAmounts, type Amounts } from '../payItems'

// A money column: an item of the payroll, or one of its results.
type Money = { key: string; header: string; band?: string; strong?: boolean; onCards?: boolean; value: (a: Amounts) => number }

// The money columns by band, so each band reads as one step of the computation: earnings,
// the employee's insurance, income tax, net pay, then what the employer pays on top.
// Department totals leave out what does not add up meaningfully across people.
function moneyOf(t: TFunction, columns: PayColumn[], totalsOnly: boolean): Money[] {
  const items = (band: string, ...classes: PayColumn['class'][]) =>
    classes.flatMap((k) =>
      columns
        .filter((c) => c.class === k)
        .map((c): Money => {
          const name = itemName(t, 'hrm.payroll.col', c)
          return {
            key: `${c.class}:${c.code}`,
            header: c.class === 'employer' ? t('hrm.payroll.col.employer', { name }) : name,
            band: t(`hrm.payroll.band.${band}`),
            onCards: c.class === 'tax',
            value: (a) => itemAmount(a, c),
          }
        }),
    )
  return [
    ...(totalsOnly ? [] : items('income', 'earning')),
    { key: 'gross', header: t('hrm.payroll.col.gross'), band: t('hrm.payroll.band.income'), onCards: true, value: (a) => a.gross },
    ...(totalsOnly ? items('insurance', 'contribution') : items('insurance', 'contribution_base', 'contribution')),
    ...(totalsOnly ? items('tax', 'tax') : items('tax', 'tax_base', 'tax')),
    { key: 'net', header: t('hrm.payroll.col.net'), strong: true, onCards: true, value: (a) => a.net },
    ...items('employer', 'employer'),
    { key: 'cost', header: t('hrm.payroll.col.cost'), band: t('hrm.payroll.band.employer'), strong: true, onCards: true, value: (a) => a.cost },
  ]
}

// Below 1024px the table becomes a list of cards, with only the main figures.
function moneyColumns<T extends Amounts>(money: Money[]): Column<T>[] {
  return money.map((m) => ({
    key: m.key,
    header: m.header,
    role: m.onCards ? 'meta' : 'hidden',
    kind: 'number',
    band: m.band,
    strong: m.strong,
    render: (r: T) => amount.render(dong(m.value(r)), 'cell'),
  }))
}

const attendance = (t: TFunction): Column<PayrollLine>[] => [
  { key: 'days', header: t('hrm.payroll.paid_days'), role: 'meta', kind: 'number', band: t('hrm.payroll.band.attendance'), render: (l) => (l.paid_days ? `${formatDecimal(l.paid_days)}/${l.standard_days}` : '') },
  {
    key: 'hours',
    header: t('hrm.payroll.overtime_hours'),
    role: 'hidden',
    kind: 'number',
    band: t('hrm.payroll.band.attendance'),
    // A total row has none.
    render: (l) => l.overtime_hours && figure.render({ value: l.overtime_hours }, 'cell'),
  },
]

// inOrder is the lines of a payroll as the table has them, by department.
export function inOrder(payroll: Payroll): PayrollLine[] {
  const names = new Map(payroll.totals.map((x) => [x.org_unit_id, x.org_unit_name]))
  return [...(payroll.lines ?? [])].sort((a, b) => (names.get(a.org_unit_id) ?? '').localeCompare(names.get(b.org_unit_id) ?? ''))
}

// PayrollTable shows each employee's pay grouped by department, with each department's total
// and the grand total; without the amounts of persons, only the department totals. With
// onPrint, each employee's row offers to print their payslip; opening a row explains it.
export function PayrollTable({ payroll, onOpen, onPrint }: { payroll: Payroll; onOpen: (employee: number) => void; onPrint?: (line: PayrollLine) => void }) {
  const { t } = useTranslation()
  const names = new Map(payroll.totals.map((x) => [x.org_unit_id, x.org_unit_name]))
  const sum = (rows: Amounts[]) => sumAmounts(payroll.columns, rows)
  const grand = sum(payroll.totals)

  if (!payroll.lines) {
    type Row = PayrollTotal & { key: string }
    const columns: Column<Row>[] = [
      { key: 'org_unit', header: t('hrm.payroll.org_unit'), role: 'title', render: (r) => r.org_unit_name },
      { key: 'employees', header: t('hrm.payroll.employees'), role: 'meta', kind: 'number', render: (r) => figure.render({ value: String(r.employees) }, 'cell') },
      ...moneyColumns<Row>(moneyOf(t, payroll.columns, true)),
    ]
    const rows = payroll.totals.map((x) => ({ ...x, key: String(x.org_unit_id) }))
    const employees = payroll.totals.reduce((n, x) => n + x.employees, 0)
    return (
      <DataTable
        label={t('hrm.payroll.totals')}
        columns={columns}
        rows={rows}
        rowKey={(r) => r.key}
        footer={{ ...grand, key: 'total', org_unit_id: 0, org_unit_name: t('hrm.payroll.grand_total'), employees }}
        maxHeight="70dvh"
      />
    )
  }

  const lines = inOrder(payroll)
  const total = (name: string, rows: Amounts[]): PayrollLine => ({
    ...sum(rows),
    employee_id: 0,
    employee_code: '',
    employee_name: name,
    org_unit_id: 0,
    standard_days: 0,
    paid_days: '',
    overtime_hours: '',
    warnings: [],
    coverage: [],
  })
  const columns: Column<PayrollLine>[] = [
    {
      key: 'employee',
      header: t('hrm.payroll.employee'),
      role: 'title',
      render: (l) =>
        l.employee_code ? (
          <>
            <Text render={<span />} size="xs" tone="dimmed">
              {l.employee_code}
            </Text>{' '}
            {l.employee_name}
          </>
        ) : (
          l.employee_name
        ),
    },
    // A separate payroll knows no attendance.
    ...(payroll.kind === 'separate' ? [] : attendance(t)),
    ...moneyColumns<PayrollLine>(moneyOf(t, shown(payroll.columns, grand), false)),
    // Why a contribution is zero or only a trial; only where someone has one.
    ...(lines.some((l) => l.coverage.length > 0)
      ? [{ key: 'coverage', header: t('hrm.payroll.coverage'), role: 'meta', render: (l) => l.coverage.map((c) => <div key={c.element}>{coverageText(t, c)}</div>) } satisfies Column<PayrollLine>]
      : []),
  ]
  return (
    <DataTable
      label={t('hrm.payroll.lines')}
      columns={columns}
      rows={lines}
      rowKey={(l) => l.employee_id}
      onRowClick={(l) => l.employee_id && onOpen(l.employee_id)}
      menu={
        onPrint &&
        ((l) =>
          l.employee_id ? (
            <MenuAction icon={IconPrinter} onClick={() => onPrint(l)}>
              {t('hrm.payroll.print_payslip')}
            </MenuAction>
          ) : null)
      }
      group={{ of: (l) => names.get(l.org_unit_id) ?? '', total: (rows) => total(t('hrm.payroll.group_total'), rows) }}
      footer={total(t('hrm.payroll.grand_total'), lines)}
      maxHeight="70dvh"
    />
  )
}
