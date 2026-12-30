import { IconCalendarEvent } from '@tabler/icons-react'
import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Leave, type MyJob } from '@/shared/api/hrm'
import { useDocumentMutation } from '@/shared/document'
import { formatDecimal } from '@/shared/i18n'
import { CheckboxField, DateField, DecimalField, Form, FormActions, FormSection, SelectField, TextField, type ErrorFields } from '@/shared/ui/form'
import { useLeaveTypes, useLeaveWorkingDays } from '../hooks/useLeave'
import { EmployeeField } from './EmployeeField'
import { JobField } from './JobField'
import { leaveDocType } from '../keys'
import { useRequestPaths } from '../requestPaths'
import { leaveDays } from '../leaveDays'

type Values = {
  employee_id: string | null
  leave_type_id: string | null
  start_date: string | null
  end_date: string | null
  days: string
  start_half: boolean
  end_half: boolean
  reason: string
}

const errorFields: ErrorFields<Values> = {
  invalid_leave_days: 'days',
  leave_days_changed: 'days',
  leave_days_exceed_working_days: 'days',
  leave_days_exceed_type_max: 'days',
  leave_end_before_start: 'end_date',
  leave_half_days: 'end_half',
  leave_no_working_days: 'start_date',
  leave_overlaps: 'start_date',
  leave_spans_years: 'end_date',
  leave_type_inactive: 'leave_type_id',
  not_an_employee: 'employee_id',
}

type Props = {
  // The saved draft, which the user may edit.
  doc?: Leave
  // Who a new request is for. Without chooseEmployee it is the user's own.
  self?: { id: number; name: string } | null
  chooseEmployee?: boolean
  // The user's own jobs to choose from instead, and the one they came from.
  jobs?: MyJob[]
  job?: number
  onCreated?: (id: number) => Promise<void>
}

// LeaveForm creates a leave request, and edits a draft on its page as a whole: one save at the
// version shown, the server counting the days again.
export function LeaveForm({ doc, self, chooseEmployee, jobs, job, onCreated }: Props) {
  const { t } = useTranslation()
  const paths = useRequestPaths('leave')
  const mutation = useDocumentMutation(leaveDocType, doc?.id ?? 0, doc?.version ?? 0)
  // One id per opened form: sending it twice returns the document made the first time.
  const [requestId] = useState(() => crypto.randomUUID())
  const types = useLeaveTypes()
  const form = useForm<Values>({
    mode: 'onTouched',
    defaultValues: {
      employee_id: job ? String(job) : self ? String(self.id) : null,
      leave_type_id: doc ? String(doc.leave_type_id) : null,
      start_date: doc?.start_date ?? null,
      end_date: doc?.end_date ?? null,
      days: doc?.days ?? '',
      start_half: !!doc?.start_half,
      end_half: !!doc?.end_half,
      reason: doc?.reason ?? '',
    },
  })
  // The day count comes from the calendar: the working days of the range less the half days,
  // shown as soon as both dates are known.
  const [start, end, chosen, typeID, startHalf, endHalf] = form.watch(['start_date', 'end_date', 'employee_id', 'leave_type_id', 'start_half', 'end_half'])
  const forEmployee = doc ? doc.employee_id : chosen && Number(chosen) !== self?.id ? Number(chosen) : undefined
  const working = useLeaveWorkingDays(start, end, forEmployee)
  const oneDay = !!start && start === end
  const computed = working.data ? leaveDays(working.data.working_days, startHalf, !oneDay && endHalf) : null
  useEffect(() => {
    // Cleared with a date; kept while a count loads, so a saved count does not blink away.
    if (computed !== null || !start || !end) form.setValue('days', computed ?? '')
  }, [form, computed, start, end])
  // The chosen kind's own rules, shown before they refuse anything.
  const kind = types.data?.find((x) => String(x.id) === typeID)
  const daysHint = [
    t('hrm.leave.days_hint'),
    working.data && t('hrm.leave.working_days', { days: working.data.working_days }),
    kind?.max_days && t('hrm.leave.type_max_days', { days: formatDecimal(kind.max_days) }),
  ]
    .filter(Boolean)
    .join(' ')
  // Inactive kinds stay visible on requests that already use them.
  const options = (types.data ?? []).filter((x) => x.active || String(x.id) === form.getValues('leave_type_id')).map((x) => ({ value: String(x.id), label: x.name }))

  async function save(v: Values) {
    const fields = {
      leave_type_id: Number(v.leave_type_id),
      start_date: v.start_date ?? '',
      end_date: v.end_date ?? '',
      // The count the user saw: refused if the calendar now gives another.
      days: v.days === '' ? undefined : v.days,
      start_half: v.start_half,
      end_half: !oneDay && v.end_half,
      reason: v.reason.trim() === '' ? null : v.reason.trim(),
    }
    if (doc) {
      await mutation.run((version) => unwrap(api.PUT('/hrm/leaves/{id}', { params: { path: { id: doc.id } }, body: { version, ...fields } })))
      return
    }
    const employee = (chooseEmployee || jobs) && v.employee_id && Number(v.employee_id) !== self?.id ? Number(v.employee_id) : undefined
    const { id } = await unwrap(api.POST('/hrm/leaves', { body: { request_id: requestId, employee_id: employee, ...fields } }))
    await onCreated?.(id)
  }

  const inputs = (
    <>
      {!doc && jobs && <JobField jobs={jobs} />}
      {!doc && chooseEmployee && (
        <EmployeeField name="employee_id" label={t('hrm.leave.employee')} required current={self ? { id: self.id, code: '', name: self.name } : undefined} />
      )}
      <SelectField
        name="leave_type_id"
        label={t('hrm.leave.type')}
        description={kind?.requires_attachment ? t('hrm.leave.type_needs_attachment') : undefined}
        required
        data={options}
      />
      <DateField name="start_date" label={t('hrm.leave.start_date')} required />
      <DateField name="end_date" label={t('hrm.leave.end_date')} description={daysHint} required />
      <CheckboxField name="start_half" label={oneDay ? t('hrm.leave.half_day') : t('hrm.leave.start_half')} />
      {!oneDay && <CheckboxField name="end_half" label={t('hrm.leave.end_half')} />}
      <DecimalField name="days" label={t('hrm.leave.days')} readOnly scale={1} />
      <TextField name="reason" label={t('hrm.leave.reason')} description={t('hrm.leave.reason_hint')} multiline maxLength={1000} />
    </>
  )

  return (
    <Form form={form} onSubmit={save} errorFields={errorFields}>
      <FormSection title={t('hrm.leave.section')} description={t('hrm.leave.section_hint')} icon={IconCalendarEvent} compact>
        {inputs}
      </FormSection>
      {/* A kind that needs a file is sent from the draft, where the file is added. */}
      <FormActions submitLabel={t(doc ? 'hrm.common.save' : 'hrm.common.create_draft')} cancelTo={doc ? undefined : paths.list} noSend={kind?.requires_attachment} />
      {mutation.dialog}
    </Form>
  )
}
