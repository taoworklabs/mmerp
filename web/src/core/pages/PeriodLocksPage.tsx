import { Anchor, List, Stack, Text } from '@mmerp/ui'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, ApiError, unwrap, type PeriodLock } from '@/shared/api/core'
import { useRecordLink } from '@/shared/area'
import { formatDate } from '@/shared/i18n'
import { docNumber, orgUnit } from '@/shared/master'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { DateField, Form, FormActions } from '@/shared/ui/form'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal, ListPage } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { EmptyState } from '@/shared/ui/states'
import { valueColumn } from '@/shared/value'
import { coreKeys } from '../keys'

// PeriodLocksPage: each legal entity's lock date. Documents dated on or before it are frozen.
export function PeriodLocksPage() {
  const { t } = useTranslation()
  const [editing, setEditing] = useState<PeriodLock | null>(null)
  const locks = useQuery({ queryKey: coreKeys.periodLocks(), queryFn: async () => (await unwrap(api.GET('/period-locks'))) ?? [] })
  const columns: Column<PeriodLock>[] = [
    valueColumn(orgUnit.as('primary'), { key: 'name', header: t('core.period.legal_entity'), role: 'title', value: (l) => ({ id: l.legal_entity_id, name: l.legal_entity_name }) }),
    { key: 'locked_until', header: t('core.period.locked_until'), role: 'meta', kind: 'date', render: (l) => (l.locked_until ? formatDate(l.locked_until) : t('core.period.open')) },
  ]
  const body = (
    <QueryView query={locks} empty={<EmptyState title={t('core.period.empty')} />}>
      {(data) => (
        <DataTable
          label={t('core.period.title')}
          columns={columns}
          rows={data}
          rowKey={(l) => l.legal_entity_id}
          // One action per row: the row itself opens it.
          onRowClick={(l) => setEditing(l)}
        />
      )}
    </QueryView>
  )
  return (
    <ListPage title={t('core.period.title')} description={t('core.period.description')}>
      {body}
      {editing && <LockModal lock={editing} onClose={() => setEditing(null)} />}
    </ListPage>
  )
}

type Pending = { doc_type: string; id: number; number: string; date: string }

// One document may be listed by two sources.
const uniqueDocs = (docs: Pending[]) => [...new Map(docs.map((d) => [`${d.doc_type}:${d.id}`, d])).values()]

function LockModal({ lock, onClose }: { lock: PeriodLock; onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const [pending, setPending] = useState<Pending[]>([])
  const form = useForm<{ locked_until: string | null }>({ mode: 'onTouched', defaultValues: { locked_until: lock.locked_until ?? null } })

  async function save(v: { locked_until: string | null }) {
    setPending([])
    try {
      await unwrap(api.PUT('/period-locks/{legal_entity}', { params: { path: { legal_entity: lock.legal_entity_id } }, body: { locked_until: v.locked_until } }))
    } catch (err) {
      if (err instanceof ApiError && err.code === 'period_has_pending_documents') setPending(uniqueDocs((err.params.documents as Pending[]) ?? []))
      throw err
    }
    await qc.invalidateQueries({ queryKey: coreKeys.periodLocks() })
    notifySuccess(t('core.period.saved'))
    onClose()
  }

  return (
    <FormModal open title={t('core.period.change_title', { name: lock.legal_entity_name })} onOpenChange={onClose}>
      <Form form={form} onSubmit={save}>
        <DateField name="locked_until" label={t('core.period.locked_until')} description={t('core.period.locked_until_hint')} clearable />
        {pending.length > 0 && (
          <Stack gap="xs">
            <Text size="sm" weight={500}>
              {t('core.period.pending')}
            </Text>
            <List>
              {pending.map((d) => (
                <PendingItem key={`${d.doc_type}:${d.id}`} doc={d} />
              ))}
            </List>
          </Stack>
        )}
        <FormActions submitLabel={t('core.common.save')} onCancel={onClose} cancelLabel={t('core.common.cancel')} />
      </Form>
    </FormModal>
  )
}

function PendingItem({ doc }: { doc: Pending }) {
  const link = useRecordLink(doc.doc_type, doc.id)
  const text = (
    <>
      {docNumber.as('reference').render({ id: doc.id, code: doc.number }, 'inline')} · {formatDate(doc.date)}
    </>
  )
  return (
    <List.Item>
      {link ? (
        <Anchor render={<Link to={link} />} size="sm">
          {text}
        </Anchor>
      ) : (
        text
      )}
    </List.Item>
  )
}
