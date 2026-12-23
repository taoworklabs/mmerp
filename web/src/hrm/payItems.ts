import type { TFunction } from 'i18next'
import type { PayColumn, PayItem } from '@/shared/api/hrm'

// What a payroll line, a department total and a payslip have in common.
export type Amounts = { items: PayItem[]; gross: number; net: number; cost: number }

const same = (a: { code: string; class: string }, b: { code: string; class: string }) => a.code === b.code && a.class === b.class

export const itemAmount = (a: Amounts, c: PayColumn) => a.items.find((i) => same(i, c))?.amount ?? 0

export function sumAmounts(columns: PayColumn[], rows: Amounts[]): Amounts {
  const of = (f: (a: Amounts) => number) => rows.reduce((n, r) => n + f(r), 0)
  return {
    items: columns.map((c) => ({ code: c.code, class: c.class, amount: of((r) => itemAmount(r, c)) })),
    gross: of((r) => r.gross),
    net: of((r) => r.net),
    cost: of((r) => r.cost),
  }
}

// A contribution or tax comes with its name; the app has its own words for the rest, under prefix.
export const itemName = (t: TFunction, prefix: string, c: PayColumn) => c.name ?? t(`${prefix}.${c.code}`)

// The allowance on leaving is shown only where someone gets one.
export const shown = (columns: PayColumn[], a: Amounts) => columns.filter((c) => c.code !== 'severance' || itemAmount(a, c) !== 0)
