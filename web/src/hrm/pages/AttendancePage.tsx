import { Button, Group, InlineMessage, Stack, Text } from '@mmerp/ui'
import { IconEdit, IconFileImport, IconTrash } from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Attendance, type AttendanceDay } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import { formatDate, formatDecimal, formatTime, formatWeekday, instantAt, today } from '@/shared/i18n'
import { ImportDialog } from '@/shared/jobs'
import { CellGrid } from '@/shared/ui/CellGrid'
import { DateField, Form, FormActions, MonthFilter, OrgUnitFilter, SelectField, TextField } from '@/shared/ui/form'
import { FormModal, ListPage } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { EmptyState } from '@/shared/ui/states'
import { icon } from '@/shared/ui/theme'
import { useAction } from '@/shared/ui/useAction'
import { useListParams } from '@/shared/url/listParams'
import { useAttendance } from '../hooks/useShifts'
import { hrmKeys } from '../keys'

const defaults = { filters: { org_unit_id: '', month: '' }, sort: '', sorts: [], pageSize: 50 }

// AttendancePage: a unit's month of shifts and punches, and the days they give, which a draft
// timesheet can take with "Lấy từ chấm công". The unit and month are on the URL.
export function AttendancePage() {
  const { t } = useTranslation()
  const me = useMe()
  const [params, , filterBar] = useListParams(defaults)
  const { org_unit_id } = params.filters as typeof defaults.filters
  const month = (params.filters as typeof defaults.filters).month || today(me.timezone).slice(0, 7)
  const unit = org_unit_id ? Number(org_unit_id) : undefined
  const attendance = useAttendance(unit, month)
  const [importing, setImporting] = useState(false)
  const [editing, setEditing] = useState(false)
  const can = (a: string) => attendance.data?.allowed_actions.includes(a) ?? false

  return (
    <ListPage
      title={t('hrm.attendance.title')}
      description={t('hrm.attendance.description')}
      action={
        can('edit') && (
          <Button leftSection={<IconEdit {...icon.button} />} onClick={() => setEditing(true)}>
            {t('hrm.attendance.edit_day')}
          </Button>
        )
      }
      tools={
        can('import') && (
          <Button variant="default" leftSection={<IconFileImport {...icon.button} />} onClick={() => setImporting(true)}>
            {t('hrm.attendance.import')}
          </Button>
        )
      }
      filters={
        <>
          <OrgUnitFilter label={t('hrm.attendance.org_unit')} product="hrm" permission="hrm.timesheet.view" {...filterBar.bind('org_unit_id')} />
          <MonthFilter label={t('hrm.attendance.month')} {...filterBar.bind('month')} />
        </>
      }
    >
      {unit === undefined ? (
        <EmptyState title={t('hrm.attendance.pick_unit')} description={t('hrm.attendance.pick_unit_description')} />
      ) : (
        <QueryView query={attendance}>
          {(a) =>
            a.employees.length === 0 ? (
              <EmptyState title={t('hrm.attendance.empty')} description={t('hrm.attendance.empty_description')} />
            ) : (
              <AttendanceGrid attendance={a} month={month} />
            )
          }
        </QueryView>
      )}
      {importing && (
        <ImportDialog
          kind="hrm.punch"
          title={t('hrm.attendance.import_title')}
          description={t('hrm.attendance.import_hint')}
          writes={[hrmKeys.attendance.all()]}
          onClose={() => setImporting(false)}
        />
      )}
      {editing && attendance.data && <DayModal attendance={attendance.data} onClose={() => setEditing(false)} />}
    </ListPage>
  )
}

function monthDates(month: string): string[] {
  const out: string[] = []
  for (let d = new Date(`${month}-01T00:00:00Z`); d.toISOString().slice(0, 7) === month; d.setUTCDate(d.getUTCDate() + 1)) out.push(d.toISOString().slice(0, 10))
  return out
}

function AttendanceGrid({ attendance: a, month }: { attendance: Attendance; month: string }) {
  const { t } = useTranslation()
  const me = useMe()
  const dates = monthDates(month)
  const byCell = new Map(a.days.map((d) => [`${d.employee_id}:${d.date}`, d]))
  const offDays = new Set(a.off_days)
  const flags = (d: AttendanceDay | undefined) => {
    if (!d) return undefined
    const notes = [d.late && t('hrm.attendance.late'), d.early && t('hrm.attendance.early'), d.missing && t('hrm.attendance.missing')].filter(Boolean)
    if (notes.length === 0) return undefined
    const times = d.punches.map((p) => formatTime(p.at, me.timezone)).join(', ')
    return `${notes.join(', ')}${times ? ` (${times})` : ''}`
  }
  return (
    <Stack gap="xs">
      <Text size="sm" tone="dimmed">
        {t('hrm.attendance.grid_hint')}
      </Text>
      <CellGrid
        label={t('hrm.attendance.grid')}
        corner={t('hrm.attendance.employee')}
        rows={a.employees.map((e) => ({ key: String(e.id), header: `${e.code} · ${e.full_name}`, label: e.full_name }))}
        columns={dates.map((d) => ({
          key: d,
          label: formatDate(d),
          header: (
            <Stack gap={0}>
              <span>{Number(d.slice(8))}</span>
              <span>{formatWeekday(d)}</span>
            </Stack>
          ),
        }))}
        value={(r, c) => {
          const d = byCell.get(`${r}:${c}`)
          return d?.days ? formatDecimal(d.days) : ''
        }}
        warning={(r, c) => flags(byCell.get(`${r}:${c}`))}
        off={(_, c) => offDays.has(c)}
      />
    </Stack>
  )
}

