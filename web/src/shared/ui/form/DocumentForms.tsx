import { FieldValue, Text } from '@mmerp/ui'
import { createContext, use, type ReactNode } from 'react'
import classes from './Form.module.css'

const Context = createContext(false)

// DocumentForms marks the forms of a document's pages, which read like a record's values: each
// section's title over its fields, and a read-only field as its value in text, never a greyed box.
export function DocumentForms({ children }: { children: ReactNode }) {
  return <Context value>{children}</Context>
}

export const useDocumentForms = () => use(Context)

// ReadValue is a read-only field on a document's page: its label over its value, "—" when empty,
// and under it an error the server gave the field (a day count that no longer holds).
export function ReadValue({ id, label, error, children }: { id?: string; label: string; error?: string; children: ReactNode }) {
  const empty = children === null || children === undefined || children === ''
  // Focusable while it has an error, so a failed save can step to it like to an input.
  return (
    <div id={id} tabIndex={error ? -1 : undefined}>
      <dl className={classes.read}>
        <FieldValue label={label} empty={empty}>
          {empty ? '—' : children}
        </FieldValue>
      </dl>
      {error && (
        <Text size="xs" tone="danger" role="alert">
          {error}
        </Text>
      )}
    </div>
  )
}
