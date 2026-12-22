import { Button } from '@mmerp/ui'
import { IconPlus } from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { useProductOn } from '@/shared/auth/me'
import { api, unwrap, type JobTitle, type JobTitleInput } from '@/shared/api/hrm'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { CheckboxField, Form, FormActions, TextField } from '@/shared/ui/form'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal, ListPage } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { EmptyState } from '@/shared/ui/states'
import { StatusBadge } from '@/shared/ui/StatusBadge'
import { icon } from '@/shared/ui/theme'
import { useJobTitles } from '../hooks/useJobTitles'
import { hrmKeys } from '../keys'

// JobTitlesPage: the job titles employees may have.
export function JobTitlesPage() {
  const { t } = useTranslation()
  const titles = useJobTitles()
  const [editing, setEditing] = useState<JobTitle | 'new' | null>(null)
  // Catalog writes have no allowed_actions; a disabled product is read-only.
  const writable = useProductOn('hrm')
  const columns: Column<JobTitle>[] = [
    { key: 'name', header: t('hrm.job_title.name'), role: 'title', render: (x) => x.name },
    {
      key: 'active',
      header: t('hrm.job_title.active'),
      role: 'status',
      kind: 'status',
      render: (x) => <StatusBadge tone={x.active ? 'success' : 'neutral'}>{t(x.active ? 'hrm.job_title.in_use' : 'hrm.job_title.retired')}</StatusBadge>,
    },
  ]
  return (
    <ListPage
      title={t('hrm.job_title.title')}
      description={t('hrm.job_title.description')}
      action={
        writable && (
          <Button leftSection={<IconPlus {...icon.button} />} onClick={() => setEditing('new')}>
            {t('hrm.job_title.create')}
          </Button>
        )
      }
    >
      <QueryView query={titles} empty={<EmptyState title={t('hrm.job_title.empty')} description={t('hrm.job_title.empty_description')} />}>
        {(data) => (
          <DataTable
            label={t('hrm.job_title.title')}
            columns={columns}
            rows={data}
            rowKey={(x) => x.id}
            // One action per row: the row itself opens it.
            onRowClick={writable ? (x) => setEditing(x) : undefined}
          />
        )}
      </QueryView>
      {editing && <JobTitleModal title={editing === 'new' ? null : editing} onClose={() => setEditing(null)} />}
    </ListPage>
  )
}

function JobTitleModal({ title, onClose }: { title: JobTitle | null; onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const form = useForm<JobTitleInput>({ mode: 'onTouched', defaultValues: title ?? { name: '', active: true } })
  async function save(v: JobTitleInput) {
    const body = { name: v.name.trim(), active: v.active }
    if (title) await unwrap(api.PUT('/hrm/job-titles/{id}', { params: { path: { id: title.id } }, body }))
    else await unwrap(api.POST('/hrm/job-titles', { body }))
    // Employees show the title's name.
    await Promise.all([qc.invalidateQueries({ queryKey: hrmKeys.jobTitles() }), qc.invalidateQueries({ queryKey: hrmKeys.employees.all() })])
    notifySuccess(t('hrm.job_title.saved'))
    onClose()
  }
  return (
    <FormModal open title={t(title ? 'hrm.job_title.edit' : 'hrm.job_title.create')} onOpenChange={onClose}>
      <Form form={form} onSubmit={save} errorFields={{ job_title_taken: 'name' }}>
        <TextField name="name" label={t('hrm.job_title.name')} required maxLength={200} />
        <CheckboxField name="active" label={t('hrm.job_title.active')} description={t('hrm.job_title.active_hint')} />
        <FormActions submitLabel={t('hrm.common.save')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}
