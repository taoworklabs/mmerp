import { Anchor, Button, FieldList } from '@mmerp/ui'
import { IconAddressBook, IconClockHour4, IconEye, IconEyeOff, IconLock, IconUser } from '@tabler/icons-react'
import { useState, type ReactNode } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type Employee } from '@/shared/api/hrm'
import { useInvalidateRecord } from '@/shared/area'
import { useMe } from '@/shared/auth/me'
import { formatDate, today } from '@/shared/i18n'
import { MissingValue } from '@/shared/ui/MissingValue'
import { EditablePanel, Form, FormActions, FormFields, OrgUnitField, SelectField, SensitiveValue, TextField } from '@/shared/ui/form'
import { FormModal } from '@/shared/ui/page'
import { icon } from '@/shared/ui/theme'
import { useDocumentMutation } from '@/shared/document'
import { employeeDocType } from '../keys'
import { tenure } from '../tenure'
import { EmployeeField } from './EmployeeField'
import { EmployeeLink } from './EmployeeLink'
import { useShiftTypes } from '../hooks/useShifts'
import { MainFields, PersonalFields, revealSensitive, SensitiveFields, sensitiveFields, useEmployeeForm } from './EmployeeForm'

type Part = 'main' | 'personal' | 'sensitive'
// A move is saved like any edit, through a form that holds only what it changes.
export type Move = 'transfer'

