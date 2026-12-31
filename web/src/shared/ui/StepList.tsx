import { Text } from '@mmerp/ui'
import type { ReactNode } from 'react'
import { formatNumber } from '@/shared/i18n'
import classes from './StepList.module.css'

// StepList is a computation read from top to bottom, a row for each step.
export function StepList({ label, children }: { label: string; children: ReactNode }) {
  return (
    <ul className={classes.list} aria-label={label}>
      {children}
    </ul>
  )
}

// Step is what a step comes to, with how under it: the sum it stands for, then where its values come
// from. strong is for a result the steps before it lead to, signed for a difference.
export function Step({ label, amount: given, strong, signed, how = [] }: { label: string; amount?: number; strong?: boolean; signed?: boolean; how?: (string | false | null | undefined)[] }) {
  // What takes off nothing is 0, not -0.
  const amount = given === undefined ? undefined : given || 0
  return (
    <li className={classes.step}>
      <Text render={<span />} size="sm" weight={strong ? 600 : undefined}>
        {label}
      </Text>
      {amount !== undefined && (
        <Text render={<span />} size="sm" weight={strong ? 600 : undefined} className={classes.amount}>
          {signed && amount > 0 ? `+${formatNumber(amount)}` : formatNumber(amount)}
        </Text>
      )}
      {how.filter(Boolean).map((h) => (
        <Text key={String(h)} size="xs" tone="dimmed" className={classes.how}>
          {h}
        </Text>
      ))}
    </li>
  )
}
