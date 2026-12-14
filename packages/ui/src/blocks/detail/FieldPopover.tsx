import { useRef } from 'react'
import type * as React from 'react'
import { useMediaQuery } from '../../hooks/useMediaQuery.ts'
import { CloseIcon } from '../../internal/icons.tsx'
import { breakpoint, icon } from '../../tokens/tokens.ts'
import { ActionIcon } from '../../primitives/input/ActionIcon.tsx'
import { Drawer } from '../../primitives/overlay/Drawer.tsx'
import { Popover, type PopoverAnchor } from '../../primitives/overlay/Popover.tsx'
import styles from './FieldPopover.module.css'

// Why the editor closed: 'escape' (Esc, the close button) drops the draft, 'outside' (a click
// elsewhere, the sheet swiped away) keeps it for when the field is opened again.
export type FieldPopoverCloseReason = 'escape' | 'outside'

export interface FieldPopoverProps {
  open: boolean
  onClose(reason: FieldPopoverCloseReason): void
  // Enter in an input, or the submit button among the actions.
  onSubmit(): void
  // The FieldValue being edited.
  anchor: PopoverAnchor
  // What is edited, e.g. "Sửa điện thoại".
  title: React.ReactNode
  // The close button's accessible name.
  closeLabel: string
  // Where focus goes on close: the field's pencil.
  finalFocus?: React.RefObject<HTMLElement | null>
  // Wider for an editor of two inputs.
  width?: number
  // The inputs, then an error or a conflict.
  children: React.ReactNode
  // Cancel and a submit button, at the end.
  actions: React.ReactNode
}

// FieldPopover is the editor of one FieldValue: anchored just under it, over the page so nothing
// moves, Tab staying inside; a sheet at the bottom of the screen below 48em.
export function FieldPopover({ open, onClose, onSubmit, anchor, title, closeLabel, finalFocus, width = 360, children, actions }: FieldPopoverProps) {
  const phone = !useMediaQuery(`(min-width: ${breakpoint.sm})`, true)
  const form = useRef<HTMLFormElement>(null)
  // Into the input, not the close button before it, so typing starts at once.
  const first = () => form.current?.querySelector<HTMLElement>('input:not([type=hidden]), textarea, [role=combobox]') ?? true
  const body = (
    <form
      ref={form}
      className={styles.form}
      noValidate
      onSubmit={(e) => {
        e.preventDefault()
        onSubmit()
      }}
    >
      {children}
      <div className={styles.actions}>{actions}</div>
    </form>
  )
  if (phone)
    return (
      <Drawer open={open} onOpenChange={(next) => !next && onClose('outside')} position="bottom" title={title} closeLabel={closeLabel} finalFocus={finalFocus}>
        {body}
      </Drawer>
    )
  return (
    <Popover.Root
      open={open}
      modal="trap-focus"
      onOpenChange={(next, details) => !next && onClose(details.reason === 'escape-key' || details.reason === 'close-press' ? 'escape' : 'outside')}
    >
      <Popover.Popup anchor={anchor} side="bottom" align="start" width={width} initialFocus={first} finalFocus={finalFocus} className={styles.popup}>
        <div className={styles.titleRow}>
          <Popover.Title className={styles.title}>{title}</Popover.Title>
          <Popover.Close render={<ActionIcon variant="subtle" tone="neutral" size="xs" aria-label={closeLabel} />}>
            <CloseIcon size={icon.text.size} />
          </Popover.Close>
        </div>
        {body}
      </Popover.Popup>
    </Popover.Root>
  )
}
