import { Anchor, Group } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import type { Supplier } from '@/shared/api/purchase'
import { DetailView, FieldEditProvider, FieldGroups } from '@/shared/detail'
import { PersonAvatar } from '@/shared/ui/avatar'
import { loaded } from '@/shared/ui/loaded'
import { SupplierOrdersTab, useSupplierFacts, useSupplierOverview } from '../components/SupplierOverview'
import { SupplierStatus } from '../components/SupplierStatus'
import { useSupplier, useSupplierOrders } from '../hooks/usePurchase'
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
  const orders = useSupplierOrders(s.id)
  const count = orders.data?.total
  const p = s.partner
  return (
    <FieldEditProvider model={overview.model} save={overview.save} reload={overview.reload}>
      <DetailView
        title={p.name}
        breadcrumbs={[{ label: t('purchase.suppliers.title'), to: '/purchase/suppliers' }]}
        leading={<PersonAvatar name={p.name} size="lg" />}
        status={<SupplierStatus active={s.active} />}
        subtitle={
          <Group gap="xs" render={<span />}>
            {[s.code, s.org_unit_name].join(' · ')}
            {p.phone && <Anchor href={`tel:${p.phone.replace(/\s/g, '')}`}>{p.phone}</Anchor>}
            {p.email && <Anchor href={`mailto:${p.email}`}>{p.email}</Anchor>}
          </Group>
        }
        facts={facts}
        overview={<FieldGroups groups={overview.groups} />}
        // A list the user may not read has no tab.
        tabs={
          orders.isError
            ? []
            : [{ value: 'orders', label: count ? t('purchase.orders.title_count', { count }) : t('purchase.orders.title'), content: <SupplierOrdersTab supplier={s} /> }]
        }
        attachments={{ docType: supplierDocType, id: s.id }}
        activity={{ docType: supplierDocType, id: s.id }}
        activityDigest
        // The activity was a card beside the profile; its old links land on its tab.
        aliases={{ history: 'activity', discussion: 'activity' }}
      />
    </FieldEditProvider>
  )
}
