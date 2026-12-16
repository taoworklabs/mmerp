import { useTranslation } from 'react-i18next'
import type { PartnerPatch } from '@/shared/api/core'
import { defineFields, kinds, type Access } from '@/shared/detail'

const f = defineFields<PartnerPatch>()

// canEditPartner: whether the identity may be changed, from the partner's own actions.
export const canEditPartner = (p?: { allowed_actions: string[] }) => !!p?.allowed_actions.includes('edit')

// useIdentityFields are a partner's identity fields, on the partner's page and on the page of a
// role over it (a customer), which names the partner its own way.
export function useIdentityFields(access: Access, nameLabel?: string) {
  const { t } = useTranslation()
  return {
    name: f.field('name', kinds.text({ maxLength: 300 }), { label: nameLabel ?? t('shared.partner.name'), access, required: true }),
    tax_code: f.field('tax_code', kinds.text({ maxLength: 20 }), { label: t('shared.partner.tax_code'), access }),
    contact: [
      f.field('contact_name', kinds.text({ maxLength: 200 }), { label: t('shared.partner.contact_name'), access }),
      f.field('phone', kinds.phone(), { label: t('shared.partner.phone'), access }),
      f.field('email', kinds.email(), { label: t('shared.partner.email'), access }),
      f.field('address', kinds.textarea({ maxLength: 500 }), { label: t('shared.partner.address'), access, wide: true }),
    ],
  }
}
