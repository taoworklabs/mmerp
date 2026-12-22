import { Toaster } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'

// Toasts sit top centre, under the header, clear of a document's action bar at the bottom.
export function Toasts() {
  const { t } = useTranslation()
  return <Toaster closeLabel={t('shared.toast.close')} />
}
