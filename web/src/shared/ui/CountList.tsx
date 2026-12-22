import { Skeleton, Text } from '@mmerp/ui'
import { IconChevronRight } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { LoadFailed } from './states'
import { icon } from './theme'
import classes from './CountList.module.css'

// CountList is a list of figures, a row each, every row opening the list it counts.
export function CountList({ label, children }: { label: string; children: ReactNode }) {
  return (
    <ul className={classes.list} aria-label={label}>
      {children}
    </ul>
  )
}

// CountRow: value undefined means loading. A failed count is no link: it says so and offers Retry.
export function CountRow({ label, value, to, onRetry }: { label: string; value: ReactNode; to: string; onRetry?: () => void }) {
  if (onRetry)
    return (
      <li className={classes.row}>
        <Text render={<span />}>{label}</Text>
        <LoadFailed onRetry={onRetry} />
      </li>
    )
  return (
    <li>
      <Link to={to} className={classes.row} aria-busy={value === undefined}>
        <Text render={<span />}>{label}</Text>
        <span className={classes.end}>
          {value === undefined ? (
            <Skeleton width={24} height={20} />
          ) : (
            <Text render={<span />} weight={600} className={classes.value}>
              {value}
            </Text>
          )}
          <IconChevronRight {...icon.text} className={classes.chevron} aria-hidden />
        </span>
      </Link>
    </li>
  )
}
