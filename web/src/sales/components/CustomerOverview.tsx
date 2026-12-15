import { Anchor } from '@mmerp/ui'
import { IconAddressBook, IconBuildingStore, IconFileDollar, IconId, IconReceipt } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api as coreApi, type PartnerPatch } from '@/shared/api/core'
import { api, unwrap, type Customer, type CustomerPatch } from '@/shared/api/sales'
import { useInvalidateRecord } from '@/shared/area'
import { useCan } from '@/shared/auth/me'
import { defineFields, kinds, LatestList, type Facts, type FieldGroup, type RecordSection } from '@/shared/detail'
import { formatNumber } from '@/shared/i18n'
import { canEditPartner, useIdentityFields } from '@/shared/master'
import { MissingValue } from '@/shared/ui/MissingValue'
import { useCustomerDocs } from '../hooks/useSales'
import { customerDocType, partnerType, pathOf, type Kind } from '../keys'
import { useDocColumns } from './docColumns'
import { CustomerStatus } from './CustomerStatus'

// CustomerEdit is the customer as its page edits it: the identity, which is the partner's and saved
// on the partner, and the customer role's own fields.
export type CustomerEdit = PartnerPatch & CustomerPatch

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

// useCustomerOverview is the customer page's adapter. The identity is the partner's: only who may
// edit both the customer and the partner edits it, and it is saved on the partner at the partner's
// version; the role's fields on the customer at the customer's.
export function useCustomerOverview(c: Customer) {
  const { t } = useTranslation()
  const invalidate = useInvalidateRecord()
  const canSeePartner = useCan('partner.view')
  const role = c.allowed_actions.includes('edit') ? 'editable' : 'readonly'
  const identity = role === 'editable' && canEditPartner({ allowed_actions: c.partner_actions }) ? 'editable' : 'readonly'
  const refresh = () => invalidate(customerDocType, c.id)
  const ident = useIdentityFields(identity, t('sales.customer.name'))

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

  const groups: FieldGroup<CustomerEdit>[] = [
    {
      key: 'general',
      title: t('sales.customer.section.general'),
      icon: IconId,
      column: 'start',
      fields: [
        ident.name,
        f.derived('code', { label: t('sales.customer.code'), value: c.code }),
        f.derived('partner', {
          label: t('sales.customer.partner'),
          value: canSeePartner ? <Anchor render={<Link to={`/sales/partners/${c.partner_id}`} />}>{c.partner_code}</Anchor> : c.partner_code,
        }),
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
          display: () => c.org_unit_name,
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
  return { model: editModel(c), save, reload: refresh, groups }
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
