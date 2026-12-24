import { Stack, Text } from '@mmerp/ui'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type PrintTemplate, type PrintTemplateBlocks } from '@/shared/api/core'
import { useMe } from '@/shared/auth/me'
import { formatDateTime } from '@/shared/i18n'
import { DataTable } from '@/shared/ui/DataTable'
import { Form, FormActions, TextField } from '@/shared/ui/form'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal, ListPage } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { ContentSkeleton, ErrorState } from '@/shared/ui/states'
import { coreKeys } from '../keys'
import { user } from '../values'

// PrintTemplatesPage: the templates products print with. Their layout is fixed; tenant
// administrators edit the wording of their text blocks, each save a new version.
export function PrintTemplatesPage() {
  const { t } = useTranslation()
  const me = useMe()
  const [editing, setEditing] = useState<string | null>(null)
  const templates = useQuery({ queryKey: coreKeys.printTemplates.all(), queryFn: () => unwrap(api.GET('/print-templates')) })

  const body = (
    <QueryView query={templates}>
      {(data) => (
        <DataTable<PrintTemplate>
          label={t('core.print.title')}
          rows={data}
          rowKey={(p) => p.code}
          columns={[
            { key: 'name', header: t('core.print.name'), role: 'title', render: (p) => p.name },
            {
              key: 'version',
              header: t('core.print.version'),
              role: 'meta',
              render: (p) => (p.version === 0 ? t('core.print.default') : t('core.print.version_n', { n: p.version })),
            },
            {
              key: 'saved',
              header: t('core.print.saved'),
              role: 'meta',
              render: (p) =>
                p.saved_at && (
                  <>
                    {formatDateTime(p.saved_at, me.timezone)}
                    {p.saved_by_name && <> · {user.as('metadata').render({ name: p.saved_by_name }, 'cell')}</>}
                  </>
                ),
            },
          ]}
          // One action per row: the row itself opens it.
          onRowClick={(p) => setEditing(p.code)}
        />
      )}
    </QueryView>
  )

  return (
    <ListPage title={t('core.print.title')} description={t('core.print.description')}>
      {body}
      {editing && <BlocksModal code={editing} onClose={() => setEditing(null)} />}
    </ListPage>
  )
}

type Values = { blocks: Record<string, { vi: string; en: string }> }

function BlocksModal({ code, onClose }: { code: string; onClose: () => void }) {
  const { t } = useTranslation()
  const template = useQuery({ queryKey: coreKeys.printTemplates.detail(code), queryFn: () => unwrap(api.GET('/print-templates/{code}', { params: { path: { code } } })) })
  return (
    <FormModal open wide title={template.data ? t('core.print.edit_title', { name: template.data.name }) : t('core.print.edit')} onOpenChange={onClose}>
      {template.isPending ? (
        <ContentSkeleton />
      ) : template.isError ? (
        <ErrorState queries={[template]} />
      ) : (
        <BlocksForm template={template.data} onClose={onClose} />
      )}
    </FormModal>
  )
}

function BlocksForm({ template, onClose }: { template: PrintTemplateBlocks; onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const form = useForm<Values>({
    mode: 'onTouched',
    defaultValues: { blocks: Object.fromEntries(template.blocks.map((b) => [b.key, { vi: b.vi, en: b.en }])) },
  })

  async function save(v: Values) {
    const blocks = template.blocks.map((b) => ({ key: b.key, vi: v.blocks[b.key]?.vi ?? '', en: v.blocks[b.key]?.en ?? '' }))
    await unwrap(api.PUT('/print-templates/{code}/blocks', { params: { path: { code: template.code } }, body: { blocks } }))
    await qc.invalidateQueries({ queryKey: coreKeys.printTemplates.all() })
    notifySuccess(t('core.print.saved_notice'))
    onClose()
  }

  return (
    <Form form={form} onSubmit={save}>
      <Text size="sm" tone="dimmed">
        {t('core.print.hint')}
      </Text>
      {template.blocks.map((b) => {
        const placeholders = b.placeholders.map((p) => `{${p}}`).join(', ')
        const description = placeholders ? t('core.print.placeholders', { list: placeholders }) : undefined
        return (
          <Stack key={b.key} gap="xs">
            <TextField name={`blocks.${b.key}.vi`} label={t('core.print.block_vi', { label: b.label })} description={description} multiline maxLength={4000} />
            <TextField name={`blocks.${b.key}.en`} label={t('core.print.block_en', { label: b.label })} description={description} multiline maxLength={4000} />
          </Stack>
        )
      })}
      <FormActions submitLabel={t('core.print.save')} onCancel={onClose} cancelLabel={t('core.common.cancel')} />
    </Form>
  )
}
