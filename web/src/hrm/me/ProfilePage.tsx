import { FieldList, Stack } from '@mmerp/ui'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { api, unwrap } from '@/shared/api/hrm'
import { formatDate } from '@/shared/i18n'
import { orgUnit } from '@/shared/master'
import { Page } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { Section } from '@/shared/ui/Section'
import { Unavailable } from '@/shared/ui/value'
import { code, email, phone } from '@/shared/value'
import { hrmKeys } from '../keys'
import { employee } from '../values'
import { useJob } from './useJob'

// ProfilePage: the user's own record, read only; changes go through HR.
export function ProfilePage() {
  const { t } = useTranslation()
  const { job, chooser } = useJob()
  const q = useQuery({ queryKey: hrmKeys.me.profile(job), queryFn: () => unwrap(api.GET('/hrm/me', { params: { query: { employee_id: job } } })) })
  return (
    <Page title={t('hrm.me.profile.title')} description={t('hrm.me.profile.description')} centered>
      {chooser}
      <QueryView query={q}>
        {(p) => {
          const dash = <Unavailable why="absent" />
          const date = (d: string | null): ReactNode => (d ? formatDate(d) : dash)
          return (
            <Stack gap="lg">
              <Section title={t('hrm.me.profile.general')}>
                <FieldList
                  rows={[
                    [t('hrm.employee.code'), code.render(p.code, 'detail')],
                    [t('hrm.employee.full_name'), p.full_name],
                    [t('hrm.employee.date_of_birth'), date(p.date_of_birth)],
                    [t('hrm.employee.gender'), p.gender ? t(`hrm.employee.gender.${p.gender}`) : dash],
                    [t('hrm.employee.phone'), phone.render(p.phone, 'detail')],
                    [t('hrm.employee.email'), email.render(p.email, 'detail')],
                    [t('hrm.employee.address'), p.address ?? dash, 'wide'],
                  ]}
                />
              </Section>
              <Section title={t('hrm.me.profile.work')}>
                <FieldList
                  rows={[
                    [t('hrm.employee.org_unit'), orgUnit.as('reference').render({ name: p.org_unit_name }, 'detail')],
                    [t('hrm.employee.manager'), employee.as('reference').render(p.manager_name ? { name: p.manager_name } : null, 'detail')],
                    [t('hrm.employee.hire_date'), formatDate(p.hire_date)],
                    [t('hrm.employee.termination_date'), date(p.termination_date)],
                  ]}
                />
              </Section>
              {p.contract && (
                <Section title={t('hrm.me.profile.contract')}>
                  <FieldList
                    rows={[
                      [t('hrm.contract.field.contract_type'), p.contract.type_name],
                      [t('hrm.contract.field.start_date'), formatDate(p.contract.start_date)],
                      [t('hrm.contract.field.end_date'), p.contract.end_date ? formatDate(p.contract.end_date) : t('hrm.contract.no_end')],
                    ]}
                  />
                </Section>
              )}
            </Stack>
          )
        }}
      </QueryView>
    </Page>
  )
}
