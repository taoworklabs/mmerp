import { IconFileDollar, IconListDetails, IconNotes } from '@tabler/icons-react'
import { useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type Doc, type DocFields, type LineInput } from '@/shared/api/sales'
import { LinePrice, LinesPreview, LineUnit, PreviewNet, PreviewTotals, useDocumentMutation, usePickItem, type CatalogueItem } from '@/shared/document'
import { formatDecimal, formatNumber } from '@/shared/i18n'
import { StatusLozenge } from '@/shared/ui/StatusLozenge'
import { CellAside, DateField, DecimalField, Form, FormActions, FormRow, FormSection, LinesTable, LinesTotals, MoneyField, OrgUnitField, SelectField, TextField, type ErrorFields, type LineColumn } from '@/shared/ui/form'
import { item, useVatRates } from '@/shared/master'
import { amount, dong, figure, quantity } from '@/shared/value'
import { isShort } from '../deliveryLines'
import { docTypeOf, pathOf, salesKeys, type Kind } from '../keys'
import { delivery } from '../values'
import { CustomerField, ItemField } from './pickers'

type LineValues = {
  item_id: string | null
  item_code: string
  description: string
  quantity: string
  unit_price: number | null
  discount_percent: string
  vat_rate: string | null
  // Stock still free, from the server; never sent.
  available?: string
  // Shown, never sent: the item's unit, and the item as picked in this form.
  unit?: string
  catalogue?: CatalogueItem
}

type Values = {
  date: string | null
  valid_until: string | null
  delivery_date: string | null
  org_unit_id: string | null
  customer_id: string | null
  payment_terms: string
  delivery_terms: string
  note: string
  lines: LineValues[]
}

const emptyLine: LineValues = { item_id: null, item_code: '', description: '', quantity: '1', unit_price: null, discount_percent: '0', vat_rate: null }

function defaults(doc?: Doc): Values {
  return {
    date: doc?.date ?? null,
    valid_until: doc?.valid_until ?? null,
    delivery_date: doc?.delivery_date ?? null,
    org_unit_id: doc ? String(doc.org_unit_id) : null,
    customer_id: doc ? String(doc.customer.id) : null,
    payment_terms: doc?.payment_terms ?? '',
    delivery_terms: doc?.delivery_terms ?? '',
    note: doc?.note ?? '',
    lines: doc
      ? doc.lines.map((l) => ({
          item_id: String(l.item_id),
          item_code: l.item_code,
          description: l.description,
          quantity: l.quantity,
          unit_price: l.unit_price,
          discount_percent: l.discount_percent,
          vat_rate: l.vat_rate,
          available: l.available,
          unit: l.unit,
        }))
      : [{ ...emptyLine }],
  }
}

const orNull = (s: string) => (s.trim() === '' ? null : s.trim())

const errorFields: ErrorFields<Values> = {
  customer_inactive: 'customer_id',
  quote_valid_until_before_date: 'valid_until',
  order_delivery_before_date: 'delivery_date',
  invalid_quantity: 'lines.*.quantity',
  line_amount_too_large: 'lines.*.quantity',
  invalid_discount: 'lines.*.discount_percent',
  invalid_vat_rate: 'lines.*.vat_rate',
  item_inactive: 'lines.*.item_id',
}

type Line = Doc['lines'][number]

type Props = {
  kind: Kind
  doc?: Doc
  // A new document: called with its id once created.
  onCreated?: (id: number) => Promise<void>
}

