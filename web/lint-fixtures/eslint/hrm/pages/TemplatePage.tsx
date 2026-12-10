import { useTranslation } from 'react-i18next'
import { ListPage } from '@/shared/ui/page'

export function TemplatePage() {
  const { t } = useTranslation('hrm')
  return <ListPage title={t('title')} />
}
