import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import type { Customer } from '@/shared/api/sales'
import { DetailView, FieldEditProvider, FieldGroups } from '@/shared/detail'
import { PartnerRoles } from '@/shared/master'
import { PersonAvatar } from '@/shared/ui/avatar'
import { loaded } from '@/shared/ui/loaded'
import { ErrorState } from '@/shared/ui/states'
import { RecentOrders, useCustomerFacts, useCustomerOverview, useCustomerStatus, useCustomerTabs } from '../components/CustomerOverview'
import { CustomerStatus } from '../components/CustomerStatus'
import { useCustomer } from '../hooks/useSales'
import { customerDocType } from '../keys'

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
  const tabs = useCustomerTabs(c)
  const status = useCustomerStatus(c)
  const p = c.partner
  return (
    <FieldEditProvider model={overview.model} save={overview.save} reload={overview.reload}>
      <DetailView
        title={p.name}
        breadcrumbs={[{ label: t('sales.customers.title'), to: '/sales/customers' }]}
        leading={<PersonAvatar name={p.name} size="lg" />}
        status={<CustomerStatus active={c.active} />}
        subtitle={[c.code, c.org_unit_name].join(' · ')}
        contact={{ phone: p.phone, email: p.email }}
        warning={status.error && <ErrorState message={status.error} />}
        facts={facts}
        more={status.item}
        layout="context"
        overview={<FieldGroups groups={overview.groups} keys={['general', 'contact', 'sales']} />}
        aside={
          <>
            <FieldGroups groups={overview.groups} keys={['relations']} />
            <PartnerRoles partner={c.partner_id} title={t('shared.partner.other_roles')} except={{ type: customerDocType, id: c.id }} />
            <RecentOrders customer={c.id} />
          </>
        }
        tabs={tabs}
        attachments={{ docType: customerDocType, id: c.id }}
        activity={{ docType: customerDocType, id: c.id }}
      >
        {status.dialog}
      </DetailView>
    </FieldEditProvider>
  )
}
