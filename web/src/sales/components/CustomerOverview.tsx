import { Anchor } from '@mmerp/ui'
import { IconAddressBook, IconBuildingStore, IconFileDollar, IconId, IconReceipt } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api as coreApi, type PartnerPatch } from '@/shared/api/core'
import { api, unwrap, type Customer, type CustomerPatch, type NewCustomer } from '@/shared/api/sales'
import { useInvalidateRecord } from '@/shared/area'
import { useCan } from '@/shared/auth/me'
import { defineFields, kinds, LatestList, useRecordForm, type Access, type Facts, type FieldGroup, type RecordSection } from '@/shared/detail'
import { formatNumber } from '@/shared/i18n'
import { canEditPartner, partnerOf, useIdentityFields, useNewPartnerRole } from '@/shared/master'
import { MissingValue } from '@/shared/ui/MissingValue'
import { useCustomerDocs } from '../hooks/useSales'
import { customerDocType, partnerType, pathOf, type Kind } from '../keys'
import { useDocColumns } from './docColumns'
import { CustomerStatus } from './CustomerStatus'

// CustomerEdit is the customer as its pages edit it: the identity, which is the partner's and saved
// on the partner, the customer role's own fields, and what only a new one asks: its code and the
// partner it is made over.
export type CustomerEdit = PartnerPatch & CustomerPatch & { code?: string | null; partner_id?: number | null }

const f = defineFields<CustomerEdit>()

function editModel(c: Customer): CustomerEdit {
  const p = c.partner
  return {
    name: p.name,
    tax_code: p.tax_code ?? null,
    address: p.address ?? null,
    phone: p.phone ?? null,
    email: p.email ?? null,
    contact_name: p.contact_name ?? null,
    payment_terms: c.payment_terms ?? null,
    org_unit_id: c.org_unit_id,
    active: c.active,
  }
}

// A new customer: nothing typed in, trading.
const blank: CustomerEdit = { code: null, partner_id: null, name: '', tax_code: null, address: null, phone: null, email: null, contact_name: null, payment_terms: null, active: true }

// newCustomerBody is what creating the customer sends: its own fields over the partner picked or
// typed in. A code left empty takes the next of the customers' series.
export function newCustomerBody(v: CustomerEdit): NewCustomer {
  return { code: v.code ?? '', payment_terms: v.payment_terms ?? null, org_unit_id: v.org_unit_id!, active: v.active ?? true, ...partnerOf(v) }
}

type Ctx = {
  // Who may change the customer's own fields, and its identity (the partner's).
  role: Access
  identity: Access
  // A new customer's pick of an existing partner, first in its card.
  pick?: FieldGroup<CustomerEdit>['fields']
}

// useCustomerGroups is the customer as its pages show it, the page of an existing one (c) and the
// page of a new one alike.
function useCustomerGroups(c: Customer | undefined, { role, identity, pick = [] }: Ctx): FieldGroup<CustomerEdit>[] {
  const { t } = useTranslation()
  const canSeePartner = useCan('partner.view')
  const ident = useIdentityFields(identity, t('sales.customer.name'))
  return [
    {
      key: 'general',
      title: t('sales.customer.section.general'),
      icon: IconId,
      column: 'start',
      fields: [
        ...pick,
        ident.name,
        // Given when the customer is created (or taken from the series), never changed after.
        c
          ? f.derived('code', { label: t('sales.customer.code'), value: c.code })
          : f.field('code', kinds.text({ maxLength: 50 }), { label: t('sales.customer.code'), access: 'editable', hint: t('shared.form.code_hint') }),
        ...(c
          ? [
              f.derived('partner', {
                label: t('sales.customer.partner'),
                value: canSeePartner ? <Anchor render={<Link to={`/sales/partners/${c.partner_id}`} />}>{c.partner_code}</Anchor> : c.partner_code,
              }),
            ]
          : []),
        ident.tax_code,
      ],
    },
    { key: 'contact', title: t('shared.partner.contact'), icon: IconAddressBook, column: 'end', fields: ident.contact },
    {
      key: 'sales',
      title: t('sales.customer.section.sales'),
      icon: IconBuildingStore,
      column: 'start',
      fields: [
        f.field('org_unit_id', kinds.orgUnit({ product: 'sales', permission: 'sales.customer.edit' }), {
          label: t('sales.customer.org_unit'),
          access: role,
          required: true,
          display: () => c?.org_unit_name,
        }),
        f.field('active', kinds.flag({ on: t('sales.customer.status.active'), off: t('sales.customer.status.inactive') }), {
          label: t('sales.customer.status'),
          access: role,
          required: true,
          hint: t('sales.customer.status_hint'),
          display: (v) => <CustomerStatus active={v} />,
        }),
        f.field('payment_terms', kinds.textarea({ maxLength: 1000 }), {
          label: t('sales.customer.payment_terms'),
          access: role,
          hint: t('sales.customer.payment_terms_hint'),
          wide: true,
        }),
      ],
    },
  ]
}

