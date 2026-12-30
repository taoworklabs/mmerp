import { Anchor, Button, RecordLink } from '@mmerp/ui'
import { IconArrowsExchange, IconAddressBook, IconBriefcase, IconClockHour4, IconEye, IconEyeOff, IconFileText, IconFileX, IconLock, IconUrgent, IconUserCircle, IconUsers } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type Employee, type EmployeeInput, type EmployeePatch } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import { arrange, defineFields, kinds, type Access, type FieldGroup } from '@/shared/detail'
import { formatDate, today } from '@/shared/i18n'
import { orgUnit } from '@/shared/master'
import { PersonAvatar } from '@/shared/ui/avatar'
import { MissingValue } from '@/shared/ui/MissingValue'
import { icon } from '@/shared/ui/theme'
import { useJobTitles } from '../hooks/useJobTitles'
import { useShiftTypes } from '../hooks/useShifts'
import { tenure } from '../tenure'
import { employee } from '../values'
import { EmployeeLink } from './EmployeeLink'
import { OtherJobs } from './OtherJobs'
import { employeeKind } from './employeeKinds'

const sensitiveFields = ['national_id', 'social_insurance_no', 'tax_code', 'bank_account'] as const
type SensitiveName = (typeof sensitiveFields)[number]

// revealSensitive fetches one sensitive value; the backend audits each call.
const revealSensitive = async (id: number, field: SensitiveName) => {
  const { value } = await unwrap(api.GET('/hrm/employees/{id}/sensitive/{field}', { params: { path: { id, field } } }))
  return value
}

// EmployeeEdit is the employee as its pages edit it: the fields PATCH takes, the code and the place
// (asked only when creating), and the attendance fields, which have a permission and an endpoint of their own.
export type EmployeeEdit = Omit<EmployeePatch, '$schema'> &
  Partial<Pick<EmployeeInput, 'org_unit_id' | 'job_title_id' | 'manager_id'>> & { code?: string | null; shift_type_id?: number | null; attendance_code?: string | null }

const f = defineFields<EmployeeEdit>()

// A new employee: nothing filled in yet.
export const blank: EmployeeEdit = {
  code: null,
  full_name: '',
  date_of_birth: null,
  gender: null,
  phone: null,
  email: null,
  address: null,
  national_id_issued_on: null,
  national_id_issued_by: null,
  national_id_expires_on: null,
  bank_name: null,
  emergency_name: null,
  emergency_relation: null,
  emergency_phone: null,
  job_title_id: null,
  manager_id: null,
  user_login: null,
  shift_type_id: null,
  attendance_code: null,
}

export function editModel(e: Employee): EmployeeEdit {
  return {
    code: e.code,
    full_name: e.full_name,
    date_of_birth: e.date_of_birth ?? null,
    gender: e.gender ?? null,
    phone: e.phone ?? null,
    email: e.email ?? null,
    address: e.address ?? null,
    org_unit_id: e.org_unit_id,
    national_id_issued_on: e.national_id_issued_on ?? null,
    national_id_issued_by: e.national_id_issued_by ?? null,
    national_id_expires_on: e.national_id_expires_on ?? null,
    bank_name: e.bank_name ?? null,
    emergency_name: e.emergency_name ?? null,
    emergency_relation: e.emergency_relation ?? null,
    emergency_phone: e.emergency_phone ?? null,
    job_title_id: e.job_title_id ?? null,
    manager_id: e.manager_id ?? null,
    user_login: e.user_login ?? null,
    hire_date: e.hire_date,
    shift_type_id: e.shift_type_id ?? null,
    attendance_code: e.attendance_code ?? null,
  }
}

// API errors shown at the field they are about.
export const errorFields: Record<string, keyof EmployeeEdit> = {
  employee_code_taken: 'code',
  job_title_inactive: 'job_title_id',
  user_not_found: 'user_login',
  user_already_linked: 'user_login',
  manager_not_found: 'manager_id',
  manager_cycle: 'manager_id',
  manager_self: 'manager_id',
  rehire_before_left: 'hire_date',
  rehire_overlaps: 'hire_date',
  person_employed: 'org_unit_id',
  job_left: 'hire_date',
}

