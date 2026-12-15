import { IconAddressBook, IconId } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'
import { usePartner } from '@/shared/master/keys'
import { FilterChip } from '@/shared/ui/form'
import { idFilter, type FilterBar } from '@/shared/url/listParams'
import { useCustomer } from '../hooks/useSales'

type Bound = ReturnType<FilterBar['bind']>

// useCustomerFilter reads ?customer_id=, set by a customer's page to list only its documents:
// the id to query by and a chip naming the customer that takes the filter off.
export function useCustomerFilter(bound: Bound) {
  const { t } = useTranslation()
  const id = idFilter(bound.value)
  const name = useCustomer(id ?? 0, id !== undefined).data?.partner.name
  const chip = id !== undefined && (
    <FilterChip label={t('sales.doc.customer')} icon={IconAddressBook} data={[{ value: String(id), label: name ?? String(id) }]} {...bound} />
  )
  return { id, chip }
}

// usePartnerFilter reads ?partner_id=, set by a partner's page to list only its customers.
export function usePartnerFilter(bound: Bound) {
  const { t } = useTranslation()
  const id = idFilter(bound.value)
  const name = usePartner(id).data?.name
  const chip = id !== undefined && (
    <FilterChip label={t('sales.customer.partner')} icon={IconId} data={[{ value: String(id), label: name ?? String(id) }]} {...bound} />
  )
  return { id, chip }
}
