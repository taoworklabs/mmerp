import { Anchor } from '@mmerp/ui'
import { IconAddressBook, IconId, IconReceipt, IconShoppingCart } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api as coreApi, type PartnerPatch } from '@/shared/api/core'
import { api, unwrap, type Supplier, type SupplierPatch } from '@/shared/api/purchase'
import { useInvalidateRecord } from '@/shared/area'
import { useCan } from '@/shared/auth/me'
import { defineFields, kinds, LatestList, type Facts, type FieldGroup, type RecordSection } from '@/shared/detail'
import { formatNumber } from '@/shared/i18n'
import { canEditPartner, useIdentityFields } from '@/shared/master'
import { MissingValue } from '@/shared/ui/MissingValue'
import { useSupplierOrders } from '../hooks/usePurchase'
import { partnerType, supplierDocType } from '../keys'
import { useOrderColumns } from './docColumns'
import { SupplierStatus } from './SupplierStatus'

// SupplierEdit is the supplier as its page edits it: the identity, which is the partner's and saved
// on the partner, and the supplier role's own fields.
export type SupplierEdit = PartnerPatch & SupplierPatch

const f = defineFields<SupplierEdit>()

function editModel(s: Supplier): SupplierEdit {
  const p = s.partner
  return {
    name: p.name,
    tax_code: p.tax_code ?? null,
    address: p.address ?? null,
    phone: p.phone ?? null,
    email: p.email ?? null,
    contact_name: p.contact_name ?? null,
    payment_terms: s.payment_terms ?? null,
    org_unit_id: s.org_unit_id,
    active: s.active,
  }
}

// useSupplierOverview is the supplier page's adapter. The identity is the partner's: only who may
// edit both the supplier and the partner edits it, and it is saved on the partner at the partner's
// version; the role's fields on the supplier at the supplier's.
export function useSupplierOverview(s: Supplier) {
  const { t } = useTranslation()
  const invalidate = useInvalidateRecord()
  const canSeePartner = useCan('partner.view')
  const role = s.allowed_actions.includes('edit') ? 'editable' : 'readonly'
  const identity = role === 'editable' && canEditPartner({ allowed_actions: s.partner_actions }) ? 'editable' : 'readonly'
  const refresh = () => invalidate(supplierDocType, s.id)
  const ident = useIdentityFields(identity, t('purchase.supplier.name'))

  async function save(patch: Partial<SupplierEdit>) {
    // One field at a time: either the role's or the identity's.
    const { payment_terms, org_unit_id, active, ...partner } = patch
    if (Object.keys(partner).length > 0) {
      await unwrap(coreApi.PATCH('/partners/{id}', { params: { path: { id: s.partner_id } }, body: { ...partner, version: s.partner_version } }))
      await invalidate(partnerType, s.partner_id)
    } else {
      await unwrap(api.PATCH('/purchase/suppliers/{id}', { params: { path: { id: s.id } }, body: { payment_terms, org_unit_id, active, version: s.version } }))
    }
    await refresh()
  }

  const groups: FieldGroup<SupplierEdit>[] = [
    {
      key: 'general',
      title: t('purchase.supplier.section.general'),
      icon: IconId,
      column: 'start',
      fields: [
        ident.name,
        f.derived('code', { label: t('purchase.supplier.code'), value: s.code }),
        f.derived('partner', {
          label: t('purchase.supplier.partner'),
          value: canSeePartner ? <Anchor render={<Link to={`/sales/partners/${s.partner_id}`} />}>{s.partner_code}</Anchor> : s.partner_code,
        }),
        ident.tax_code,
      ],
    },
    { key: 'contact', title: t('shared.partner.contact'), icon: IconAddressBook, column: 'end', fields: ident.contact },
    {
      key: 'purchase',
      title: t('purchase.supplier.section.purchase'),
      icon: IconShoppingCart,
      column: 'start',
      fields: [
        f.field('org_unit_id', kinds.orgUnit({ product: 'purchase', permission: 'purchase.supplier.edit' }), {
          label: t('purchase.supplier.org_unit'),
          access: role,
          required: true,
          display: () => s.org_unit_name,
        }),
        f.field('active', kinds.flag({ on: t('purchase.supplier.status.active'), off: t('purchase.supplier.status.inactive') }), {
          label: t('purchase.supplier.status'),
          access: role,
          required: true,
          hint: t('purchase.supplier.status_hint'),
          display: (v) => <SupplierStatus active={v} />,
        }),
        f.field('payment_terms', kinds.textarea({ maxLength: 1000 }), {
          label: t('purchase.supplier.payment_terms'),
          access: role,
          hint: t('purchase.supplier.payment_terms_hint'),
          wide: true,
        }),
      ],
    },
  ]
  return { model: editModel(s), save, reload: refresh, groups }
}

// useSupplierFacts is the supplier's key facts under the page title: who to talk to, the default
// terms, and how many orders they have. A list the user may not read is left out.
export function useSupplierFacts(s: Supplier): Facts {
  const { t } = useTranslation()
  const orders = useSupplierOrders(s.id)
  const facts: [string, ReactNode][] = [
    [t('purchase.supplier.contact_name'), s.partner.contact_name || <MissingValue label={t('purchase.supplier.contact_name')} />],
    [t('purchase.supplier.payment_terms'), s.payment_terms || <MissingValue label={t('purchase.supplier.payment_terms')} />],
  ]
  if (!orders.isError) facts.push([t('purchase.orders.title'), orders.isPending ? '…' : formatNumber(orders.data?.total ?? 0)])
  return facts as Facts
}

// useSupplierSections: the supplier's latest orders, newest first, each opening its page; none
// when the user may not read orders.
export function useSupplierSections(s: Supplier): RecordSection[] {
  const { t } = useTranslation()
  const list = useSupplierOrders(s.id)
  const columns = useOrderColumns({ supplier: false })
  if (list.isError) return []
  const count = list.data?.total
  return [
    {
      key: 'orders',
      title: count ? t('purchase.orders.title_count', { count }) : t('purchase.orders.title'),
      icon: IconReceipt,
      to: `/purchase/orders?supplier_id=${s.id}`,
      content: (
        <LatestList
          query={list}
          label={t('purchase.orders.title')}
          columns={columns}
          rowKey={(d) => d.id}
          href={(d) => `/purchase/orders/${d.id}`}
          empty={t('purchase.orders.empty')}
        />
      ),
    },
  ]
}