// DocForm creates a quotation or order, or edits a draft whose allowed_actions has edit;
// otherwise it shows the document read-only. Amounts come from the server only.
export function DocForm({ kind, doc, onCreated }: Props) {
  const { t } = useTranslation()
  const vat = useVatRates()
  const mutation = useDocumentMutation(docTypeOf(kind), doc?.id ?? 0, doc?.version ?? 0)
  // One id per opened form: sending it twice returns the document made the first time.
  const [requestId] = useState(() => crypto.randomUUID())
  const form = useForm<Values>({ mode: 'onTouched', defaultValues: defaults(doc) })
  // Rates the document's date allows.
  const date = form.watch('date')
  const editable = doc ? doc.allowed_actions.includes('edit') : true
  const ro = !editable
  const quote = kind === 'quote'
  const pick = usePickItem(form)

  async function save(v: Values) {
    const body: DocFields = {
      date: v.date ?? '',
      org_unit_id: Number(v.org_unit_id),
      customer_id: Number(v.customer_id),
      valid_until: quote ? v.valid_until : null,
      delivery_date: quote ? null : v.delivery_date,
      payment_terms: orNull(v.payment_terms),
      delivery_terms: orNull(v.delivery_terms),
      note: orNull(v.note),
      lines: v.lines.map((l): LineInput => ({
        item_id: Number(l.item_id),
        description: l.description.trim(),
        quantity: l.quantity,
        unit_price: l.unit_price ?? 0,
        discount_percent: l.discount_percent || '0',
        vat_rate: (l.vat_rate ?? 'none') as LineInput['vat_rate'],
      })),
    }
    if (doc) {
      await mutation.run((version) =>
        unwrap(
          quote
            ? api.PUT('/sales/quotes/{id}', { params: { path: { id: doc.id } }, body: { version, ...body } })
            : api.PUT('/sales/orders/{id}', { params: { path: { id: doc.id } }, body: { version, ...body } }),
        ),
      )
      return
    }
    const { id } = await unwrap(
      quote ? api.POST('/sales/quotes', { body: { request_id: requestId, ...body } }) : api.POST('/sales/orders', { body: { request_id: requestId, ...body } }),
    )
    await onCreated?.(id)
  }

  // The item cell fills description, price, VAT and unit from the catalogue; each but the unit
  // stays editable. Read-only lines show the stored amounts: the discount and the net instead of
  // the percentage. While editing, the net is the server's preview.
  // Per line, only an order part way says more than the progress in its header.
  const partWay = ro && doc?.status === 'posted' && (doc.delivery_state === 'partial' || doc.invoice_state === 'partial')
  const lineColumns: LineColumn<Line>[] = [
    {
      key: 'item',
      header: t('sales.line.item_col'),
      names: true,
      value: (l) => item.as('reference').render({ code: l.item_code, name: l.description }, 'cell'),
      required: true,
      width: 220,
      field: 'item_id',
      cell: (i, bare, line) => (
        <ItemField
          name={`lines.${i}.item_id`}
          label={t('sales.line.item', { n: i + 1 })}
          bare={bare}
          current={
            doc?.lines[i] && String(doc.lines[i].item_id) === line.item_id ? { id: doc.lines[i].item_id, code: doc.lines[i].item_code, name: doc.lines[i].description } : undefined
          }
          onPicked={(it, previous) => {
            // The availability read was the previous item's.
            form.setValue(`lines.${i}.available`, undefined)
            pick(i, it, previous)
          }}
        />
      ),
    },
    {
      key: 'description',
      header: t('sales.line.description_col'),
      required: true,
      field: 'description',
      cell: (i, bare) => <TextField name={`lines.${i}.description`} label={t('sales.line.description', { n: i + 1 })} bare={bare} required maxLength={500} />,
    },
    {
      key: 'quantity',
      header: t('sales.line.quantity_col'),
      numeric: true,
      required: true,
      width: 128,
      field: 'quantity',
      // The stock still free while the order waits: a warning only, sending is never blocked.
      value: (l) => (
        <>
          {quantity.render({ value: l.quantity, unit: l.unit }, 'cell')}
          {isShort(l.available, l.quantity) && (
            <div>
              <AvailableLozenge available={l.available} />
            </div>
          )}
        </>
      ),
      cell: (i, bare, line) => {
        const field = <DecimalField name={`lines.${i}.quantity`} label={t('sales.line.quantity', { n: i + 1 })} bare={bare} required scale={3} min={0} unit={<LineUnit index={i} />} />
        if (typeof line.available !== 'string') return field
        return <CellAside aside={<Shortage index={i} available={line.available} />}>{field}</CellAside>
      },
    },
    ...(partWay
      ? [
          { key: 'delivered', header: t('sales.line.delivered_col'), numeric: true, value: (l: Line) => delivered(l) },
          { key: 'invoiced', header: t('sales.line.invoiced_col'), numeric: true, value: (l: Line) => figure.render({ value: l.invoiced ?? '0' }, 'cell') },
        ]
      : []),
    {
      key: 'unit_price',
      header: t('sales.line.unit_price_col'),
      numeric: true,
      required: true,
      width: 128,
      field: 'unit_price',
      value: (l) => amount.render(dong(l.unit_price), 'cell'),
      cell: (i, bare) => (
        <CellAside aside={<LinePrice index={i} />}>
          <MoneyField name={`lines.${i}.unit_price`} label={t('sales.line.unit_price', { n: i + 1 })} bare={bare} required />
        </CellAside>
      ),
    },
    {
      key: 'discount',
      header: t(ro ? 'sales.line.discount_col' : 'sales.line.discount_percent_col'),
      numeric: true,
      width: 88,
      field: 'discount_percent',
      value: doc?.lines.some((l) => l.discount) ? (l) => amount.render(dong(l.discount), 'cell') : undefined,
      cell: (i, bare) => <DecimalField name={`lines.${i}.discount_percent`} label={t('sales.line.discount', { n: i + 1 })} bare={bare} scale={2} min={0} />,
    },
    {
      key: 'vat_rate',
      header: t('sales.line.vat_rate_col'),
      required: true,
      width: 96,
      field: 'vat_rate',
      value: (l) => vat.label(l.vat_rate),
      cell: (i, bare) => <SelectField name={`lines.${i}.vat_rate`} label={t('sales.line.vat_rate', { n: i + 1 })} bare={bare} required data={vat.options(date)} />,
    },
    {
      key: 'net',
      header: t('sales.line.net_col'),
      numeric: true,
      width: 128,
      value: (l) => amount.render(dong(l.amount - l.discount), 'cell'),
      cell: (i, bare) => <PreviewNet index={i} label={bare ? undefined : t('sales.line.net_col')} />,
    },
  ]

  return (
    <Form form={form} onSubmit={save} errorFields={errorFields}>
      <FormSection title={t(`sales.${kind}.section.general`)} description={t(`sales.${kind}.section.general_hint`)} icon={IconFileDollar}>
        <DateField name="date" label={t(`sales.${kind}.date`)} required readOnly={ro} />
        {quote ? (
          <DateField name="valid_until" label={t('sales.quote.valid_until')} description={t('sales.quote.valid_until_hint')} required readOnly={ro} />
        ) : (
          <DateField name="delivery_date" label={t('sales.order.delivery_date')} clearable readOnly={ro} />
        )}
        <OrgUnitField
          name="org_unit_id"
          label={t('sales.doc.org_unit')}
          required
          product="sales"
          permission={`sales.${kind}.${ro ? 'view' : 'edit'}`}
          readOnly={ro}
        />
        <CustomerField
          name="customer_id"
          label={t('sales.doc.customer')}
          readOnly={ro}
          current={doc ? { id: doc.customer.id, code: doc.customer.code, name: doc.customer.name } : undefined}
          onPicked={(c) => {
            if (!form.getValues('payment_terms') && c.payment_terms) form.setValue('payment_terms', c.payment_terms, { shouldDirty: true })
          }}
        />
      </FormSection>
      <FormSection
        title={t('sales.doc.section.lines')}
        description={t(ro ? 'sales.doc.section.lines_hint_ro' : 'sales.doc.section.lines_hint')}
        icon={IconListDetails}
        wide
      >
        <FormRow>
          {ro && doc ? (
            <LinesTable
              readOnly
              label={t('sales.doc.section.lines')}
              columns={lineColumns}
              lines={doc.lines}
              lineLabel={(n) => t('sales.line.title', { n })}
              footer={<Totals doc={doc} />}
            />
          ) : (
            <LinesPreview
              queryKey={salesKeys.docs.preview(kind)}
              fetch={(body, signal) => unwrap(quote ? api.POST('/sales/quotes/preview', { body, signal }) : api.POST('/sales/orders/preview', { body, signal }))}
            >
              <LinesTable
                name="lines"
                label={t('sales.doc.section.lines')}
                columns={lineColumns}
                newLine={() => ({ ...emptyLine })}
                addLabel={t('sales.line.add')}
                lineLabel={(n) => t('sales.line.title', { n })}
                removeLabel={(n) => t('sales.line.remove', { n })}
                minLines={1}
                interaction="grid"
                footer={
                  <PreviewTotals
                    labels={{
                      subtotal: t('sales.doc.subtotal'),
                      discount_total: t('sales.doc.discount_total'),
                      vat_total: t('sales.doc.vat_total'),
                      total: t('sales.doc.total'),
                    }}
                  />
                }
              />
            </LinesPreview>
          )}
        </FormRow>
      </FormSection>
      <FormSection title={t('sales.doc.section.terms')} description={t('sales.doc.section.terms_hint')} icon={IconNotes}>
        <TextField name="payment_terms" label={t('sales.doc.payment_terms')} maxLength={1000} readOnly={ro} />
        <TextField name="delivery_terms" label={t('sales.doc.delivery_terms')} maxLength={1000} readOnly={ro} />
        <TextField name="note" label={t('sales.doc.note')} maxLength={2000} multiline readOnly={ro} />
      </FormSection>
      {editable && <FormActions submitLabel={t(doc ? 'sales.common.save' : 'sales.common.create_draft')} cancelTo={doc ? undefined : `/sales/${pathOf(kind)}`} />}
      {mutation.dialog}
    </Form>
  )
}

