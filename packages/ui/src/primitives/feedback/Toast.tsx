import { Toast as BaseToast } from '@base-ui/react/toast'
import type * as React from 'react'
import type { StyleVars } from '../../internal/style.ts'
import { toneColor, type Tone } from '../../internal/tone.ts'
import { ActionIcon } from '../input/ActionIcon.tsx'
import { Button } from '../input/Button.tsx'
import styles from './Toast.module.css'
import { AlertCircleIcon, AlertTriangleIcon, CircleCheckIcon, CloseIcon, InfoCircleIcon } from '../../internal/icons.tsx'
import { icon } from '../../tokens/tokens.ts'

type ToastTone = Extract<Tone, 'success' | 'danger' | 'info' | 'warning'>

const icons = { success: CircleCheckIcon, danger: AlertCircleIcon, info: InfoCircleIcon, warning: AlertTriangleIcon }

export interface ToastOptions {
  message: React.ReactNode
  tone?: ToastTone
  timeout?: number | null
  action?: { label: string; onClick(): void }
}

interface ToastData {
  tone: ToastTone
  action?: { label: string; onClick(): void }
}

// Module-level so callers outside React (mutation callbacks, non-component code) can show a toast;
// Toaster subscribes this same manager to a store once mounted.
const manager = BaseToast.createToastManager<ToastData>()

export const toast = {
  show(options: ToastOptions): string {
    const timeout = options.timeout === undefined ? 3000 : options.timeout === null ? 0 : options.timeout
    return manager.add({
      description: options.message,
      timeout,
      data: { tone: options.tone ?? 'info', action: options.action },
    })
  },
  close(id: string) {
    manager.close(id)
  },
}

export interface ToasterProps {
  closeLabel: string
}

function ToastList({ closeLabel }: { closeLabel: string }) {
  const { toasts, close } = BaseToast.useToastManager<ToastData>()
  return toasts.map((item) => {
    const tone = item.data?.tone ?? 'info'
    const action = item.data?.action
    const Icon = icons[tone]
    const vars: StyleVars = { '--mmerp-toast-icon': toneColor(tone, 'inherit') }
    return (
      <BaseToast.Root
        key={item.id}
        toast={item}
        role="status"
        aria-modal={undefined}
        swipeDirection="up"
        data-mmerp-surface="overlay"
        className={styles.root}
        style={vars}
      >
        <Icon size={icon.button.size} className={styles.icon} />
        <BaseToast.Description className={styles.description} />
        {action && (
          <Button
            variant="subtle"
            size="xs"
            onClick={() => {
              action.onClick()
              close(item.id)
            }}
          >
            {action.label}
          </Button>
        )}
        <ActionIcon variant="subtle" tone="neutral" size="xs" aria-label={closeLabel} onClick={() => close(item.id)}>
          <CloseIcon />
        </ActionIcon>
      </BaseToast.Root>
    )
  })
}

export function Toaster({ closeLabel }: ToasterProps) {
  return (
    <BaseToast.Provider toastManager={manager}>
      <BaseToast.Portal>
        <BaseToast.Viewport className={styles.viewport}>
          <ToastList closeLabel={closeLabel} />
        </BaseToast.Viewport>
      </BaseToast.Portal>
    </BaseToast.Provider>
  )
}
