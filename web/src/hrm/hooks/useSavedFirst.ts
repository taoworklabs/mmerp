import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useUnsaved } from '@/shared/ui/form'

// useSavedFirst refuses what reloads the payroll over unsaved edits; the message goes once they
// are saved or dropped.
export function useSavedFirst(onError: (e: string | null) => void) {
  const { t } = useTranslation()
  const unsaved = useUnsaved()
  const [refused, setRefused] = useState(false)
  useEffect(() => {
    if (!refused || unsaved) return
    setRefused(false)
    onError(null)
  }, [refused, unsaved, onError])
  return () => {
    if (!unsaved) return true
    setRefused(true)
    onError(t('hrm.payroll.save_first'))
    return false
  }
}
