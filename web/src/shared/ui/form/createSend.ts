import { createContext } from 'react'

// CreateSend lets a create page's footer offer "create and send" beside "create draft". The form
// itself only creates the draft; the page sends it afterwards when that button was the one pressed.
export type CreateSend = {
  label: string
  // Sending is the usual next step (a leave request), so it is the page's primary button.
  primary: boolean
  // The submit under way was started by the send button.
  sending: boolean
  // Called by the send button just before it submits the form.
  arm: () => void
  // Called at the start of every submit: only the one right after arm() sends, so Enter and Ctrl+S
  // always create a draft.
  begin: () => void
  // Called when a submit failed without a clear refusal, so the draft may exist after all.
  lost: () => void
}

export const CreateSendContext = createContext<CreateSend | null>(null)