// What the employee's groups need from the page showing them.
type Ctx = {
  // Who may change the profile, the attendance and the sensitive values.
  edit: Access
  attendance: Access
  sensitive: Access
  canSensitive: boolean
  // "Hiện tất cả" on the employee's page: every sensitive value with one shown, each read audited.
  all?: boolean
  setAll?: (all: boolean) => void
  // After a sensitive value is shown: the read is in the activity.
  refresh?: () => Promise<unknown>
  // A new employee only: the profile it follows, or stands beside, whose sensitive values are copied
  // when left empty.
  from?: Employee
}

// useEmployeeGroups is the employee as its pages show it, the page of an existing one (e) and the
// page of a new one alike: the same cards, values and permissions.
export function useEmployeeGroups(e: Employee | undefined, ctx: Ctx): FieldGroup<EmployeeEdit>[] {
  const { t } = useTranslation()
  const me = useMe()
  const shifts = useShiftTypes().data ?? []
  const jobTitles = useJobTitles().data ?? []
  const { edit, attendance, canSensitive, all = false, setAll } = ctx
  const now = today(me.timezone)
  // Given when the employee is created; only a transfer changes it after.
  const place: Access = e ? 'readonly' : edit
  const manager = e?.manager_id && e.manager_code && e.manager_name ? { id: e.manager_id, code: e.manager_code, name: e.manager_name } : undefined
  const [nationalId, socialInsurance, taxCode, bankAccount] = sensitiveFields.map((name) => {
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
          void ctx.refresh?.()
          return value
        },
        // A new version, or "Ẩn tất cả", masks a value shown before.
        key: `${e?.version}-${all}`,
      }),
      {
        label,
        access: ctx.sensitive,
        value: e?.sensitive[name] ? label : null,
        start: '',
        hint: e ? t('shared.detail.sensitive_hint') : ctx.from?.sensitive[name] ? t('hrm.employee.rehire_copied') : undefined,
        editLabel: t('shared.detail.replace', { label }),
        // A new employee sends only the values typed in; on the page '' clears one.
        toPatch: (v) => (e || v ? { sensitive: { [name]: v ?? '' } } : {}),
      },
    )
  })

  // The contract in force, opening its page; who may draw one up is led to it when there is none.
  const currentContract = (e: Employee) => {
    const c = e.current_contract
    const label = t('hrm.employee.current_contract')
    return f.derived('current_contract', {
      label,
      value: c ? (
        <RecordLink
          leading={<IconFileText {...icon.text} aria-hidden />}
          title={<Anchor render={<Link to={`/hrm/contracts/${c.id}`} />}>{c.contract_type}</Anchor>}
          meta={c.end_date ? t('hrm.employee.contract_until', { date: formatDate(c.end_date) }) : t('hrm.employee.contract_open_ended')}
        />
      ) : (
        <MissingValue label={label} to={e.allowed_actions.includes('create_contract') ? `/hrm/contracts/new?employee=${e.id}` : undefined} />
      ),
    })
  }

  // The groups in the order a new employee asks them; the employee's page shows relations in its
  // aside and the others as its sections.
  return [
    {
      key: 'work',
      title: t('hrm.employee.section.work'),
      icon: IconBriefcase,
      fields: [
        f.field('full_name', kinds.text({ maxLength: 200 }), { label: t('hrm.employee.full_name'), access: edit, required: true }),
        // Given when the employee is created (or taken from the series), never changed after.
        f.field('code', kinds.text({ maxLength: 50 }), { label: t('hrm.employee.code'), access: e ? 'readonly' : 'editable', hint: e ? undefined : t('shared.form.code_hint') }),
        f.field('org_unit_id', kinds.orgUnit({ product: 'hrm', permission: 'hrm.employee.edit' }), {
          label: t('hrm.employee.org_unit'),
          access: place,
          required: true,
          display: () => e && orgUnit.as('reference').render({ id: e.org_unit_id, name: e.org_unit_name }, 'detail'),
        }),
        // A retired title stays on offer only to who has it.
        f.field('job_title_id', kinds.selectId(jobTitles.filter((x) => x.active || x.id === e?.job_title_id).map((x) => ({ value: x.id, label: x.name }))), {
          label: t('hrm.employee.job_title'),
          access: place,
          display: () => e?.job_title_name,
        }),
        f.field('hire_date', kinds.date(), { label: t('hrm.employee.hire_date'), access: edit, required: true }),
        // Leaving is recorded by a termination; the date shows once there is one.
        ...(e?.termination_date ? [f.derived('termination_date', { label: t('hrm.employee.termination_date'), value: formatDate(e.termination_date) })] : []),
      ],
    },
    {
      key: 'relations',
      title: t('hrm.employee.section.relations'),
      icon: IconUsers,
      fields: [
        f.field('manager_id', employeeKind({ current: manager, managerOf: e?.id }), {
          label: t('hrm.employee.manager'),
          access: place,
          display: () =>
            manager && <RecordLink leading={<PersonAvatar name={manager.name} />} title={employee.as('reference').render({ id: manager.id, name: manager.name }, 'inline')} meta={manager.code} />,
        }),
        f.field('user_login', kinds.text({ maxLength: 200 }), {
          label: t('hrm.employee.user_login'),
          access: edit,
          hint: t('hrm.employee.user_login_hint'),
          display: (v) => <RecordLink leading={<IconUserCircle {...icon.text} aria-hidden />} title={v} />,
        }),
        ...(e?.allowed_actions.includes('view_contracts') && (e.status === 'active' || e.current_contract) ? [currentContract(e)] : []),
        ...(e?.transfer
          ? [
              f.derived('transfer', {
                label: t('hrm.employee.open_transfer'),
                value: (
                  <RecordLink
                    leading={<IconArrowsExchange {...icon.text} aria-hidden />}
                    title={<Anchor render={<Link to={`/hrm/transfers/${e.transfer.id}`} />}>{e.transfer.number}</Anchor>}
                  />
                ),
              }),
            ]
          : []),
        ...(e && e.jobs.length + e.hidden_jobs > 0 ? [f.derived('jobs', { label: t('hrm.employee.other_jobs'), value: <OtherJobs employee={e} /> })] : []),
        ...(['previous', 'next'] as const).flatMap((k) => {
          const other = e?.[k]
          return other
            ? [
                f.derived(k, {
                  label: t(`hrm.employee.${k}`),
                  value: <RecordLink leading={<IconUserCircle {...icon.text} aria-hidden />} title={<EmployeeLink id={other.id}>{other.code}</EmployeeLink>} meta={other.org_unit_name} />,
                }),
              ]
            : []
        }),
        ...(e?.termination
          ? [
              f.derived('termination', {
                label: t('hrm.employee.termination'),
                value: (
                  <RecordLink
                    leading={<IconFileX {...icon.text} aria-hidden />}
                    title={<Anchor render={<Link to={`/hrm/terminations/${e.termination.id}`} />}>{e.termination.number}</Anchor>}
                  />
                ),
              }),
            ]
          : []),
      ],
    },
    {
      key: 'personal',
      title: t('hrm.employee.section.personal'),
      icon: IconAddressBook,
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
        f.field('address', kinds.textarea({ maxLength: 500 }), { label: t('hrm.employee.address'), access: edit }),
      ],
    },
    {
      key: 'emergency',
      title: t('hrm.employee.section.emergency'),
      icon: IconUrgent,
      // Filled in on the employee's page, once HR has it.
      fields: [
        f.field('emergency_name', kinds.text({ maxLength: 200 }), { label: t('hrm.employee.emergency_name'), access: edit, create: false }),
        f.field('emergency_relation', kinds.text({ maxLength: 100 }), { label: t('hrm.employee.emergency_relation'), access: edit, create: false }),
        f.field('emergency_phone', kinds.phone(), { label: t('hrm.employee.emergency_phone'), access: edit, create: false }),
      ],
    },
    {
      key: 'attendance',
      title: t('hrm.employee.section.attendance'),
      icon: IconClockHour4,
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
      key: 'papers',
      title: t('hrm.employee.section.papers'),
      // Each value shown is a read recorded in the activity.
      description: e && canSensitive ? t('hrm.employee.section.papers_audited') : undefined,
      icon: IconLock,
      // Each number with what goes with it, shown to the same people: without the right to see the
      // numbers the whole section is left out.
      fields: [
        nationalId!,
        f.field('national_id_issued_on', kinds.date(), { label: t('hrm.employee.national_id_issued_on'), access: ctx.sensitive }),
        f.field('national_id_issued_by', kinds.text({ maxLength: 200 }), { label: t('hrm.employee.national_id_issued_by'), access: ctx.sensitive }),
        f.field('national_id_expires_on', kinds.date(), { label: t('hrm.employee.national_id_expires_on'), access: ctx.sensitive }),
        socialInsurance!,
        taxCode!,
        f.field('bank_name', kinds.text({ maxLength: 200 }), { label: t('hrm.employee.bank_name'), access: ctx.sensitive }),
        bankAccount!,
      ],
      // They usually come later, with the papers.
      later: t('hrm.employee.add_sensitive'),
      actions: canSensitive && setAll && e && sensitiveFields.some((x) => e.sensitive[x]) && (
        <Button variant="subtle" leftSection={all ? <IconEyeOff {...icon.button} /> : <IconEye {...icon.button} />} onClick={() => setAll(!all)}>
          {t(all ? 'shared.sensitive.hide_all' : 'shared.sensitive.show_all')}
        </Button>
      ),
    },
  ]
}

