import { Anchor, Group } from '@mmerp/ui'
import { IconAddressBook, IconId } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { api as coreApi, type Partner, type PartnerPatch } from '@/shared/api/core'
import { api, unwrap, type CustomerListItem } from '@/shared/api/sales'
import { useInvalidateRecord } from '@/shared/area'
import { defineFields, DetailView, FieldEditProvider, FieldGroups, type FieldGroup } from '@/shared/detail'
import { canEditPartner, useIdentityFields, usePartner } from '@/shared/master'
import { PersonAvatar } from '@/shared/ui/avatar'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { loaded } from '@/shared/ui/loaded'
import { SeeAll, TabContent } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { EmptyState } from '@/shared/ui/states'
import { CustomerStatus } from '../components/CustomerStatus'
import { partnerType, salesKeys } from '../keys'

// PartnerPage: a partner's identity, its own files and activity, and the customers it is in
// the units the user may see.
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
  const customers = usePartnerCustomers(p.id)
  const count = customers.data?.total
  return (
    <FieldEditProvider model={overview.model} save={overview.save} reload={overview.reload}>
      <DetailView
        title={p.name}
        breadcrumbs={[{ label: t('sales.customers.title'), to: '/sales/customers' }]}
        leading={<PersonAvatar name={p.name} size="lg" />}
        subtitle={
          <Group gap="xs" render={<span />}>
            {[p.code, p.tax_code].filter(Boolean).join(' · ')}
            {p.phone && <Anchor href={`tel:${p.phone.replace(/\s/g, '')}`}>{p.phone}</Anchor>}
            {p.email && <Anchor href={`mailto:${p.email}`}>{p.email}</Anchor>}
          </Group>
        }
        overview={<FieldGroups groups={overview.groups} />}
        // A list the user may not read has no tab.
        tabs={
          customers.isError
            ? []
            : [{ value: 'customers', label: count ? t('sales.partner.customers_count', { count }) : t('sales.partner.customers'), content: <CustomersTab partner={p.id} /> }]
        }
        attachments={{ docType: partnerType, id: p.id }}
        activity={{ docType: partnerType, id: p.id }}
        activityDigest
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
      column: 'start',
      fields: [ident.name, f.derived('code', { label: t('shared.partner.code'), value: p.code }), ident.tax_code],
    },
    { key: 'contact', title: t('shared.partner.contact'), icon: IconAddressBook, column: 'end', fields: ident.contact },
  ]
  return { model: editModel(p), save, reload: refresh, groups }
}

// usePartnerCustomers: the partner's customers in the units the user may see.
function usePartnerCustomers(partner: number) {
  return useQuery({
    queryKey: salesKeys.customers.partner(partner),
    queryFn: () => unwrap(api.GET('/sales/customers', { params: { query: { partner_id: partner, page_size: 100 } } })),
  })
}

function CustomersTab({ partner }: { partner: number }) {
  const { t } = useTranslation()
  const list = usePartnerCustomers(partner)
  const columns: Column<CustomerListItem>[] = [
    { key: 'code', header: t('sales.customer.code'), role: 'title', kind: 'code', render: (c) => c.code },
    { key: 'org_unit', header: t('sales.customer.org_unit'), role: 'meta', render: (c) => c.org_unit_name },
    { key: 'active', header: t('sales.customer.status'), role: 'status', kind: 'status', render: (c) => <CustomerStatus active={c.active} /> },
  ]
  const cut = list.data && list.data.total > list.data.items.length
  return (
    <TabContent actions={cut && <SeeAll to={`/sales/customers?partner_id=${partner}`} />}>
      <QueryView query={list} select={(d) => d.items} empty={<EmptyState title={t('sales.partner.no_customers')} />}>
        {(rows) => <DataTable label={t('sales.partner.customers')} columns={columns} rows={rows} rowKey={(c) => c.id} href={(c) => `/sales/customers/${c.id}`} />}
      </QueryView>
    </TabContent>
  )
}
