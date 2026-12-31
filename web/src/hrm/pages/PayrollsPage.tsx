import { Button } from '@mmerp/ui'
import { IconBuildingSkyscraper, IconCash, IconPlus } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'
import { api, unwrap, type PayrollListItem } from '@/shared/api/hrm'
import { useInvalidateRecord } from '@/shared/area'
import { DocumentStatusFilter, useStatusColumn, type DocStatus } from '@/shared/document'
import { formatDate, formatMonthShort } from '@/shared/i18n'
import { docNumber, orgUnit } from '@/shared/master'
import { DateField, FilterChip, Form, FormActions, LegalEntityField, MonthField, MonthFilter, RadioField, useLegalEntities } from '@/shared/ui/form'
import { useListView } from '@/shared/ui/ListView'
import type { ListColumn } from '@/shared/ui/listView'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal, ListPage } from '@/shared/ui/page'
import { ErrorState } from '@/shared/ui/states'
import { icon } from '@/shared/ui/theme'
import { useListParams } from '@/shared/url/listParams'
import { valueColumn } from '@/shared/value'
import { usePayrollActions } from '../hooks/usePayroll'
import { hrmKeys, payrollDocType } from '../keys'
import { employee, personOf } from '../values'

const defaults = { filters: { month: '', legal_entity_id: '', status: '', kind: '' }, sort: '', sorts: [], pageSize: 50 }

type Kind = PayrollListItem['kind']
const kinds: Kind[] = ['monthly', 'separate', 'leaving']
// A leaving payment starts from the termination, which knows whom it pays.
const started: Kind[] = ['monthly', 'separate']

