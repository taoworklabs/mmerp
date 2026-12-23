import { VisuallyHidden } from '@mmerp/ui'
import { IconAlertCircle, IconAlertTriangle } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'
import { DotLabel } from '../DotLabel'
import { StatusBadge } from '../StatusBadge'
import { stateView } from './state'
import type { Place, StateData, StateLook } from './types'
import classes from './value.module.css'

// StateValue is the state a record is in: a dot and its name in a table, a badge where someone must
// act or on the record's own page, and a badge of its own for what is wrong or due.
export function StateValue<S extends string>({ look, value, place }: { look: StateLook; value: StateData<S>; place: Place }) {
  const { t } = useTranslation()
  const { label, emphasis, mark, notice } = stateView(look, value, place)
  const name = t(label)
  const critical = value.notice?.severity === 'critical'
  const state =
    emphasis === 'badge' ? (
      <StatusBadge tone={mark.tone} icon={mark.icon}>
        {name}
      </StatusBadge>
    ) : emphasis === 'dot' ? (
      <DotLabel tone={mark.tone}>{name}</DotLabel>
    ) : (
      <VisuallyHidden>{name}</VisuallyHidden>
    )
  if (!notice) return state
  const badge = (
    <StatusBadge tone={notice.mark.tone} icon={notice.mark.icon ?? (critical ? IconAlertCircle : IconAlertTriangle)}>
      {notice.text}
    </StatusBadge>
  )
  return (
    <span className={classes.states}>
      {critical && badge}
      {state}
      {!critical && badge}
    </span>
  )
}
