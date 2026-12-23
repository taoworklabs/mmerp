import type { UseQueryResult } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { useInvalidateRecord, useRecordLinks } from '@/shared/area'
import { notifySuccess } from '@/shared/ui/notify'

type Gate = Pick<UseQueryResult<string[]>, 'isPending' | 'isError' | 'data'>

// createGate says what a create page shows for the actions the API allows before a record exists.
export function createGate(actions: Gate | string[], action: string): 'pending' | 'error' | 'forbidden' | 'ok' {
  if (!Array.isArray(actions)) {
    if (actions.isPending) return 'pending'
    if (actions.isError || !actions.data) return 'error'
    actions = actions.data
  }
  return actions.includes(action) ? 'ok' : 'forbidden'
}

// useOpenCreated is what a create page does once the record exists: refresh it, say so, open it
// (at openAt, or the area's page for the record) in place of the form.
export function useOpenCreated(docType: string, created: string, openAt?: (id: number) => string) {
  const navigate = useNavigate()
  const invalidate = useInvalidateRecord()
  const link = useRecordLinks()
  // message replaces the created toast, null shows none; state goes to the record's page with the navigation.
  return async (id: number, opts?: { message?: string | null; state?: unknown }) => {
    await invalidate(docType, id)
    const message = opts?.message === undefined ? created : opts.message
    if (message !== null) notifySuccess(message)
    const to = openAt ? openAt(id) : link(docType, id)
    // The form is clean after a successful save, so leaving is not blocked.
    if (to) setTimeout(() => navigate(to, { replace: true, state: opts?.state }))
  }
}
