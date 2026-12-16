import { useTranslation } from 'react-i18next'
import { NewRecordView } from '@/shared/detail'
import { useNewItemFields } from '../components/ItemOverview'
import { itemDocType } from '../keys'

// The route lets in only who manages the catalogue, so the page itself asks no actions.
const allowed = ['create']

export function NewItemPage() {
  const { t } = useTranslation()
  const fields = useNewItemFields()
  return (
    <NewRecordView
      docType={itemDocType}
      actions={allowed}
      title={t('stock.items.create')}
      breadcrumbs={[{ label: t('stock.items.title'), to: '/stock/items' }]}
      created={t('stock.item.created')}
      openAt={(id) => `/stock/items/${id}`}
      groups={fields.groups}
      initial={fields.initial}
      form={fields.form}
      create={fields.create}
      errorFields={fields.errorFields}
      submitLabel={t('stock.items.create')}
    />
  )
}
