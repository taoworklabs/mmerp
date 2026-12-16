import { useTranslation } from 'react-i18next'
import { NewRecordView } from '@/shared/detail'
import { useNewUserFields } from '../components/userFields'

// The route lets in only who manages users, so the page itself asks no actions.
const allowed = ['create']

export function NewUserPage() {
  const { t } = useTranslation()
  const fields = useNewUserFields()
  return (
    <NewRecordView
      docType="core.user"
      actions={allowed}
      title={t('core.user.create')}
      breadcrumbs={[{ label: t('core.user.title'), to: '/admin/users' }]}
      created={t('core.user.created')}
      openAt={(id) => `/admin/users/${id}`}
      groups={fields.groups}
      initial={fields.initial}
      form={fields.form}
      create={fields.create}
      errorFields={fields.errorFields}
      submitLabel={t('core.user.create')}
    >
      {fields.notice}
    </NewRecordView>
  )
}
