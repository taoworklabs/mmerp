import { useTranslation } from 'react-i18next'
import { NewRecordView } from '@/shared/detail'
import { useNewSupplierFields } from '../components/SupplierOverview'
import { useSupplierActions } from '../hooks/usePurchase'
import { supplierDocType } from '../keys'

export function NewSupplierPage() {
  const { t } = useTranslation()
  const actions = useSupplierActions()
  const fields = useNewSupplierFields()
  return (
    <NewRecordView
      docType={supplierDocType}
      actions={actions}
      title={t('purchase.suppliers.create')}
      breadcrumbs={[{ label: t('purchase.suppliers.title'), to: '/purchase/suppliers' }]}
      created={t('purchase.supplier.created')}
      openAt={(id) => `/purchase/suppliers/${id}`}
      groups={fields.groups}
      initial={fields.initial}
      form={fields.form}
      create={fields.create}
      errorFields={fields.errorFields}
      submitLabel={t('purchase.suppliers.create')}
    >
      {fields.notice}
    </NewRecordView>
  )
}
