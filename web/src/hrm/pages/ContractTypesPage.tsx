import { Button } from '@mmerp/ui'
import { IconPlus } from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { useProductOn } from '@/shared/auth/me'
import { api, unwrap, type ContractType, type ContractTypeInput } from '@/shared/api/hrm'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { CheckboxField, Form, FormActions, SelectField, TextField } from '@/shared/ui/form'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal, ListPage } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { EmptyState } from '@/shared/ui/states'
import { StatusBadge } from '@/shared/ui/StatusBadge'
import { icon } from '@/shared/ui/theme'
import { useContractTypes } from '../hooks/useContract'
import { hrmKeys } from '../keys'

// ContractTypesPage: the kinds of contract the customer uses, the approval field contract_kind.
export function ContractTypesPage() {
  const { t } = useTranslation()
  const types = useContractTypes()
  const [editing, setEditing] = useState<ContractType | 'new' | null>(null)
  // Catalog writes have no allowed_actions; a disabled product is read-only.
  const writable = useProductOn('hrm')
  const columns: Column<ContractType>[] = [
    { key: 'name', header: t('hrm.contract_type.name'), role: 'title', render: (x) => x.name },
    { key: 'fixed_term', header: t('hrm.contract_type.term'), role: 'meta', render: (x) => t(x.fixed_term ? 'hrm.contract_type.fixed_term' : 'hrm.contract_type.no_term') },
    {
      key: 'category',
      header: t('hrm.contract_type.category'),
      role: 'meta',
      render: (x) => (x.category ? t(`hrm.contract_type.category.${x.category}`) : <StatusBadge tone="warning">{t('hrm.contract_type.category.none')}</StatusBadge>),
    },
    {
      key: 'active',
      header: t('hrm.contract_type.active'),
      role: 'status',
      kind: 'status',
      render: (x) => <StatusBadge tone={x.active ? 'success' : 'neutral'}>{t(x.active ? 'hrm.contract_type.in_use' : 'hrm.contract_type.retired')}</StatusBadge>,
    },
  ]
  const body = (
    <QueryView query={types} empty={<EmptyState title={t('hrm.contract_type.empty')} description={t('hrm.contract_type.empty_description')} />}>
      {(data) => (
        <DataTable
          label={t('hrm.contract_type.title')}
          columns={columns}
          rows={data}
          rowKey={(x) => x.id}
          // One action per row: the row itself opens it.
          onRowClick={writable ? (x) => setEditing(x) : undefined}
        />
      )}
    </QueryView>
  )
  return (
    <ListPage
      title={t('hrm.contract_type.title')}
      description={t('hrm.contract_type.description')}
      action={
        writable && (
          <Button leftSection={<IconPlus {...icon.button} />} onClick={() => setEditing('new')}>
            {t('hrm.contract_type.create')}
          </Button>
        )
      }
    >
      {body}
      {editing && <ContractTypeModal type={editing === 'new' ? null : editing} onClose={() => setEditing(null)} />}
    </ListPage>
  )
}

type Values = Omit<ContractTypeInput, 'category'> & { category: ContractTypeInput['category'] | null }

const categories = ['employment', 'probation', 'service'] as const

function ContractTypeModal({ type, onClose }: { type: ContractType | null; onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const form = useForm<Values>({ mode: 'onTouched', defaultValues: type ?? { name: '', fixed_term: false, active: true, category: null } })
  const category = useWatch({ control: form.control, name: 'category' })
  async function save(v: Values) {
    const body = { name: v.name.trim(), fixed_term: v.fixed_term, active: v.active, category: v.category! }
    if (type) await unwrap(api.PUT('/hrm/contract-types/{id}', { params: { path: { id: type.id } }, body }))
    else await unwrap(api.POST('/hrm/contract-types', { body }))
    await qc.invalidateQueries({ queryKey: hrmKeys.contractTypes() })
    notifySuccess(t('hrm.contract_type.saved'))
    onClose()
  }
  return (
    <FormModal open title={t(type ? 'hrm.contract_type.edit' : 'hrm.contract_type.create')} onOpenChange={onClose}>
      <Form form={form} onSubmit={save} errorFields={{ contract_type_taken: 'name' }}>
        <TextField name="name" label={t('hrm.contract_type.name')} required maxLength={100} />
        <SelectField
          name="category"
          label={t('hrm.contract_type.category')}
          description={t(category ? `hrm.contract_type.category_hint.${category}` : 'hrm.contract_type.category_hint')}
          required
          data={categories.map((c) => ({ value: c, label: t(`hrm.contract_type.category.${c}`) }))}
        />
        <CheckboxField name="fixed_term" label={t('hrm.contract_type.fixed_term')} description={t('hrm.contract_type.fixed_term_hint')} />
        <CheckboxField name="active" label={t('hrm.contract_type.active')} description={t('hrm.contract_type.active_hint')} />
        <FormActions submitLabel={t('hrm.common.save')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}