// useCustomerOverview is the customer page's adapter. The identity is the partner's: only who may
// edit both the customer and the partner edits it, and it is saved on the partner at the partner's
// version; the role's fields on the customer at the customer's.
export function useCustomerOverview(c: Customer) {
  const invalidate = useInvalidateRecord()
  const role = c.allowed_actions.includes('edit') ? 'editable' : 'readonly'
  const identity = role === 'editable' && canEditPartner({ allowed_actions: c.partner_actions }) ? 'editable' : 'readonly'
  const refresh = () => invalidate(customerDocType, c.id)

  async function save(patch: Partial<CustomerEdit>) {
    // One field at a time: either the role's or the identity's.
    const { payment_terms, org_unit_id, active, ...partner } = patch
    if (Object.keys(partner).length > 0) {
      await unwrap(coreApi.PATCH('/partners/{id}', { params: { path: { id: c.partner_id } }, body: { ...partner, version: c.partner_version } }))
      await invalidate(partnerType, c.partner_id)
    } else {
      await unwrap(api.PATCH('/sales/customers/{id}', { params: { path: { id: c.id } }, body: { payment_terms, org_unit_id, active, version: c.version } }))
    }
    await refresh()
  }

  const groups = useCustomerGroups(c, { role, identity })
  return { model: editModel(c), save, reload: refresh, groups }
}

// useNewCustomerFields is the adapter of a new customer's page: made over a partner picked, or
// over a new one with the identity typed in; a tax code another partner holds offers that one.
export function useNewCustomerFields() {
  const { t } = useTranslation()
  const form = useRecordForm(blank)
  const partner = useNewPartnerRole(form, {
    pick: t('sales.customer.existing_partner'),
    takenTitle: t('sales.customer.partner_taken_title'),
    taken: (p) => t('sales.customer.partner_taken', { name: p.name, code: p.code }),
    use: t('sales.customer.use_partner'),
  })
  const groups = useCustomerGroups(undefined, { role: 'editable', identity: partner.identity, pick: partner.pick })
  async function create(v: CustomerEdit) {
    try {
      return (await unwrap(api.POST('/sales/customers', { body: newCustomerBody(v) }))).id
    } catch (err) {
      if (partner.refused(err)) return undefined
      throw err
    }
  }
  return { form, initial: blank, create, groups, notice: partner.notice, errorFields: { customer_code_taken: 'code', partner_tax_code_taken: 'tax_code' } }
}

// useCustomerFacts is the customer's key facts under the page title: who to talk to, the default
// terms, and how many quotations and orders they have. A list the user may not read is left out.
export function useCustomerFacts(c: Customer): Facts {
  const { t } = useTranslation()
  const quotes = useCustomerDocs('quote', c.id)
  const orders = useCustomerDocs('order', c.id)
  const count = (q: typeof quotes) => (q.isPending ? '…' : formatNumber(q.data?.total ?? 0))
  const facts: [string, ReactNode][] = [
    [t('sales.customer.contact_name'), c.partner.contact_name || <MissingValue label={t('sales.customer.contact_name')} />],
    [t('sales.customer.payment_terms'), c.payment_terms || <MissingValue label={t('sales.customer.payment_terms')} />],
  ]
  if (!quotes.isError) facts.push([t('sales.quotes.title'), count(quotes)])
  if (!orders.isError) facts.push([t('sales.orders.title'), count(orders)])
  return facts as Facts
}

// useCustomerSections: the customer's latest quotations and orders, newest first, each opening its
// page; a list the user may not read has no section.
export function useCustomerSections(c: Customer): RecordSection[] {
  const quotes = useDocsSection(c, 'quote', IconFileDollar)
  const orders = useDocsSection(c, 'order', IconReceipt)
  return [quotes, orders].filter((s): s is RecordSection => !!s)
}

function useDocsSection(c: Customer, kind: Kind, icon: RecordSection['icon']): RecordSection | null {
  const { t } = useTranslation()
  const list = useCustomerDocs(kind, c.id)
  const columns = useDocColumns(kind, { customer: false })
  if (list.isError) return null
  const path = pathOf(kind)
  const count = list.data?.total
  return {
    key: path,
    title: count ? t(`sales.${path}.title_count`, { count }) : t(`sales.${path}.title`),
    icon,
    to: `/sales/${path}?customer_id=${c.id}`,
    content: (
      <LatestList
        query={list}
        label={t(`sales.${path}.title`)}
        columns={columns}
        rowKey={(d) => d.id}
        href={(d) => `/sales/${path}/${d.id}`}
        empty={t(`sales.${path}.empty`)}
      />
    ),
  }
}
