import { Tooltip as BaseTooltip } from '@base-ui/react/tooltip'
import type * as React from 'react'
import styles from './Tooltip.module.css'

export type TooltipSide = 'top' | 'bottom' | 'left' | 'right'

export interface TooltipProps {
  label: React.ReactNode
  side?: TooltipSide
  disabled?: boolean
  // Controlled: shown while open is true, e.g. an error shown while its field has focus.
  // onOpenChange still reports hover, so the owner can add it to its own reason to show.
  open?: boolean
  onOpenChange?(open: boolean): void
  children: React.ReactElement
}

export function Tooltip({ label, side = 'top', disabled, open, onOpenChange, children }: TooltipProps) {
  return (
    <BaseTooltip.Root disabled={disabled} open={open} onOpenChange={onOpenChange ? (next) => onOpenChange(next) : undefined}>
      <BaseTooltip.Trigger render={children} />
      <BaseTooltip.Portal>
        <BaseTooltip.Positioner side={side} sideOffset={6} className={styles.positioner}>
          {/* Base UI leaves tooltips visual-only; role="tooltip" is ours to add. */}
          <BaseTooltip.Popup role="tooltip" className={styles.popup}>
            {label}
          </BaseTooltip.Popup>
        </BaseTooltip.Positioner>
      </BaseTooltip.Portal>
    </BaseTooltip.Root>
  )
}