export function PayrollsPage() {
  const { t } = useTranslation()
  const canCreate = usePayrollActions().data?.includes('create') ?? false
  const entities = useLegalEntities({ product: 'hrm', permission: 'hrm.payroll.view' }).options
  const [creating, setCreating] = useState(false)
  const [params, set, filterBar] = useListParams(defaults)
  const { month, legal_entity_id, status, kind } = params.filters as typeof defaults.filters
  const query = { month, legal_entity_id, status, kind, page: params.page, pageSize: params.pageSize }
  const list = useQuery({
    queryKey: hrmKeys.payrolls.list(query),
    queryFn: () =>
      unwrap(
        api.GET('/hrm/payrolls', {
          params: {
            query: {
              month: month || undefined,
              legal_entity_id: legal_entity_id ? Number(legal_entity_id) : undefined,
              status: (status || undefined) as DocStatus | undefined,
              kind: (kind || undefined) as Kind | undefined,
              page: params.page,
              page_size: params.pageSize as 50,
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  })

  const statusColumn = useStatusColumn<PayrollListItem>(payrollDocType)
  const columns: ListColumn<PayrollListItem>[] = [
    valueColumn(docNumber.as('primary'), { key: 'number', header: t('hrm.payroll.number'), role: 'title', value: (p) => ({ id: p.id, code: p.number }) }),
    valueColumn(orgUnit.as('reference'), { key: 'legal_entity', header: t('hrm.payroll.legal_entity'), role: 'meta', value: (p) => ({ id: p.legal_entity_id, name: p.legal_entity_name }) }),
    { key: 'kind', header: t('hrm.payroll.kind'), role: 'meta', render: (p) => t(`hrm.payroll.kind.${p.kind}`) },
    valueColumn(employee.as('reference'), { key: 'employee', header: t('hrm.payroll.employee'), role: 'hidden', value: (p) => personOf(p.employee) }),
    { key: 'month', header: t('hrm.payroll.month'), role: 'meta', kind: 'date', render: (p) => formatMonthShort(p.period_start.slice(0, 7)) },
    { key: 'pay_date', header: t('hrm.payroll.pay_date'), role: 'meta', kind: 'date', render: (p) => formatDate(p.pay_date) },
    statusColumn,
  ]
  const view = useListView('hrm.payrolls', columns)

  return (
    <ListPage
      title={t('hrm.payrolls.title')}
      description={t('hrm.payrolls.description')}
      action={
        canCreate && (
          <Button leftSection={<IconPlus {...icon.button} />} onClick={() => setCreating(true)}>
            {t('hrm.payrolls.create')}
          </Button>
        )
      }
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      filters={
        <>
          <FilterChip
            label={t('hrm.payroll.legal_entity')}
            icon={IconBuildingSkyscraper}
            data={entities}
            {...filterBar.bind('legal_entity_id')}
          />
          <FilterChip label={t('hrm.payroll.kind')} icon={IconCash} data={kinds.map((k) => ({ value: k, label: t(`hrm.payroll.kind.${k}`) }))} {...filterBar.bind('kind')} />
          <DocumentStatusFilter docType={payrollDocType} {...filterBar.bind('status')} />
          <MonthFilter label={t('hrm.payroll.month')} {...filterBar.bind('month')} />
        </>
      }
      tools={view.tools}
      list={{
        query: list,
        table: {
          label: t('hrm.payrolls.title'),
          columns: view.columns,
          onResize: view.onResize,
          rowKey: (p) => p.id,
          href: (p) => `/hrm/payrolls/${p.id}`,
        },
        empty: { title: t('hrm.payrolls.empty'), description: t('hrm.payrolls.empty_description') },
        noResults: t('hrm.payrolls.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    >
      {creating && <NewPayroll onClose={() => setCreating(false)} />}
    </ListPage>
  )
}

type NewPayrollForm = { kind: Kind; legal_entity_id: string | null; month: string | null; pay_date: string | null }

// NewPayroll creates a draft for a legal entity and month, then opens it while the job computes it.
// The pay date is the pay calendar's, or follows the last monthly payroll, until the user picks one. A separate
// payroll is of the month it is paid in, and opens where what it pays is entered.
function NewPayroll({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation()
  // One id per opened form: sending it twice returns the document made the first time.
  const [requestId] = useState(() => crypto.randomUUID())
  const navigate = useNavigate()
  const invalidate = useInvalidateRecord()
  const form = useForm<NewPayrollForm>({
    mode: 'onTouched',
    defaultValues: { kind: 'monthly', legal_entity_id: null, month: null, pay_date: null },
  })
  const [entity, month, kind] = useWatch({ control: form.control, name: ['legal_entity_id', 'month', 'kind'] })
  const separate = kind === 'separate'
  const suggestionQuery = useQuery({
    queryKey: hrmKeys.payDate(Number(entity ?? 0), month ?? ''),
    queryFn: () => unwrap(api.GET('/hrm/pay-calendars/{legal_entity}/periods/{month}/pay-date', { params: { path: { legal_entity: Number(entity), month: month! } } })),
    enabled: !!entity && !!month && !separate,
  })
  const suggestion = suggestionQuery.data
  const suggested = !separate && entity && month ? (suggestion?.pay_date ?? null) : null
  // Said before a day is picked: a notice appearing on leaving the field would move the button being clicked.
  const calendar = suggested && suggestion?.from === 'calendar' ? `${t('hrm.payroll.calendar_says', { date: formatDate(suggested) })} ` : ''
  const picked = form.formState.dirtyFields.pay_date
  useEffect(() => {
    if (!picked) form.setValue('pay_date', suggested)
  }, [form, suggested, picked])

  async function create(v: NewPayrollForm) {
    const { id, job_id } = await unwrap(api.POST('/hrm/payrolls', { body: { request_id: requestId, kind: v.kind, legal_entity_id: Number(v.legal_entity_id), month: separate ? undefined : (v.month ?? ''), pay_date: v.pay_date ?? '' } }))
    await invalidate(payrollDocType, id)
    notifySuccess(t(separate ? 'hrm.payroll.separate_created' : 'hrm.payrolls.created'))
    if (separate) navigate(`/hrm/payrolls/${id}?tab=entries`)
    else navigate(job_id ? `/hrm/payrolls/${id}?job=${job_id}` : `/hrm/payrolls/${id}`)
  }

  return (
    <FormModal open title={t('hrm.payrolls.create')} onOpenChange={onClose}>
      <Form form={form} onSubmit={create} errorFields={{ payroll_timesheets_missing: 'month', invalid_pay_date: 'pay_date', separate_payroll_unsupported: 'pay_date' }}>
        <RadioField name="kind" label={t('hrm.payroll.kind')} required data={started.map((k) => ({ value: k, label: t(`hrm.payroll.kind.${k}`), description: t(`hrm.payroll.kind_hint.${k}`) }))} />
        <LegalEntityField name="legal_entity_id" label={t('hrm.payroll.legal_entity')} product="hrm" permission="hrm.payroll.edit" required />
        {!separate && <MonthField name="month" label={t('hrm.payroll.month')} description={t('hrm.payroll.month_hint')} required />}
        {suggestionQuery.isError && <ErrorState queries={[suggestionQuery]} />}
        <DateField name="pay_date" label={t('hrm.payroll.pay_date')} description={calendar + t(separate ? 'hrm.payroll.separate_pay_date_hint' : 'hrm.payroll.pay_date_hint')} required />
        <FormActions submitLabel={t(separate ? 'hrm.payroll.separate_create' : 'hrm.payrolls.create_compute')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}
