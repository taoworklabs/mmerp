import { ApiError } from '@/shared/api/error'

// EditState is what the fields of one page are doing: at most one editor open, the drafts kept
// when an editor was left without saving, and each field's last outcome.
export type EditState = {
  open: string | null
  drafts: Record<string, unknown>
  // What each draft started from, to tell an edited draft from one only opened.
  starts: Record<string, unknown>
  errors: Record<string, string>
  // The field whose save met a newer version of the record.
  conflict: string | null
  saving: string | null
  // The field just saved, for "Đã lưu" beside it.
  saved: string | null
}

export type EditAction =
  | { type: 'open'; key: string; start: unknown }
  | { type: 'change'; key: string; value: unknown }
  // A click elsewhere: the editor closes, its draft stays for next time.
  | { type: 'leave' }
  // Esc or Huỷ: the draft goes too.
  | { type: 'cancel'; key: string }
  | { type: 'saving'; key: string }
  | { type: 'saved'; key: string; note: boolean }
  | { type: 'failed'; key: string; error: string }
  | { type: 'conflict'; key: string }
  // The newer version is loaded: the editor stays open on the draft, to be saved again on it.
  | { type: 'reloaded' }
  | { type: 'fade'; key: string }

export const initialEditState: EditState = { open: null, drafts: {}, starts: {}, errors: {}, conflict: null, saving: null, saved: null }

const without = <T>(m: Record<string, T>, key: string) => Object.fromEntries(Object.entries(m).filter(([k]) => k !== key))

export function editReducer(s: EditState, a: EditAction): EditState {
  switch (a.type) {
    case 'open':
      // Another field's editor closes; its draft is kept like after a click elsewhere.
      if (s.saving) return s
      if (a.key in s.drafts) return { ...s, open: a.key, conflict: null }
      return { ...s, open: a.key, drafts: { ...s.drafts, [a.key]: a.start }, starts: { ...s.starts, [a.key]: a.start }, conflict: null }
    case 'change':
      return { ...s, drafts: { ...s.drafts, [a.key]: a.value }, errors: without(s.errors, a.key) }
    case 'leave':
      return s.saving ? s : { ...s, open: null, conflict: null }
    case 'cancel':
      return { ...s, open: s.open === a.key ? null : s.open, drafts: without(s.drafts, a.key), starts: without(s.starts, a.key), errors: without(s.errors, a.key), conflict: null }
    case 'saving':
      return { ...s, saving: a.key, errors: without(s.errors, a.key), conflict: null }
    case 'saved':
      return { ...s, saving: null, open: s.open === a.key ? null : s.open, drafts: without(s.drafts, a.key), starts: without(s.starts, a.key), saved: a.note ? a.key : s.saved }
    case 'failed':
      return { ...s, saving: null, errors: { ...s.errors, [a.key]: a.error } }
    case 'conflict':
      return { ...s, saving: null, conflict: a.key }
    case 'reloaded':
      return { ...s, conflict: null }
    case 'fade':
      return s.saved === a.key ? { ...s, saved: null } : s
  }
}

// edited lists the fields whose draft differs from what it started from: what leaving would lose.
export function edited(s: EditState): string[] {
  return Object.keys(s.drafts).filter((k) => !unchanged(s.drafts[k], s.starts[k]))
}

// isConflict: the record changed since it was read (409 version_conflict, or 412 for a stale If-Match).
export function isConflict(err: unknown): boolean {
  return err instanceof ApiError && (err.code === 'version_conflict' || err.status === 412)
}

// unchanged compares a draft with the stored value, null and '' alike.
export function unchanged(draft: unknown, stored: unknown): boolean {
  const norm = (v: unknown) => (v === undefined || v === '' ? null : v)
  return JSON.stringify(norm(draft)) === JSON.stringify(norm(stored))
}

// lowerFirst puts a label inside a sentence ("Sửa điện thoại"), leaving an acronym ("Số CCCD" →
// "số CCCD", "CCCD" stays) as written.
export function lowerFirst(label: string): string {
  const first = label.split(/\s/, 1)[0] ?? ''
  if (first.length > 1 && first === first.toUpperCase()) return label
  return label.charAt(0).toLocaleLowerCase() + label.slice(1)
}
