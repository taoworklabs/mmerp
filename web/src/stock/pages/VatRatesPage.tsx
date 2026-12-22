import { Button } from '@mmerp/ui'
import { IconPlus } from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap } from '@/shared/api/core'
import { useCan } from '@/shared/auth/me'
import { formatDate } from '@/shared/i18n'
import { masterKeys, useVatRates } from '@/shared/master'
import { type Column } from '@/shared/ui/DataTable'
import { DateField, Form, FormActions, TextField } from '@/shared/ui/form'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal, ListPage } from '@/shared/ui/page'
import { icon } from '@/shared/ui/theme'

type Rate = { code: string; valid_from: string | null; valid_to: string | null }

// VatRatesPage: the VAT rates lines may carry, with the dates each is allowed; tax managers add
// rates and move their dates in a modal.
export function VatRatesPage() {
  const { t } = useTranslation()
  const writable = useCan('tax.manage')
  const vat = useVatRates()
  const [editing, setEditing] = useState<Rate | 'new' | null>(null)
  const rates = vat.query.data?.rates ?? []
  const columns: Column<Rate>[] = [
    { key: 'code', header: t('stock.vat_rate.rate'), role: 'title', render: (x) => vat.label(x.code) },
    { key: 'valid_from', header: t('stock.vat_rate.valid_from'), role: 'meta', kind: 'date', render: (x) => formatDate(x.valid_from) },
    { key: 'valid_to', header: t('stock.vat_rate.valid_to'), role: 'meta', kind: 'date', render: (x) => formatDate(x.valid_to) },
  ]
  return (
    <ListPage
      title={t('stock.vat_rates.title')}
      description={t('stock.vat_rates.description')}
      action={
        writable && (
          <Button leftSection={<IconPlus {...icon.button} />} onClick={() => setEditing('new')}>
            {t('stock.vat_rates.create')}
          </Button>
        )
      }
      list={{
        query: { ...vat.query, data: vat.query.data && { items: rates, total: rates.length } },
        table: { label: t('stock.vat_rates.title'), columns, rowKey: (x) => x.code, onRowClick: writable ? (x) => setEditing(x) : undefined },
        empty: { title: t('stock.vat_rates.empty') },
        noResults: t('stock.common.no_results'),
      }}
    >
      {editing && <RateModal rate={editing === 'new' ? null : editing} onClose={() => setEditing(null)} />}
    </ListPage>
  )
}

function RateModal({ rate, onClose }: { rate: Rate | null; onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const form = useForm<Rate>({ mode: 'onTouched', defaultValues: rate ?? { code: '', valid_from: null, valid_to: null } })
  async function save(v: Rate) {
    const body = { valid_from: v.valid_from || null, valid_to: v.valid_to || null }
    if (rate) await unwrap(api.PUT('/vat-rates/{code}', { params: { path: { code: rate.code } }, body }))
    else await unwrap(api.POST('/vat-rates', { body: { ...body, code: v.code.trim() } }))
    await qc.invalidateQueries({ queryKey: masterKeys.vatRates() })
    notifySuccess(t('stock.vat_rates.saved'))
    onClose()
  }
  return (
    <FormModal open title={t(rate ? 'stock.vat_rates.edit' : 'stock.vat_rates.create')} onOpenChange={onClose}>
      <Form form={form} onSubmit={save} errorFields={{ vat_rate_taken: 'code', invalid_vat_rate: 'code', vat_rate_dates: 'valid_to' }}>
        {/* The code is the rate itself, so it never changes. */}
        <TextField name="code" label={t('stock.vat_rate.code')} description={t('stock.vat_rate.code_hint')} required maxLength={5} readOnly={!!rate} />
        <DateField name="valid_from" label={t('stock.vat_rate.valid_from')} clearable />
        <DateField name="valid_to" label={t('stock.vat_rate.valid_to')} description={t('stock.vat_rate.valid_to_hint')} clearable />
        <FormActions submitLabel={t('stock.common.save')} onCancel={onClose} cancelLabel={t('stock.common.cancel')} />
      </Form>
    </FormModal>
  )
}
