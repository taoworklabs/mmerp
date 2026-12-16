import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import type { Supplier } from '@/shared/api/purchase'
import { DetailView, FieldEditProvider, FieldGroups } from '@/shared/detail'
import { PartnerRoles } from '@/shared/master'
import { PersonAvatar } from '@/shared/ui/avatar'
import { loaded } from '@/shared/ui/loaded'
import { ErrorState } from '@/shared/ui/states'
import { RecentOrders, useSupplierFacts, useSupplierOverview, useSupplierStatus, useSupplierTabs } from '../components/SupplierOverview'
import { SupplierStatus } from '../components/SupplierStatus'
import { useSupplier } from '../hooks/usePurchase'
import { supplierDocType } from '../keys'

export function SupplierPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const supplier = useSupplier(id)
  const state = loaded(supplier, t, { to: '/purchase/suppliers', label: t('purchase.suppliers.back') })
  if (!state.ok) return state.fallback
  // Keyed, so the drafts of one supplier never carry over to the next.
  return <SupplierView key={state.data.id} supplier={state.data} />
}

function SupplierView({ supplier: s }: { supplier: Supplier }) {
  const { t } = useTranslation()
  const overview = useSupplierOverview(s)
  const facts = useSupplierFacts(s)
  const tabs = useSupplierTabs(s)
  const status = useSupplierStatus(s)
  const p = s.partner
  return (
    <FieldEditProvider model={overview.model} save={overview.save} reload={overview.reload}>
      <DetailView
        title={p.name}
        breadcrumbs={[{ label: t('purchase.suppliers.title'), to: '/purchase/suppliers' }]}
        leading={<PersonAvatar name={p.name} size="lg" />}
        status={<SupplierStatus active={s.active} />}
        subtitle={[s.code, s.org_unit_name].join(' · ')}
        contact={{ phone: p.phone, email: p.email }}
        warning={status.error && <ErrorState message={status.error} />}
        facts={facts}
        more={status.item}
        layout="context"
        overview={<FieldGroups groups={overview.groups} keys={['general', 'contact', 'purchase']} />}
        aside={
          <>
            <FieldGroups groups={overview.groups} keys={['relations']} />
            <PartnerRoles partner={s.partner_id} title={t('shared.partner.other_roles')} except={{ type: supplierDocType, id: s.id }} />
            <RecentOrders supplier={s.id} />
          </>
        }
        tabs={tabs}
        attachments={{ docType: supplierDocType, id: s.id }}
        activity={{ docType: supplierDocType, id: s.id }}
      >
        {status.dialog}
      </DetailView>
    </FieldEditProvider>
  )
}
