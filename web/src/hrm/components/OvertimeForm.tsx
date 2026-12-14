import { IconClockHour4 } from '@tabler/icons-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Overtime } from '@/shared/api/hrm'
import { DateField, DecimalField, Form, FormActions, FormSection, SelectField, TextField, type ErrorFields } from '@/shared/ui/form'
import { useRequestPaths } from '../requestPaths'
import { EmployeeField } from './EmployeeField'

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
  // Who the request is for. Without chooseEmployee it is the user's own.
  self?: { id: number; name: string } | null
  chooseEmployee?: boolean
  onCreated?: (id: number) => Promise<void>
}

// OvertimeForm creates an overtime request; a draft is edited a field at a time on its page.
export function OvertimeForm({ self, chooseEmployee, onCreated }: Props) {
  const { t } = useTranslation()
  const paths = useRequestPaths('overtime')
  // One id per opened form: sending it twice returns the document made the first time.
  const [requestId] = useState(() => crypto.randomUUID())
  const form = useForm<Values>({
    mode: 'onBlur',
    defaultValues: {
      employee_id: self ? String(self.id) : null,
      date: null,
      day_kind: 'weekday',
      day_hours: '0',
      night_hours: '0',
      reason: '',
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
    const employee = chooseEmployee && v.employee_id && Number(v.employee_id) !== self?.id ? Number(v.employee_id) : undefined
    const { id } = await unwrap(api.POST('/hrm/overtimes', { body: { request_id: requestId, employee_id: employee, ...fields } }))
    await onCreated?.(id)
  }

  const inputs = (
    <>
      {chooseEmployee && (
        <EmployeeField name="employee_id" label={t('hrm.overtime.employee')} required current={self ? { id: self.id, code: '', name: self.name } : undefined} />
      )}
      <DateField name="date" label={t('hrm.overtime.date')} required />
      <SelectField
        name="day_kind"
        label={t('hrm.overtime.day_kind')}
        description={t('hrm.overtime.day_kind_hint')}
        required
       
        data={dayKinds.map((k) => ({ value: k, label: t(`hrm.overtime.day_kind.${k}`) }))}
      />
      <DecimalField name="day_hours" label={t('hrm.overtime.day_hours')} description={t('hrm.overtime.hours_hint')} required scale={1} step={0.5} min={0} />
      <DecimalField name="night_hours" label={t('hrm.overtime.night_hours')} description={t('hrm.overtime.night_hint')} required scale={1} step={0.5} min={0} />
      <TextField name="reason" label={t('hrm.overtime.reason')} multiline maxLength={1000} />
    </>
  )

  return (
    <Form form={form} onSubmit={save} errorFields={errorFields}>
      <FormSection title={t('hrm.overtime.section')} description={t('hrm.overtime.section_hint')} icon={IconClockHour4} compact>
        {inputs}
      </FormSection>
      <FormActions submitLabel={t('hrm.common.create_draft')} cancelTo={paths.list} />
    </Form>
  )
}
