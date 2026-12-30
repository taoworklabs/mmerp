import { Anchor, Button, FieldList, Stack } from '@mmerp/ui'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type Employee } from '@/shared/api/hrm'
import { useInvalidateRecord } from '@/shared/area'
import { formatDate } from '@/shared/i18n'
import { ModalFooter } from '@/shared/ui/ModalFooter'
import { Notice } from '@/shared/ui/Notice'
import { FormModal } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { ErrorState } from '@/shared/ui/states'
import { useAction } from '@/shared/ui/useAction'
import { employeeDocType, hrmKeys } from '../keys'
import { EmployeeSelect } from './EmployeeField'

type Found = { id: number; code: string; name: string }

// JoinPersonModal says that another profile is the same person's: it is picked, its papers are
// compared with this one's, and only what they prove can be joined.
export function JoinPersonModal({ employee: e, found, onClose }: { employee: Employee; found?: Found; onClose: () => void }) {
  const { t } = useTranslation()
  const invalidate = useInvalidateRecord()
  const [other, setOther] = useState<number | null>(found?.id ?? null)
  const action = useAction()
  const match = useQuery({
    queryKey: hrmKeys.employees.match(e.id, other ?? 0),
    queryFn: () => unwrap(api.GET('/hrm/employees/{id}/person/{other}', { params: { path: { id: e.id, other: other! } } })),
    enabled: !!other,
    // Papers are read again for each comparison: what was put right meanwhile counts.
    gcTime: 0,
    retry: false,
  })
  const papers = (fields: string[]) => fields.map((f) => t(`hrm.employee.${f}`)).join(', ')
  const joinable = !!match.data && match.data.same.length > 0 && match.data.differs.length === 0
  async function join() {
    const path = { id: e.id, other: other! }
    if (await action.run(() => unwrap(api.PUT('/hrm/employees/{id}/person/{other}', { params: { path } })), { success: t('hrm.employee.joined') })) onClose()
    // Refused too: someone may have joined them, or changed a paper, meanwhile.
    void invalidate(employeeDocType, path.other)
    void invalidate(employeeDocType, e.id)
  }
  return (
    <FormModal open title={t('hrm.employee.join_title', { name: e.full_name })} onOpenChange={onClose}>
      <Stack gap="md">
        {action.error && <ErrorState message={action.error} />}
        <EmployeeSelect label={t('hrm.employee.join_other')} current={found} withTerminated required value={other} onChange={setOther} />
        {!!other && (
          <QueryView query={match}>
            {(m) => (
              <Stack gap="md">
                <FieldList
                  rows={[
                    [t('hrm.employee.full_name'), m.full_name],
                    [t('hrm.employee.legal_entity'), m.employee.legal_entity_name],
                    [t('hrm.employee.org_unit'), m.employee.org_unit_name],
                    [t('hrm.employee.hire_date'), formatDate(m.employee.hire_date)],
                    ...(m.employee.termination_date ? [[t('hrm.employee.termination_date'), formatDate(m.employee.termination_date)] as [string, string]] : []),
                    ...(m.same.length > 0 ? [[t('hrm.employee.join_same'), papers(m.same)] as [string, string]] : []),
                  ]}
                />
                {m.differs.length > 0 && (
                  <Notice tone="danger" title={t('hrm.employee.join_differs', { papers: papers(m.differs) })}>
                    {t('hrm.employee.join_differs_hint')}
                  </Notice>
                )}
                {m.differs.length === 0 && m.same.length === 0 && (
                  <Notice tone="warning" title={t('hrm.employee.join_unproven')}>
                    {t('hrm.employee.join_unproven_hint')}
                  </Notice>
                )}
                {m.deducted_twice && (
                  <Notice tone="warning">
                    {t('hrm.employee.join_deducted_twice')}
                    {m.deducted_on.map((p) => (
                      <div key={p.id}>
                        <Anchor render={<Link to={`/hrm/payrolls/${p.id}`} />}>{p.number}</Anchor>
                        {` · ${p.legal_entity_name}`}
                      </div>
                    ))}
                  </Notice>
                )}
                {joinable && <Notice tone="info">{t('hrm.employee.join_note')}</Notice>}
              </Stack>
            )}
          </QueryView>
        )}
        <ModalFooter>
          <Button variant="subtle" tone="neutral" onClick={onClose}>
            {t('hrm.common.cancel')}
          </Button>
          <Button disabled={!joinable} onClick={() => void join()}>
            {t('hrm.employee.join_submit')}
          </Button>
        </ModalFooter>
      </Stack>
    </FormModal>
  )
}
