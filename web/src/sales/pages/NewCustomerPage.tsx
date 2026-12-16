import { useTranslation } from 'react-i18next'
import { NewRecordView } from '@/shared/detail'
import { useNewCustomerFields } from '../components/CustomerOverview'
import { useCustomerActions } from '../hooks/useSales'
import { customerDocType } from '../keys'

export function NewCustomerPage() {
  const { t } = useTranslation()
  const actions = useCustomerActions()
  const fields = useNewCustomerFields()
  return (
    <NewRecordView
      docType={customerDocType}
      actions={actions}
      title={t('sales.customers.create')}
      breadcrumbs={[{ label: t('sales.customers.title'), to: '/sales/customers' }]}
      created={t('sales.customer.created')}
      openAt={(id) => `/sales/customers/${id}`}
      groups={fields.groups}
      initial={fields.initial}
      form={fields.form}
      create={fields.create}
      errorFields={fields.errorFields}
      submitLabel={t('sales.customers.create')}
    >
      {fields.notice}
    </NewRecordView>
  )
}
