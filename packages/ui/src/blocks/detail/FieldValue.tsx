import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import { PencilIcon } from '../../internal/icons.tsx'
import { ActionIcon } from '../../primitives/input/ActionIcon.tsx'
import type { FieldSpan } from './FieldGrid.tsx'
import styles from './FieldValue.module.css'

export interface FieldValueProps extends Omit<React.ComponentPropsWithRef<'div'>, 'children'> {
  label: string
  // The value as read; the caller gives the empty state its own text.
  children: React.ReactNode
  // Shown dimmed: nothing is stored.
  empty?: boolean
  // Columns of its FieldGrid it takes: two, or the whole row (an address).
  span?: FieldSpan
  // Makes the value editable: the pencil and a click on the value call it.
  onEdit?: () => void
  // The pencil's accessible name, e.g. "Sửa Điện thoại".
  editLabel?: string
  // Where focus returns when the editor closes.
  editRef?: React.Ref<HTMLButtonElement>
  // Its editor is open.
  active?: boolean
  // After the value, before the pencil: an action of its own (show a masked value).
  extra?: React.ReactNode
  // Beside the label: a short status, e.g. "Đã lưu" after a save.
  note?: React.ReactNode
}

// FieldValue is one label over its value in a FieldGrid. Editable, the value reads as text with a
// pencil after it; a click on either opens the editor, which the page shows in a FieldPopover
// anchored here. Nothing in the field moves when the editor opens or closes.
export function FieldValue({ label, children, empty, span, onEdit, editLabel, editRef, active, extra, note, className, ...props }: FieldValueProps) {
  return (
    <div
      className={cx(styles.root, className)}
      data-span={span}
      data-editable={onEdit ? '' : undefined}
      data-active={active ? '' : undefined}
      {...props}
    >
      <dt className={styles.label}>
        {label}
        {note && <span className={styles.note}>{note}</span>}
      </dt>
      <dd className={styles.row}>
        <span
          className={styles.value}
          data-empty={empty ? '' : undefined}
          // The pencil is the keyboard's way in; a click on the value is a shortcut for the mouse,
          // except on a link inside it (a phone number, a manager).
          onClick={onEdit && ((e) => !(e.target as Element).closest('a, button') && onEdit())}
        >
          {children}
        </span>
        {extra}
        {onEdit && (
          <ActionIcon ref={editRef} className={styles.pencil} variant="subtle" tone="neutral" size="xs" aria-label={editLabel ?? label} onClick={onEdit}>
            <PencilIcon />
          </ActionIcon>
        )}
      </dd>
    </div>
  )
}
