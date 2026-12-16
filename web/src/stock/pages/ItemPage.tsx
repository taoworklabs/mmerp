import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import type { ItemDetail } from '@/shared/api/core'
import { DetailView, FieldEditProvider, FieldGroups } from '@/shared/detail'
import { loaded } from '@/shared/ui/loaded'
import { ErrorState } from '@/shared/ui/states'
import { StatusBadge } from '@/shared/ui/StatusBadge'
import { useItemFacts, useItemOverview, useItemStatus, useItemTabs, useStockOf, WarehouseStock } from '../components/ItemOverview'
import { useItem } from '../hooks/useStock'
import { itemDocType } from '../keys'

export function ItemPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const item = useItem(id)
  const state = loaded(item, t, { to: '/stock/items', label: t('stock.items.back') })
  if (!state.ok) return state.fallback
  // Keyed, so the drafts of one item never carry over to the next.
  return <ItemView key={state.data.id} item={state.data} />
}

function ItemView({ item: it }: { item: ItemDetail }) {
  const { t } = useTranslation()
  const overview = useItemOverview(it)
  const status = useItemStatus(it)
  const stock = useStockOf(it)
  const facts = useItemFacts(it, stock)
  const tabs = useItemTabs(it, stock)
  return (
    <FieldEditProvider model={overview.model} save={overview.save} reload={overview.reload}>
      <DetailView
        title={it.name}
        breadcrumbs={[{ label: t('stock.items.title'), to: '/stock/items' }]}
        status={<StatusBadge tone={it.active ? 'success' : 'neutral'}>{t(it.active ? 'stock.item.in_use' : 'stock.item.retired')}</StatusBadge>}
        subtitle={it.code}
        warning={status.error && <ErrorState message={status.error} />}
        facts={facts}
        more={status.item}
        overview={<FieldGroups groups={overview.groups} />}
        aside={stock && <WarehouseStock it={it} />}
        tabs={tabs}
        attachments={{ docType: itemDocType, id: it.id }}
        activity={{ docType: itemDocType, id: it.id }}
      >
        {status.dialog}
      </DetailView>
    </FieldEditProvider>
  )
}
