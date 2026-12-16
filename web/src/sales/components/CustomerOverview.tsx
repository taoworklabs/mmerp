import { IconAddressBook, IconBuildingStore, IconId, IconUsers } from '@tabler/icons-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api as coreApi, type PartnerPatch } from '@/shared/api/core'
import { api, unwrap, type Customer, type CustomerPatch, type NewCustomer } from '@/shared/api/sales'
import { useInvalidateRecord } from '@/shared/area'
import { defineFields, kinds, RecentRecords, useRecordForm, useStatusChange, type Access, type Facts, type FieldGroup } from '@/shared/detail'
import { DocumentStatus } from '@/shared/document'
import { formatDate, formatMoney, formatNumber } from '@/shared/i18n'
import { canEditPartner, PartnerLink, partnerOf, useIdentityFields, useNewPartnerRole } from '@/shared/master'
import { TabTable, type RecordTab } from '@/shared/ui/page'
import { openDocCount, useCustomerDocs } from '../hooks/useSales'
import { customerDocType, docTypeOf, partnerType, pathOf, type Kind } from '../keys'
import { useDocColumns } from './docColumns'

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
  }
}

// A new customer: nothing typed in; it trades from the start, stopped later from its page.
const blank: CustomerEdit = { code: null, partner_id: null, name: '', tax_code: null, address: null, phone: null, email: null, contact_name: null, payment_terms: null }

// newCustomerBody is what creating the customer sends: its own fields over the partner picked or
// typed in. A code left empty takes the next of the customers' series.
export function newCustomerBody(v: CustomerEdit): NewCustomer {
  return { code: v.code ?? '', payment_terms: v.payment_terms ?? null, org_unit_id: v.org_unit_id!, active: true, ...partnerOf(v) }
}

type Ctx = {
  // Who may change the customer's own fields, and its identity (the partner's).
  role: Access
  identity: Access
  // A new customer's pick of an existing partner, first in its section.
  pick?: FieldGroup<CustomerEdit>['fields']
}

