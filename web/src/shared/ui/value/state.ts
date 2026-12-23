import type { Icon } from '@tabler/icons-react'
import type { StatusTone } from '../StatusBadge'
import type { Place, StateData, StateLook } from './types'

type Mark = { tone: StatusTone; icon?: Icon }

export type StateView = {
  // An i18n key: what the state is called, to who must act or to anyone.
  label: string
  // badge: stands out. dot: said quietly. heard: the notice says it all to the eye, so only read aloud.
  emphasis: 'badge' | 'dot' | 'heard'
  mark: Mark
  notice?: { text: string; mark: Mark }
}

// stateView settles three things one by one: the words, how much they stand out, and the notice. The
// notice is never dropped nor folded into an action, so what is critical shows whoever must act.
export function stateView<S extends string>(look: StateLook, { action, notice }: StateData<S>, place: Place): StateView {
  const mine = action === 'me' && look.waits === true
  const waiting = look.waits === true && action === undefined
  const standsOut = mine || waiting || place === 'detail'
  return {
    label: mine ? look.mine : look.label,
    emphasis: standsOut ? 'badge' : notice ? 'heard' : 'dot',
    mark: { tone: look.tone, icon: look.icon },
    notice: notice && { text: notice.text, mark: { tone: notice.severity === 'critical' ? 'danger' : 'warning', icon: notice.icon } },
  }
}
