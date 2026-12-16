import { IconAddressBook, IconId, IconShoppingCart, IconUsers } from '@tabler/icons-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api as coreApi, type PartnerPatch } from '@/shared/api/core'
import { api, unwrap, type NewSupplier, type Supplier, type SupplierPatch } from '@/shared/api/purchase'
import { useInvalidateRecord } from '@/shared/area'
import { defineFields, kinds, RecentRecords, useRecordForm, useStatusChange, type Access, type Facts, type FieldGroup } from '@/shared/detail'
import { DocumentStatus } from '@/shared/document'
import { formatDate, formatMoney, formatNumber } from '@/shared/i18n'
import { canEditPartner, PartnerLink, partnerOf, useIdentityFields, useNewPartnerRole } from '@/shared/master'
import { TabTable, type RecordTab } from '@/shared/ui/page'
import { openOrderCount, useSupplierOrders } from '../hooks/usePurchase'
import { orderDocType, partnerType, supplierDocType } from '../keys'
import { useOrderColumns } from './docColumns'

// SupplierEdit is the supplier as its pages edit it: the identity, which is the partner's and saved
// on the partner, the supplier role's own fields, and what only a new one asks: its code and the
// partner it is made over.
export type SupplierEdit = PartnerPatch & SupplierPatch & { code?: string | null; partner_id?: number | null }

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
  }
}

// A new supplier: nothing typed in; it trades from the start, stopped later from its page.
const blank: SupplierEdit = { code: null, partner_id: null, name: '', tax_code: null, address: null, phone: null, email: null, contact_name: null, payment_terms: null }

// newSupplierBody is what creating the supplier sends: its own fields over the partner picked or
// typed in. A code left empty takes the next of the suppliers' series.
export function newSupplierBody(v: SupplierEdit): NewSupplier {
  return { code: v.code ?? '', payment_terms: v.payment_terms ?? null, org_unit_id: v.org_unit_id!, active: true, ...partnerOf(v) }
}

type Ctx = {
  // Who may change the supplier's own fields, and its identity (the partner's).
  role: Access
  identity: Access
  // A new supplier's pick of an existing partner, first in its section.
  pick?: FieldGroup<SupplierEdit>['fields']
}

// useSupplierGroups is the supplier as its pages show it, the page of an existing one (s) and the
// page of a new one alike. Its status is changed from the page's menu, not as a field.
function useSupplierGroups(s: Supplier | undefined, { role, identity, pick = [] }: Ctx): FieldGroup<SupplierEdit>[] {
  const { t } = useTranslation()
  const ident = useIdentityFields(identity, t('purchase.supplier.name'))
  return [
    {
      key: 'general',
      title: t('purchase.supplier.section.general'),
      icon: IconId,
      fields: [
        ...pick,
        ident.name,
        // Given when the supplier is created (or taken from the series), never changed after.
        s
          ? f.derived('code', { label: t('purchase.supplier.code'), value: s.code })
          : f.field('code', kinds.text({ maxLength: 50 }), { label: t('purchase.supplier.code'), access: 'editable', hint: t('shared.form.code_hint') }),
        ident.tax_code,
      ],
    },
    { key: 'contact', title: t('shared.partner.contact'), icon: IconAddressBook, fields: ident.contact },
    {
      key: 'purchase',
      title: t('purchase.supplier.section.purchase'),
      icon: IconShoppingCart,
      fields: [
        f.field('org_unit_id', kinds.orgUnit({ product: 'purchase', permission: 'purchase.supplier.edit' }), {
          label: t('purchase.supplier.org_unit'),
          access: role,
          required: true,
          display: () => s?.org_unit_name,
        }),
        f.field('payment_terms', kinds.textarea({ maxLength: 1000 }), {
          label: t('purchase.supplier.payment_terms'),
          access: role,
          hint: t('purchase.supplier.payment_terms_hint'),
        }),
      ],
    },
    {
      key: 'relations',
      title: t('shared.partner.relations'),
      icon: IconUsers,
      fields: s ? [f.derived('partner', { label: t('purchase.supplier.partner'), value: <PartnerLink id={s.partner_id} code={s.partner_code} /> })] : [],
    },
  ]
}

// useSupplierOverview is the supplier page's adapter. The identity is the partner's: only who may
// edit both the supplier and the partner edits it, and it is saved on the partner at the partner's
// version; the role's fields on the supplier at the supplier's.
export function useSupplierOverview(s: Supplier) {
  const invalidate = useInvalidateRecord()
  const role = s.allowed_actions.includes('edit') ? 'editable' : 'readonly'
  const identity = role === 'editable' && canEditPartner({ allowed_actions: s.partner_actions }) ? 'editable' : 'readonly'
  const refresh = () => invalidate(supplierDocType, s.id)

  async function save(patch: Partial<SupplierEdit>) {
    // One field at a time: either the role's or the identity's.
    const { payment_terms, org_unit_id, ...partner } = patch
    if (Object.keys(partner).length > 0) {
      await unwrap(coreApi.PATCH('/partners/{id}', { params: { path: { id: s.partner_id } }, body: { ...partner, version: s.partner_version } }))
      await invalidate(partnerType, s.partner_id)
    } else {
      await unwrap(api.PATCH('/purchase/suppliers/{id}', { params: { path: { id: s.id } }, body: { payment_terms, org_unit_id, version: s.version } }))
    }
    await refresh()
  }

  const groups = useSupplierGroups(s, { role, identity })
  return { model: editModel(s), save, reload: refresh, groups }
}

