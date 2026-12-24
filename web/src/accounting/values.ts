import type { PendingDoc, Rule, Start } from '@/shared/api/accounting'
import type { Column } from '@/shared/ui/DataTable'
import type { Maybe, MoneyData } from '@/shared/ui/value'
import { defineActive, defineEntity, defineState, dong } from '@/shared/value'

export const account = defineEntity({ identity: 'code-first' })
export const accountState = defineActive({ on: 'accounting.account.active', off: 'accounting.account.retired' })

type RuleState = 'set' | 'suggested' | 'unset'
export const ruleState = defineState<RuleState>({
  set: { label: 'accounting.rule.set', tone: 'success' },
  suggested: { label: 'accounting.rule.suggested', tone: 'info' },
  unset: { label: 'accounting.rule.unset', tone: 'neutral' },
})
// ruleStateOf: what the chart template suggests counts only until an account is chosen.
export const ruleStateOf = (r: Pick<Rule, 'account_id' | 'suggested'>): RuleState => (r.account_id ? 'set' : r.suggested ? 'suggested' : 'unset')

type StartState = 'fixed' | 'open' | 'unset'
export const startState = defineState<StartState>({
  fixed: { label: 'accounting.start.fixed', tone: 'success' },
  open: { label: 'accounting.start.open', tone: 'neutral' },
  unset: { label: 'accounting.start.unset', tone: 'neutral' },
})
export const startStateOf = (s: Pick<Start, 'fixed' | 'start_date'>): StartState => (s.fixed ? 'fixed' : s.start_date ? 'open' : 'unset')

export const pendingReason = defineState<PendingDoc['reason']>({
  queued: { label: 'accounting.pending.reason_queued', tone: 'info' },
  unmapped: { label: 'accounting.pending.reason_unmapped', tone: 'warning' },
  unbalanced: { label: 'accounting.pending.reason_unbalanced', tone: 'danger' },
  too_large: { label: 'accounting.pending.reason_too_large', tone: 'danger' },
})

// entrySide is one side of an entry's line. A line books on one side only: the other has no amount,
// which is not a zero.
export const entrySide = (amount: number): Maybe<MoneyData> => (amount === 0 ? null : dong(amount))

// balanceSide puts a balance (debit minus credit) on its side, the other having none; a balance of
// nothing is a zero on both.
export function balanceSide(balance: number, side: 'debit' | 'credit'): Maybe<MoneyData> {
  if (balance === 0) return dong(0)
  return balance > 0 === (side === 'debit') ? dong(Math.abs(balance)) : null
}

// blankOn leaves a column empty on the rows it says nothing of (a total, an opening balance), where a
// dash would read as a value missing.
export const blankOn = <T>(is: (row: T) => boolean, column: Column<T>): Column<T> => ({ ...column, render: (row) => (is(row) ? '' : column.render(row)) })
