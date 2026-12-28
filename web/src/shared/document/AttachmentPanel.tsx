import { ActionIcon, Anchor, Button, Group, InlineMessage, Loader, Paper, Stack, Text, ThemeIcon, type ThemeIconProps, UnstyledButton } from '@mmerp/ui'
import {
  IconFile,
  IconFileTypeDocx,
  IconFileTypePdf,
  IconFileTypeXls,
  IconPaperclip,
  IconPhoto,
  IconPlus,
  IconTrash,
  type Icon as TablerIcon,
} from '@tabler/icons-react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useRef, useState, type DragEvent, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Attachment } from '@/shared/api/core'
import { useMe } from '@/shared/auth/me'
import { errorText, formatDateTime, formatFileSize } from '@/shared/i18n'
import { useConfirm } from '@/shared/ui/confirm'
import { notifySuccess } from '@/shared/ui/notify'
import type { DocumentSection } from '@/shared/ui/page'
import { ContentSkeleton, ErrorState } from '@/shared/ui/states'
import { icon } from '@/shared/ui/theme'
import classes from './AttachmentPanel.module.css'
import { documentKeys } from './keys'
import { sectionTitle } from './sectionTitle'

function useAttachments(docType: string, id: number) {
  return useQuery({
    queryKey: documentKeys.attachments(docType, id),
    queryFn: () => unwrap(api.GET('/records/{type}/{id}/attachments', { params: { path: { type: docType, id } } })),
  })
}

export type AttachmentSection = DocumentSection & {
  // Nothing to show or do here: the user may not see the files, or there are none and they may not add any.
  blank: boolean
  // Opens the files left out by `limit`; absent when none are.
  showAll?: () => void
}

// useAttachmentSection is the attachments of a record as a DocumentPage section, its count in the
// title. With a `limit` only the latest files are listed until all are asked for.
export function useAttachmentSection(docType: string, id: number, limit?: number): AttachmentSection {
  const { t } = useTranslation()
  const q = useAttachments(docType, id)
  const [all, setAll] = useState(false)
  const count = q.data?.items.length
  const cut = !all && limit !== undefined && (count ?? 0) > limit
  return {
    key: 'attachments',
    title: sectionTitle(t, 'shared.attachments.title', count),
    content: <AttachmentPanel docType={docType} id={id} latest={cut ? limit : undefined} />,
    blank: !!q.data && (q.data.hidden || (count === 0 && !q.data.allowed_actions.includes('attach'))),
    showAll: cut ? () => setAll(true) : undefined,
  }
}

// Each kind of file has its own icon and accent colour, so a list of them reads at a glance.
const photo = { Icon: IconPhoto, tone: 'success' as const }
const fileLooks: Record<string, { Icon: TablerIcon; tone: ThemeIconProps['tone'] }> = {
  pdf: { Icon: IconFileTypePdf, tone: 'danger' },
  png: photo,
  jpg: photo,
  jpeg: photo,
  docx: { Icon: IconFileTypeDocx, tone: 'primary' },
  xlsx: { Icon: IconFileTypeXls, tone: 'success' },
}
const fileLook = (name: string) => fileLooks[name.toLowerCase().split('.').pop() ?? ''] ?? { Icon: IconFile, tone: 'neutral' }