// useNewEmployeeFields is the adapter of a new employee's page, the list's actions saying what it
// may ask: created at once by POST; the attendance is set on its page once it exists.
export function useNewEmployeeFields(actions: string[] = [], from?: Employee, beside = false) {
  const { t } = useTranslation()
  const canSensitive = actions.includes('view_sensitive')
  const own = useEmployeeGroups(undefined, {
    // Only created with create allowed, so all it asks is editable.
    edit: 'editable',
    attendance: 'editable',
    // Without the permission the values are left for someone who has it.
    sensitive: canSensitive ? 'editable' : 'hidden',
    canSensitive,
    from,
  })
  // Asked in the order HR has them: the job first, what creating needs; the rest can wait.
  const groups = arrange(own, [
    { key: 'work', title: t('hrm.employee.section.work'), fields: ['full_name', 'code', 'org_unit_id', 'job_title_id', 'hire_date', 'manager_id'] },
    { key: 'contact', title: t('hrm.employee.section.contact'), fields: ['phone', 'email', 'address'], optional: true },
    { key: 'personal', title: t('hrm.employee.section.personal_details'), fields: ['date_of_birth', 'gender'] },
    { key: 'account', title: t('hrm.employee.section.account'), fields: ['user_login'] },
    { from: 'papers' },
  ])
  async function create(v: EmployeeEdit) {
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
      national_id_issued_on: v.national_id_issued_on ?? null,
      national_id_issued_by: v.national_id_issued_by ?? null,
      national_id_expires_on: v.national_id_expires_on ?? null,
      bank_name: v.bank_name ?? null,
      emergency_name: v.emergency_name ?? null,
      emergency_relation: v.emergency_relation ?? null,
      emergency_phone: v.emergency_phone ?? null,
      job_title_id: v.job_title_id ?? null,
      manager_id: v.manager_id ?? null,
      user_login: v.user_login ?? null,
      hire_date: v.hire_date!,
      termination_date: null,
      sensitive: v.sensitive,
      previous_id: beside ? undefined : from?.id,
      beside_id: beside ? from?.id : undefined,
    }
    const { id } = await unwrap(api.POST('/hrm/employees', { body }))
    return id
  }
  // The same person: who they are comes along; the job, the account and the clock's code do not.
  const initial: EmployeeEdit = from
    ? { ...editModel(from), code: null, org_unit_id: undefined, job_title_id: null, manager_id: null, user_login: null, hire_date: undefined, shift_type_id: null, attendance_code: null }
    : blank
  return { initial, create, errorFields, groups }
}
