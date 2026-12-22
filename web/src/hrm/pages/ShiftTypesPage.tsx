import { Button } from '@mmerp/ui'
import { IconNetwork, IconPlus } from '@tabler/icons-react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { useProductOn } from '@/shared/auth/me'
import { api, unwrap, type ShiftType, type ShiftTypeInput } from '@/shared/api/hrm'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { CheckboxField, Form, FormActions, IntegerField, SelectField, TextField, useLegalEntities } from '@/shared/ui/form'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal, ListPage } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { EmptyState } from '@/shared/ui/states'
import { StatusBadge } from '@/shared/ui/StatusBadge'
import { icon } from '@/shared/ui/theme'
import { useShiftTypes } from '../hooks/useShifts'
import { hrmKeys } from '../keys'

const clock = /^([01][0-9]|2[0-3]):[0-5][0-9]$/

// ShiftTypesPage: the kinds of shift employees work; attendance measures punches against them.
export function ShiftTypesPage() {
  const { t } = useTranslation()
  const types = useShiftTypes()
  const [editing, setEditing] = useState<ShiftType | 'new' | null>(null)
  const [networks, setNetworks] = useState(false)
  const writable = useProductOn('hrm')
  const columns: Column<ShiftType>[] = [
    { key: 'name', header: t('hrm.shift_type.name'), role: 'title', render: (x) => x.name },
    {
      key: 'hours',
      header: t('hrm.shift_type.hours'),
      role: 'meta',
      render: (x) => t(x.end_time <= x.start_time ? 'hrm.shift_type.hours_overnight' : 'hrm.shift_type.hours_value', { start: x.start_time, end: x.end_time }),
    },
    {
      key: 'break',
      header: t('hrm.shift_type.break'),
      role: 'meta',
      render: (x) => (x.break_start ? t('hrm.shift_type.break_value', { start: x.break_start, minutes: x.break_minutes }) : '–'),
    },
    { key: 'grace', header: t('hrm.shift_type.grace'), role: 'meta', render: (x) => t('hrm.shift_type.grace_value', { late: x.late_grace_minutes, early: x.early_grace_minutes }) },
    {
      key: 'active',
      header: t('hrm.shift_type.active'),
      role: 'status',
      kind: 'status',
      render: (x) => <StatusBadge tone={x.active ? 'success' : 'neutral'}>{t(x.active ? 'hrm.shift_type.in_use' : 'hrm.shift_type.retired')}</StatusBadge>,
    },
  ]
  return (
    <ListPage
      title={t('hrm.shift_type.title')}
      description={t('hrm.shift_type.description')}
      action={
        writable && (
          <Button leftSection={<IconPlus {...icon.button} />} onClick={() => setEditing('new')}>
            {t('hrm.shift_type.create')}
          </Button>
        )
      }
      tools={
        writable && (
          <Button variant="default" leftSection={<IconNetwork {...icon.button} />} onClick={() => setNetworks(true)}>
            {t('hrm.punch_network.open')}
          </Button>
        )
      }
    >
      <QueryView query={types} empty={<EmptyState title={t('hrm.shift_type.empty')} description={t('hrm.shift_type.empty_description')} />}>
        {(data) => (
          <DataTable label={t('hrm.shift_type.title')} columns={columns} rows={data} rowKey={(x) => x.id} onRowClick={writable ? (x) => setEditing(x) : undefined} />
        )}
      </QueryView>
      {editing && <ShiftTypeModal type={editing === 'new' ? null : editing} onClose={() => setEditing(null)} />}
      {networks && <NetworksModal onClose={() => setNetworks(false)} />}
    </ListPage>
  )
}

type ShiftValues = Omit<ShiftTypeInput, '$schema' | 'break_start'> & { break_start: string }