// EmployeeProfile is an employee's values in three cards, each read as label–value pairs and
// edited in place. A card shows every value its form edits, those in the page header included, so
// what can be changed is where it is read. An empty value offers to fill it in.
export function EmployeeProfile({ employee: e, onSaved }: { employee: Employee; onSaved: () => Promise<void> }) {
  const { t } = useTranslation()
  const me = useMe()
  const invalidate = useInvalidateRecord()
  // Bumped by each save and by "Hide all", so a sensitive value shown before is masked again.
  const [saves, setSaves] = useState(0)
  // "Show all": every sensitive value with one, each an audited read of its own.
  const [all, setAll] = useState(false)
  const canSensitive = e.allowed_actions.includes('view_sensitive')
  const anySensitive = sensitiveFields.some((f) => e.sensitive[f])
  const canEdit = e.allowed_actions.includes('edit')
  const now = today(me.timezone)
  const shifts = useShiftTypes().data ?? []
  const shiftName = (id: number | undefined) => shifts.find((x) => x.id === id)?.name
  const saved = async () => {
    await onSaved()
    setAll(false)
    setSaves((n) => n + 1)
  }
  const toggleAll = () => {
    if (all) setSaves((n) => n + 1)
    setAll(!all)
  }
  const edit = (part: Part) => (close: () => void) => <PartForm employee={e} part={part} onClose={close} onSaved={saved} />
  const canAttendance = e.allowed_actions.includes('edit_attendance')
  // An empty value: "+ Bổ sung" opening the card's form for who may edit that card.
  const or = (open: () => void, label: string, value: ReactNode, editable = canEdit) => value || <MissingValue label={label} onAdd={editable ? open : undefined} />

  return (
    <>
      <EditablePanel title={t('hrm.employee.section.main')} icon={IconUser} editable={canEdit} edit={edit('main')}>
        {(open) => (
          <FieldList
            stacked
            rows={[
              [t('hrm.employee.full_name'), e.full_name],
              [t('hrm.employee.code'), e.code],
              [t('hrm.employee.org_unit'), e.org_unit_name],
              [t('hrm.employee.hire_date'), formatDate(e.hire_date)],
              [
                t('hrm.employee.manager'),
                or(open, t('hrm.employee.manager'), e.manager_id && e.manager_code && e.manager_name && <EmployeeLink id={e.manager_id}>{`${e.manager_code} · ${e.manager_name}`}</EmployeeLink>),
              ],
              [t('hrm.employee.user_login'), or(open, t('hrm.employee.user_login'), e.user_login)],
              // Leaving is recorded by a termination; the date shows once there is one, with the termination.
              ...(e.termination_date ? [[t('hrm.employee.termination_date'), formatDate(e.termination_date)] as [string, ReactNode]] : []),
              ...(e.termination
                ? [[t('hrm.employee.termination'), <Anchor key="t" render={<Link to={`/hrm/terminations/${e.termination.id}`} />}>{e.termination.number}</Anchor>] as [string, ReactNode]]
                : []),
            ]}
          />
        )}
      </EditablePanel>
      <EditablePanel title={t('hrm.employee.section.personal')} icon={IconAddressBook} editable={canEdit} edit={edit('personal')}>
        {(open) => (
          <FieldList
            stacked
            rows={[
              [
                t('hrm.employee.date_of_birth'),
                or(open, t('hrm.employee.date_of_birth'), e.date_of_birth && `${formatDate(e.date_of_birth)} (${t('hrm.employee.age', { count: tenure(e.date_of_birth, now).years })})`),
              ],
              [t('hrm.employee.gender'), or(open, t('hrm.employee.gender'), e.gender && t(`hrm.employee.gender.${e.gender}`))],
              [
                t('hrm.employee.phone'),
                or(open, t('hrm.employee.phone'), e.phone && <Anchor href={`tel:${e.phone.replace(/\s/g, '')}`}>{e.phone}</Anchor>),
              ],
              [t('hrm.employee.email'), or(open, t('hrm.employee.email'), e.email && <Anchor href={`mailto:${e.email}`}>{e.email}</Anchor>)],
              [t('hrm.employee.address'), or(open, t('hrm.employee.address'), e.address), 'wide'],
            ]}
          />
        )}
      </EditablePanel>
      <EditablePanel
        title={t('hrm.employee.section.attendance')}
        icon={IconClockHour4}
        editable={canAttendance}
        edit={(close) => <AttendanceForm employee={e} onClose={close} onSaved={saved} />}
      >
        {(open) => (
          <FieldList
            stacked
            rows={[
              [t('hrm.employee.shift'), or(open, t('hrm.employee.shift'), shiftName(e.shift_type_id ?? undefined), canAttendance)],
              [t('hrm.employee.attendance_code'), or(open, t('hrm.employee.attendance_code'), e.attendance_code, canAttendance)],
            ]}
          />
        )}
      </EditablePanel>
      {/* Masked in both views: showing a value is its own audited read, editing or not. */}
      <EditablePanel
        title={t('hrm.employee.section.sensitive')}
        icon={IconLock}
        editable={canEdit}
        edit={edit('sensitive')}
        actions={
          canSensitive &&
          anySensitive && (
            <Button variant="subtle" leftSection={all ? <IconEyeOff {...icon.button} /> : <IconEye {...icon.button} />} onClick={toggleAll}>
              {t(all ? 'shared.sensitive.hide_all' : 'shared.sensitive.show_all')}
            </Button>
          )
        }
      >
        <FieldList
          key={saves}
          stacked
          rows={sensitiveFields.map((f) => [
            t(`hrm.employee.${f}`),
            <SensitiveValue
              key={f}
              label={t(`hrm.employee.${f}`)}
              present={e.sensitive[f]}
              tail={e.sensitive_tail[f]}
              revealAll={all}
              canView={canSensitive}
              reveal={async () => {
                const value = await revealSensitive(e.id, f)()
                // Each reveal is a read in the activity feed beside it.
                void invalidate(employeeDocType, e.id)
                return value
              }}
            />,
          ])}
        />
      </EditablePanel>
    </>
  )
}

