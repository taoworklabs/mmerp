import { IconCircleCheck, IconCircleOff, type Icon } from '@tabler/icons-react'
import { useEffect, useRef, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import type { ConfirmOptions } from '@/shared/ui/confirm'
import { MenuAction } from '@/shared/ui/MenuAction'
import { notifyUndo } from '@/shared/ui/notify'
import { useAction } from '@/shared/ui/useAction'

type Options = {
  active: boolean
  // Whether the user may change it (the record's edit action).
  allowed: boolean
  // Saves the status at the version the page shows, then refreshes the record.
  change: (active: boolean) => Promise<unknown>
  // Stopping that affects other documents asks first, naming what follows; `ask` may look up
  // how many documents are concerned (and must not fail: without the count, say it in general).
  // Without `ask` stopping touches nothing else: it applies at once and offers Undo.
  deactivate: { label: string; icon?: Icon; ask?: () => ConfirmOptions | Promise<ConfirmOptions>; done: string }
  // Starting again is reversible and low-impact: it applies at once and offers Undo.
  reactivate: { label: string; icon?: Icon; done: string }
}

// useStatusChange is a master record's status as the "…" menu changes it. Undo is a new write:
// the server checks the permission and the version again and audits it, as for any change.
// Render `item` in `more`, `dialog` once on the page, and `error` as the page's warning.
export function useStatusChange({ active, allowed, change, deactivate, reactivate }: Options): { item: ReactNode; dialog: ReactNode; error: string | null } {
  const { t } = useTranslation()
  const action = useAction()
  // Undo runs after the record was refreshed, so it writes at the version shown then.
  const latest = useRef(change)
  useEffect(() => {
    latest.current = change
  })
  // Each way back is the opposite write, made at the version shown by then.
  async function undoable(active: boolean, done: string) {
    if (await action.run(() => latest.current(active))) notifyUndo(done, t('shared.undo'), () => void action.run(() => latest.current(!active)))
  }
  async function stop() {
    if (!deactivate.ask) return undoable(false, deactivate.done)
    await action.run(() => latest.current(false), { confirm: await deactivate.ask(), success: deactivate.done })
  }
  const start = () => undoable(true, reactivate.done)
  const item =
    allowed &&
    (active ? (
      <MenuAction icon={deactivate.icon ?? IconCircleOff} danger onClick={() => void stop()}>
        {deactivate.label}
      </MenuAction>
    ) : (
      <MenuAction icon={reactivate.icon ?? IconCircleCheck} onClick={() => void start()}>
        {reactivate.label}
      </MenuAction>
    ))
  return { item, dialog: action.dialog, error: action.error }
}
