import type { UseQueryResult } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { Page, type Crumb } from '@/shared/ui/page'
import { ErrorState, ForbiddenPage, PageSkeleton } from '@/shared/ui/states'
import { createGate, useOpenCreated } from './create'
import { FieldForm, type RecordForm } from './FieldForm'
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
  // The adapter's own form, when its fields depend on each other.
  form?: RecordForm
  // The blank model with what was asked; undefined when it handled a failure itself.
  create: (record: M) => Promise<number | undefined>
  errorFields?: Record<string, string>
  submitLabel: string
  // Above the sections, e.g. the partner a tax code already belongs to.
  children?: ReactNode
}

// NewRecordView is the page of a new master record, the counterpart of its DetailView: the same
// header, the sections at a form's width, the fields asked as inputs and saved at once; then the
// record's own page opens.
export function NewRecordView<M>({ docType, actions, title, breadcrumbs, created, openAt, groups, initial, form, create, errorFields, submitLabel, children }: Props<M>) {
  const onCreated = useOpenCreated(docType, created, openAt)
  const gate = createGate(actions, 'create')
  if (gate === 'pending') return <PageSkeleton />
  if (gate === 'error' && !Array.isArray(actions)) return <ErrorState queries={[actions]} />
  if (gate !== 'ok') return <ForbiddenPage />
  return (
    <Page centered title={title} breadcrumbs={breadcrumbs} withBack>
      <FieldForm
        groups={groups}
        initial={initial}
        form={form}
        create={create}
        onCreated={onCreated}
        errorFields={errorFields}
        submitLabel={submitLabel}
        cancelTo={breadcrumbs[breadcrumbs.length - 1]!.to}
      >
        {children}
      </FieldForm>
    </Page>
  )
}
