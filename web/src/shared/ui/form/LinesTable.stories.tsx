import type { Meta, StoryObj } from '@storybook/react-vite'
import { useForm } from 'react-hook-form'
import { expect, userEvent, within } from 'storybook/test'
import { formatDecimal, formatNumber } from '@/shared/i18n'
import { DecimalField, IntegerField, MoneyField, TextField } from './fields'
import { Form, FormActions, FormRow, FormSection } from './Form'
import { LinesTable, LinesTotals } from './LinesTable'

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
