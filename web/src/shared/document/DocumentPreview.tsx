import { FieldList, Stack } from '@mmerp/ui'
import type { UseQueryResult } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { ContentSkeleton, ErrorState } from '@/shared/ui/states'
import { DocumentStatus, type DocStatus } from './DocumentStatus'

// A label–value row, or a falsy value for one the document leaves out.
export type PreviewRow = [string, ReactNode] | false | null | undefined | ''

export const previewRows = (rows: PreviewRow[]): [string, ReactNode][] => rows.filter((r): r is [string, ReactNode] => !!r)

type Props<T> = {
  docType: string
  query: UseQueryResult<T>
  rows: (doc: T) => PreviewRow[]
  // Shown between the status and the rows (a warning).
  notice?: (doc: T) => ReactNode
}

// DocumentPreview is the read-only view of a document in the approval inbox and side panels:
// its status, then its rows. An area's preview loads outside its screens, so its strings live
// in the area's meta translations.
export function DocumentPreview<T extends { status: DocStatus }>({ docType, query, rows, notice }: Props<T>) {
  if (query.isPending) return <ContentSkeleton />
  if (query.isError) return <ErrorState queries={[query]} />
  const d = query.data
  return (
    <Stack gap="sm">
      <DocumentStatus docType={docType} status={d.status} />
      {notice?.(d)}
      <FieldList rows={previewRows(rows(d))} />
    </Stack>
  )
}
