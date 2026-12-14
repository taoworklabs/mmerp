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
import { revealSensitive, sensitiveFields } from './EmployeeForm'
import { EmployeeLink } from './EmployeeLink'
import { employeeKind, orgUnitKind } from './employeeKinds'

// EmployeeEdit is the employee as its page edits it: the fields PATCH takes, and the attendance
// fields, which have a permission and an endpoint of their own.
export type EmployeeEdit = Omit<EmployeePatch, '$schema'> & { shift_type_id?: number | null; attendance_code?: string | null }

const f = defineFields<EmployeeEdit>()

function editModel(e: Employee): EmployeeEdit {
  return {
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

// useEmployeeOverview is the employee page's adapter: the values it edits, who may edit which,
// and how a change is saved: a profile field by PATCH, the attendance fields by their own PUT,
// each on the version the page shows, then the employee and its activity are refreshed.
export function useEmployeeOverview(e: Employee) {
  const { t } = useTranslation()
  const me = useMe()
  const invalidate = useInvalidateRecord()
  // "Hiện tất cả": every sensitive value with one, each an audited read of its own.
  const [all, setAll] = useState(false)
  const shifts = useShiftTypes().data ?? []
  const can = (a: string) => e.allowed_actions.includes(a)
  const edit = can('edit') ? 'editable' : 'readonly'
  const attendance = can('edit_attendance') ? 'editable' : 'readonly'
  const canSensitive = can('view_sensitive')
  const now = today(me.timezone)
  const manager = e.manager_id && e.manager_code && e.manager_name ? { id: e.manager_id, code: e.manager_code, name: e.manager_name } : undefined
  const refresh = () => invalidate(employeeDocType, e.id)

  async function save(patch: Partial<EmployeeEdit>) {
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

  const sensitive = sensitiveFields.map((name) => {
    const label = t(`hrm.employee.${name}`)
    return f.custom(
      name,
      kinds.sensitive({
        label,
        present: e.sensitive[name],
        tail: e.sensitive_tail[name],
        canView: canSensitive,
        revealAll: all,
        reveal: async () => {
          const value = await revealSensitive(e.id, name)()
          // Each reveal is a read in the activity.
          void refresh()
          return value
        },
        // A new version, or "Ẩn tất cả", masks a value shown before.
        key: `${e.version}-${all}`,
      }),
      {
        label,
        access: can('edit') && canSensitive ? 'editable' : 'readonly',
        value: e.sensitive[name] ? label : null,
        start: '',
        hint: t('shared.detail.sensitive_hint'),
        editLabel: t('shared.detail.replace', { label }),
        toPatch: (v) => ({ sensitive: { [name]: v ?? '' } }),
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
        f.derived('code', { label: t('hrm.employee.code'), value: e.code }),
        f.field('org_unit_id', orgUnitKind({ product: 'hrm', permission: 'hrm.employee.edit' }), {
          label: t('hrm.employee.org_unit'),
          access: edit,
          required: true,
          display: () => e.org_unit_name,
        }),
        f.field('manager_id', employeeKind({ current: manager, managerOf: e.id }), {
          label: t('hrm.employee.manager'),
          access: edit,
          display: () => manager && <EmployeeLink id={manager.id}>{`${manager.code} · ${manager.name}`}</EmployeeLink>,
        }),
        f.field('hire_date', kinds.date(), { label: t('hrm.employee.hire_date'), access: edit, required: true }),
        f.field('user_login', kinds.text({ maxLength: 200 }), { label: t('hrm.employee.user_login'), access: edit, hint: t('hrm.employee.user_login_hint') }),
        // Leaving is recorded by a termination; the date shows once there is one, with the termination.
        ...(e.termination_date ? [f.derived('termination_date', { label: t('hrm.employee.termination_date'), value: formatDate(e.termination_date) })] : []),
        ...(e.termination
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
          kinds.selectId(shifts.filter((x) => x.active || x.id === e.shift_type_id).map((x) => ({ value: x.id, label: `${x.name} (${x.start_time}–${x.end_time})` }))),
          { label: t('hrm.employee.shift'), access: attendance, hint: t('hrm.employee.shift_hint'), display: (v) => shifts.find((x) => x.id === v)?.name ?? '' },
        ),
        f.field('attendance_code', kinds.text({ maxLength: 50 }), { label: t('hrm.employee.attendance_code'), access: attendance, hint: t('hrm.employee.attendance_code_hint') }),
      ],
    },
    {
      key: 'sensitive',
      title: t('hrm.employee.section.sensitive'),
      icon: IconLock,
      column: 'end',
      fields: sensitive,
      actions: canSensitive && sensitiveFields.some((x) => e.sensitive[x]) && (
        <Button variant="subtle" leftSection={all ? <IconEyeOff {...icon.button} /> : <IconEye {...icon.button} />} onClick={() => setAll(!all)}>
          {t(all ? 'shared.sensitive.hide_all' : 'shared.sensitive.show_all')}
        </Button>
      ),
    },
  ]
  return { model: editModel(e), save, reload: refresh, groups }
}
