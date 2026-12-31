import { Button } from '@mmerp/ui'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Employee } from '@/shared/api/hrm'
import { Notice } from '@/shared/ui/Notice'
import { ErrorState } from '@/shared/ui/states'
import { hrmKeys } from '../keys'
import { EmployeeLink } from './EmployeeLink'

// SameNationalID warns that the national ID of the profile is on another that is not joined to it:
// insurance and deductions count them as two people, and their payrolls are not sent.
export function SameNationalID({ employee: e, onJoin }: { employee: Employee; onJoin: (other: { id: number; code: string; name: string }) => void }) {
  const { t } = useTranslation()
  const query = useQuery({
    queryKey: hrmKeys.employees.sameNationalID(e.id),
    queryFn: () => unwrap(api.GET('/hrm/employees/{id}/same-national-id', { params: { path: { id: e.id } } })),
    enabled: e.allowed_actions.includes('view_sensitive') && e.sensitive.national_id,
  })
  const { data } = query
  if (query.isError) return <ErrorState queries={[query]} />
  if (!data || data.employees.length + data.hidden === 0) return null
  return (
    <Notice tone="warning" title={t('hrm.employee.same_national_id')}>
      {t('hrm.employee.same_national_id_hint')}
      {data.employees.map((x) => (
        <div key={x.id}>
          <EmployeeLink id={x.id}>{x.code}</EmployeeLink>
          {` · ${x.org_unit_name} `}
          {e.allowed_actions.includes('join_person') && (
            <Button variant="subtle" onClick={() => onJoin({ id: x.id, code: x.code, name: x.org_unit_name })}>
              {t('hrm.employee.join')}
            </Button>
          )}
        </div>
      ))}
      {data.hidden > 0 && <div>{t('hrm.employee.same_national_id_hidden', { count: data.hidden })}</div>}
    </Notice>
  )
}