function ShiftTypeModal({ type, onClose }: { type: ShiftType | null; onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const form = useForm<ShiftValues>({
    mode: 'onTouched',
    defaultValues: type
      ? { ...type, break_start: type.break_start ?? '' }
      : { name: '', start_time: '08:00', end_time: '17:00', break_start: '12:00', break_minutes: 60, late_grace_minutes: 0, early_grace_minutes: 0, active: true },
  })
  const time = { pattern: { value: clock, message: t('hrm.shift_type.invalid_time') } }
  async function save(v: ShiftValues) {
    const breakStart = v.break_start.trim()
    const body = {
      name: v.name.trim(),
      start_time: v.start_time,
      end_time: v.end_time,
      // No break: neither its start nor minutes.
      break_start: breakStart && v.break_minutes > 0 ? breakStart : undefined,
      break_minutes: breakStart ? v.break_minutes : 0,
      late_grace_minutes: v.late_grace_minutes,
      early_grace_minutes: v.early_grace_minutes,
      active: v.active,
    }
    if (type) await unwrap(api.PUT('/hrm/shift-types/{id}', { params: { path: { id: type.id } }, body }))
    else await unwrap(api.POST('/hrm/shift-types', { body }))
    await qc.invalidateQueries({ queryKey: hrmKeys.shiftTypes() })
    notifySuccess(t('hrm.shift_type.saved'))
    onClose()
  }
  return (
    <FormModal open title={t(type ? 'hrm.shift_type.edit' : 'hrm.shift_type.create')} onOpenChange={onClose}>
      <Form form={form} onSubmit={save} errorFields={{ invalid_shift_break: 'break_start', invalid_shift_times: 'end_time' }}>
        <TextField name="name" label={t('hrm.shift_type.name')} required maxLength={100} />
        <TextField name="start_time" label={t('hrm.shift_type.start_time')} required short placeholder="08:00" rules={time} />
        <TextField name="end_time" label={t('hrm.shift_type.end_time')} description={t('hrm.shift_type.end_time_hint')} required short placeholder="17:00" rules={time} />
        <TextField
          name="break_start"
          label={t('hrm.shift_type.break_start')}
          description={t('hrm.shift_type.break_start_hint')}
          short
          placeholder="12:00"
          rules={{ validate: (v: string) => v.trim() === '' || clock.test(v.trim()) || t('hrm.shift_type.invalid_time') }}
        />
        <IntegerField name="break_minutes" label={t('hrm.shift_type.break_minutes')} short min={0} max={720} />
        <IntegerField name="late_grace_minutes" label={t('hrm.shift_type.late_grace')} description={t('hrm.shift_type.late_grace_hint')} short min={0} max={240} />
        <IntegerField name="early_grace_minutes" label={t('hrm.shift_type.early_grace')} description={t('hrm.shift_type.early_grace_hint')} short min={0} max={240} />
        <CheckboxField name="active" label={t('hrm.shift_type.active')} description={t('hrm.shift_type.active_hint')} />
        <FormActions submitLabel={t('hrm.common.save')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}

// NetworksModal: the networks a legal entity's web clock-ins must come from, one per line.
function NetworksModal({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const [picked, setPicked] = useState('')
  const units = useLegalEntities({ product: 'hrm', permission: 'hrm.shift.manage' }, picked)
  const entity = units.chosen
  const current = useQuery({
    queryKey: hrmKeys.punchNetworks(entity ?? 0),
    queryFn: () => unwrap(api.GET('/hrm/punch-networks', { params: { query: { legal_entity_id: entity! } } })),
    enabled: entity !== undefined,
  })
  const form = useForm<{ legal_entity: string; networks: string }>({ values: { legal_entity: String(entity ?? ''), networks: (current.data?.networks ?? []).join('\n') } })
  async function save(v: { networks: string }) {
    const networks = v.networks
      .split(/[\s,]+/)
      .map((n) => n.trim())
      .filter(Boolean)
    await unwrap(api.PUT('/hrm/punch-networks', { params: { query: { legal_entity_id: entity! } }, body: { networks } }))
    await qc.invalidateQueries({ queryKey: hrmKeys.punchNetworks(entity!) })
    notifySuccess(t('hrm.punch_network.saved'))
    onClose()
  }
  return (
    <FormModal open title={t('hrm.punch_network.title')} onOpenChange={onClose}>
      <Form form={form} onSubmit={save} errorFields={{ invalid_network: 'networks' }}>
        <SelectField name="legal_entity" label={t('hrm.punch_network.legal_entity')} data={units.options} required onChange={(v) => setPicked(v ?? '')} />
        <TextField name="networks" label={t('hrm.punch_network.networks')} description={t('hrm.punch_network.networks_hint')} multiline placeholder="192.168.1.0/24" />
        <FormActions submitLabel={t('hrm.common.save')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}
