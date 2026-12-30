import { Button } from '@mmerp/ui'
import { IconBuildingSkyscraper, IconPlus } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'
import { api, unwrap, type PayrollOpeningListItem } from '@/shared/api/hrm'
import { useInvalidateRecord } from '@/shared/area'
import { DocumentStatusFilter, useStatusColumn, type DocStatus } from '@/shared/document'
import { formatMonthShort } from '@/shared/i18n'
import { docNumber, orgUnit } from '@/shared/master'
import { FilterChip, Form, FormActions, LegalEntityField, MonthField, RadioField, useLegalEntities } from '@/shared/ui/form'
import { FormModal, ListPage } from '@/shared/ui/page'
import { useListView } from '@/shared/ui/ListView'
import type { ListColumn } from '@/shared/ui/listView'
import { icon } from '@/shared/ui/theme'
import { useListParams } from '@/shared/url/listParams'
import { valueColumn } from '@/shared/value'
import { hrmKeys, openingDocType } from '../keys'

const defaults = { filters: { legal_entity_id: '', status: '' }, sort: '', sorts: [], pageSize: 50 }

// PayrollOpeningsPage: what each legal entity paid before it used mmerp, which its first payrolls and
// the tax returns of that year stand on.
export function PayrollOpeningsPage() {
  const { t } = useTranslation()
  const [creating, setCreating] = useState(false)
  const [params, set, filterBar] = useListParams(defaults)
  const { legal_entity_id, status } = params.filters as typeof defaults.filters
  const entities = useLegalEntities({ product: 'hrm', permission: 'hrm.payroll.view' }).options
  const list = useQuery({
    queryKey: hrmKeys.openings.list({ legal_entity_id, status, page: params.page, pageSize: params.pageSize }),
    queryFn: () =>
      unwrap(
        api.GET('/hrm/payroll-openings', {
          params: { query: { legal_entity_id: legal_entity_id ? Number(legal_entity_id) : undefined, status: (status || undefined) as DocStatus | undefined, page: params.page, page_size: params.pageSize as 50 } },
        }),
      ),
    placeholderData: keepPreviousData,
  })
  const statusColumn = useStatusColumn<PayrollOpeningListItem>(openingDocType)
  const columns: ListColumn<PayrollOpeningListItem>[] = [
    valueColumn(docNumber.as('primary'), { key: 'number', header: t('hrm.payroll.number'), role: 'title', value: (o) => ({ id: o.id, code: o.number }) }),
    valueColumn(orgUnit.as('reference'), { key: 'legal_entity', header: t('hrm.payroll.legal_entity'), role: 'meta', value: (o) => ({ id: o.legal_entity_id, name: o.legal_entity_name }) }),
    { key: 'first_month', header: t('hrm.opening.first_month'), role: 'meta', kind: 'date', render: (o) => formatMonthShort(o.first_month) },
    { key: 'paid', header: t('hrm.opening.paid_before'), role: 'meta', render: (o) => t(o.nothing_paid ? 'hrm.opening.nothing_paid' : 'hrm.opening.something_paid') },
    statusColumn,
  ]
  const view = useListView('hrm.payroll_openings', columns)
  return (
    <ListPage
      title={t('hrm.openings.title')}
      description={t('hrm.openings.description')}
      action={
        list.data?.allowed_actions.includes('create') && (
          <Button leftSection={<IconPlus {...icon.button} />} onClick={() => setCreating(true)}>
            {t('hrm.openings.create')}
          </Button>
        )
      }
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      filters={
        <>
          <FilterChip label={t('hrm.payroll.legal_entity')} icon={IconBuildingSkyscraper} data={entities} {...filterBar.bind('legal_entity_id')} />
          <DocumentStatusFilter docType={openingDocType} {...filterBar.bind('status')} />
        </>
      }
      tools={view.tools}
      list={{
        query: list,
        table: { label: t('hrm.openings.title'), columns: view.columns, onResize: view.onResize, rowKey: (o) => o.id, href: (o) => `/hrm/payroll-openings/${o.id}` },
        empty: { title: t('hrm.openings.empty'), description: t('hrm.openings.empty_description') },
        noResults: t('hrm.openings.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    >
      {creating && <NewOpening onClose={() => setCreating(false)} />}
    </ListPage>
  )
}

type Values = { legal_entity_id: string | null; first_month: string | null; paid: 'something' | 'nothing' | null }

function NewOpening({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation()
  // One id per opened form: sending it twice returns the document made the first time.
  const [requestId] = useState(() => crypto.randomUUID())
  const navigate = useNavigate()
  const invalidate = useInvalidateRecord()
  const form = useForm<Values>({ mode: 'onTouched', defaultValues: { legal_entity_id: null, first_month: null, paid: null } })
  async function create(v: Values) {
    const { id } = await unwrap(
      api.POST('/hrm/payroll-openings', { body: { request_id: requestId, legal_entity_id: Number(v.legal_entity_id), first_month: v.first_month ?? '', nothing_paid: v.paid === 'nothing' } }),
    )
    await invalidate(openingDocType, id)
    navigate(`/hrm/payroll-openings/${id}`)
  }
  return (
    <FormModal open title={t('hrm.openings.create')} onOpenChange={onClose}>
      <Form form={form} onSubmit={create}>
        <LegalEntityField name="legal_entity_id" label={t('hrm.payroll.legal_entity')} product="hrm" permission="hrm.payroll.edit" required />
        <MonthField name="first_month" label={t('hrm.opening.first_month')} description={t('hrm.opening.first_month_hint')} required />
        <RadioField
          name="paid"
          label={t('hrm.opening.paid_before')}
          required
          data={(['something', 'nothing'] as const).map((v) => ({ value: v, label: t(`hrm.opening.${v}_paid`), description: t(`hrm.opening.${v}_paid_hint`) }))}
        />
        <FormActions submitLabel={t('hrm.common.create_draft')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}
