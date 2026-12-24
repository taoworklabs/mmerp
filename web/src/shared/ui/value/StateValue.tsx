import { VisuallyHidden } from '@mmerp/ui'
import { IconAlertCircle, IconAlertTriangle } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'
import { StatusLozenge } from '../StatusLozenge'
import { stateView } from './state'
import type { Place, StateData, StateLook } from './types'
import classes from './value.module.css'

// StateValue is the state a record is in: the same lozenge in a table and on the record's own
// page, and a lozenge of its own for what is wrong or due.
export function StateValue<S extends string>({ look, value, place }: { look: StateLook; value: StateData<S>; place: Place }) {
  const { t } = useTranslation()
  const { label, heard, mark, notice } = stateView(look, value, place)
  const name = t(label)
  const critical = value.notice?.severity === 'critical'
  const state =
    heard ? (
      <VisuallyHidden>{name}</VisuallyHidden>
    ) : (
      <StatusLozenge tone={mark.tone} icon={mark.icon}>
        {name}
      </StatusLozenge>
    )
  if (!notice) return state
  const warned = (
    <StatusLozenge tone={notice.mark.tone} icon={notice.mark.icon ?? (critical ? IconAlertCircle : IconAlertTriangle)}>
      {notice.text}
    </StatusLozenge>
  )
  return (
    <span className={classes.states}>
      {critical && warned}
      {state}
      {!critical && warned}
    </span>
  )
}
