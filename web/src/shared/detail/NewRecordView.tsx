import type { UseQueryResult } from '@tanstack/react-query'
import { Page, type Crumb } from '@/shared/ui/page'
import { ErrorState, ForbiddenPage, PageSkeleton } from '@/shared/ui/states'
import { createGate, useOpenCreated } from './create'
import { FieldForm } from './FieldForm'
import type { FieldGroup } from './fields'

type Props<M> = {
  docType: string
  // The type's actions before a record exists; without create the page is forbidden.
  actions: UseQueryResult<string[]> | string[]
  title: string
  // The pages above, the list last: Back and Cancel return to it.
  breadcrumbs: [Crumb, ...Crumb[]]
  // The success toast once created.
  created: string
  // Where to go once created, when not the area's page for the record.
  openAt?: (id: number) => string
  // The record's groups, as its DetailView shows them.
  groups: FieldGroup<M>[]
  initial: M
  create: (values: Partial<M>) => Promise<number>
  errorFields?: Record<string, string>
  submitLabel: string
}

// NewRecordView is the page of a new master record, the counterpart of its DetailView: the same
// header and cards, the fields asked as inputs and saved at once; then the record's own page opens.
export function NewRecordView<M>({ docType, actions, title, breadcrumbs, created, openAt, groups, initial, create, errorFields, submitLabel }: Props<M>) {
  const onCreated = useOpenCreated(docType, created, openAt)
  const gate = createGate(actions, 'create')
  if (gate === 'pending') return <PageSkeleton />
  if (gate === 'error' && !Array.isArray(actions)) return <ErrorState queries={[actions]} />
  if (gate !== 'ok') return <ForbiddenPage />
  return (
    <Page title={title} breadcrumbs={breadcrumbs} withBack centered="detail">
      <FieldForm groups={groups} initial={initial} create={create} onCreated={onCreated} errorFields={errorFields} submitLabel={submitLabel} cancelTo={breadcrumbs[breadcrumbs.length - 1]!.to} />
    </Page>
  )
}
