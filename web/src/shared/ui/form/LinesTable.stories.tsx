import { Stack } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import { useForm } from 'react-hook-form'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { LinePrice, LinesPreview, LineUnit, PreviewNet, PreviewTotals, usePickItem, type PreviewRequest, type PreviewResponse } from '@/shared/document'
import { formatDecimal, formatNumber } from '@/shared/i18n'
import { item } from '@/shared/master'
import { amount, defineProgress, dong, figure, quantity } from '@/shared/value'
import { Section } from '../Section'
import { StatusLozenge } from '../StatusLozenge'
import { DecimalField, IntegerField, MoneyField, SelectField, TextField } from './fields'
import { Form, FormActions, FormRow, FormSection } from './Form'
import { CellAside, LinesTable, LinesTotals, type LineColumn } from './LinesTable'
import { RemoteSelectField } from './RemoteSelectField'

const meta: Meta<typeof LinesTable> = {
  title: 'App/Form/LinesTable',
  component: LinesTable,
  subcomponents: { LinesTotals },
  parameters: {
    docs: {
      description: {
        component: [
          'Document lines: add, remove, Tab between cells, totals below; also read-only.',
          "**Use when** a document's item lines.",
          '**Avoid** a list of records: use DataTable.',
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof LinesTable>

const totals: [string, string][] = [
  ['Cộng tiền hàng', formatNumber(3000000)],
  ['Tổng thanh toán', formatNumber(3240000)],
]

function Editable() {
  const form = useForm({ defaultValues: { levels: 2, lines: [{ description: 'Dịch vụ tư vấn', quantity: '2', unit_price: 1500000 }] } })
  return (
    <Form form={form} onSubmit={async () => {}}>
      <FormSection title="Form">
        <IntegerField name="levels" label="Số cấp duyệt" min={1} max={5} />
        <FormRow>
          <LinesTable
            name="lines"
            label="Dòng chứng từ"
            columns={[
              { key: 'description', header: 'Tên', required: true, cell: (i, bare) => <TextField name={`lines.${i}.description`} label={`Tên (${i + 1})`} bare={bare} required /> },
              { key: 'quantity', header: 'Số lượng', numeric: true, width: 110, cell: (i, bare) => <DecimalField name={`lines.${i}.quantity`} label={`Số lượng (${i + 1})`} bare={bare} scale={3} min={0} /> },
              { key: 'unit_price', header: 'Số tiền', numeric: true, width: 140, cell: (i, bare) => <MoneyField name={`lines.${i}.unit_price`} label={`Số tiền (${i + 1})`} bare={bare} /> },
            ]}
            newLine={() => ({ description: '', quantity: '1', unit_price: 0 })}
            addLabel="Thêm"
            lineLabel={(n) => `# ${n}`}
            removeLabel={(n) => `Xóa dòng ${n}`}
            minLines={1}
            footer={<LinesTotals note="Số tiền tính theo lần lưu gần nhất." rows={totals} />}
          />
        </FormRow>
      </FormSection>
      <FormActions submitLabel="Lưu" />
    </Form>
  )
}

// Lines edited inside a form: Thêm appends a blank line, each line has its own remove button.
export const Edit: Story = {
  render: () => <Editable />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    await userEvent.click(canvas.getByRole('button', { name: 'Thêm' }))
    const added = canvas.getByRole('textbox', { name: /^Tên \(2\)/ })
    await expect(added).toHaveValue('')
    await userEvent.type(added, 'Phí vận chuyển')
    await expect(canvas.getByRole('button', { name: 'Xóa dòng 2' })).toBeVisible()
  },
}

type Line = { description: string; quantity: string; unit_price: number }

// Saved lines, read-only, with the same totals below.
export const ReadOnly: Story = {
  render: () => (
    <LinesTable<Line>
      readOnly
      label="Dòng chứng từ"
      lines={[
        { description: 'Bàn làm việc', quantity: '2', unit_price: 1000000 },
        { description: 'Ghế xoay', quantity: '1.5', unit_price: 666667 },
      ]}
      columns={[
        { key: 'description', header: 'Tên', value: (l) => l.description },
        { key: 'quantity', header: 'Số lượng', numeric: true, value: (l) => formatDecimal(l.quantity, 3) },
        { key: 'unit_price', header: 'Số tiền', numeric: true, value: (l) => formatNumber(l.unit_price) },
      ]}
      lineLabel={(n) => `# ${n}`}
      footer={<LinesTotals rows={totals} />}
    />
  ),
}

// An order's saved lines, as its page shows them.
type OrderLine = { code: string; name: string; quantity: string; unit: string; price: number; discount: number; vat: string; delivered?: string; invoiced: string; available?: string }
const ordered: OrderLine[] = [
  { code: 'SP0107', name: 'Gạo ST25 túi 5kg', quantity: '1200', unit: 'túi', price: 185_000, discount: 0, vat: '5%', delivered: '800', invoiced: '800' },
  { code: 'SP0231', name: 'Hạt điều rang muối loại 1, đóng hộp thiếc 500g', quantity: '2.5', unit: 'tạ', price: 38_500_000, discount: 0, vat: '8%', delivered: '0', invoiced: '0' },
  { code: 'DV-VC', name: 'Vận chuyển nội thành', quantity: '3', unit: 'chuyến', price: 350_000, discount: 0, vat: '8%', invoiced: '3' },
]
const discounted = ordered.map((l, i) => (i === 0 ? { ...l, discount: 11_100_000 } : l))
const waiting = ordered.map((l, i): OrderLine => ({ ...l, delivered: undefined, invoiced: '0', available: i === 0 ? '950' : undefined }))

const net = (l: OrderLine) => Number(l.quantity) * l.price - l.discount
const delivery = defineProgress({ what: 'Giao hàng', notApplicable: 'Không cần' })

const orderColumns = (lines: OrderLine[], progress: boolean): LineColumn<OrderLine>[] => [
  { key: 'item', header: 'Mặt hàng', names: true, value: (l) => item.as('reference').render({ code: l.code, name: l.name }, 'cell') },
  {
    key: 'quantity',
    header: 'Số lượng',
    numeric: true,
    value: (l) => (
      <>
        {quantity.render({ value: l.quantity, unit: l.unit }, 'cell')}
        {l.available && (
          <div>
            <StatusLozenge tone="warning">{`Còn ${formatDecimal(l.available, 3)}`}</StatusLozenge>
          </div>
        )}
      </>
    ),
  },
  ...(progress
    ? [
        { key: 'delivered', header: 'Đã giao', numeric: true, value: (l: OrderLine) => (l.delivered === undefined ? delivery.render({ missing: 'notApplicable' }, 'cell') : figure.render({ value: l.delivered }, 'cell')) },
        { key: 'invoiced', header: 'Đã xuất HĐ', numeric: true, value: (l: OrderLine) => figure.render({ value: l.invoiced }, 'cell') },
      ]
    : []),
  { key: 'price', header: 'Đơn giá (đ)', numeric: true, value: (l) => amount.render(dong(l.price), 'cell') },
  ...(lines.some((l) => l.discount) ? [{ key: 'discount', header: 'Chiết khấu (đ)', numeric: true, value: (l: OrderLine) => amount.render(dong(l.discount), 'cell') }] : []),
  { key: 'vat', header: 'Thuế', value: (l) => l.vat },
  { key: 'net', header: 'Thành tiền (đ)', numeric: true, value: (l) => amount.render(dong(net(l)), 'cell') },
]

// The main column of an order's page in a 1280px window.
const Column = ({ children }: { children: ReactNode }) => <div style={{ maxWidth: 540 }}>{children}</div>
const Lines = ({ title, hint, lines, columns }: { title: string; hint: string; lines: OrderLine[]; columns: LineColumn<OrderLine>[] }) => (
  <Section title={title} description={hint}>
    <Column>
      <LinesTable<OrderLine> readOnly label={title} lines={lines} columns={columns} lineLabel={(n) => `Dòng ${n}`} />
    </Column>
  </Section>
)

export const OrderLines: Story = {
  name: 'Dòng hàng của đơn',
  render: () => (
    <Stack gap="lg">
      <Lines title="Đơn chưa giao hoặc đã giao đủ" hint="Tiến độ ở đầu trang đã nói hết, nên bảng không lặp lại." lines={ordered} columns={orderColumns(ordered, false)} />
      <Lines title="Đơn đang giao dở" hint="Đã giao và đã xuất hóa đơn đứng ngay cạnh số lượng để so. Phần còn lại cuộn ngang, mặt hàng luôn ở lại." lines={ordered} columns={orderColumns(ordered, true)} />
      <Lines title="Có dòng được chiết khấu" hint="Cột Chiết khấu chỉ hiện khi có." lines={discounted} columns={orderColumns(discounted, false)} />
      <Lines title="Đơn chờ duyệt, thiếu hàng" hint="Số còn trong kho nằm dưới số lượng đặt." lines={waiting} columns={orderColumns(waiting, false)} />
    </Stack>
  ),
}

// Grid: a quotation's lines as Sales edits them. The catalogue and the preview answer in the
// browser; the preview's figures stand in for the server's.
const catalogue = [
  { id: 1, code: 'MIN-LZ', name: 'Máy in laser HP M211', unit: 'cái', price: 3_900_000, vat_rate: '10' },
  { id: 2, code: 'GIAY-A4', name: 'Giấy A4 Double A 80gsm', unit: 'ram', price: 68_000, vat_rate: '10' },
  { id: 3, code: 'MUC-136', name: 'Hộp mực HP 136A', unit: 'hộp', price: 1_250_000, vat_rate: '8' },
  { id: 4, code: 'DV-VC', name: 'Vận chuyển nội thành', unit: 'chuyến', price: 350_000, vat_rate: '8' },
]
const searchItems = async (q: string) => catalogue.filter((it) => `${it.code} ${it.name}`.toLowerCase().includes(q.toLowerCase()))
const vatRates = [
  { value: '0', label: '0%' },
  { value: '8', label: '8%' },
  { value: '10', label: '10%' },
]

// Stands in for POST …/preview: whole đồng, half away from zero, VAT per line, none without the header.
async function fakePreview(body: PreviewRequest): Promise<PreviewResponse> {
  await new Promise((r) => setTimeout(r, 150))
  const lines = body.lines.map((l) => {
    const amount = Math.round(Number(l.quantity) * l.unit_price)
    const discount = Math.round((amount * Number(l.discount_percent)) / 100)
    const vat = Math.round(((amount - discount) * Number(l.vat_rate)) / 100)
    return { amount, discount, net: amount - discount, vat }
  })
  const sum = (f: (l: (typeof lines)[number]) => number) => lines.reduce((s, l) => s + f(l), 0)
  const subtotal = sum((l) => l.amount)
  const discount_total = sum((l) => l.discount)
  const vat_total = sum((l) => l.vat)
  if (!body.date || !body.org_unit_id) {
    return { lines: lines.map((l) => ({ ...l, vat: null })), totals: { subtotal, discount_total, vat_total: null, total: null } }
  }
  return { lines, totals: { subtotal, discount_total, vat_total, total: subtotal - discount_total + vat_total } }
}

type GridLine = { item_id: string | null; item_code: string; description: string; quantity: string; unit_price: number | null; discount_percent: string; vat_rate: string | null; unit?: string }
const blank: GridLine = { item_id: null, item_code: '', description: '', quantity: '1', unit_price: null, discount_percent: '0', vat_rate: null }

function Grid({ lines, header = true }: { lines: GridLine[]; header?: boolean }) {
  const form = useForm({ defaultValues: { date: header ? '2026-12-18' : null, org_unit_id: header ? '2' : null, lines } })
  const pick = usePickItem(form)
  const columns: LineColumn[] = [
    {
      key: 'item',
      header: 'Mặt hàng',
      required: true,
      width: 220,
      field: 'item_id',
      cell: (i, bare) => (
        <RemoteSelectField
          name={`lines.${i}.item_id`}
          label={`Mặt hàng (${i + 1})`}
          bare={bare}
          required
          queryKey={(q) => ['storybook', 'items', q]}
          search={searchItems}
          current={lines[i]?.item_id ? catalogue.find((it) => String(it.id) === lines[i]?.item_id) : undefined}
          meta={(it) => `${it.unit} · ${formatNumber(it.price)} đ`}
          onPicked={(it, previous) => pick(i, it, previous)}
        />
      ),
    },
    { key: 'description', header: 'Diễn giải', required: true, field: 'description', cell: (i, bare) => <TextField name={`lines.${i}.description`} label={`Diễn giải (${i + 1})`} bare={bare} required /> },
    {
      key: 'quantity',
      header: 'Số lượng',
      numeric: true,
      required: true,
      width: 128,
      field: 'quantity',
      cell: (i, bare) => <DecimalField name={`lines.${i}.quantity`} label={`Số lượng (${i + 1})`} bare={bare} required scale={3} min={0} unit={<LineUnit index={i} />} />,
    },
    {
      key: 'unit_price',
      header: 'Đơn giá (đ)',
      numeric: true,
      required: true,
      width: 128,
      field: 'unit_price',
      cell: (i, bare) => (
        <CellAside aside={<LinePrice index={i} />}>
          <MoneyField name={`lines.${i}.unit_price`} label={`Đơn giá (${i + 1})`} bare={bare} required />
        </CellAside>
      ),
    },
    { key: 'discount', header: 'Chiết khấu %', numeric: true, width: 88, field: 'discount_percent', cell: (i, bare) => <DecimalField name={`lines.${i}.discount_percent`} label={`Chiết khấu % (${i + 1})`} bare={bare} scale={2} min={0} /> },
    { key: 'vat_rate', header: 'Thuế suất', required: true, width: 96, field: 'vat_rate', cell: (i, bare) => <SelectField name={`lines.${i}.vat_rate`} label={`Thuế suất (${i + 1})`} bare={bare} required data={vatRates} /> },
    { key: 'net', header: 'Thành tiền (đ)', numeric: true, width: 128, cell: (i, bare) => <PreviewNet index={i} label={bare ? undefined : 'Thành tiền (đ)'} /> },
  ]
  return (
    <Form form={form} onSubmit={async () => {}}>
      <FormSection title="Dòng hàng" description="Giá và thuế suất lấy sẵn từ danh mục, sửa được trên từng dòng" wide>
        <FormRow>
          <LinesPreview queryKey={['storybook', 'preview']} fetch={fakePreview}>
            <LinesTable
              name="lines"
              label="Dòng hàng"
              columns={columns}
              newLine={() => ({ ...blank })}
              addLabel="Thêm dòng hàng"
              lineLabel={(n) => `Dòng ${n}`}
              removeLabel={(n) => `Xóa dòng ${n}`}
              minLines={1}
              interaction="grid"
              footer={<PreviewTotals labels={{ subtotal: 'Tạm tính (đ)', discount_total: 'Chiết khấu (đ)', vat_total: 'Thuế GTGT (đ)', total: 'Tổng cộng (đ)' }} />}
            />
          </LinesPreview>
        </FormRow>
      </FormSection>
      <FormActions submitLabel="Tạo nháp" cancelTo="/" />
    </Form>
  )
}

const filled: GridLine[] = [
  { item_id: '1', item_code: 'MIN-LZ', description: 'Máy in laser HP M211', quantity: '3', unit_price: 3_900_000, discount_percent: '0', vat_rate: '10', unit: 'cái' },
  { item_id: '2', item_code: 'GIAY-A4', description: 'Giấy A4 Double A 80gsm', quantity: '20', unit_price: 68_000, discount_percent: '5', vat_rate: '10', unit: 'ram' },
  { item_id: '3', item_code: 'MUC-136', description: 'Hộp mực HP 136A', quantity: '6', unit_price: 1_150_000, discount_percent: '0', vat_rate: '10', unit: 'hộp' },
]

const focused = () => document.activeElement as HTMLElement

// Keyboard only: pick an item, the quantity is next with its value selected; Enter runs to the
// line's end and past it into a new line.
export const GridEntry: Story = {
  render: () => <Grid lines={[{ ...blank }]} />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const item = canvas.getByRole('combobox', { name: 'Mặt hàng (1)' })
    await userEvent.click(item)
    await userEvent.keyboard('giay')
    const option = await within(document.body).findByRole('option', { name: /GIAY-A4/ })
    await expect(option).toHaveTextContent('ram · 68.000 đ')
    await userEvent.keyboard('{ArrowDown}{Enter}')
    await waitFor(() => expect(focused()).toHaveAccessibleName('Số lượng (1)'))
    await expect(canvas.getByRole('textbox', { name: 'Diễn giải (1)' })).toHaveValue('Giấy A4 Double A 80gsm')
    await userEvent.keyboard('20{Enter}')
    await expect(focused()).toHaveAccessibleName('Đơn giá (1)')
    await userEvent.keyboard('{Enter}{Enter}')
    await expect(focused()).toHaveAccessibleName('Thuế suất (1)')
    await userEvent.keyboard('{Enter}')
    await waitFor(() => expect(focused()).toHaveAccessibleName('Mặt hàng (2)'))
    await waitFor(() => expect(canvas.getByText('1.496.000')).toBeVisible())
    await expect(canvas.getByText('Tạm tính, sẽ tính lại khi lưu.')).toBeVisible()
  },
}

// Up and down keep the column; a number does not step on them.
export const GridArrows: Story = {
  render: () => <Grid lines={filled} />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const qty = canvas.getByRole('textbox', { name: 'Số lượng (2)' })
    await userEvent.click(qty)
    await userEvent.keyboard('{ArrowDown}')
    await expect(focused()).toHaveAccessibleName('Số lượng (3)')
    await expect(qty).toHaveValue('20')
    await userEvent.keyboard('{ArrowUp}{ArrowUp}')
    await expect(focused()).toHaveAccessibleName('Số lượng (1)')
  },
}

// A failed save marks the lines without making them taller; the message shows on focus.
export const GridErrors: Story = {
  render: () => <Grid lines={[filled[0]!, { ...blank }]} />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const row = canvas.getByRole('textbox', { name: 'Diễn giải (2)' }).closest('tr')!
    const height = row.getBoundingClientRect().height
    await userEvent.click(canvas.getByRole('button', { name: 'Tạo nháp' }))
    await expect(canvas.getByRole('img', { name: 'Dòng 2 có 4 lỗi' })).toBeVisible()
    await expect(row.getBoundingClientRect().height).toBe(height)
    await userEvent.click(canvas.getByRole('textbox', { name: 'Diễn giải (2)' }))
    await expect(await within(document.body).findByRole('tooltip')).toHaveTextContent('Chưa nhập.')
    await expect(canvas.getByRole('textbox', { name: 'Diễn giải (2)' })).toHaveAccessibleDescription('Chưa nhập.')
  },
}

// Another item replaces a typed description and price; the toast undoes it.
export const GridItemChange: Story = {
  render: () => <Grid lines={filled} />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const description = canvas.getByRole('textbox', { name: 'Diễn giải (3)' })
    await userEvent.clear(description)
    await userEvent.type(description, 'Mực in giao kho Huế')
    await userEvent.click(canvas.getByRole('combobox', { name: 'Mặt hàng (3)' }))
    await userEvent.keyboard('{Control>}a{/Control}máy in')
    await userEvent.click(await within(document.body).findByRole('option', { name: /MIN-LZ/ }))
    await expect(description).toHaveValue('Máy in laser HP M211')
    const undo = await within(document.body).findByRole('button', { name: 'Hoàn tác' })
    await expect(document.body).toHaveTextContent('Dòng 3: diễn giải, đơn giá đã sửa được thay theo MIN-LZ.')
    await expect(document.body).toHaveTextContent('đơn vị tính đổi từ hộp sang cái')
    await userEvent.click(undo)
    await expect(description).toHaveValue('Mực in giao kho Huế')
    await expect(canvas.getByRole('textbox', { name: 'Đơn giá (3)' })).toHaveValue('1.150.000')
  },
}

// Three filled lines: each net and the totals as the server would answer.
export const GridPopulated: Story = {
  render: () => <Grid lines={filled} />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    await waitFor(() => expect(canvas.getByText('21.881.200')).toBeVisible())
  },
}

// A new document before its date and org unit: the nets show, VAT and total wait for them.
export const GridNoHeader: Story = {
  render: () => <Grid lines={filled} header={false} />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    await waitFor(() => expect(canvas.getByText('11.700.000')).toBeVisible())
    await expect(canvas.getByText('19.960.000')).toBeVisible()
    await expect(canvas.getByText('Chọn ngày và đơn vị để tính thuế.')).toBeVisible()
  },
}
