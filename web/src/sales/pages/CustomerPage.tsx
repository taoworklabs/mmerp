import { Anchor, Group } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import type { Customer } from '@/shared/api/sales'
import { DetailView, FieldEditProvider, FieldGroups } from '@/shared/detail'
import { PersonAvatar } from '@/shared/ui/avatar'
import { loaded } from '@/shared/ui/loaded'
import { CustomerDocsTab, useCustomerFacts, useCustomerOverview } from '../components/CustomerOverview'
import { CustomerStatus } from '../components/CustomerStatus'
import { useCustomer, useCustomerDocs } from '../hooks/useSales'
import { customerDocType, pathOf, type Kind } from '../keys'

export function CustomerPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const customer = useCustomer(id)
  const state = loaded(customer, t, { to: '/sales/customers', label: t('sales.customers.back') })
  if (!state.ok) return state.fallback
  // Keyed, so the drafts of one customer never carry over to the next.
  return <CustomerView key={state.data.id} customer={state.data} />
}

function CustomerView({ customer: c }: { customer: Customer }) {
  const { t } = useTranslation()
  const overview = useCustomerOverview(c)
  const facts = useCustomerFacts(c)
  const docs = { quote: useCustomerDocs('quote', c.id), order: useCustomerDocs('order', c.id) }
  // A list the user may not read has no tab.
  const docTab = (k: Kind) => {
    const list = docs[k]
    if (list.isError) return []
    const count = list.data?.total
    return [{ value: pathOf(k), label: count ? t(`sales.${pathOf(k)}.title_count`, { count }) : t(`sales.${pathOf(k)}.title`), content: <CustomerDocsTab customer={c} kind={k} /> }]
  }
  const p = c.partner
  return (
    <FieldEditProvider model={overview.model} save={overview.save} reload={overview.reload}>
      <DetailView
        title={p.name}
        breadcrumbs={[{ label: t('sales.customers.title'), to: '/sales/customers' }]}
        leading={<PersonAvatar name={p.name} size="lg" />}
        status={<CustomerStatus active={c.active} />}
        subtitle={
          <Group gap="xs" render={<span />}>
            {[c.code, c.org_unit_name].join(' · ')}
            {p.phone && <Anchor href={`tel:${p.phone.replace(/\s/g, '')}`}>{p.phone}</Anchor>}
            {p.email && <Anchor href={`mailto:${p.email}`}>{p.email}</Anchor>}
          </Group>
        }
        facts={facts}
        overview={<FieldGroups groups={overview.groups} />}
        tabs={[...docTab('quote'), ...docTab('order')]}
        attachments={{ docType: customerDocType, id: c.id }}
        activity={{ docType: customerDocType, id: c.id }}
        activityDigest
        // The activity was a card beside the profile; its old links land on its tab.
        aliases={{ history: 'activity', discussion: 'activity' }}
      />
    </FieldEditProvider>
  )
}