// useSupplierStatus: stopping trade holds back the supplier's open orders, so it asks first,
// saying how many; trading again applies at once with Undo.
export function useSupplierStatus(s: Supplier) {
  const { t } = useTranslation()
  const invalidate = useInvalidateRecord()
  const name = s.partner.name
  return useStatusChange({
    active: s.active,
    allowed: s.allowed_actions.includes('edit'),
    change: async (active) => {
      await unwrap(api.PATCH('/purchase/suppliers/{id}', { params: { path: { id: s.id } }, body: { active, version: s.version } }))
      await invalidate(supplierDocType, s.id)
    },
    deactivate: {
      label: t('purchase.supplier.deactivate'),
      ask: async () => {
        const count = await openOrderCount(s.id).catch(() => 0)
        return {
          title: t('purchase.supplier.deactivate_title', { name }),
          message: count ? t('purchase.supplier.deactivate_open', { count }) : t('purchase.supplier.deactivate_none'),
          confirmLabel: t('purchase.supplier.deactivate'),
          danger: true,
        }
      },
      done: t('purchase.supplier.deactivated', { name }),
    },
    reactivate: { label: t('purchase.supplier.reactivate'), done: t('purchase.supplier.reactivated', { name }) },
  })
}

// useNewSupplierFields is the adapter of a new supplier's page: made over a partner picked, or
// over a new one with the identity typed in; a tax code another partner holds offers that one.
export function useNewSupplierFields() {
  const { t } = useTranslation()
  const form = useRecordForm(blank)
  const partner = useNewPartnerRole(form, {
    pick: t('purchase.supplier.existing_partner'),
    takenTitle: t('purchase.supplier.partner_taken_title'),
    taken: (p) => t('purchase.supplier.partner_taken', { name: p.name, code: p.code }),
    use: t('purchase.supplier.use_partner'),
  })
  const groups = useSupplierGroups(undefined, { role: 'editable', identity: partner.identity, pick: partner.pick })
  async function create(v: SupplierEdit) {
    try {
      return (await unwrap(api.POST('/purchase/suppliers', { body: newSupplierBody(v) }))).id
    } catch (err) {
      if (partner.refused(err)) return undefined
      throw err
    }
  }
  return { form, initial: blank, create, groups, notice: partner.notice, errorFields: { supplier_code_taken: 'code', partner_tax_code_taken: 'tax_code' } }
}

// useSupplierFacts: how many orders the supplier has; left out when the user may not read orders.
export function useSupplierFacts(s: Supplier): Facts {
  const { t } = useTranslation()
  const orders = useSupplierOrders(s.id)
  return orders.isError ? [] : [[t('purchase.orders.title'), orders.isPending ? '…' : formatNumber(orders.data?.total ?? 0)]]
}

// useSupplierTabs: the supplier's orders as a whole paged table; no tab when the user may not
// read orders.
export function useSupplierTabs(s: Supplier): RecordTab[] {
  const { t } = useTranslation()
  const first = useSupplierOrders(s.id)
  if (first.isError) return []
  const count = first.data?.total
  return [{ value: 'orders', label: count ? t('purchase.orders.title_count', { count }) : t('purchase.orders.title'), content: <SupplierOrders supplier={s.id} /> }]
}

function SupplierOrders({ supplier }: { supplier: number }) {
  const { t } = useTranslation()
  const [paging, setPaging] = useState({ page: 1, pageSize: 20 })
  const list = useSupplierOrders(supplier, paging)
  const columns = useOrderColumns({ supplier: false })
  return (
    <TabTable
      query={list}
      table={{ label: t('purchase.orders.title'), columns, rowKey: (d) => d.id, href: (d) => `/purchase/orders/${d.id}` }}
      empty={{ title: t('purchase.orders.empty') }}
      paging={{ ...paging, onPage: (page) => setPaging((p) => ({ ...p, page })), onPageSize: (pageSize) => setPaging({ page: 1, pageSize }) }}
    />
  )
}

// RecentOrders: the supplier's latest three orders in the aside.
export function RecentOrders({ supplier }: { supplier: number }) {
  const { t } = useTranslation()
  return (
    <RecentRecords
      title={t('purchase.supplier.recent_orders')}
      seeAll={{ to: `/purchase/orders?supplier_id=${supplier}` }}
      query={useSupplierOrders(supplier)}
      row={(d) => ({
        key: d.id,
        href: `/purchase/orders/${d.id}`,
        title: d.number,
        badge: <DocumentStatus docType={orderDocType} status={d.status} />,
        meta: formatDate(d.date),
        value: formatMoney(d.total),
      })}
    />
  )
}
