import { IconMail, IconUserCircle } from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api, ApiError, unwrap, type User } from '@/shared/api/core'
import { defineFields, kinds, useRecordForm, type FieldGroup } from '@/shared/detail'
import { passwordErrorText } from '@/shared/ui/form'
import { coreKeys } from '../keys'
import { PasswordRules } from './PasswordRules'

// UserEdit is the user as its pages edit it: the name and where email notifications go, each saved
// on its own; the login and the first password only when the user is created.
export type UserEdit = { login?: string; name: string; email: string | null; password?: string }

const f = defineFields<UserEdit>()

// useUserGroups is the user as its pages show it, the page of an existing one (u) and the page of
// a new one alike.
export function useUserGroups(u: User | undefined): FieldGroup<UserEdit>[] {
  const { t } = useTranslation()
  return [
    {
      key: 'account',
      title: t('core.user.account'),
      icon: IconUserCircle,
      column: 'start',
      fields: [
        u
          ? f.derived('login', { label: t('core.user.login'), value: u.login })
          : f.field('login', kinds.text({ maxLength: 200 }), { label: t('core.user.login'), access: 'editable', required: true }),
        f.field('name', kinds.text({ maxLength: 200 }), { label: t('core.user.name'), access: 'editable', required: true }),
        // Later passwords are the user's own, or reset from the page's menu.
        ...(u ? [] : [f.field('password', kinds.password(), { label: t('core.user.password'), access: 'editable', required: true, hint: t('core.user.password_hint') })]),
      ],
    },
    {
      key: 'contact',
      title: t('core.user.contact'),
      icon: IconMail,
      column: 'start',
      // Set on the user's page: creating a user takes no email.
      fields: [f.field('email', kinds.email(), { label: t('core.user.email'), access: 'editable', hint: t('core.user.email_hint'), create: false })],
    },
  ]
}

const blank: UserEdit = { login: '', name: '', email: null, password: '' }

// useNewUserFields is the adapter of a new user's page. A password the policy refuses is answered
// with the rules it breaks, above the cards.
export function useNewUserFields() {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const form = useRecordForm(blank)
  const [rules, setRules] = useState<string[]>([])
  const groups = useUserGroups(undefined)
  async function create(v: UserEdit) {
    setRules([])
    try {
      const { id } = await unwrap(api.POST('/users', { body: { login: v.login ?? '', name: v.name, password: v.password ?? '' } }))
      await qc.invalidateQueries({ queryKey: coreKeys.users.all() })
      return id
    } catch (err) {
      if (!(err instanceof ApiError) || err.code !== 'password_weak') throw err
      setRules(passwordErrorText(t, err))
      form.setFocus('password')
      return undefined
    }
  }
  return { form, initial: blank, create, groups, notice: <PasswordRules rules={rules} />, errorFields: { login_taken: 'login' } }
}
