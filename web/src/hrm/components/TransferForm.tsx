import { IconArrowsExchange, IconBriefcase } from '@tabler/icons-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Transfer, type TransferFields, type WorkHistoryItem } from '@/shared/api/hrm'
import { useDocumentMutation } from '@/shared/document'
import { orgUnit } from '@/shared/master'
import { DateField, Form, FormActions, FormSection, OrgUnitField, ReadValue, SelectField, TextField, type ErrorFields } from '@/shared/ui/form'
import { useJobTitles } from '../hooks/useJobTitles'
import { transferDocType } from '../keys'
import { employee } from '../values'
import { EmployeeField } from './EmployeeField'

// Pickers hold ids as strings.
type Values = {
  effective_date: string | null
  org_unit_id: string | null
  job_title_id: string | null
  manager_id: string | null
  reason: string
}

const errorFields: ErrorFields<Values> = {
  transfer_before_hire: 'effective_date',
  transfer_before_last: 'effective_date',
  transfer_after_termination: 'effective_date',
  transfer_legal_entity: 'org_unit_id',
  job_title_inactive: 'job_title_id',
  manager_not_found: 'manager_id',
  manager_cycle: 'manager_id',
  manager_self: 'manager_id',
}

const id = (v: number | null | undefined) => (v == null ? null : String(v))

type Props = {
  // The saved transfer: a draft the user may edit is edited here, otherwise it shows read-only.
  doc?: Transfer
  employeeId: number
  // Where the employee is after their last move: a new transfer starts from it.
  from?: WorkHistoryItem
  onCreated?: (id: number) => Promise<void>
}

// TransferForm creates a transfer, and edits a draft on its page as a whole: one save at the
// version shown. It asks the whole new place; what is left as it was does not change.
export function TransferForm({ doc, employeeId, from, onCreated }: Props) {
  const { t } = useTranslation()
  // One id per opened form: sending it twice returns the document made the first time.
  const [requestId] = useState(() => crypto.randomUUID())
  const titles = useJobTitles().data ?? []
  const ro = doc ? !doc.allowed_actions.includes('edit') : false
  const mutation = useDocumentMutation(transferDocType, doc?.id ?? 0, doc?.version ?? 0)
  const start = doc ?? from
  const next = doc?.next ?? from
  const previous = doc?.previous ?? from
  const title = start?.job_title_id ?? null
  const form = useForm<Values>({
    mode: 'onTouched',
    defaultValues: {
      effective_date: doc?.effective_date ?? null,
      org_unit_id: id(start?.org_unit_id),
      job_title_id: id(title),
      manager_id: id(start?.manager_id),
      reason: doc?.reason ?? '',
    },
  })

  async function save(v: Values) {
    const body: TransferFields = {
      effective_date: v.effective_date ?? '',
      org_unit_id: Number(v.org_unit_id),
      job_title_id: v.job_title_id ? Number(v.job_title_id) : null,
      manager_id: v.manager_id ? Number(v.manager_id) : null,
      reason: v.reason.trim() || null,
    }
    if (doc) {
      await mutation.run((version) => unwrap(api.PUT('/hrm/transfers/{id}', { params: { path: { id: doc.id } }, body: { version, ...body } })))
      return
    }
    const created = await unwrap(api.POST('/hrm/transfers', { body: { request_id: requestId, employee_id: employeeId, ...body } }))
    await onCreated?.(created.id)
  }

  // A retired title stays on offer only to who has it.
  const options = titles.filter((x) => x.active || x.id === title).map((x) => ({ value: String(x.id), label: x.name }))
  const manager = start?.manager_id && next?.manager_code && next.manager_name ? { id: start.manager_id, code: next.manager_code, name: next.manager_name } : undefined
  return (
    <Form form={form} onSubmit={save} errorFields={errorFields}>
      <FormSection title={t('hrm.transfer.section_previous')} icon={IconBriefcase}>
        <ReadValue label={t('hrm.transfer.org_unit')}>{previous && orgUnit.as('reference').render({ name: previous.org_unit_name }, 'detail')}</ReadValue>
        <ReadValue label={t('hrm.transfer.job_title')}>{previous?.job_title_name}</ReadValue>
        <ReadValue label={t('hrm.transfer.manager')}>
          {previous?.manager_name && employee.as('reference').render({ name: previous.manager_name, code: previous.manager_code }, 'detail')}
        </ReadValue>
      </FormSection>
      <FormSection title={t('hrm.transfer.section')} description={ro ? undefined : t('hrm.transfer.section_hint')} icon={IconArrowsExchange}>
        <DateField name="effective_date" label={t('hrm.transfer.date')} description={ro ? undefined : t('hrm.transfer.date_hint')} required readOnly={ro} />
        {ro ? (
          // The unit may be outside those the user can pick, so its name is the document's.
          <ReadValue label={t('hrm.transfer.org_unit')}>{next && orgUnit.as('reference').render({ name: next.org_unit_name }, 'detail')}</ReadValue>
        ) : (
          <OrgUnitField name="org_unit_id" label={t('hrm.transfer.org_unit')} product="hrm" permission="hrm.transfer.edit" required />
        )}
        {ro ? (
          <ReadValue label={t('hrm.transfer.job_title')}>{next?.job_title_name}</ReadValue>
        ) : (
          <SelectField name="job_title_id" label={t('hrm.transfer.job_title')} data={options} clearable />
        )}
        <EmployeeField name="manager_id" label={t('hrm.transfer.manager')} current={manager} managerOf={employeeId} readOnly={ro} />
        <TextField name="reason" label={t('hrm.transfer.reason')} multiline wide maxLength={1000} readOnly={ro} />
      </FormSection>
      {!ro && <FormActions submitLabel={t(doc ? 'hrm.common.save' : 'hrm.common.create_draft')} cancelTo={doc ? undefined : `/hrm/employees/${employeeId}`} />}
      {mutation.dialog}
    </Form>
  )
}
