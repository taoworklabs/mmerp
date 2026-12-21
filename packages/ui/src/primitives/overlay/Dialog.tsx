import { Dialog as BaseDialog } from '@base-ui/react/dialog'
import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import { CloseIcon } from '../../internal/icons.tsx'
import { icon } from '../../tokens/tokens.ts'
import type { StyleVars } from '../../internal/style.ts'
import { ActionIcon } from '../input/ActionIcon.tsx'
import styles from './Dialog.module.css'

export type DialogSize = 'sm' | 'md' | 'lg' | 'xl'
type DialogFocusProp = React.ComponentProps<typeof BaseDialog.Popup>['initialFocus']

const sizeWidths: Record<DialogSize, number> = { sm: 380, md: 440, lg: 620, xl: 780 }

export interface DialogProps extends Omit<React.ComponentPropsWithRef<'div'>, 'children' | 'title'> {
  open?: boolean
  defaultOpen?: boolean
  onOpenChange?(open: boolean): void
  title: React.ReactNode
  size?: DialogSize | number
  closeLabel: string
  withCloseButton?: boolean
  // false keeps the dialog open on a click outside, e.g. while its form holds unsaved edits;
  // Escape and the close button still close it, being deliberate.
  closeOnClickOutside?: boolean
  // Where focus lands on open, e.g. the confirm button of a confirmation; default the first tabbable.
  initialFocus?: DialogFocusProp
  children: React.ReactNode
}

function DialogRoot({
  open,
  defaultOpen,
  onOpenChange,
  title,
  size = 'md',
  closeLabel,
  withCloseButton = true,
  closeOnClickOutside = true,
  initialFocus,
  className,
  style,
  children,
  ...props
}: DialogProps) {
  const width = typeof size === 'number' ? size : sizeWidths[size]
  const vars: StyleVars = { '--mmerp-dialog-width': `${width}px`, ...style }
  return (
    <BaseDialog.Root
      open={open}
      defaultOpen={defaultOpen}
      onOpenChange={onOpenChange}
      disablePointerDismissal={!closeOnClickOutside}
    >
      <BaseDialog.Portal>
        <BaseDialog.Backdrop className={styles.backdrop} />
        <BaseDialog.Popup data-mmerp-surface="overlay" initialFocus={initialFocus} className={cx(styles.popup, className)} style={vars} {...props}>
          <div className={styles.header}>
            <BaseDialog.Title className={styles.title}>{title}</BaseDialog.Title>
            {withCloseButton && (
              <BaseDialog.Close render={<ActionIcon variant="subtle" tone="neutral" aria-label={closeLabel} />}>
                <CloseIcon size={icon.button.size} />
              </BaseDialog.Close>
            )}
          </div>
          <div className={styles.body}>{children}</div>
        </BaseDialog.Popup>
      </BaseDialog.Portal>
    </BaseDialog.Root>
  )
}

// The dialog's buttons: the way out, then the primary, together at the right edge. Placed inside the
// body (within a form, if any) so a submit button still submits it.
function DialogActions({ className, ...props }: React.ComponentPropsWithRef<'div'>) {
  return <div className={cx(styles.actions, className)} {...props} />
}

export const Dialog = Object.assign(DialogRoot, { Actions: DialogActions })
