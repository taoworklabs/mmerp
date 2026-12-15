import { Button } from '@mmerp/ui'
import { IconPlus } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type User } from '@/shared/api/core'
import { PersonName } from '@/shared/ui/avatar'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { SearchInput } from '@/shared/ui/form'
import { ListPage } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { EmptyState } from '@/shared/ui/states'
import { icon } from '@/shared/ui/theme'
import { useListParams } from '@/shared/url/listParams'
import { UserBadges } from '../components/UserBadges'
import { coreKeys } from '../keys'

const defaults = { filters: { q: '' }, sort: '', sorts: [''], pageSize: 50 }

// UsersPage lists every account. The list is small and loads whole, so the search filters it here.
export function UsersPage() {
  const { t } = useTranslation()
  const [params, set] = useListParams(defaults)
  const { q } = params.filters as typeof defaults.filters
  const users = useQuery({ queryKey: coreKeys.users.all(), queryFn: async () => (await unwrap(api.GET('/users'))) ?? [] })
  const needle = q.trim().toLocaleLowerCase()
  const matches = (u: User) => !needle || u.name.toLocaleLowerCase().includes(needle) || u.login.toLocaleLowerCase().includes(needle)
  const columns: Column<User>[] = [
    { key: 'name', header: t('core.user.name'), role: 'title', kind: 'person', render: (u) => <PersonName name={u.name} /> },
    { key: 'login', header: t('core.user.login'), role: 'meta', kind: 'code', render: (u) => u.login },
    { key: 'status', header: t('core.user.status'), role: 'status', render: (u) => <UserBadges user={u} /> },
  ]

  const body = (
    <QueryView
      query={users}
      select={(all) => all.filter(matches)}
      empty={<EmptyState title={t('core.user.empty')} />}
      noResults={
        <EmptyState
          title={t('core.common.no_results')}
          action={
            <Button variant="default" onClick={() => set({ filters: defaults.filters })}>
              {t('shared.list.clear_filters')}
            </Button>
          }
        />
      }
    >
      {(shown) => <DataTable label={t('core.user.title')} columns={columns} rows={shown} rowKey={(u) => u.id} href={(u) => `/admin/users/${u.id}`} />}
    </QueryView>
  )

  return (
    <ListPage
      title={t('core.user.title')}
      description={t('core.user.description')}
      action={
        <Button render={<Link to="/admin/users/new" />} leftSection={<IconPlus {...icon.button} />}>
          {t('core.user.create')}
        </Button>
      }
      filters={<SearchInput label={t('core.user.search')} placeholder={t('core.user.search_hint')} value={q} onSearch={(v) => set({ filters: { q: v } })} />}
    >
      {body}
    </ListPage>
  )
}