// PartForm edits one part in its card with a form holding the whole employee: the API saves it as a whole.
function PartForm({ employee: e, part, onClose, onSaved }: { employee: Employee; part: Part; onClose: () => void; onSaved: () => Promise<void> }) {
  const { t } = useTranslation()
  const { form, save, errorFields, dialog } = useEmployeeForm(
    e,
    async () => {
      await onSaved()
      onClose()
    },
    onClose,
  )
  return (
    // Errors mapped to a field belong to the main part; elsewhere they show as the form's banner.
    <Form form={form} onSubmit={save} errorFields={part === 'main' ? errorFields : undefined}>
      <FormFields>
        {part === 'main' && <MainFields employee={e} />}
        {part === 'personal' && <PersonalFields />}
        {part === 'sensitive' && <SensitiveFields employee={e} canView={e.allowed_actions.includes('view_sensitive')} canEdit />}
      </FormFields>
      <FormActions submitLabel={t('hrm.common.save')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      {dialog}
    </Form>
  )
}

// MoveModal moves an employee to another department (and manager).
export function MoveModal({ employee: e, move, onClose, onSaved }: { employee: Employee; move: Move; onClose: () => void; onSaved: () => Promise<void> }) {
  const { t } = useTranslation()
  const { form, save, errorFields, dialog } = useEmployeeForm(
    e,
    async () => {
      await onSaved()
      onClose()
    },
    onClose,
  )
  return (
    <FormModal open title={t(`hrm.employee.${move}_title`, { name: e.full_name })} onOpenChange={onClose}>
      <Form form={form} onSubmit={save} errorFields={errorFields}>
        <OrgUnitField name="org_unit_id" label={t('hrm.employee.org_unit')} required product="hrm" permission="hrm.employee.edit" />
        <EmployeeField
          name="manager_id"
          label={t('hrm.employee.manager')}
          managerOf={e.id}
          current={e.manager_id && e.manager_code && e.manager_name ? { id: e.manager_id, code: e.manager_code, name: e.manager_name } : undefined}
        />
        <FormActions submitLabel={t(`hrm.employee.${move}`)} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
        {dialog}
      </Form>
    </FormModal>
  )
}

type AttendanceValues = { shift_type_id: string | null; attendance_code: string }

// AttendanceForm edits how attendance knows the employee: default shift and time clock ID.
function AttendanceForm({ employee: e, onClose, onSaved }: { employee: Employee; onClose: () => void; onSaved: () => Promise<void> }) {
  const { t } = useTranslation()
  const shifts = (useShiftTypes().data ?? [])
    .filter((x) => x.active || x.id === e.shift_type_id)
    .map((x) => ({ value: String(x.id), label: `${x.name} (${x.start_time}–${x.end_time})` }))
  // The version the card was opened on, as in useEmployeeForm.
  const [version] = useState(e.version)
  const mutation = useDocumentMutation(employeeDocType, e.id, version, { message: t('hrm.employee.conflict'), onReload: onClose })
  const form = useForm<AttendanceValues>({
    mode: 'onBlur',
    defaultValues: { shift_type_id: e.shift_type_id ? String(e.shift_type_id) : null, attendance_code: e.attendance_code ?? '' },
  })
  async function save(v: AttendanceValues) {
    const code = v.attendance_code.trim()
    await mutation.run((at) =>
      unwrap(
        api.PUT('/hrm/employees/{id}/attendance', {
          params: { path: { id: e.id } },
          body: { shift_type_id: v.shift_type_id ? Number(v.shift_type_id) : null, attendance_code: code || null, version: at },
        }),
      ),
    )
    await onSaved()
    onClose()
  }
  return (
    <Form form={form} onSubmit={save} errorFields={{ attendance_code_taken: 'attendance_code', shift_type_inactive: 'shift_type_id' }}>
      <FormFields>
        <SelectField name="shift_type_id" label={t('hrm.employee.shift')} description={t('hrm.employee.shift_hint')} data={shifts} clearable />
        <TextField name="attendance_code" label={t('hrm.employee.attendance_code')} description={t('hrm.employee.attendance_code_hint')} maxLength={50} short />
      </FormFields>
      <FormActions submitLabel={t('hrm.common.save')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      {mutation.dialog}
    </Form>
  )
}
