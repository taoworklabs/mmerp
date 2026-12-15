import { IconAddressBook } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'
import { FilterChip } from '@/shared/ui/form'
import { idFilter, type FilterBar } from '@/shared/url/listParams'
import { useSupplier } from '../hooks/usePurchase'

// useSupplierFilter reads ?supplier_id=, set by a supplier's page to list only its documents:
// the id to query by and a chip naming the supplier that takes the filter off.
export function useSupplierFilter(bound: ReturnType<FilterBar['bind']>) {
  const { t } = useTranslation()
  const id = idFilter(bound.value)
  const name = useSupplier(id ?? 0, id !== undefined).data?.partner.name
  const chip = id !== undefined && (
    <FilterChip label={t('purchase.doc.supplier')} icon={IconAddressBook} data={[{ value: String(id), label: name ?? String(id) }]} {...bound} />
  )
  return { id, chip }
}
