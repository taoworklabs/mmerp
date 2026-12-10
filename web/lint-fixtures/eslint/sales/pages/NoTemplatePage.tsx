import { Stack, Text } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'

export function NoTemplatePage() {
  const { t } = useTranslation('sales')
  return (
    <Stack>
      <Text>{t('title')}</Text>
    </Stack>
  )
}
