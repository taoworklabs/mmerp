import type { Icon } from '@tabler/icons-react'
import type { StatusTone } from '../StatusLozenge'
import type { Place, StateData, StateLook } from './types'

type Mark = { tone: StatusTone; icon?: Icon }

export type StateView = {
  // An i18n key: what the state is called, to who must act or to anyone.
  label: string
  // The notice says it all to the eye, so the state is only read aloud.
  heard: boolean
  mark: Mark
  notice?: { text: string; mark: Mark }
}

// stateView settles the words and the notice one by one; the look is the same everywhere. The
// notice is never dropped nor folded into an action, so what is critical shows whoever must act.
export function stateView<S extends string>(look: StateLook, { action, notice }: StateData<S>, place: Place): StateView {
  const mine = action === 'me' ? look.mine : undefined
  return {
    label: mine ?? look.label,
    heard: !!notice && !mine && place !== 'detail',
    mark: { tone: look.tone, icon: look.icon },
    notice: notice && { text: notice.text, mark: { tone: notice.severity === 'critical' ? 'danger' : 'warning', icon: notice.icon } },
  }
}
