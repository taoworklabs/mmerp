import { Button, Panel, RecordLink, Stack } from '@mmerp/ui'
import { IconKey, IconLock, IconLockOpen, IconPlus, IconTrash } from '@tabler/icons-react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { api, ApiError, unwrap, type Grant, type User } from '@/shared/api/core'
import { DetailView, FieldEditProvider, FieldGroups, useStatusChange } from '@/shared/detail'
import { orgUnit } from '@/shared/master'
import { PersonAvatar } from '@/shared/ui/avatar'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { Form, FormActions, OrgUnitField, PasswordField, SelectField, passwordErrorText } from '@/shared/ui/form'
import { MenuAction } from '@/shared/ui/MenuAction'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal, SeeAll, TabContent } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { loaded } from '@/shared/ui/loaded'
import { EmptyState, ErrorState } from '@/shared/ui/states'
import { icon } from '@/shared/ui/theme'
import { useAction } from '@/shared/ui/useAction'
import { valueColumn } from '@/shared/value'
import { coreKeys } from '../keys'
import { useUserGroups, type UserEdit } from '../components/userFields'
import { PasswordRules } from '../components/PasswordRules'
import { userState, userStateOf } from '../values'

export function UserPage() {
  const { t } = useTranslation()
  const id = Number(useParams().id)
  const user = useQuery({ queryKey: coreKeys.users.detail(id), queryFn: () => unwrap(api.GET('/users/{id}', { params: { path: { id } } })) })
  const state = loaded(user, { to: '/admin/users', label: t('core.user.back') })
  if (!state.ok) return state.fallback
  // Keyed, so the drafts of one user never carry over to the next.
  return <UserView key={state.data.id} user={state.data} />
}

function UserView({ user: u }: { user: User }) {
  const { t } = useTranslation()
  const id = u.id
  const [granting, setGranting] = useState(false)
  const [resetting, setResetting] = useState(false)
  const qc = useQueryClient()
  const grants = useGrants(id)
  const count = grants.data?.length
  const reload = () => qc.invalidateQueries({ queryKey: coreKeys.users.all() })
  // Each value has its own endpoint; a field's patch holds only its own key.
  async function save(patch: Partial<UserEdit>) {
    if (patch.name !== undefined) await unwrap(api.PUT('/users/{id}/name', { params: { path: { id } }, body: { name: patch.name } }))
    if (patch.email !== undefined) await unwrap(api.PUT('/users/{id}/email', { params: { path: { id } }, body: { email: patch.email } }))
    await reload()
  }
  const groups = useUserGroups(u)
  const state = userStateOf(u)
  // Locking signs the user out everywhere, so it asks first; unlocking offers Undo.
  const status = useStatusChange({
    active: !u.locked,
    allowed: !u.root,
    change: async (active) => {
      await unwrap(api.POST(active ? '/users/{id}/unlock' : '/users/{id}/lock', { params: { path: { id } } }))
      await reload()
    },
    deactivate: {
      label: t('core.user.lock'),
      icon: IconLock,
      ask: () => ({ title: t('core.user.lock_title'), message: t('core.user.lock_confirm', { name: u.name }), confirmLabel: t('core.user.lock'), danger: true }),
      done: t('core.user.locked_done'),
    },
    reactivate: { label: t('core.user.unlock'), icon: IconLockOpen, done: t('core.user.unlocked') },
  })
  return (
    <FieldEditProvider model={{ name: u.name, email: u.email ?? null }} save={save} reload={reload}>
      <DetailView
        title={u.name}
        subtitle={u.login}
        leading={<PersonAvatar name={u.name} size="lg" />}
        status={state && userState.render(state, 'detail')}
        breadcrumbs={[{ label: t('core.user.title'), to: '/admin/users' }]}
        warning={status.error && <ErrorState message={status.error} />}
        actions={
          <Button variant="default" leftSection={<IconPlus {...icon.button} />} onClick={() => setGranting(true)}>
            {t('core.user.grant')}
          </Button>
        }
        more={
          !u.root && (
            <>
              <MenuAction icon={IconKey} onClick={() => setResetting(true)}>
                {t('core.user.reset_password')}
              </MenuAction>
              {status.item}
            </>
          )
        }
        overview={<FieldGroups groups={groups} />}
        aside={<RolesDigest userId={id} />}
        tabs={[{ value: 'roles', label: count ? t('core.user.roles_count', { count }) : t('core.user.roles'), content: <RolesTab userId={id} root={u.root} /> }]}
      >
        {granting && <GrantModal userId={id} onClose={() => setGranting(false)} />}
        {resetting && <ResetPasswordModal userId={id} onClose={() => setResetting(false)} />}
        {status.dialog}
      </DetailView>
    </FieldEditProvider>
  )
}

function useGrants(userId: number) {
  return useQuery({
    queryKey: coreKeys.users.roles(userId),
    queryFn: async () => (await unwrap(api.GET('/users/{id}/roles', { params: { path: { id: userId } } }))) ?? [],
  })
}

// RolesDigest lists the user's first roles in the aside, leading to the tab of them all. With
// none it leaves no trace: the tab says so.
function RolesDigest({ userId }: { userId: number }) {
  const { t } = useTranslation()
  const grants = useGrants(userId)
  if (!grants.data?.length) return null
  return (
    <Panel plain title={t('core.user.roles')} actions={<SeeAll tab="roles" />}>
      <Stack gap="md" role="list" aria-label={t('core.user.roles')}>
        {grants.data.slice(0, digestSize).map((g) => (
          <div key={g.id} role="listitem">
            <RecordLink title={roleLabel(t, g.product, g.role)} meta={g.org_unit_name ?? t('core.user.tenant_wide')} />
          </div>
        ))}
      </Stack>
    </Panel>
  )
}

