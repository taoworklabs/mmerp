import { Anchor } from '@mmerp/ui'
import { IconAddressBook, IconId, IconReceipt, IconShoppingCart } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api as coreApi, type PartnerPatch } from '@/shared/api/core'
import { api, unwrap, type NewSupplier, type Supplier, type SupplierPatch } from '@/shared/api/purchase'
import { useInvalidateRecord } from '@/shared/area'
import { useCan } from '@/shared/auth/me'
import { defineFields, kinds, LatestList, useRecordForm, type Access, type Facts, type FieldGroup, type RecordSection } from '@/shared/detail'
import { formatNumber } from '@/shared/i18n'
import { canEditPartner, partnerOf, useIdentityFields, useNewPartnerRole } from '@/shared/master'
import { MissingValue } from '@/shared/ui/MissingValue'
import { useSupplierOrders } from '../hooks/usePurchase'
import { partnerType, supplierDocType } from '../keys'
import { useOrderColumns } from './docColumns'
import { SupplierStatus } from './SupplierStatus'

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
    active: s.active,
  }
}

// A new supplier: nothing typed in, trading.
const blank: SupplierEdit = { code: null, partner_id: null, name: '', tax_code: null, address: null, phone: null, email: null, contact_name: null, payment_terms: null, active: true }

// newSupplierBody is what creating the supplier sends: its own fields over the partner picked or
// typed in. A code left empty takes the next of the suppliers' series.
export function newSupplierBody(v: SupplierEdit): NewSupplier {
  return { code: v.code ?? '', payment_terms: v.payment_terms ?? null, org_unit_id: v.org_unit_id!, active: v.active ?? true, ...partnerOf(v) }
}

type Ctx = {
  // Who may change the supplier's own fields, and its identity (the partner's).
  role: Access
  identity: Access
  // A new supplier's pick of an existing partner, first in its card.
  pick?: FieldGroup<SupplierEdit>['fields']
}

// useSupplierGroups is the supplier as its pages show it, the page of an existing one (s) and the
// page of a new one alike.
function useSupplierGroups(s: Supplier | undefined, { role, identity, pick = [] }: Ctx): FieldGroup<SupplierEdit>[] {
  const { t } = useTranslation()
  const canSeePartner = useCan('partner.view')
  const ident = useIdentityFields(identity, t('purchase.supplier.name'))
  return [
    {
      key: 'general',
      title: t('purchase.supplier.section.general'),
      icon: IconId,
      column: 'start',
      fields: [
        ...pick,
        ident.name,
        // Given when the supplier is created (or taken from the series), never changed after.
        s
          ? f.derived('code', { label: t('purchase.supplier.code'), value: s.code })
          : f.field('code', kinds.text({ maxLength: 50 }), { label: t('purchase.supplier.code'), access: 'editable', hint: t('shared.form.code_hint') }),
        ...(s
          ? [
              f.derived('partner', {
                label: t('purchase.supplier.partner'),
                value: canSeePartner ? <Anchor render={<Link to={`/sales/partners/${s.partner_id}`} />}>{s.partner_code}</Anchor> : s.partner_code,
              }),
            ]
          : []),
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
          display: () => s?.org_unit_name,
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
    const { payment_terms, org_unit_id, active, ...partner } = patch
    if (Object.keys(partner).length > 0) {
      await unwrap(coreApi.PATCH('/partners/{id}', { params: { path: { id: s.partner_id } }, body: { ...partner, version: s.partner_version } }))
      await invalidate(partnerType, s.partner_id)
    } else {
      await unwrap(api.PATCH('/purchase/suppliers/{id}', { params: { path: { id: s.id } }, body: { payment_terms, org_unit_id, active, version: s.version } }))
    }
    await refresh()
  }

  const groups = useSupplierGroups(s, { role, identity })
  return { model: editModel(s), save, reload: refresh, groups }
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
