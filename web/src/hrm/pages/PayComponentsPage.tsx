import { Button, Stack, Text } from '@mmerp/ui'
import { IconPlus } from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { useProductOn } from '@/shared/auth/me'
import { api, unwrap, type PayComponent } from '@/shared/api/hrm'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { CheckboxField, Form, FormActions, RadioField, ReadValue, TextField } from '@/shared/ui/form'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal, ListPage } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { EmptyState } from '@/shared/ui/states'
import { icon } from '@/shared/ui/theme'
import { valueColumn } from '@/shared/value'
import { usePayComponents } from '../hooks/usePayroll'
import { hrmKeys } from '../keys'
import { payComponentState } from '../values'

// PayComponentsPage: what the company pays beside contract and attendance, entered on payrolls.
export function PayComponentsPage() {
  const { t } = useTranslation()
  const components = usePayComponents()
  const [editing, setEditing] = useState<PayComponent | 'new' | null>(null)
  // Catalog writes have no allowed_actions; a disabled product is read-only.
  const writable = useProductOn('hrm')
  const columns: Column<PayComponent>[] = [
    { key: 'name', header: t('hrm.pay_component.name'), role: 'title', render: (x) => x.name },
    { key: 'tax', header: t('hrm.pay_component.tax'), role: 'meta', render: (x) => t(`hrm.pay_component.tax.${x.taxable ? 'taxable' : 'exempt'}`) },
    { key: 'basis', header: t('hrm.pay_component.basis'), role: 'meta', render: (x) => x.basis },
    valueColumn(payComponentState, { key: 'active', header: t('hrm.pay_component.active'), role: 'status', value: (x) => x.active }),
  ]
  return (
    <ListPage
      title={t('hrm.pay_component.title')}
      description={t('hrm.pay_component.description')}
      action={
        writable && (
          <Button leftSection={<IconPlus {...icon.button} />} onClick={() => setEditing('new')}>
            {t('hrm.pay_component.create')}
          </Button>
        )
      }
    >
      <QueryView query={components} empty={<EmptyState title={t('hrm.pay_component.empty')} description={t('hrm.pay_component.empty_description')} />}>
        {(data) => (
          <DataTable
            label={t('hrm.pay_component.title')}
            columns={columns}
            rows={data}
            rowKey={(x) => x.id}
            // One action per row: the row itself opens it.
            onRowClick={writable ? (x) => setEditing(x) : undefined}
          />
        )}
      </QueryView>
      {editing && <PayComponentModal component={editing === 'new' ? null : editing} onClose={() => setEditing(null)} />}
    </ListPage>
  )
}

type Values = { name: string; tax: 'taxable' | 'exempt' | null; basis: string; active: boolean }

function PayComponentModal({ component, onClose }: { component: PayComponent | null; onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const form = useForm<Values>({
    mode: 'onTouched',
    defaultValues: component
      ? { name: component.name, tax: component.taxable ? 'taxable' : 'exempt', basis: component.basis ?? '', active: component.active }
      : { name: '', tax: null, basis: '', active: true },
  })
  const tax = useWatch({ control: form.control, name: 'tax' })
  async function save(v: Values) {
    const exempt = v.tax === 'exempt'
    const body = { name: v.name.trim(), taxable: !exempt, basis: exempt ? v.basis.trim() : null, active: v.active }
    if (component) await unwrap(api.PUT('/hrm/pay-components/{id}', { params: { path: { id: component.id } }, body }))
    else await unwrap(api.POST('/hrm/pay-components', { body }))
    await qc.invalidateQueries({ queryKey: hrmKeys.payComponents() })
    notifySuccess(t('hrm.pay_component.saved'))
    onClose()
  }
  return (
    <FormModal open title={t(component ? 'hrm.pay_component.edit' : 'hrm.pay_component.create')} onOpenChange={onClose}>
      <Form form={form} onSubmit={save} errorFields={{ pay_component_taken: 'name', pay_component_used: 'tax' }}>
        <TextField name="name" label={t('hrm.pay_component.name')} description={t('hrm.pay_component.name_hint')} required maxLength={100} />
        {component?.used ? (
          // A payroll has it: only told, with why.
          <Stack gap="xxs">
            <ReadValue id="tax" label={t('hrm.pay_component.tax')}>
              {t(`hrm.pay_component.tax.${component.taxable ? 'taxable' : 'exempt'}`)}
            </ReadValue>
            <Text size="sm" tone="dimmed">
              {t('hrm.pay_component.tax_fixed')}
            </Text>
          </Stack>
        ) : (
          <RadioField
            name="tax"
            label={t('hrm.pay_component.tax')}
            required
            data={(['taxable', 'exempt'] as const).map((x) => ({ value: x, label: t(`hrm.pay_component.tax.${x}`), description: t(`hrm.pay_component.tax_hint.${x}`) }))}
          />
        )}
        {tax === 'exempt' && <TextField name="basis" label={t('hrm.pay_component.basis')} description={t('hrm.pay_component.basis_hint')} required maxLength={500} />}
        <CheckboxField name="active" label={t('hrm.pay_component.active')} description={t('hrm.pay_component.active_hint')} />
        <FormActions submitLabel={t('hrm.common.save')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}
