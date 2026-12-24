import { api, unwrap, type SupplierListItem, type LineItem } from '@/shared/api/purchase'
import { useTranslation } from 'react-i18next'
import { formatNumber } from '@/shared/i18n'
import { partner } from '@/shared/master'
import { RemoteSelectField, type RemoteRow } from '@/shared/ui/form'
import { purchaseKeys } from '../keys'

// SupplierField picks an active supplier the user can see, by code, name or tax code.
export function SupplierField({
  name,
  label,
  current,
  readOnly,
  onPicked,
}: {
  name: string
  label: string
  current?: RemoteRow
  readOnly?: boolean
  onPicked?: (c: SupplierListItem) => void
}) {
  return (
    <RemoteSelectField
      name={name}
      label={label}
      current={current}
      readOnly={readOnly}
      required
      onPicked={onPicked}
      read={current && partner.as('reference').render(current, 'detail')}
      queryKey={purchaseKeys.suppliers.picker}
      search={async (q) => (await unwrap(api.GET('/purchase/suppliers', { params: { query: { q: q || undefined, active: 'true', page_size: 20 } } }))).items}
    />
  )
}

// ItemField picks an active item for a document line by code or name; writing quotations or
// orders is enough, no item role needed.
export function ItemField({
  name,
  label,
  current,
  readOnly,
  bare,
  onPicked,
}: {
  name: string
  label: string
  current?: RemoteRow
  readOnly?: boolean
  bare?: boolean
  onPicked?: (i: LineItem, previous: string | null) => void
}) {
  const { t } = useTranslation()
  return (
    <RemoteSelectField
      name={name}
      label={label}
      current={current}
      readOnly={readOnly}
      required
      bare={bare}
      onPicked={onPicked}
      // The unit and price tell apart items of like names.
      meta={(it) => t('shared.lines.item_meta', { unit: it.unit, price: formatNumber(it.price) })}
      queryKey={purchaseKeys.items.picker}
      search={async (q) => (await unwrap(api.GET('/purchase/line-items', { params: { query: { q: q || undefined } } }))).items}
    />
  )
}