type DayValues = { employee: string | null; date: string | null; shift: string | null; time: string }

// DayModal edits one employee's day: its shift and its punches.
function DayModal({ attendance: a, onClose }: { attendance: Attendance; onClose: () => void }) {
  const { t } = useTranslation()
  const me = useMe()
  const qc = useQueryClient()
  const action = useAction()
  const form = useForm<DayValues>({ defaultValues: { employee: null, date: null, shift: 'default', time: '' } })
  const employee = form.watch('employee')
  const date = form.watch('date')
  const day = a.days.find((d) => String(d.employee_id) === employee && d.date === date)
  // The select starts from what the day has, so saving it unchanged changes nothing.
  const own = day ? (day.own ? (day.shift_type_id ? String(day.shift_type_id) : 'none') : 'default') : 'default'
  useEffect(() => form.setValue('shift', own), [form, own])
  const refresh = () => qc.invalidateQueries({ queryKey: hrmKeys.attendance.all() })
  const shiftOptions = [
    { value: 'default', label: t('hrm.attendance.shift_default') },
    { value: 'none', label: t('hrm.attendance.shift_none') },
    ...a.shift_types.filter((s) => s.active).map((s) => ({ value: String(s.id), label: `${s.name} (${s.start_time}–${s.end_time})` })),
  ]

  async function saveShift(v: DayValues) {
    const shift = v.shift ?? 'default'
    await unwrap(
      api.PUT('/hrm/shift-days', {
        body: {
          days: [{ employee_id: Number(v.employee), date: v.date!, shift_type_id: shift === 'default' || shift === 'none' ? null : Number(shift), default: shift === 'default' }],
        },
      }),
    )
    await refresh()
  }
  async function addPunch() {
    const time = form.getValues('time').trim()
    if (!/^([01][0-9]|2[0-3]):[0-5][0-9]$/.test(time)) {
      form.setError('time', { message: t('hrm.shift_type.invalid_time') })
      return
    }
    const at = instantAt(date!, time, me.timezone)
    await action.run(async () => {
      await unwrap(api.POST('/hrm/punches', { body: { employee_id: Number(employee), at } }))
      form.setValue('time', '')
      await refresh()
    })
  }
  return (
    <FormModal open title={t('hrm.attendance.edit_day')} onOpenChange={onClose}>
      <Form form={form} onSubmit={saveShift}>
        <SelectField
          name="employee"
          label={t('hrm.attendance.employee')}
          required
          data={a.employees.map((e) => ({ value: String(e.id), label: `${e.code} · ${e.full_name}` }))}
        />
        <DateField name="date" label={t('hrm.attendance.date')} required />
        {employee && date && (
          <>
            <SelectField name="shift" label={t('hrm.attendance.shift')} description={t('hrm.attendance.shift_hint')} data={shiftOptions} />
            <Stack gap="xs">
              <Text size="sm" weight={600}>
                {t('hrm.attendance.punches')}
              </Text>
              {(day?.punches ?? []).length === 0 && (
                <Text size="sm" tone="dimmed">
                  {t('hrm.attendance.no_punches')}
                </Text>
              )}
              <Text size="sm" tone="dimmed">
                {t('hrm.attendance.punches_hint')}
              </Text>
              {day?.punches.map((p) => (
                <Group key={p.id} gap="xs">
                  <Text size="sm">
                    {formatTime(p.at, me.timezone)} · {t(`hrm.attendance.source.${p.source}`)}
                  </Text>
                  <Button
                    variant="subtle"
                    leftSection={<IconTrash {...icon.button} />}
                    aria-label={t('hrm.attendance.delete_punch', { time: formatTime(p.at, me.timezone) })}
                    onClick={() =>
                      action.run(
                        async () => {
                          await unwrap(api.DELETE('/hrm/punches/{id}', { params: { path: { id: p.id } } }))
                          await refresh()
                        },
                        { confirm: { title: t('hrm.attendance.delete_punch_title'), message: t('hrm.attendance.delete_punch_message', { time: formatTime(p.at, me.timezone) }), confirmLabel: t('hrm.attendance.delete'), danger: true } },
                      )
                    }
                  >
                    {t('hrm.attendance.delete')}
                  </Button>
                </Group>
              ))}
              <Group gap="xs" align="end">
                <TextField name="time" label={t('hrm.attendance.add_punch')} short placeholder="08:00" />
                <Button variant="default" onClick={() => void addPunch()}>
                  {t('hrm.attendance.add')}
                </Button>
              </Group>
              {action.error && (
                <InlineMessage tone="danger" announce="alert">
                  {action.error}
                </InlineMessage>
              )}
            </Stack>
          </>
        )}
        <FormActions submitLabel={t('hrm.attendance.save_shift')} onCancel={onClose} cancelLabel={t('hrm.common.close')} />
      </Form>
      {action.dialog}
    </FormModal>
  )
}
