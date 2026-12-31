import { IconClockHour4 } from '@tabler/icons-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type MyJob, type Overtime } from '@/shared/api/hrm'
import { useDocumentMutation } from '@/shared/document'
import { DateField, DecimalField, Form, FormActions, FormSection, SelectField, TextField, type ErrorFields } from '@/shared/ui/form'
import { overtimeDocType } from '../keys'
import { useRequestPaths } from '../requestPaths'
import { EmployeeField } from './EmployeeField'
import { JobField } from './JobField'

type Values = {
  employee_id: string | null
  date: string | null
  day_kind: string | null
  day_hours: string
  night_hours: string
  reason: string
}

type DayKind = Overtime['day_kind']
// Keyed by the API's day kinds, so tsc fails when that list changes.
const dayKindSet: Record<DayKind, true> = { weekday: true, weekly_off: true, holiday: true }
const dayKinds = Object.keys(dayKindSet) as DayKind[]

const errorFields: ErrorFields<Values> = {
  invalid_overtime_hours: 'day_hours',
  overtime_day_kind_mismatch: 'day_kind',
  not_an_employee: 'employee_id',
}

type Props = {
  // The saved request: a draft the user may edit is edited here, otherwise it shows read-only.
  doc?: Overtime
  // Who a new request is for. Without chooseEmployee it is the user's own.
  self?: { id: number; name: string } | null
  chooseEmployee?: boolean
  // The user's own jobs to choose from instead, and the one they came from.
  jobs?: MyJob[]
  job?: number
  onCreated?: (id: number) => Promise<void>
}

// OvertimeForm creates an overtime request, and edits a draft on its page as a whole: one save
// at the version shown.
export function OvertimeForm({ doc, self, chooseEmployee, jobs, job, onCreated }: Props) {
  const { t } = useTranslation()
  const paths = useRequestPaths('overtime')
  const ro = doc ? !doc.allowed_actions.includes('edit') : false
  const mutation = useDocumentMutation(overtimeDocType, doc?.id ?? 0, doc?.version ?? 0)
  // One id per opened form: sending it twice returns the document made the first time.
  const [requestId] = useState(() => crypto.randomUUID())
  const form = useForm<Values>({
    mode: 'onTouched',
    defaultValues: {
      employee_id: job ? String(job) : self ? String(self.id) : null,
      date: doc?.date ?? null,
      day_kind: doc?.day_kind ?? 'weekday',
      day_hours: doc?.day_hours ?? '0',
      night_hours: doc?.night_hours ?? '0',
      reason: doc?.reason ?? '',
    },
  })

  async function save(v: Values) {
    const fields = {
      date: v.date ?? '',
      day_kind: v.day_kind as DayKind,
      day_hours: v.day_hours || '0',
      night_hours: v.night_hours || '0',
      reason: v.reason.trim() === '' ? null : v.reason.trim(),
    }
    if (doc) {
      await mutation.run((version) => unwrap(api.PUT('/hrm/overtimes/{id}', { params: { path: { id: doc.id } }, body: { version, ...fields } })))
      return
    }
    const employee = (chooseEmployee || jobs) && v.employee_id && Number(v.employee_id) !== self?.id ? Number(v.employee_id) : undefined
    const { id } = await unwrap(api.POST('/hrm/overtimes', { body: { request_id: requestId, employee_id: employee, ...fields } }))
    await onCreated?.(id)
  }

  const inputs = (
    <>
      {!doc && jobs && <JobField jobs={jobs} />}
      {!doc && chooseEmployee && (
        <EmployeeField name="employee_id" label={t('hrm.overtime.employee')} required current={self ? { id: self.id, code: '', name: self.name } : undefined} />
      )}
      <DateField name="date" label={t('hrm.overtime.date')} required readOnly={ro} />
      <SelectField
        name="day_kind"
        label={t('hrm.overtime.day_kind')}
        description={t('hrm.overtime.day_kind_hint')}
        required
        readOnly={ro}
        data={dayKinds.map((k) => ({ value: k, label: t(`hrm.overtime.day_kind.${k}`) }))}
      />
      <DecimalField name="day_hours" label={t('hrm.overtime.day_hours')} description={t('hrm.overtime.hours_hint')} required readOnly={ro} scale={1} step={0.5} min={0} />
      <DecimalField name="night_hours" label={t('hrm.overtime.night_hours')} description={t('hrm.overtime.night_hint')} required readOnly={ro} scale={1} step={0.5} min={0} />
      <TextField name="reason" label={t('hrm.overtime.reason')} multiline maxLength={1000} readOnly={ro} />
    </>
  )

  return (
    <Form form={form} onSubmit={save} errorFields={errorFields}>
      <FormSection title={t('hrm.overtime.section')} description={t('hrm.overtime.section_hint')} icon={IconClockHour4} compact>
        {inputs}
      </FormSection>
      {!ro && <FormActions submitLabel={t(doc ? 'hrm.common.save' : 'hrm.common.create_draft')} cancelTo={doc ? undefined : paths.list} />}
      {mutation.dialog}
    </Form>
  )
}