const digestSize = 3

// roleLabel names a role by its product's translation, e.g. hrm.role.hr.
const roleLabel = (t: TFunction, product: string, role: string) => t(`${product}.role.${role}`, { defaultValue: `${product}.${role}` })

function RolesTab({ userId, root }: { userId: number; root: boolean }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const grants = useGrants(userId)
  const action = useAction()

  const revoke = (g: Grant) =>
    action.run(
      async () => {
        await unwrap(api.DELETE('/users/{id}/roles/{grant}', { params: { path: { id: userId, grant: g.id } } }))
        await qc.invalidateQueries({ queryKey: coreKeys.users.roles(userId) })
      },
      {
        confirm: {
          title: t('core.user.revoke_title'),
          message: t('core.user.revoke_confirm', { role: roleLabel(t, g.product, g.role) }),
          confirmLabel: t('core.user.revoke'),
          danger: true,
        },
        success: t('core.user.revoked'),
      },
    )

  const columns: Column<Grant>[] = [
    { key: 'role', header: t('core.user.role'), role: 'title', render: (g) => roleLabel(t, g.product, g.role) },
    valueColumn(orgUnit.as('reference'), { key: 'unit', header: t('core.user.org_unit'), role: 'meta', value: (g) => ({ name: g.org_unit_name ?? t('core.user.tenant_wide') }) }),
  ]

  const body = (
    <QueryView query={grants} empty={<EmptyState title={t('core.user.no_roles')} />}>
      {(data) => (
        <DataTable
          label={t('core.user.roles')}
          columns={columns}
          rows={data}
          rowKey={(g) => g.id}
          // Root keeps its tenant-wide administrator grant.
          menu={(g) =>
            root && g.product === 'core' && g.role === 'admin' && g.org_unit_id === null ? null : (
              <MenuAction icon={IconTrash} danger onClick={() => void revoke(g)}>
                {t('core.user.revoke')}
              </MenuAction>
            )
          }
        />
      )}
    </QueryView>
  )

  return (
    <TabContent error={action.error}>
      {body}
      {action.dialog}
    </TabContent>
  )
}

type Values = { role: string | null; org_unit_id: string | null }

function GrantModal({ userId, onClose }: { userId: number; onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const roles = useQuery({ queryKey: coreKeys.roles(), queryFn: async () => (await unwrap(api.GET('/roles'))) ?? [] })
  const form = useForm<Values>({ mode: 'onTouched', defaultValues: { role: null, org_unit_id: null } })
  const picked = form.watch('role')
  const tenantWide = roles.data?.some((r) => `${r.product}:${r.role}` === picked && r.tenant_wide) ?? false

  async function save(v: Values) {
    const [product = '', role = ''] = (v.role ?? '').split(':')
    await unwrap(
      api.POST('/users/{id}/roles', {
        params: { path: { id: userId } },
        body: { product, role, org_unit_id: v.org_unit_id && !tenantWide ? Number(v.org_unit_id) : null },
      }),
    )
    await qc.invalidateQueries({ queryKey: coreKeys.users.roles(userId) })
    notifySuccess(t('core.user.granted'))
    onClose()
  }

  return (
    <FormModal open title={t('core.user.grant')} onOpenChange={onClose}>
      <Form form={form} onSubmit={save} errorFields={{ role_already_granted: 'role' }}>
        <SelectField
          name="role"
          label={t('core.user.role')}
          required
          data={(roles.data ?? []).map((r) => ({ value: `${r.product}:${r.role}`, label: roleLabel(t, r.product, r.role) }))}
        />
        {!tenantWide && <OrgUnitField name="org_unit_id" label={t('core.user.org_unit')} clearable />}
        <FormActions submitLabel={t('core.user.grant')} onCancel={onClose} cancelLabel={t('core.common.cancel')} />
      </Form>
    </FormModal>
  )
}

// ResetPasswordModal sets a temporary password; the user must change it at the next sign-in.
function ResetPasswordModal({ userId, onClose }: { userId: number; onClose: () => void }) {
  const { t } = useTranslation()
  const form = useForm<{ password: string }>({ mode: 'onTouched', defaultValues: { password: '' } })
  const [rules, setRules] = useState<string[]>([])

  async function save(v: { password: string }) {
    setRules([])
    try {
      await unwrap(api.POST('/users/{id}/password', { params: { path: { id: userId } }, body: { password: v.password } }))
    } catch (err) {
      if (err instanceof ApiError && err.code === 'password_weak') {
        setRules(passwordErrorText(t, err))
        form.setFocus('password')
        return false
      }
      throw err
    }
    notifySuccess(t('core.user.password_reset'))
    onClose()
  }

  return (
    <FormModal open title={t('core.user.reset_password')} onOpenChange={onClose}>
      <Form form={form} onSubmit={save}>
        <PasswordField name="password" label={t('core.user.temporary_password')} required description={t('core.user.temporary_password_hint')} />
        <PasswordRules rules={rules} />
        <FormActions submitLabel={t('core.user.reset_password')} onCancel={onClose} cancelLabel={t('core.common.cancel')} />
      </Form>
    </FormModal>
  )
}
