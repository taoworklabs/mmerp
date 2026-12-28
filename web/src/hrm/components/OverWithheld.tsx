import { Button, Text } from '@mmerp/ui'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type OverWithheld as Item, type OverWithheldChoice, type Payroll } from '@/shared/api/hrm'
import { useDocumentMutation } from '@/shared/document'
import { formatNumber } from '@/shared/i18n'
import { Form, FormActions, RadioField, TextField } from '@/shared/ui/form'
import { Notice } from '@/shared/ui/Notice'
import { FormModal } from '@/shared/ui/page'
import { payrollDocType } from '../keys'

const ways: OverWithheldChoice['way'][] = ['refund', 'carry_forward', 'annual_reconciliation']

const person = (i: { employee_code: string; employee_name: string }) => `${i.employee_code} · ${i.employee_name}`

// OverWithheld lists who was withheld more than the payments of the window owe, and what someone
// chose to do about it. onQueued follows the computation a choice starts; without it nobody chooses.
export function OverWithheld({ payroll: p, savedFirst, onQueued }: { payroll: Payroll; savedFirst: () => boolean; onQueued?: (job: number) => void }) {
  const { t } = useTranslation()
  const [choosing, setChoosing] = useState<Item | null>(null)
  const items = p.over_withheld ?? []
  if (items.length === 0) return null
  const open = items.some((i) => i.way === null)
  return (
    <Notice tone={open ? 'warning' : 'info'} title={t(open ? 'hrm.payroll.over.open' : 'hrm.payroll.over.settled')}>
      {open && t('hrm.payroll.over.open_hint')}
      {items.map((i) => (
        <div key={`${i.employee_id} ${i.element}`}>
          {t('hrm.payroll.over.item', { who: person(i), name: i.name, amount: formatNumber(i.amount) })}
          {i.way && ` · ${t(`hrm.payroll.over.way.${i.way}`)} (${i.note})`}{' '}
          {onQueued && (
            <Button variant="subtle" size="xs" aria-label={t('hrm.payroll.over.choose_for', { who: person(i) })} onClick={() => savedFirst() && setChoosing(i)}>
              {t(i.way ? 'hrm.payroll.over.change' : 'hrm.payroll.over.choose')}
            </Button>
          )}
        </div>
      ))}
      {choosing && onQueued && <ChooseModal payroll={p} item={choosing} onQueued={onQueued} onClose={() => setChoosing(null)} />}
    </Notice>
  )
}

function ChooseModal({ payroll, item, onQueued, onClose }: { payroll: Payroll; item: Item; onQueued: (job: number) => void; onClose: () => void }) {
  const { t } = useTranslation()
  const mutation = useDocumentMutation(payrollDocType, payroll.id, payroll.version, { onReload: onClose })
  const form = useForm<{ way: Item['way']; note: string }>({ mode: 'onTouched', defaultValues: { way: item.way, note: item.note ?? '' } })

  async function save(v: { way: Item['way']; note: string }) {
    const out = await mutation.run((version) =>
      unwrap(
        api.PUT('/hrm/payrolls/{id}/over-withheld', {
          params: { path: { id: payroll.id } },
          body: { version, employee_id: item.employee_id, element: item.element, way: v.way!, note: v.note.trim() },
        }),
      ),
    )
    onQueued(out.job_id)
    onClose()
  }

  return (
    <>
      <FormModal open title={t('hrm.payroll.over.title')} onOpenChange={onClose}>
        <Form form={form} onSubmit={save}>
          <Text size="sm">{t('hrm.payroll.over.item', { who: person(item), name: item.name, amount: formatNumber(item.amount) })}</Text>
          <RadioField name="way" label={t('hrm.payroll.over.way')} required data={ways.map((w) => ({ value: w, label: t(`hrm.payroll.over.way.${w}`), description: t(`hrm.payroll.over.way_hint.${w}`) }))} />
          <TextField name="note" label={t('hrm.payroll.over.note')} description={t('hrm.payroll.over.note_hint')} multiline required maxLength={500} />
          <FormActions submitLabel={t('hrm.payroll.save_compute')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
        </Form>
      </FormModal>
      {mutation.dialog}
    </>
  )
}
