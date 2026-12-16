import { IconAddressBook, IconId } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { api as coreApi, type Partner, type PartnerPatch } from '@/shared/api/core'
import { unwrap } from '@/shared/api/sales'
import { useInvalidateRecord } from '@/shared/area'
import { defineFields, DetailView, FieldEditProvider, FieldGroups, type FieldGroup } from '@/shared/detail'
import { canEditPartner, PartnerRoles, useIdentityFields, usePartner } from '@/shared/master'
import { PersonAvatar } from '@/shared/ui/avatar'
import { loaded } from '@/shared/ui/loaded'
import { partnerType } from '../keys'

// PartnerPage: a partner's identity, and beside it the customers and suppliers it is in the units
// the user may see, its own files and its activity. It has no tabs.
export function PartnerPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const partner = usePartner(id)
  const state = loaded(partner, t, { to: '/sales/customers', label: t('sales.customers.back') })
  if (!state.ok) return state.fallback
  // Keyed, so the drafts of one partner never carry over to the next.
  return <PartnerView key={state.data.id} partner={state.data} />
}

function PartnerView({ partner: p }: { partner: Partner }) {
  const { t } = useTranslation()
  const overview = usePartnerOverview(p)
  return (
    <FieldEditProvider model={overview.model} save={overview.save} reload={overview.reload}>
      <DetailView
        title={p.name}
        breadcrumbs={[{ label: t('sales.customers.title'), to: '/sales/customers' }]}
        leading={<PersonAvatar name={p.name} size="lg" />}
        subtitle={[p.code, p.tax_code].filter(Boolean).join(' · ')}
        contact={{ phone: p.phone, email: p.email }}
        layout="context"
        overview={<FieldGroups groups={overview.groups} />}
        aside={<PartnerRoles partner={p.id} title={t('shared.partner.roles')} />}
        attachments={{ docType: partnerType, id: p.id }}
        activity={{ docType: partnerType, id: p.id }}
      />
    </FieldEditProvider>
  )
}

const f = defineFields<PartnerPatch>()

function editModel(p: Partner): PartnerPatch {
  return { name: p.name, tax_code: p.tax_code ?? null, address: p.address ?? null, phone: p.phone ?? null, email: p.email ?? null, contact_name: p.contact_name ?? null }
}

// usePartnerOverview is the partner page's adapter: the identity, edited by who may edit the
// partner and saved at the version the page shows.
function usePartnerOverview(p: Partner) {
  const { t } = useTranslation()
  const invalidate = useInvalidateRecord()
  const ident = useIdentityFields(canEditPartner(p) ? 'editable' : 'readonly')
  const refresh = () => invalidate(partnerType, p.id)
  async function save(patch: Partial<PartnerPatch>) {
    await unwrap(coreApi.PATCH('/partners/{id}', { params: { path: { id: p.id } }, body: { ...patch, version: p.version } }))
    await refresh()
  }
  const groups: FieldGroup<PartnerPatch>[] = [
    {
      key: 'identity',
      title: t('sales.partner.identity'),
      icon: IconId,
      fields: [ident.name, f.derived('code', { label: t('shared.partner.code'), value: p.code }), ident.tax_code],
    },
    { key: 'contact', title: t('shared.partner.contact'), icon: IconAddressBook, fields: ident.contact },
  ]
  return { model: editModel(p), save, reload: refresh, groups }
}