// AttachmentPanel lists a record's files to download and, as allowed_actions say, adds and removes
// them: by clicking the empty list or "Add file" under the files, or by dropping files anywhere on the panel.
function AttachmentPanel({ docType, id, latest }: { docType: string; id: number; latest?: number }) {
  const { t } = useTranslation()
  const me = useMe()
  const qc = useQueryClient()
  const q = useAttachments(docType, id)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [dragging, setDragging] = useState(false)
  const [ask, confirm] = useConfirm()
  const fileInput = useRef<HTMLInputElement>(null)
  if (q.isPending) return <ContentSkeleton />
  if (q.isError) return <ErrorState queries={[q]} />
  if (q.data.hidden)
    return (
      <Text size="sm" tone="dimmed">
        {t('shared.attachments.forbidden')}
      </Text>
    )
  // The server tells a file's type from its content; checking the name first only spares
  // a long upload that would be refused.
  const { max_mb: maxMB, accept } = q.data
  const canAttach = q.data.allowed_actions.includes('attach')
  const empty = q.data.items.length === 0
  // The server lists the oldest first, so a file just added stays in sight at the end.
  const shown = latest ? q.data.items.slice(-latest) : q.data.items

  // One file at a time, so each upload succeeds or fails on its own.
  async function addAll(files: File[]) {
    for (const f of files) await add(f)
  }

  async function add(file: File | null) {
    if (!file) return
    setError(null)
    if (!accept.some((ext) => file.name.toLowerCase().endsWith(ext))) return setError(t('shared.error.file_type_not_allowed'))
    if (file.size > maxMB << 20) return setError(t('shared.error.file_too_large', { max_mb: maxMB }))
    setBusy(true)
    try {
      await unwrap(
        api.POST('/records/{type}/{id}/attachments', {
          params: { path: { type: docType, id } },
          body: { file: '' },
          bodySerializer: () => {
            const data = new FormData()
            data.append('file', file)
            return data
          },
        }),
      )
      await qc.invalidateQueries({ queryKey: documentKeys.document(docType, id) })
      notifySuccess(t('shared.attachments.added', { name: file.name }))
    } catch (err) {
      setError(errorText(t, err))
    } finally {
      setBusy(false)
    }
  }

  async function remove(a: Attachment) {
    const yes = await ask({
      title: t('shared.attachments.remove_title'),
      message: t('shared.attachments.remove_confirm', { name: a.name }),
      confirmLabel: t('shared.attachments.remove'),
      danger: true,
    })
    if (!yes) return
    setError(null)
    try {
      await unwrap(api.DELETE('/attachments/{id}', { params: { path: { id: a.id } } }))
      await qc.invalidateQueries({ queryKey: documentKeys.document(docType, id) })
      notifySuccess(t('shared.attachments.removed', { name: a.name }))
    } catch (err) {
      setError(errorText(t, err))
    }
  }

  const drop = canAttach
    ? {
        onDragOver: (e: DragEvent) => {
          if (!e.dataTransfer.types.includes('Files')) return
          e.preventDefault()
          setDragging(true)
        },
        // Leaving for a child of the panel is not leaving the panel.
        onDragLeave: (e: DragEvent) => {
          if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setDragging(false)
        },
        onDrop: (e: DragEvent) => {
          e.preventDefault()
          setDragging(false)
          void addAll([...e.dataTransfer.files])
        },
      }
    : {}

  const picker = (child: (open: () => void) => ReactNode) => (
    <>
      <input
        ref={fileInput}
        type="file"
        multiple
        hidden
        accept={accept.join(',')}
        onChange={(e) => {
          const files = [...(e.currentTarget.files ?? [])]
          // Emptied, so picking the same file again still fires a change.
          e.currentTarget.value = ''
          void addAll(files)
        }}
      />
      {child(() => fileInput.current?.click())}
    </>
  )

  return (
    <Stack gap="sm" {...drop}>
      {confirm}
      {error && (
        <InlineMessage tone="danger" size="xs" announce="alert">
          {error}
        </InlineMessage>
      )}
      {empty && canAttach ? (
        // The empty list is where files go: click it to pick them, or drop them on it.
        picker((open) => (
          <UnstyledButton onClick={open} disabled={busy} className={classes.drop} data-active={dragging || undefined}>
            <Group gap="xs" justify="center" wrap={false}>
              {busy ? <Loader size="xs" label={t('shared.state.loading')} /> : <IconPaperclip {...icon.text} aria-hidden />}
              <Text size="sm" tone="dimmed">
                {t(dragging ? 'shared.attachments.drop' : 'shared.attachments.drop_hint')}
              </Text>
            </Group>
          </UnstyledButton>
        ))
      ) : empty ? (
        <Text size="sm" tone="dimmed">
          {t('shared.attachments.none')}
        </Text>
      ) : (
        // The files sit in a frame, like a table inside a page; it lights up while files are dragged over the panel.
        <Paper withBorder className={classes.list} data-active={dragging || undefined}>
          {shown.map((a) => {
            const { Icon, tone } = fileLook(a.name)
            return (
              <Group key={a.id} gap="sm" wrap={false} align="center" className={classes.row}>
                <ThemeIcon variant="light" tone={tone} size={36} aria-hidden>
                  <Icon {...icon.button} />
                </ThemeIcon>
                <Stack gap={0} fill>
                  <Anchor href={`/api/attachments/${a.id}`} size="sm" className={classes.name}>
                    {a.name}
                  </Anchor>
                  <Text size="xs" tone="dimmed">
                    {[formatFileSize(a.size), a.uploaded_by_name, formatDateTime(a.uploaded_at, me.timezone)].join(' · ')}
                  </Text>
                </Stack>
                {a.allowed_actions.includes('delete') && (
                  <ActionIcon variant="subtle" tone="neutral" aria-label={t('shared.attachments.remove_named', { name: a.name })} onClick={() => void remove(a)}>
                    <IconTrash {...icon.text} />
                  </ActionIcon>
                )}
              </Group>
            )
          })}
        </Paper>
      )}
      {!empty &&
        canAttach &&
        picker((open) => (
          <Button variant="subtle" onClick={open} loading={busy} leftSection={<IconPlus {...icon.button} />} className={classes.add}>
            {t('shared.attachments.add')}
          </Button>
        ))}
    </Stack>
  )
}
