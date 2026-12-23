import { useTranslation } from 'react-i18next'
import type { PolicyValue } from '@/shared/api/hrm'
import { StatusBadge } from '@/shared/ui/StatusBadge'

// PolicySource says where a value comes from; only what departs from the bundle stands out.
export function PolicySource({ source }: { source: PolicyValue['source'] }) {
  const { t } = useTranslation()
  const text = t(`hrm.policy.source.${source}`)
  if (source === 'bundle') return text
  return <StatusBadge tone={source === 'own' ? 'info' : 'warning'}>{text}</StatusBadge>
}
