import { FieldList, FieldValue, Text } from '@mmerp/ui'
import { createContext, use, type ReactNode } from 'react'
import classes from './Form.module.css'

// 'form' on a document's page while it can be edited, 'locked' once it only reads.
const Context = createContext<'form' | 'locked' | null>(null)

// DocumentForms marks the forms of a document's pages, which read like a record's values: each
// section's title over its fields, and a read-only field as its value in text, never a greyed box.
// Locked, the whole form only reads: its values stand in one list, label left.
export function DocumentForms({ locked, children }: { locked?: boolean; children: ReactNode }) {
  return <Context value={locked ? 'locked' : 'form'}>{children}</Context>
}

export const useDocumentForms = () => use(Context) !== null
export const useLockedForm = () => use(Context) === 'locked'

// ReadValue is a read-only field on a document's page: its label over its value (beside it once the
// document is locked), "—" when empty, and under it an error the server gave the field (a day count
// that no longer holds).
export function ReadValue({ id, label, error, children }: { id?: string; label: string; error?: string; children: ReactNode }) {
  const locked = useLockedForm()
  const empty = children === null || children === undefined || children === ''
  const value = empty ? '—' : children
  // Focusable while it has an error, so a failed save can step to it like to an input.
  return (
    <div id={id} tabIndex={error ? -1 : undefined}>
      {locked ? (
        <FieldList className={classes.listed} rows={[[label, value]]} />
      ) : (
        <dl className={classes.read}>
          <FieldValue label={label} empty={empty}>
            {value}
          </FieldValue>
        </dl>
      )}
      {error && (
        <Text size="xs" tone="danger" role="alert">
          {error}
        </Text>
      )}
    </div>
  )
}