// useCustomerGroups is the customer as its pages show it, the page of an existing one (c) and the
// page of a new one alike. Its status is changed from the page's menu, not as a field.
function useCustomerGroups(c: Customer | undefined, { role, identity, pick = [] }: Ctx): FieldGroup<CustomerEdit>[] {
  const { t } = useTranslation()
  const ident = useIdentityFields(identity, t('sales.customer.name'))
  return [
    {
      key: 'general',
      title: t('sales.customer.section.general'),
      icon: IconId,
      fields: [
        ...pick,
        ident.name,
        // Given when the customer is created (or taken from the series), never changed after.
        c
          ? f.derived('code', { label: t('sales.customer.code'), value: c.code })
          : f.field('code', kinds.text({ maxLength: 50 }), { label: t('sales.customer.code'), access: 'editable', hint: t('shared.form.code_hint') }),
        ident.tax_code,
      ],
    },
    { key: 'contact', title: t('shared.partner.contact'), icon: IconAddressBook, fields: ident.contact },
    {
      key: 'sales',
      title: t('sales.customer.section.sales'),
      icon: IconBuildingStore,
      fields: [
        f.field('org_unit_id', kinds.orgUnit({ product: 'sales', permission: 'sales.customer.edit' }), {
          label: t('sales.customer.org_unit'),
          access: role,
          required: true,
          display: () => c?.org_unit_name,
        }),
        f.field('payment_terms', kinds.textarea({ maxLength: 1000 }), {
          label: t('sales.customer.payment_terms'),
          access: role,
          hint: t('sales.customer.payment_terms_hint'),
        }),
      ],
    },
    {
      key: 'relations',
      title: t('shared.partner.relations'),
      icon: IconUsers,
      fields: c ? [f.derived('partner', { label: t('sales.customer.partner'), value: <PartnerLink id={c.partner_id} code={c.partner_code} /> })] : [],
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
    const { payment_terms, org_unit_id, ...partner } = patch
    if (Object.keys(partner).length > 0) {
      await unwrap(coreApi.PATCH('/partners/{id}', { params: { path: { id: c.partner_id } }, body: { ...partner, version: c.partner_version } }))
      await invalidate(partnerType, c.partner_id)
    } else {
      await unwrap(api.PATCH('/sales/customers/{id}', { params: { path: { id: c.id } }, body: { payment_terms, org_unit_id, version: c.version } }))
    }
    await refresh()
  }

  const groups = useCustomerGroups(c, { role, identity })
  return { model: editModel(c), save, reload: refresh, groups }
}

// useCustomerStatus: stopping trade holds back the customer's open quotations and orders, so it
// asks first, saying how many; trading again applies at once with Undo.
export function useCustomerStatus(c: Customer) {
  const { t } = useTranslation()
  const invalidate = useInvalidateRecord()
  const name = c.partner.name
  return useStatusChange({
    active: c.active,
    allowed: c.allowed_actions.includes('edit'),
    change: async (active) => {
      await unwrap(api.PATCH('/sales/customers/{id}', { params: { path: { id: c.id } }, body: { active, version: c.version } }))
      await invalidate(customerDocType, c.id)
    },
    deactivate: {
      label: t('sales.customer.deactivate'),
      ask: async () => {
        const count = await openDocCount(c.id).catch(() => 0)
        return {
          title: t('sales.customer.deactivate_title', { name }),
          message: count ? t('sales.customer.deactivate_open', { count }) : t('sales.customer.deactivate_none'),
          confirmLabel: t('sales.customer.deactivate'),
          danger: true,
        }
      },
      done: t('sales.customer.deactivated', { name }),
    },
    reactivate: { label: t('sales.customer.reactivate'), done: t('sales.customer.reactivated', { name }) },
  })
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

// useCustomerFacts: how many quotations and orders the customer has; a list the user may not read
// is left out.
export function useCustomerFacts(c: Customer): Facts {
  const { t } = useTranslation()
  const quotes = useCustomerDocs('quote', c.id)
  const orders = useCustomerDocs('order', c.id)
  const count = (q: typeof quotes) => (q.isPending ? '…' : formatNumber(q.data?.total ?? 0))
  const facts: [string, string][] = []
  if (!quotes.isError) facts.push([t('sales.quotes.title'), count(quotes)])
  if (!orders.isError) facts.push([t('sales.orders.title'), count(orders)])
  return facts as Facts
}

// useCustomerTabs: the customer's quotations and orders, each a whole paged table; a list the user
// may not read has no tab.
export function useCustomerTabs(c: Customer): RecordTab[] {
  const quotes = useDocsTab(c, 'quote')
  const orders = useDocsTab(c, 'order')
  return [quotes, orders].filter((tab): tab is RecordTab => !!tab)
}

function useDocsTab(c: Customer, kind: Kind): RecordTab | null {
  const { t } = useTranslation()
  const first = useCustomerDocs(kind, c.id)
  if (first.isError) return null
  const path = pathOf(kind)
  const count = first.data?.total
  return {
    value: path,
    label: count ? t(`sales.${path}.title_count`, { count }) : t(`sales.${path}.title`),
    content: <CustomerDocs customer={c.id} kind={kind} />,
  }
}

function CustomerDocs({ customer, kind }: { customer: number; kind: Kind }) {
  const { t } = useTranslation()
  const [paging, setPaging] = useState({ page: 1, pageSize: 20 })
  const list = useCustomerDocs(kind, customer, paging)
  const columns = useDocColumns(kind, { customer: false })
  const path = pathOf(kind)
  return (
    <TabTable
      query={list}
      table={{ label: t(`sales.${path}.title`), columns, rowKey: (d) => d.id, href: (d) => `/sales/${path}/${d.id}` }}
      empty={{ title: t(`sales.${path}.empty`) }}
      paging={{ ...paging, onPage: (page) => setPaging((p) => ({ ...p, page })), onPageSize: (pageSize) => setPaging({ page: 1, pageSize }) }}
    />
  )
}

// RecentOrders: the customer's latest three orders in the aside.
export function RecentOrders({ customer }: { customer: number }) {
  const { t } = useTranslation()
  return (
    <RecentRecords
      title={t('sales.customer.recent_orders')}
      seeAll={{ to: `/sales/orders?customer_id=${customer}` }}
      query={useCustomerDocs('order', customer)}
      row={(d) => ({
        key: d.id,
        href: `/sales/orders/${d.id}`,
        title: d.number,
        badge: <DocumentStatus docType={docTypeOf('order')} status={d.status} />,
        meta: formatDate(d.date),
        value: formatMoney(d.total),
      })}
    />
  )
}
