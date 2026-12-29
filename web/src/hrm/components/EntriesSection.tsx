import { Anchor } from '@mmerp/ui'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type Payroll } from '@/shared/api/hrm'
import { useCan } from '@/shared/auth/me'
import { useDocumentMutation } from '@/shared/document'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { Form, FormActions, LinesTable, MoneyField, SelectField, TextField } from '@/shared/ui/form'
import { Notice } from '@/shared/ui/Notice'
import { QueryView } from '@/shared/ui/QueryView'
import { Section } from '@/shared/ui/Section'
import { EmptyState } from '@/shared/ui/states'
import { amount, dong, valueColumn } from '@/shared/value'
import { usePayComponents } from '../hooks/usePayroll'
import { payrollDocType } from '../keys'
import { employee, employeeOf } from '../values'
import { EmployeeField } from './EmployeeField'
import { EntriesExcel } from './EntriesExcel'

type Entry = NonNullable<Payroll['entries']>[number]
// Adding a line redraws every line: about 0.4 s at this many, a second at three times as many.
const formMax = 100

type Item = { employee_id: string | null; component_id: string | null; amount: number | null; note: string }

// EntriesSection holds what a payroll pays beside contract and attendance, one row per employee and
// component: edited in place while the payroll may be adjusted, saving queues a new computation,
// whose job onQueued follows. Otherwise it lists them read-only, as it does when there are too many
// to edit in place: those are changed in Excel.
export function EntriesSection({ payroll, editable, onQueued }: { payroll: Payroll; editable: boolean; onQueued: (job: number) => void }) {
  const { t } = useTranslation()
  const canManage = useCan('hrm.pay_component.manage')
  const [error, setError] = useState<string | null>(null)
  const current = payroll.entries ?? []
  const many = current.length > formMax
  const columns: Column<Entry>[] = [
    valueColumn(employee.as('reference'), { key: 'employee', header: t('hrm.payroll.employee'), role: 'title', value: employeeOf }),
    { key: 'component', header: t('hrm.payroll.component'), role: 'meta', render: (e) => e.component_name },
    { key: 'tax', header: t('hrm.pay_component.tax'), role: 'meta', render: (e) => t(`hrm.pay_component.tax.${e.taxable ? 'taxable' : 'exempt'}`) },
    { key: 'note', header: t('hrm.payroll.note'), role: 'meta', render: (e) => e.note },
    valueColumn(amount, { key: 'amount', header: t('hrm.payroll.adjustment_amount_col'), role: 'meta', value: (e) => dong(e.amount) }),
  ]
  const manage = canManage && <Anchor render={<Link to="/hrm/pay-components" />}>{t('hrm.payroll.entries_manage')}</Anchor>
  const hint = t(payroll.kind === 'separate' ? 'hrm.payroll.separate_entries_hint' : 'hrm.payroll.entries_hint')
  return (
    <Section
      description={
        editable && !many ? (
          <>
            {hint} {manage}
          </>
        ) : current.length === 0 ? (
          t('hrm.payroll.no_entries')
        ) : (
          editable && t('hrm.payroll.entries_many', { count: current.length })
        )
      }
      actions={<EntriesExcel payroll={payroll} editable={editable} onQueued={onQueued} onError={setError} />}
    >
      {error && <Notice tone="danger">{error}</Notice>}
      {editable && !many ? (
        <EntriesForm key={payroll.version} payroll={payroll} current={current} onQueued={onQueued} />
      ) : (
        current.length > 0 && <DataTable label={t('hrm.payroll.entries')} rows={current} rowKey={(e) => `${e.employee_id}:${e.component_id}`} columns={columns} />
      )}
    </Section>
  )
}

function EntriesForm({ payroll, current, onQueued }: { payroll: Payroll; current: Entry[]; onQueued: (job: number) => void }) {
  const { t } = useTranslation()
  const components = usePayComponents()
  const mutation = useDocumentMutation(payrollDocType, payroll.id, payroll.version)
  const form = useForm<{ items: Item[] }>({
    mode: 'onTouched',
    defaultValues: { items: current.map((e) => ({ employee_id: String(e.employee_id), component_id: String(e.component_id), amount: e.amount, note: e.note })) },
  })

  async function save(v: { items: Item[] }) {
    const items = v.items.map((i) => ({ employee_id: Number(i.employee_id), component_id: Number(i.component_id), amount: i.amount ?? 0, note: i.note.trim() }))
    const out = await mutation.run((version) => unwrap(api.PUT('/hrm/payrolls/{id}/entries', { params: { path: { id: payroll.id } }, body: { version, items } })))
    onQueued(out.job_id)
  }

  return (
    <>
      <QueryView query={components}>
        {(all) => {
          // One retired since stays on the payroll that has it.
          const options = all.filter((c) => c.active || current.some((e) => e.component_id === c.id)).map((c) => ({ value: String(c.id), label: c.name }))
          if (options.length === 0)
            return all.length > 0 ? (
              <EmptyState title={t('hrm.payroll.entries_retired')} description={t('hrm.payroll.entries_retired_hint')} />
            ) : (
              <EmptyState title={t('hrm.pay_component.empty')} description={t('hrm.pay_component.empty_description')} />
            )
          return (
            <Form form={form} onSubmit={save}>
              <LinesTable
                name="items"
                label={t('hrm.payroll.entries')}
                columns={[
                  {
                    key: 'employee',
                    header: t('hrm.payroll.employee'),
                    required: true,
                    width: 240,
                    cell: (i, bare, line) => {
                      const was = current.find((e) => String(e.employee_id) === line.employee_id)
                      return (
                        <EmployeeField
                          name={`items.${i}.employee_id`}
                          label={t('hrm.payroll.adjustment_employee', { n: i + 1 })}
                          current={was && { id: was.employee_id, code: was.employee_code, name: was.employee_name }}
                          withTerminated
                          required
                          bare={bare}
                        />
                      )
                    },
                  },
                  {
                    key: 'component',
                    header: t('hrm.payroll.component'),
                    required: true,
                    width: 184,
                    cell: (i, bare) => <SelectField name={`items.${i}.component_id`} label={t('hrm.payroll.entry_component', { n: i + 1 })} bare={bare} required data={options} />,
                  },
                  {
                    key: 'note',
                    header: t('hrm.payroll.note'),
                    cell: (i, bare) => <TextField name={`items.${i}.note`} label={t('hrm.payroll.entry_note', { n: i + 1 })} bare={bare} maxLength={1000} />,
                  },
                  {
                    key: 'amount',
                    header: t('hrm.payroll.adjustment_amount_col'),
                    numeric: true,
                    required: true,
                    width: 144,
                    cell: (i, bare) => <MoneyField name={`items.${i}.amount`} label={t('hrm.payroll.adjustment_amount', { n: i + 1 })} bare={bare} min={1} required />,
                  },
                ]}
                newLine={() => ({ employee_id: null, component_id: null, amount: null, note: '' })}
                addLabel={t('hrm.payroll.add_entry')}
                lineLabel={(n) => t('hrm.payroll.entry_title', { n })}
                removeLabel={(n) => t('hrm.payroll.remove_entry', { n })}
              />
              <FormActions submitLabel={t('hrm.payroll.save_compute')} />
            </Form>
          )
        }}
      </QueryView>
      {mutation.dialog}
    </>
  )
}
