import type { User } from '@/shared/api/core'
import type { Job } from '@/shared/jobs'
import type { StateData } from '@/shared/ui/value'
import { defineEntity, defineState } from '@/shared/value'

// A user another record names is their name alone.
export const user = defineEntity({ identity: 'name-only' })
// In the list of users each leads with their avatar, on one line; their login has its own column.
export const listedUser = defineEntity({ identity: 'name-first', nature: 'person' })

type UserState = 'root' | 'locked'
export const userState = defineState<UserState>({
  root: { label: 'core.user.root', tone: 'info' },
  locked: { label: 'core.user.locked', tone: 'danger' },
})
// userStateOf is what sets an account apart; most have nothing to say.
export function userStateOf(u: Pick<User, 'root' | 'locked'>): StateData<UserState> | null {
  if (u.locked) return { state: 'locked' }
  return u.root ? { state: 'root' } : null
}

// The strings below are in meta: their pages live at the root, outside the admin screens.
export const sessionState = defineState<'current'>({ current: { label: 'core.sessions.this_device', tone: 'info' } })
export const delegationState = defineState<'active' | 'upcoming'>({
  active: { label: 'core.delegations.active', tone: 'success' },
  upcoming: { label: 'core.delegations.upcoming', tone: 'info' },
})
export const jobState = defineState<Job['state']>({
  queued: { label: 'core.jobs.state.queued', tone: 'neutral' },
  running: { label: 'core.jobs.state.running', tone: 'info' },
  retrying: { label: 'core.jobs.state.retrying', tone: 'warning' },
  completed: { label: 'core.jobs.state.completed', tone: 'success' },
  // Not tried again: whoever started it has to look, so it stands out.
  failed: { label: 'core.jobs.state.failed', tone: 'danger', waits: true, mine: 'core.jobs.state.failed' },
})
