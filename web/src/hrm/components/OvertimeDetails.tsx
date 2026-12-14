import { IconClockHour4 } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Overtime } from '@/shared/api/hrm'
import { useInvalidateRecord } from '@/shared/area'
import { defineFields, FieldEditProvider, FieldGroups, kinds, type FieldGroup } from '@/shared/detail'
import { overtimeDocType } from '../keys'

// The draft as its page edits it: hours as numbers, sent back as the API's decimal strings.
type OvertimeEdit = { date: string; day_kind: Overtime['day_kind']; day_hours: number; night_hours: number; reason: string | null }

const f = defineFields<OvertimeEdit>()

const editModel = (o: Overtime): OvertimeEdit => ({
  date: o.date,
  day_kind: o.day_kind,
  day_hours: Number(o.day_hours),
  night_hours: Number(o.night_hours),
  reason: o.reason ?? null,
})

// OvertimeDetails is an overtime request's values, each edited in place while it is a draft the
// user may edit. A change saves the whole draft at the version shown.
export function OvertimeDetails({ overtime: o }: { overtime: Overtime }) {
  const { t } = useTranslation()
  const invalidate = useInvalidateRecord()
  const access = o.allowed_actions.includes('edit') ? 'editable' : 'readonly'
  const model = editModel(o)
  const refresh = () => invalidate(overtimeDocType, o.id)

  async function save(patch: Partial<OvertimeEdit>) {
    const v = { ...model, ...patch }
    const body = { version: o.version, date: v.date, day_kind: v.day_kind, day_hours: String(v.day_hours), night_hours: String(v.night_hours), reason: v.reason }
    await unwrap(api.PUT('/hrm/overtimes/{id}', { params: { path: { id: o.id } }, body }))
    await refresh()
  }

  const hours = kinds.number<number>({ scale: 1, min: 0 })
  const groups: FieldGroup<OvertimeEdit>[] = [
    {
      key: 'overtime',
      title: t('hrm.overtime.section'),
      icon: IconClockHour4,
      column: 'start',
      fields: [
        f.field('date', kinds.date(), { label: t('hrm.overtime.date'), access, required: true }),
        f.field(
          'day_kind',
          kinds.select((['weekday', 'weekly_off', 'holiday'] as const).map((k) => ({ value: k, label: t(`hrm.overtime.day_kind.${k}`) }))),
          { label: t('hrm.overtime.day_kind'), access, required: true, hint: t('hrm.overtime.day_kind_hint') },
        ),
        f.field('day_hours', hours, { label: t('hrm.overtime.day_hours'), access, required: true, hint: t('hrm.overtime.hours_hint') }),
        f.field('night_hours', hours, { label: t('hrm.overtime.night_hours'), access, required: true, hint: t('hrm.overtime.night_hint') }),
        f.field('reason', kinds.textarea({ maxLength: 1000 }), { label: t('hrm.overtime.reason'), access, wide: true }),
      ],
    },
  ]
  return (
    <FieldEditProvider model={model} save={save} reload={refresh}>
      <FieldGroups groups={groups} />
    </FieldEditProvider>
  )
}
