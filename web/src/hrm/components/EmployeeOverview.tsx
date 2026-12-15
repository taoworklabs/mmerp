import { Anchor, Button } from '@mmerp/ui'
import { IconAddressBook, IconClockHour4, IconEye, IconEyeOff, IconLock, IconUser } from '@tabler/icons-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type Employee, type EmployeePatch } from '@/shared/api/hrm'
import { useInvalidateRecord } from '@/shared/area'
import { useMe } from '@/shared/auth/me'
import { defineFields, kinds, type FieldGroup } from '@/shared/detail'
import { formatDate, today } from '@/shared/i18n'
import { icon } from '@/shared/ui/theme'
import { useShiftTypes } from '../hooks/useShifts'
import { employeeDocType } from '../keys'
import { tenure } from '../tenure'
import { EmployeeLink } from './EmployeeLink'
import { employeeKind } from './employeeKinds'

export const sensitiveFields = ['national_id', 'social_insurance_no', 'tax_code', 'bank_account'] as const
type SensitiveName = (typeof sensitiveFields)[number]

// revealSensitive fetches one sensitive value; the backend audits each call.
const revealSensitive = async (id: number, field: SensitiveName) => {
  const { value } = await unwrap(api.GET('/hrm/employees/{id}/sensitive/{field}', { params: { path: { id, field } } }))
  return value
}

// EmployeeEdit is the employee as its pages edit it: the fields PATCH takes, the code (asked only
// when creating), and the attendance fields, which have a permission and an endpoint of their own.
export type EmployeeEdit = Omit<EmployeePatch, '$schema'> & { code?: string | null; shift_type_id?: number | null; attendance_code?: string | null }

const f = defineFields<EmployeeEdit>()

// A new employee: nothing filled in yet.
const blank: EmployeeEdit = {
  code: null,
  full_name: '',
  date_of_birth: null,
  gender: null,
  phone: null,
  email: null,
  address: null,
  manager_id: null,
  user_login: null,
  shift_type_id: null,
  attendance_code: null,
}

function editModel(e: Employee): EmployeeEdit {
  return {
    code: e.code,
    full_name: e.full_name,
    date_of_birth: e.date_of_birth ?? null,
    gender: e.gender ?? null,
    phone: e.phone ?? null,
    email: e.email ?? null,
    address: e.address ?? null,
    org_unit_id: e.org_unit_id,
    manager_id: e.manager_id ?? null,
    user_login: e.user_login ?? null,
    hire_date: e.hire_date,
    shift_type_id: e.shift_type_id ?? null,
    attendance_code: e.attendance_code ?? null,
  }
}

// API errors shown at the field they are about.
const errorFields: Record<string, keyof EmployeeEdit> = {
  employee_code_taken: 'code',
  user_not_found: 'user_login',
  user_already_linked: 'user_login',
  manager_not_found: 'manager_id',
  manager_cycle: 'manager_id',
  manager_self: 'manager_id',
}

