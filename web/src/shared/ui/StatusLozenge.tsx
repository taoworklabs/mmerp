import { Lozenge, type Tone } from '@mmerp/ui'
import type { Icon } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { icon } from './theme'

// Tone of a catalog record's state; document states use DocumentStatus instead.
export type StatusTone = Extract<Tone, 'success' | 'neutral' | 'info' | 'warning' | 'danger'>

// StatusLozenge shows a state on a tint of its colour; the label always names the state, so colour is never the only signal.
// A span, since it also sits inside sentences (the activity feed's "moved to Pending").
export function StatusLozenge({ tone, icon: Glyph, children }: { tone: StatusTone; icon?: Icon; children: ReactNode }) {
  return (
    <Lozenge tone={tone}>
      {Glyph && <Glyph {...icon.text} aria-hidden />}
      {children}
    </Lozenge>
  )
}