// Only stock lines carry what was delivered.
const delivered = (l: Line) => (l.delivered === undefined ? delivery.render({ missing: 'notApplicable' }, 'cell') : figure.render({ value: l.delivered }, 'cell'))

function AvailableLozenge({ available }: { available?: string }) {
  const { t } = useTranslation()
  return <StatusLozenge tone="warning">{t('sales.line.available', { available: formatDecimal(available, 3) })}</StatusLozenge>
}

// Shortage warns while the quantity is typed; lines added in the form carry no availability.
function Shortage({ index, available }: { index: number; available?: string }) {
  const quantity = useWatch<Values, `lines.${number}.quantity`>({ name: `lines.${index}.quantity` })
  return isShort(available, quantity ?? '') && <AvailableLozenge available={available} />
}

// Totals are the stored amounts of a document no longer edited.
function Totals({ doc }: { doc: Doc }) {
  const { t } = useTranslation()
  return (
    <LinesTotals
      rows={[
        [t('sales.doc.subtotal'), formatNumber(doc.subtotal)],
        [t('sales.doc.discount_total'), formatNumber(doc.discount_total)],
        [t('sales.doc.vat_total'), formatNumber(doc.vat_total)],
        [t('sales.doc.total'), formatNumber(doc.total)],
      ]}
    />
  )
}