// useEmployeeFields is the adapter of the employee's pages: the values they show, who may edit
// which, and how they are saved. On the employee's page a profile field goes by PATCH, the
// attendance fields by their own PUT, each on the version shown, then the employee and its
// activity are refreshed. Without an employee it is the new one, created at once by POST with what
// the list's actions allow; the attendance is set on the page once the employee exists.
export function useEmployeeFields(e: Employee | undefined, actions: string[] = []) {
  const { t } = useTranslation()
  const me = useMe()
  const invalidate = useInvalidateRecord()
  // "Hiện tất cả": every sensitive value with one, each an audited read of its own.
  const [all, setAll] = useState(false)
  const shifts = useShiftTypes().data ?? []
  const can = (a: string) => (e ? e.allowed_actions : actions).includes(a)
  // A new employee is only created with create allowed, so all it asks is editable.
  const edit = !e || can('edit') ? 'editable' : 'readonly'
  const attendance = can('edit_attendance') ? 'editable' : 'readonly'
  const canSensitive = can('view_sensitive')
  const now = today(me.timezone)
  const manager = e?.manager_id && e.manager_code && e.manager_name ? { id: e.manager_id, code: e.manager_code, name: e.manager_name } : undefined
  const refresh = () => invalidate(employeeDocType, e!.id)

  async function save(patch: Partial<EmployeeEdit>) {
    if (!e) return
    if ('shift_type_id' in patch || 'attendance_code' in patch) {
      const body = {
        shift_type_id: 'shift_type_id' in patch ? (patch.shift_type_id ?? null) : (e.shift_type_id ?? null),
        attendance_code: 'attendance_code' in patch ? (patch.attendance_code ?? null) : (e.attendance_code ?? null),
        version: e.version,
      }
      await unwrap(api.PUT('/hrm/employees/{id}/attendance', { params: { path: { id: e.id } }, body }))
    } else {
      await unwrap(api.PATCH('/hrm/employees/{id}', { params: { path: { id: e.id } }, body: { ...patch, version: e.version } }))
    }
    // A saved value is masked again, like after any change.
    setAll(false)
    await refresh()
  }

  async function create(v: Partial<EmployeeEdit>) {
    const body = {
      // Left empty, the next code of the employees' series.
      code: v.code ?? undefined,
      full_name: v.full_name ?? '',
      date_of_birth: v.date_of_birth ?? null,
      gender: v.gender ?? null,
      phone: v.phone ?? null,
      email: v.email ?? null,
      address: v.address ?? null,
      org_unit_id: v.org_unit_id!,
      manager_id: v.manager_id ?? null,
      user_login: v.user_login ?? null,
      hire_date: v.hire_date!,
      termination_date: null,
      sensitive: v.sensitive,
    }
    const { id } = await unwrap(api.POST('/hrm/employees', { body }))
    return id
  }

  const sensitive = sensitiveFields.map((name) => {
    const label = t(`hrm.employee.${name}`)
    return f.custom(
      name,
      kinds.sensitive({
        label,
        present: !!e?.sensitive[name],
        tail: e?.sensitive_tail[name],
        canView: canSensitive,
        revealAll: all,
        reveal: async () => {
          const value = await revealSensitive(e!.id, name)
          // Each reveal is a read in the activity.
          void refresh()
          return value
        },
        // A new version, or "Ẩn tất cả", masks a value shown before.
        key: `${e?.version}-${all}`,
      }),
      {
        label,
        // Without the permission a new employee's values are left for someone who has it.
        access: e ? (can('edit') && canSensitive ? 'editable' : 'readonly') : canSensitive ? 'editable' : 'hidden',
        value: e?.sensitive[name] ? label : null,
        start: '',
        hint: e ? t('shared.detail.sensitive_hint') : undefined,
        editLabel: t('shared.detail.replace', { label }),
        // A new employee sends only the values typed in; on the page '' clears one.
        toPatch: (v) => (e || v ? { sensitive: { [name]: v ?? '' } } : {}),
      },
    )
  })

  const groups: FieldGroup<EmployeeEdit>[] = [
    {
      key: 'main',
      title: t('hrm.employee.section.main'),
      icon: IconUser,
      column: 'start',
      fields: [
        f.field('full_name', kinds.text({ maxLength: 200 }), { label: t('hrm.employee.full_name'), access: edit, required: true }),
        // Given when the employee is created (or taken from the series), never changed after.
        f.field('code', kinds.text({ maxLength: 50 }), { label: t('hrm.employee.code'), access: e ? 'readonly' : 'editable', hint: e ? undefined : t('shared.form.code_hint') }),
        f.field('org_unit_id', kinds.orgUnit({ product: 'hrm', permission: 'hrm.employee.edit' }), {
          label: t('hrm.employee.org_unit'),
          access: edit,
          required: true,
          display: () => e?.org_unit_name,
        }),
        f.field('manager_id', employeeKind({ current: manager, managerOf: e?.id }), {
          label: t('hrm.employee.manager'),
          access: edit,
          display: () => manager && <EmployeeLink id={manager.id}>{`${manager.code} · ${manager.name}`}</EmployeeLink>,
        }),
        f.field('hire_date', kinds.date(), { label: t('hrm.employee.hire_date'), access: edit, required: true }),
        f.field('user_login', kinds.text({ maxLength: 200 }), { label: t('hrm.employee.user_login'), access: edit, hint: t('hrm.employee.user_login_hint') }),
        // Leaving is recorded by a termination; the date shows once there is one, with the termination.
        ...(e?.termination_date ? [f.derived('termination_date', { label: t('hrm.employee.termination_date'), value: formatDate(e.termination_date) })] : []),
        ...(e?.termination
          ? [
              f.derived('termination', {
                label: t('hrm.employee.termination'),
                value: <Anchor render={<Link to={`/hrm/terminations/${e.termination.id}`} />}>{e.termination.number}</Anchor>,
              }),
            ]
          : []),
      ],
    },
    {
      key: 'personal',
      title: t('hrm.employee.section.personal'),
      icon: IconAddressBook,
      column: 'end',
      fields: [
        f.field('date_of_birth', kinds.date(), {
          label: t('hrm.employee.date_of_birth'),
          access: edit,
          display: (v) => `${formatDate(v)} (${t('hrm.employee.age', { count: tenure(v, now).years })})`,
        }),
        f.field('gender', kinds.select(['male', 'female', 'other'].map((g) => ({ value: g, label: t(`hrm.employee.gender.${g}`) }))), {
          label: t('hrm.employee.gender'),
          access: edit,
        }),
        f.field('phone', kinds.phone(), { label: t('hrm.employee.phone'), access: edit }),
        f.field('email', kinds.email(), { label: t('hrm.employee.email'), access: edit }),
        f.field('address', kinds.textarea({ maxLength: 500 }), { label: t('hrm.employee.address'), access: edit, wide: true }),
      ],
    },
    {
      key: 'attendance',
      title: t('hrm.employee.section.attendance'),
      icon: IconClockHour4,
      column: 'start',
      fields: [
        f.field(
          'shift_type_id',
          kinds.selectId(shifts.filter((x) => x.active || x.id === e?.shift_type_id).map((x) => ({ value: x.id, label: `${x.name} (${x.start_time}–${x.end_time})` }))),
          { label: t('hrm.employee.shift'), access: attendance, hint: t('hrm.employee.shift_hint'), display: (v) => shifts.find((x) => x.id === v)?.name ?? '', create: false },
        ),
        f.field('attendance_code', kinds.text({ maxLength: 50 }), { label: t('hrm.employee.attendance_code'), access: attendance, hint: t('hrm.employee.attendance_code_hint'), create: false }),
      ],
    },
    {
      key: 'sensitive',
      title: t('hrm.employee.section.sensitive'),
      icon: IconLock,
      column: 'end',
      fields: sensitive,
      // They usually come later, with the papers.
      later: t('hrm.employee.add_sensitive'),
      actions: canSensitive && e && sensitiveFields.some((x) => e.sensitive[x]) && (
        <Button variant="subtle" leftSection={all ? <IconEyeOff {...icon.button} /> : <IconEye {...icon.button} />} onClick={() => setAll(!all)}>
          {t(all ? 'shared.sensitive.hide_all' : 'shared.sensitive.show_all')}
        </Button>
      ),
    },
  ]
  return { model: e ? editModel(e) : blank, save, reload: refresh, create, errorFields, groups }
}
